package host

import (
	"os"
	"path/filepath"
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
  keyDown(key) {
    globalThis.lastKey = key;
  },
  textInput(code) {
    globalThis.lastTextCode = code;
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

	if _, err := app.keyDown(goja.Undefined(), app.js.ToValue("Enter")); err != nil {
		t.Fatalf("keyDown: %v", err)
	}
	if got := app.js.Get("lastKey").String(); got != "Enter" {
		t.Fatalf("key callback received %q, want Enter", got)
	}
	if _, err := app.textInput(goja.Undefined(), app.js.ToValue(65)); err != nil {
		t.Fatalf("textInput: %v", err)
	}
	if got := app.js.Get("lastTextCode").ToInteger(); got != 65 {
		t.Fatalf("text input callback received %d, want 65", got)
	}

	if _, err := app.resize(goja.Undefined()); err != nil {
		t.Fatalf("resize: %v", err)
	}
	if !app.js.Get("resizeCalled").ToBoolean() {
		t.Fatal("application resize callback was not invoked")
	}
}

func TestConfigureWindow(t *testing.T) {
	app := &application{}
	if err := app.configureWindow(`{"title":"Todo","width":960,"height":640}`); err != nil {
		t.Fatal(err)
	}
	if app.config.Title != "Todo" || app.config.Width != 960 || app.config.Height != 640 {
		t.Fatalf("unexpected window config: %+v", app.config)
	}
}

func TestConfigureWindowPreservesGoOptions(t *testing.T) {
	app := &application{config: Config{Title: "Go title", Width: 700}}
	if err := app.configureWindow(`{"title":"JSON title","width":960,"height":640}`); err != nil {
		t.Fatal(err)
	}
	if app.config.Title != "Go title" || app.config.Width != 700 || app.config.Height != 640 {
		t.Fatalf("unexpected window config: %+v", app.config)
	}
}

func TestConfigureWindowRejectsInvalidConfiguration(t *testing.T) {
	for _, source := range []string{`{`, `{"width":0}`, `{"height":-1}`} {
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
		{name: "missing key", source: "globalThis.__vuedrawDesktop = { dispatchPointer() {} };", wantErr: "missing desktop key handler"},
		{name: "missing text input", source: "globalThis.__vuedrawDesktop = { dispatchPointer() {}, keyDown() {} };", wantErr: "missing desktop text input handler"},
		{name: "missing resize", source: "globalThis.__vuedrawDesktop = { dispatchPointer() {}, keyDown() {}, textInput() {} };", wantErr: "missing desktop resize handler"},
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
