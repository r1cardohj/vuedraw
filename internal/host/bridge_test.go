package host

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dop251/goja"
)

func writeBundle(t *testing.T, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.js")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatalf("write application bundle: %v", err)
	}
	return path
}

func TestApplicationLoadsExternalBundle(t *testing.T) {
	bundlePath := writeBundle(t, `
const native = globalThis.__vuedrawNative;
native.render(JSON.stringify({ viewport: JSON.parse(native.getViewport()), commands: [] }));
globalThis.measuredWidth = JSON.parse(native.measureText("Hi", 16, 600)).width;
globalThis.__vuedrawDesktop = {
  dispatchPointer(type, x, y) {
    native.render(JSON.stringify({
      viewport: JSON.parse(native.getViewport()),
      commands: [{
        kind: "text",
        text: String(x) + "," + String(y),
        x: 0,
        y: 0,
        color: "#000000",
        fontSize: 16,
        fontWeight: 400
      }]
    }));
  },
  wheel(deltaY, x, y) {
    globalThis.lastWheel = [deltaY, x, y];
  },
  keyDown(key, ctrlKey, metaKey, shiftKey) {
    globalThis.lastKey = key;
    globalThis.lastKeyModifiers = [ctrlKey, metaKey, shiftKey];
  },
  textInput(text) {
    globalThis.lastText = text;
  },
  resize() {
    globalThis.resizeCalled = true;
  }
};
`)

	app, err := newApplication(bundlePath)
	if err != nil {
		t.Fatalf("newApplication: %v", err)
	}
	if app.renderer.viewport != (size{Width: 800, Height: 600}) {
		t.Fatalf("unexpected viewport: %+v", app.renderer.viewport)
	}
	if got := app.js.Get("measuredWidth").ToFloat(); got <= 0 {
		t.Fatalf("measured text width = %v, want a positive value", got)
	}

	invalidations := 0
	app.invalidate = func() { invalidations++ }
	if _, err := app.dispatchPointer(goja.Undefined(), app.js.ToValue("click"), app.js.ToValue(12), app.js.ToValue(34)); err != nil {
		t.Fatalf("dispatchPointer: %v", err)
	}
	if invalidations != 1 {
		t.Fatalf("render invalidations = %d, want 1", invalidations)
	}
	if len(app.renderer.frame.Commands) != 1 || app.renderer.frame.Commands[0].Text != "12,34" {
		t.Fatalf("unexpected rendered commands: %+v", app.renderer.frame.Commands)
	}

	if _, err := app.wheel(goja.Undefined(), app.js.ToValue(120), app.js.ToValue(12), app.js.ToValue(34)); err != nil {
		t.Fatalf("wheel: %v", err)
	}
	if got := app.js.Get("lastWheel").String(); got != "120,12,34" {
		t.Fatalf("wheel callback received %q, want 120,12,34", got)
	}

	if _, err := app.keyDown(goja.Undefined(), app.js.ToValue("Enter")); err != nil {
		t.Fatalf("keyDown: %v", err)
	}
	if got := app.js.Get("lastKey").String(); got != "Enter" {
		t.Fatalf("key callback received %q, want Enter", got)
	}
	if _, err := app.keyDown(
		goja.Undefined(), app.js.ToValue("ArrowLeft"), app.js.ToValue(true),
		app.js.ToValue(false), app.js.ToValue(true),
	); err != nil {
		t.Fatalf("modified keyDown: %v", err)
	}
	if got := app.js.Get("lastKeyModifiers").String(); got != "true,false,true" {
		t.Fatalf("key modifiers = %q, want true,false,true", got)
	}
	if _, err := app.textInput(goja.Undefined(), app.js.ToValue("A")); err != nil {
		t.Fatalf("textInput: %v", err)
	}
	if got := app.js.Get("lastText").String(); got != "A" {
		t.Fatalf("text input callback received %q, want A", got)
	}

	if _, err := app.resize(goja.Undefined()); err != nil {
		t.Fatalf("resize: %v", err)
	}
	if !app.js.Get("resizeCalled").ToBoolean() {
		t.Fatal("application resize callback was not invoked")
	}
}

func TestPendingAnimationFrames(t *testing.T) {
	app, err := newApplicationFromSource("app.js", `
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
globalThis.frameID = globalThis.__vuedrawNative.requestAnimationFrame(() => {});
globalThis.cancelledID = globalThis.__vuedrawNative.requestAnimationFrame(() => {});
globalThis.__vuedrawNative.cancelAnimationFrame(globalThis.cancelledID);
`)
	if err != nil {
		t.Fatal(err)
	}
	nativeID, err := app.requestNativeAnimationFrame(func(float64) {})
	if err != nil {
		t.Fatal(err)
	}
	var scheduled []int
	app.scheduleFrame = func(id int) { scheduled = append(scheduled, id) }
	app.flushPendingFrames()
	if len(scheduled) != 2 || !slices.Contains(scheduled, 1) || !slices.Contains(scheduled, nativeID) {
		t.Fatalf("scheduled frames = %v, want [1 %d]", scheduled, nativeID)
	}
}

func TestAnimationFrames(t *testing.T) {
	app, err := newApplicationFromSource("app.js", `
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`)
	if err != nil {
		t.Fatal(err)
	}
	scheduled := 0
	cancelled := 0
	app.scheduleFrame = func(id int) { scheduled = id }
	app.cancelFrame = func(id int) { cancelled = id }
	app.frameTimestamp = func() float64 { return 16 }
	if _, err := app.js.RunScript("app.js", `
globalThis.frameTimestamp = -1;
globalThis.frameID = globalThis.__vuedrawNative.requestAnimationFrame(timestamp => {
  globalThis.frameTimestamp = timestamp;
  globalThis.nextFrameID = globalThis.__vuedrawNative.requestAnimationFrame(() => {});
});
`); err != nil {
		t.Fatal(err)
	}
	if scheduled != 1 {
		t.Fatalf("scheduled frame = %d, want 1", scheduled)
	}
	if err := app.runAnimationFrame(1); err != nil {
		t.Fatal(err)
	}
	if got := app.js.Get("frameTimestamp").ToFloat(); got != 16 {
		t.Fatalf("frame timestamp = %v, want 16", got)
	}
	if scheduled != 2 || len(app.animationFrames) != 1 {
		t.Fatalf("callback did not schedule the next frame: scheduled=%d frames=%d", scheduled, len(app.animationFrames))
	}
	app.cancelAnimationFrame(2)
	if cancelled != 2 || len(app.animationFrames) != 0 {
		t.Fatalf("cancelled frame = %d, remaining frames = %d", cancelled, len(app.animationFrames))
	}
	if err := app.runAnimationFrame(2); err != nil {
		t.Fatal(err)
	}
}

func TestConfigureWindow(t *testing.T) {
	app := &application{}
	if err := app.configureWindow(`{"title":"Todo","width":960,"height":640,"minWidth":480,"minHeight":360,"resizable":false}`); err != nil {
		t.Fatal(err)
	}
	if app.config.Title != "Todo" || app.config.Width != 960 || app.config.Height != 640 ||
		app.config.MinWidth != 480 || app.config.MinHeight != 360 ||
		app.config.Resizable == nil || *app.config.Resizable {
		t.Fatalf("unexpected window config: %+v", app.config)
	}
}

func TestConfigureNativeFeatures(t *testing.T) {
	app := &application{}
	if err := app.configureWindow(`{"native":{"features":["fs","http"]}}`); err != nil {
		t.Fatal(err)
	}
	if !app.nativeFeatures["fs"] || !app.nativeFeatures["http"] {
		t.Fatalf("native features = %+v", app.nativeFeatures)
	}
	if err := app.configureWindow(`{"native":{"features":["http"]}}`); err != nil {
		t.Fatal(err)
	}
	if app.nativeFeatures["fs"] || !app.nativeFeatures["http"] {
		t.Fatalf("updated native features = %+v", app.nativeFeatures)
	}
	if err := app.configureWindow(`{"native":{"features":["unknown"]}}`); err == nil {
		t.Fatal("unknown native feature was accepted")
	}
}

func TestConfigureWindowPreservesGoOptions(t *testing.T) {
	resizable := true
	app := &application{config: Config{Title: "Go title", Width: 700, MinWidth: 500, Resizable: &resizable}}
	if err := app.configureWindow(`{"title":"JSON title","width":960,"height":640,"minWidth":480,"minHeight":360,"resizable":false}`); err != nil {
		t.Fatal(err)
	}
	if app.config.Title != "Go title" || app.config.Width != 700 || app.config.Height != 640 ||
		app.config.MinWidth != 500 || app.config.MinHeight != 360 ||
		app.config.Resizable == nil || !*app.config.Resizable {
		t.Fatalf("unexpected window config: %+v", app.config)
	}
}

func TestConfigureWindowRejectsInvalidConfiguration(t *testing.T) {
	for _, source := range []string{`{`, `{"width":0}`, `{"height":-1}`, `{"minWidth":0}`, `{"minHeight":-1}`} {
		app := &application{}
		if err := app.configureWindow(source); err == nil {
			t.Fatalf("configureWindow(%q) succeeded, want an error", source)
		}
	}
}

func TestApplicationRejectsUnavailableBundle(t *testing.T) {
	_, err := newApplication(filepath.Join(t.TempDir(), "missing.js"))
	if err == nil || !strings.Contains(err.Error(), "read application bundle") {
		t.Fatalf("newApplication error = %v, want a bundle read error", err)
	}
}

func TestApplicationValidatesDesktopCallbacks(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr string
	}{
		{name: "missing global", source: "", wantErr: "missing desktop global"},
		{name: "missing pointer", source: "globalThis.__vuedrawDesktop = {};", wantErr: "missing desktop pointer dispatcher"},
		{name: "missing wheel", source: "globalThis.__vuedrawDesktop = { dispatchPointer() {} };", wantErr: "missing desktop wheel handler"},
		{name: "missing key", source: "globalThis.__vuedrawDesktop = { dispatchPointer() {}, wheel() {} };", wantErr: "missing desktop key handler"},
		{name: "missing text input", source: "globalThis.__vuedrawDesktop = { dispatchPointer() {}, wheel() {}, keyDown() {} };", wantErr: "missing desktop text input handler"},
		{name: "missing resize", source: "globalThis.__vuedrawDesktop = { dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {} };", wantErr: "missing desktop resize handler"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := newApplication(writeBundle(t, test.source))
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("newApplication error = %v, want %q", err, test.wantErr)
			}
		})
	}
}

func TestNativeTimers(t *testing.T) {
	app, err := newApplicationFromSource("app.js", `
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.js.RunScript("app.js", `
globalThis.fired = false;
globalThis.timerID = globalThis.__vuedrawNative.setTimeout(2600, () => { globalThis.fired = true; });
`); err != nil {
		t.Fatal(err)
	}
	if len(app.pendingTimers) != 1 {
		t.Fatalf("timer scheduled before window ready should stay pending, got %d", len(app.pendingTimers))
	}
	scheduledMS := -1.0
	app.scheduleTimer = func(id int, ms float64) { scheduledMS = ms }
	app.flushPendingTimers()
	if scheduledMS != 2600 {
		t.Fatalf("pending timer not flushed with its delay: %v", scheduledMS)
	}
	if err := app.runTimer(app.timerNextID); err != nil {
		t.Fatal(err)
	}
	if !app.js.Get("fired").ToBoolean() {
		t.Fatal("timer callback was not invoked")
	}
}
