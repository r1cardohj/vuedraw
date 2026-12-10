package host

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime/pprof"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dop251/goja"
	vuedrawnative "github.com/r1cardohj/vuedraw/native"
	nativemarkdown "github.com/r1cardohj/vuedraw/native/markdown"
)

// TestMarkdownTypingPerf drives the real markdown example bundle through the
// host the way a keystroke does and reports where the time goes. It is a
// manual diagnostic, not part of the suite:
//
//	VUEDRAW_TYPING_BUNDLE=<abs path>/app.js \
//	  go test ./internal/host -run TestMarkdownTypingPerf -v
func TestMarkdownTypingPerf(t *testing.T) {
	bundlePath := os.Getenv("VUEDRAW_TYPING_BUNDLE")
	if bundlePath == "" {
		t.Skip("set VUEDRAW_TYPING_BUNDLE to a built app.js")
	}
	bundle, err := os.ReadFile(bundlePath)
	if err != nil {
		t.Fatal(err)
	}

	var parseNanos atomic.Int64
	var parseCount atomic.Int64
	commands := vuedrawnative.NewRegistry()
	commands.MustRegister("markdown.parse", vuedrawnative.StringHandler(func(payload string) (string, error) {
		var request struct {
			Source string `json:"source"`
		}
		if err := json.Unmarshal([]byte(payload), &request); err != nil {
			return "", err
		}
		start := time.Now()
		encoded, err := nativemarkdown.ParseJSON(request.Source)
		parseNanos.Add(int64(time.Since(start)))
		parseCount.Add(1)
		if err != nil {
			return "", err
		}
		return string(encoded), nil
	}))

	app, err := newApplicationConfigured("app.js", string(bundle), Config{
		NativeFeatures: []string{"markdown"},
		Commands:       commands,
	})
	if err != nil {
		t.Fatal(err)
	}
	app.invalidate = func() {}

	// Time the Go side of each frame the JS renderer sends, measured inside
	// goja so JS serialization and diffing stay on the other side of it.
	if _, err := app.js.RunScript("perf.js", `
globalThis.__perf = { patchCalls: 0, patchMs: 0, patchBytes: 0, renderCalls: 0, renderMs: 0, renderBytes: 0, layoutCalls: 0, inflight: 0 };
const perfNative = globalThis.__vuedrawNative;
const perfPatchTree = perfNative.patchTree.bind(perfNative);
perfNative.patchTree = (payload) => {
  const started = Date.now();
  perfPatchTree(payload);
  __perf.patchCalls += 1;
  __perf.patchMs += Date.now() - started;
  __perf.patchBytes += payload.length;
};
const perfRenderTree = perfNative.renderTree.bind(perfNative);
perfNative.renderTree = (payload) => {
  const started = Date.now();
  perfRenderTree(payload);
  __perf.renderCalls += 1;
  __perf.renderMs += Date.now() - started;
  __perf.renderBytes += payload.length;
};
const perfDesktop = globalThis.__vuedrawDesktop;
const perfLayout = perfDesktop.layout.bind(perfDesktop);
perfDesktop.layout = (id, event) => {
  __perf.layoutCalls += 1;
  perfLayout(id, event);
};
const perfInvoke = perfNative.invoke.bind(perfNative);
perfNative.invoke = (method, payload) => {
  if (method !== 'markdown.parse') return perfInvoke(method, payload);
  __perf.inflight += 1;
  const promise = perfInvoke(method, payload);
  promise.then(() => { __perf.inflight -= 1; });
  return promise;
};
globalThis.__slowThen = [];
const perfThen = Promise.prototype.then;
Promise.prototype.then = function (onFulfilled, onRejected) {
  if (typeof onFulfilled !== 'function') return perfThen.call(this, onFulfilled, onRejected);
  const label = String(onFulfilled).slice(0, 140).replace(/\s+/g, ' ');
  const wrapped = function (value) {
    const started = Date.now();
    try {
      return onFulfilled.call(this, value);
    } finally {
      const elapsed = Date.now() - started;
      if (elapsed >= 20 && __slowThen.length < 60) __slowThen.push(elapsed + 'ms ' + label);
    }
  };
  return perfThen.call(this, wrapped, onRejected);
};
`); err != nil {
		t.Fatal(err)
	}
	type perfCounters struct {
		patchCalls, patchMs, patchBytes    int64
		renderCalls, renderMs, renderBytes int64
		layoutCalls, inflight              int64
	}
	readPerf := func() perfCounters {
		obj := app.js.Get("__perf").ToObject(app.js)
		return perfCounters{
			patchCalls:  obj.Get("patchCalls").ToInteger(),
			patchMs:     obj.Get("patchMs").ToInteger(),
			patchBytes:  obj.Get("patchBytes").ToInteger(),
			renderCalls: obj.Get("renderCalls").ToInteger(),
			renderMs:    obj.Get("renderMs").ToInteger(),
			renderBytes: obj.Get("renderBytes").ToInteger(),
			layoutCalls: obj.Get("layoutCalls").ToInteger(),
			inflight:    obj.Get("inflight").ToInteger(),
		}
	}

	runFrames := func() {
		frames := make([]int, 0, len(app.animationFrames))
		for id := range app.animationFrames {
			frames = append(frames, id)
		}
		native := make([]int, 0, len(app.nativeAnimationFrames))
		for id := range app.nativeAnimationFrames {
			native = append(native, id)
		}
		for _, id := range native {
			if err := app.runAnimationFrame(id); err != nil {
				t.Fatal(err)
			}
		}
		for _, id := range frames {
			if err := app.runAnimationFrame(id); err != nil {
				t.Fatal(err)
			}
		}
	}
	flush := func() {
		if _, err := app.js.RunString(""); err != nil {
			t.Fatal(err)
		}
	}
	pump := func(until func() bool, timeout time.Duration) {
		t.Helper()
		deadline := time.Now().Add(timeout)
		for time.Now().Before(deadline) {
			runFrames()
			_ = app.processNativeResults()
			flush()
			if until() {
				return
			}
			time.Sleep(2 * time.Millisecond)
		}
		t.Fatalf("timed out (parses=%d, inflight=%d, pending=%d)", parseCount.Load(), readPerf().inflight, len(app.native.pending))
	}

	stats := func(label string, values []time.Duration) {
		if len(values) == 0 {
			return
		}
		sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
		var sum time.Duration
		for _, v := range values {
			sum += v
		}
		t.Logf("%-30s n=%2d min=%8.2fms median=%8.2fms max=%8.2fms", label, len(values),
			float64(values[0].Microseconds())/1000,
			float64(values[len(values)/2].Microseconds())/1000,
			float64(values[len(values)-1].Microseconds())/1000)
	}
	ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

	flush()

	var textareaID int
	for id, node := range app.nativeNodes {
		if node.Type == "textarea" {
			textareaID = id
		}
	}
	if textareaID == 0 {
		t.Fatal("no textarea in the native tree")
	}
	if _, err := app.dispatchPointer(goja.Undefined(),
		app.js.ToValue("pointerdown"), app.js.ToValue(10), app.js.ToValue(100),
		app.js.ToValue(textareaID), app.js.ToValue(0), app.js.ToValue(1)); err != nil {
		t.Fatal(err)
	}
	flush()

	// Settle the initial parse. Do not wait for every invoke (the sample doc's
	// image load may still be in flight).
	pump(func() bool { return parseCount.Load() > 0 && readPerf().inflight == 0 }, 10*time.Second)

	// Inject a large document the way IME/paste text arrives.
	docBytes := 100 << 10
	if raw := os.Getenv("VUEDRAW_TYPING_DOC_KB"); raw != "" {
		var kb int
		if _, err := fmt.Sscan(raw, &kb); err == nil && kb > 0 {
			docBytes = kb << 10
		}
	}
	var doc strings.Builder
	for i := 0; doc.Len() < docBytes; i++ {
		fmt.Fprintf(&doc,
			"## Section %d\n\nParagraph %d with **bold**, `code`, and [link](https://example.com/%d).\n\n- item %d\n- item %d\n\n",
			i, i, i, i, i+1)
	}
	large := doc.String()
	t.Logf("document: %d bytes, native nodes before: %d", len(large), len(app.nativeNodes))

	start := time.Now()
	if _, err := app.textInput(goja.Undefined(), app.js.ToValue(large)); err != nil {
		t.Fatal(err)
	}
	injectInput := time.Since(start)
	start = time.Now()
	flush()
	injectFlush := time.Since(start)
	t.Logf("inject text: input=%8.2fms flush=%8.2fms", ms(injectInput), ms(injectFlush))

	parsesBefore := parseCount.Load()
	parseNanos.Store(0)
	pump(func() bool { return parseCount.Load() > parsesBefore && readPerf().inflight == 0 }, 20*time.Second)
	t.Logf("injected doc parse go: %8.2fms, native nodes after: %d", ms(time.Duration(parseNanos.Swap(0))), len(app.nativeNodes))

	// Fast typing: one character per call. The Vue render flush runs before
	// textInput returns (goja drains promise jobs on return to Go).
	var inputs, flushes, patchTimes []time.Duration
	var patchCalls []int
	var patchBytesTotal int64
	for i := 0; i < 20; i++ {
		before := readPerf()
		start := time.Now()
		if _, err := app.textInput(goja.Undefined(), app.js.ToValue("x")); err != nil {
			t.Fatal(err)
		}
		inputs = append(inputs, time.Since(start))
		after := readPerf()
		patchCalls = append(patchCalls, int(after.patchCalls-before.patchCalls))
		patchTimes = append(patchTimes, time.Duration(after.patchMs-before.patchMs)*time.Millisecond)
		patchBytesTotal += after.patchBytes - before.patchBytes
		start = time.Now()
		flush()
		flushes = append(flushes, time.Since(start))
	}
	stats("type char: input total", inputs)
	stats("type char: go patchTree", patchTimes)
	stats("type char: post flush", flushes)
	var totalCalls int
	for _, c := range patchCalls {
		totalCalls += c
	}
	t.Logf("patchTree calls per char: %d (total %d); payload %.1fKB total; native nodes: %d",
		len(patchCalls), totalCalls, float64(patchBytesTotal)/1024, len(app.nativeNodes))

	// Let the debounce fire and apply the parse that followed the burst.
	parsesBefore = parseCount.Load()
	time.Sleep(150 * time.Millisecond)
	burstStart := time.Now()
	pump(func() bool { return parseCount.Load() > parsesBefore && readPerf().inflight == 0 }, 20*time.Second)
	t.Logf("burst settle (after debounce wait): %8.2fms", ms(time.Since(burstStart)))

	// Repeat single-character edits with the preview parse applied each time.
	// The parse result is split into promise resolution and microtask flush.
	if _, err := app.js.RunScript("reset.js", `globalThis.__slowThen.length = 0;`); err != nil {
		t.Fatal(err)
	}
	parseNanos.Store(0)
	var settle, applyTimes []time.Duration
	profile, err := os.CreateTemp("", "vuedraw-typing-*.pprof")
	if err == nil {
		if err := pprof.StartCPUProfile(profile); err != nil {
			t.Logf("cpu profile: %v", err)
			profile.Close()
			profile = nil
		}
	}
	for i := 0; i < 5; i++ {
		if _, err := app.textInput(goja.Undefined(), app.js.ToValue("y")); err != nil {
			t.Fatal(err)
		}
		flush()
		time.Sleep(150 * time.Millisecond)
		before := parseCount.Load()
		countersBefore := readPerf()
		start = time.Now()
		pump(func() bool { return parseCount.Load() > before && readPerf().inflight == 0 }, 20*time.Second)
		applyTimes = append(applyTimes, time.Since(start))
		settle = append(settle, time.Since(start))
		countersAfter := readPerf()
		t.Logf("edit %d: apply=%8.2fms patch=%d calls/%5dms/%6.1fKB render=%d/%dms/%5.1fKB layout=%d",
			i, ms(applyTimes[len(applyTimes)-1]),
			countersAfter.patchCalls-countersBefore.patchCalls,
			countersAfter.patchMs-countersBefore.patchMs,
			float64(countersAfter.patchBytes-countersBefore.patchBytes)/1024,
			countersAfter.renderCalls-countersBefore.renderCalls,
			countersAfter.renderMs-countersBefore.renderMs,
			float64(countersAfter.renderBytes-countersBefore.renderBytes)/1024,
			countersAfter.layoutCalls-countersBefore.layoutCalls)
	}
	if profile != nil {
		pprof.StopCPUProfile()
		profile.Close()
		t.Logf("cpu profile: %s", profile.Name())
	}
	stats("edit: settle after debounce", settle)
	t.Logf("editor parse go: %8.2fms total over 5 edits", ms(time.Duration(parseNanos.Swap(0))))
	if slow := app.js.Get("__slowThen"); slow != nil {
		if entries, ok := slow.Export().([]interface{}); ok {
			for _, entry := range entries {
				t.Logf("slow continuation: %v", entry)
			}
		}
	}
}
