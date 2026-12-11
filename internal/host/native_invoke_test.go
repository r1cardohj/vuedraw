//go:build !moejs

package host

import (
	"encoding/json"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/r1cardohj/vuedraw/native"
	nativefs "github.com/r1cardohj/vuedraw/native/fs"
	markdowncmd "github.com/r1cardohj/vuedraw/native/markdown"
)

func newNativeInvokeTestApplication(t *testing.T, method string) *application {
	t.Helper()
	app, err := newApplicationFromSource("app.js", `
globalThis.nativeResult = "";
globalThis.nativeError = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
globalThis.nativePromise = globalThis.__vuedrawNative.invoke(`+strconv.Quote(method)+`, "null").then(
  value => { globalThis.nativeResult = value; },
  error => { globalThis.nativeError = String(error); }
);
`)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func waitNativeResult(t *testing.T, app *application) nativeInvokeResult {
	t.Helper()
	select {
	case result := <-app.native.results:
		return result
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for native invocation")
		return nativeInvokeResult{}
	}
}

func TestNativeInvokeResolvesPromise(t *testing.T) {
	app := newNativeInvokeTestApplication(t, "os.getInfo")
	if got := app.js.Get("nativeResult").String(); got != "" {
		t.Fatalf("native invocation resolved synchronously: %q", got)
	}
	result := waitNativeResult(t, app)
	if result.err != nil {
		t.Fatal(result.err)
	}
	app.completeNativeResult(result)
	if err := app.processNativeResults(); err != nil {
		t.Fatal(err)
	}
	wantPlatform := `"platform":"` + runtime.GOOS + `"`
	if got := app.js.Get("nativeResult").String(); !strings.Contains(got, wantPlatform) {
		t.Fatalf("native result = %q, want platform %s", got, runtime.GOOS)
	}
	if got := app.js.Get("nativeError").String(); got != "" {
		t.Fatalf("unexpected native error: %q", got)
	}
}

func TestNativeInvokeRejectsDisabledFeature(t *testing.T) {
	commands := native.NewRegistry()
	nativefs.Register(commands)
	app, err := newApplicationConfigured("app.js", `
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`, Config{Commands: commands})
	if err != nil {
		t.Fatal(err)
	}
	_, err = app.executeNativeMethod("fs.exists", `{"path":"unused"}`)
	if err == nil || !strings.Contains(err.Error(), `native feature "fs" is disabled`) {
		t.Fatalf("disabled feature error = %v", err)
	}
}

func TestNativeInvokeRejectsUnknownMethod(t *testing.T) {
	app := newNativeInvokeTestApplication(t, "missing.method")
	result := waitNativeResult(t, app)
	if result.err == nil {
		t.Fatal("expected an unknown method error")
	}
	app.completeNativeResult(result)
	if err := app.processNativeResults(); err != nil {
		t.Fatal(err)
	}
	if got := app.js.Get("nativeError").String(); !strings.Contains(got, "unknown native method") {
		t.Fatalf("native error = %q, want unknown method error", got)
	}
	if got := app.js.Get("nativeResult").String(); got != "" {
		t.Fatalf("unexpected native result: %q", got)
	}
}

const markdownFeatureTestSource = `
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`

func TestMarkdownParseFeature(t *testing.T) {
	commands := native.NewRegistry()
	markdowncmd.Register(commands)
	app, err := newApplicationConfigured("app.js", markdownFeatureTestSource, Config{Commands: commands, NativeFeatures: []string{"markdown"}})
	if err != nil {
		t.Fatal(err)
	}
	result, err := app.executeNativeMethod("markdown.parse", `{"source":"# hi"}`)
	if err != nil {
		t.Fatalf("markdown.parse: %v", err)
	}
	var root struct {
		Kind     string `json:"kind"`
		Children []struct {
			Kind  string `json:"kind"`
			Level int    `json:"level"`
		} `json:"children"`
	}
	if err := json.Unmarshal([]byte(result), &root); err != nil {
		t.Fatal(err)
	}
	if root.Kind != "document" || len(root.Children) == 0 || root.Children[0].Kind != "heading" || root.Children[0].Level != 1 {
		t.Fatalf("parse result = %+v", root)
	}
	if _, err := app.executeNativeMethod("markdown.parse", "not json"); err == nil {
		t.Fatal("invalid payload accepted")
	}
	gated, err := newApplicationConfigured("app.js", markdownFeatureTestSource, Config{Commands: commands})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gated.executeNativeMethod("markdown.parse", `{"source":"# hi"}`); err == nil {
		t.Fatal("markdown.parse available without the markdown feature")
	}
}

func TestDialogCommandsAlwaysRegistered(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		t.Skip("platform shows real dialogs")
	}
	app := newNativeInvokeTestApplication(t, "os.getInfo")
	for _, method := range []string{"dialog.openFile", "dialog.saveFile", "dialog.openDirectory"} {
		_, err := app.executeNativeMethod(method, `{"title":"t"}`)
		if err == nil {
			continue
		}
		if strings.Contains(err.Error(), "unknown native method") {
			t.Fatalf("%s not registered: %v", method, err)
		}
		// Platform stubs or headless hosts may reject showing a dialog; registration is what matters.
		if !strings.Contains(err.Error(), "unavailable") && !strings.Contains(err.Error(), "dialog") {
			t.Fatalf("%s unexpected error: %v", method, err)
		}
	}
	if feature := nativeMethodFeature("dialog.openFile"); feature != "" {
		t.Fatalf("dialog methods must not require a native feature, got %q", feature)
	}
}

func TestUIThreadInvokeDrainsViaProcessNativeResults(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		t.Skip("platform shows real dialogs")
	}
	app, err := newApplicationConfigured("app.js", `
globalThis.nativeResult = "";
globalThis.nativeError = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
globalThis.nativePromise = globalThis.__vuedrawNative.invoke("dialog.openFile", "{\"title\":\"t\"}").then(
  value => { globalThis.nativeResult = value; },
  error => { globalThis.nativeError = String(error); }
);
`, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if got := app.js.Get("nativeResult").String(); got != "" {
		t.Fatalf("UI-thread invoke resolved synchronously: %q", got)
	}
	select {
	case <-app.native.results:
		t.Fatal("UI-thread invoke should not use the background results channel")
	case <-time.After(50 * time.Millisecond):
	}
	app.native.uiMu.Lock()
	pending := len(app.native.uiPending)
	app.native.uiMu.Unlock()
	if pending != 1 {
		t.Fatalf("uiPending = %d, want 1", pending)
	}
	if err := app.processNativeResults(); err != nil {
		t.Fatal(err)
	}
	if got := app.js.Get("nativeResult").String(); got == "" && app.js.Get("nativeError").String() == "" {
		t.Fatal("expected UI-thread invoke to resolve or reject after processNativeResults")
	}
}

func TestLifecycleMethodsDeferOntoProcessQueue(t *testing.T) {
	app, err := newApplicationConfigured("app.js", `
globalThis.nativeResult = "";
globalThis.nativeError = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`, Config{})
	if err != nil {
		t.Fatal(err)
	}
	proc := newWindowProcess(app, "app.js", "/* empty */")
	signaled := 0
	proc.signalLifecycle = func() { signaled++ }
	if _, err := app.js.RunString(`
globalThis.__vuedrawNative.invoke("window.open", JSON.stringify({title:"Preview"})).then(
  value => { globalThis.nativeResult = value; },
  error => { globalThis.nativeError = String(error); }
);
`); err != nil {
		t.Fatal(err)
	}
	if err := app.processNativeResults(); err != nil {
		t.Fatal(err)
	}
	if signaled != 1 {
		t.Fatalf("lifecycle signal=%d, want 1 (open deferred off drain)", signaled)
	}
	if got := app.js.Get("nativeResult").String(); got != "" {
		t.Fatalf("window.open resolved during drain: %q", got)
	}
	app.native.uiMu.Lock()
	pending := len(app.native.uiPending)
	app.native.uiMu.Unlock()
	if pending != 0 {
		t.Fatalf("uiPending=%d after deferral, want 0", pending)
	}
	if !proc.hasLifecycleWork() {
		t.Fatal("expected window.open on lifecycle queue")
	}
	proc.drainLifecycle()
	if got := app.js.Get("nativeError").String(); !strings.Contains(got, "unavailable") && !strings.Contains(got, "factory") && !strings.Contains(got, "process") {
		// createNative is nil in this test — open should fail after deferred run.
		if app.js.Get("nativeResult").String() == "" && got == "" {
			t.Fatal("expected deferred window.open to settle")
		}
	}
	// settleShow may still be queued after a failed/partial open; drain it.
	for proc.hasLifecycleWork() {
		proc.drainLifecycle()
	}
}

func TestProcessNativeResultsDrainsWorkQueuedFromPromise(t *testing.T) {
	app, err := newApplicationConfigured("app.js", `
globalThis.first = "";
globalThis.second = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
globalThis.__vuedrawNative.invoke("window.show", "null").then(
  () => { globalThis.first = "ok"; },
  error => {
    globalThis.first = String(error);
    return globalThis.__vuedrawNative.invoke("app.quit", "null").then(
      () => { globalThis.second = "ok"; },
      quitError => { globalThis.second = String(quitError); }
    );
  }
);
`, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.processNativeResults(); err != nil {
		t.Fatal(err)
	}
	if got := app.js.Get("first").String(); !strings.Contains(got, "unavailable") && !strings.Contains(got, "unknown") {
		t.Fatalf("first error = %q", got)
	}
	if got := app.js.Get("second").String(); !strings.Contains(got, "unavailable") && !strings.Contains(got, "unknown") && got != "ok" {
		t.Fatalf("second invoke stranded after promise flush: %q", got)
	}
	app.native.uiMu.Lock()
	pending := len(app.native.uiPending)
	app.native.uiMu.Unlock()
	if pending != 0 {
		t.Fatalf("uiPending = %d, want 0 after nested promise queue drain", pending)
	}
}
