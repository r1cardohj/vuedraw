//go:build !moejs

package host

import (
	"strings"
	"testing"
	"time"
)

func TestWindowShowAndQuitRegisteredUIThread(t *testing.T) {
	app, err := newApplicationConfigured("app.js", `
globalThis.nativeResult = "";
globalThis.nativeError = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
globalThis.nativePromise = globalThis.__vuedrawNative.invoke("window.show", "null").then(
  value => { globalThis.nativeResult = value; },
  error => { globalThis.nativeError = String(error); }
);
`, Config{})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-app.native.results:
		t.Fatal("window.show should use the UI-thread queue, not background results")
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
	if got := app.js.Get("nativeError").String(); got == "" {
		t.Fatal("expected window.show to fail without a native window")
	} else if !strings.Contains(got, "unavailable") && !strings.Contains(got, "unknown") {
		t.Fatalf("window.show error = %q", got)
	}
}

func TestAppQuitRegisteredUIThread(t *testing.T) {
	app, err := newApplicationConfigured("app.js", `
globalThis.nativeError = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
globalThis.nativePromise = globalThis.__vuedrawNative.invoke("app.quit", "null").then(
  () => {},
  error => { globalThis.nativeError = String(error); }
);
`, Config{})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-app.native.results:
		t.Fatal("app.quit should use the UI-thread queue, not background results")
	case <-time.After(50 * time.Millisecond):
	}
	if err := app.processNativeResults(); err != nil {
		t.Fatal(err)
	}
	if got := app.js.Get("nativeError").String(); !strings.Contains(got, "unavailable") {
		t.Fatalf("app.quit error = %q", got)
	}
}
