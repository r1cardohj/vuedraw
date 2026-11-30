package main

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
  dispatchClick(x, y) {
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
	if _, err := app.dispatchClick(goja.Undefined(), app.js.ToValue(12), app.js.ToValue(34)); err != nil {
		t.Fatalf("dispatchClick: %v", err)
	}
	if invalidations != 1 {
		t.Fatalf("render invalidations = %d, want 1", invalidations)
	}
	if len(app.renderer.frame.Commands) != 1 || app.renderer.frame.Commands[0].Text != "12,34" {
		t.Fatalf("unexpected rendered commands: %+v", app.renderer.frame.Commands)
	}

	if _, err := app.resize(goja.Undefined()); err != nil {
		t.Fatalf("resize: %v", err)
	}
	if !app.js.Get("resizeCalled").ToBoolean() {
		t.Fatal("application resize callback was not invoked")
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
		{name: "missing click", source: "globalThis.__vuedrawDesktop = { resize() {} };", wantErr: "missing desktop click dispatcher"},
		{name: "missing resize", source: "globalThis.__vuedrawDesktop = { dispatchClick() {} };", wantErr: "missing desktop resize handler"},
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
