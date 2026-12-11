//go:build !moejs

package host

import (
	"strings"
	"testing"
	"time"
)

func TestParseTrayMenuItemsAcceptsWrappedAndArray(t *testing.T) {
	wrapped, err := parseTrayMenuItems(`{"items":[{"id":"tray.show","label":"Show"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(wrapped) != 1 || wrapped[0].ID != "tray.show" {
		t.Fatalf("wrapped = %+v", wrapped)
	}
	array, err := parseTrayMenuItems(`[{"id":"tray.quit","label":"Quit"}]`)
	if err != nil {
		t.Fatal(err)
	}
	if len(array) != 1 || array[0].ID != "tray.quit" {
		t.Fatalf("array = %+v", array)
	}
}

func TestValidateContextMenuItemsAllowsFlatLeaves(t *testing.T) {
	if err := validateContextMenuItems([]menuItem{
		{ID: "tray.show", Label: "Show"},
		{Type: "separator"},
		{ID: "tray.quit", Label: "Quit"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := validateContextMenuItems([]menuItem{{Label: "NoID"}}); err == nil {
		t.Fatal("expected missing id to fail")
	}
	// Application menus reject top-level leaves; tray context menus allow them.
	if err := validateMenuItems([]menuItem{{ID: "tray.show", Label: "Show"}}); err == nil {
		t.Fatal("expected application menu to reject flat leaf")
	}
}

func TestTrayCreateRegisteredAndUIThread(t *testing.T) {
	app, err := newApplicationConfigured("app.js", `
globalThis.nativeResult = "";
globalThis.nativeError = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
globalThis.nativePromise = globalThis.__vuedrawNative.invoke(
  "tray.create",
  JSON.stringify({tooltip:"VueDraw",image:""})
).then(
  value => { globalThis.nativeResult = value; },
  error => { globalThis.nativeError = String(error); }
);
`, Config{})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-app.native.results:
		t.Fatal("tray.create should use the UI-thread queue, not background results")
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
	if got := app.js.Get("nativeError").String(); got != "" {
		// Linux installs an unsupported controller that rejects create.
		if !strings.Contains(got, "unavailable") {
			t.Fatalf("tray.create error = %q", got)
		}
		return
	}
	if got := app.js.Get("nativeResult").String(); got != "{}" {
		t.Fatalf("tray.create result = %q", got)
	}
	if app.pendingTray == nil || app.pendingTray.Tooltip != "VueDraw" {
		t.Fatalf("pendingTray = %+v", app.pendingTray)
	}
}

func TestDispatchTrayClickAndMenuClick(t *testing.T) {
	app, err := newApplicationConfigured("app.js", `
globalThis.clicked = "";
globalThis.trayClicked = false;
globalThis.__vuedrawTrayClick = function() { globalThis.trayClicked = true; };
globalThis.__vuedrawTrayMenuClick = function(id) { globalThis.clicked = id; };
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`, Config{})
	if err != nil {
		t.Fatal(err)
	}
	app.dispatchTrayClick()
	if !app.js.Get("trayClicked").ToBoolean() {
		t.Fatal("expected tray click bridge")
	}
	app.dispatchTrayMenuClick("tray.show")
	if got := app.js.Get("clicked").String(); got != "tray.show" {
		t.Fatalf("clicked = %q", got)
	}
}

func TestTraySetContextMenuRejectsInvalidPayload(t *testing.T) {
	app := &application{}
	if _, err := app.handleTraySetContextMenu("{"); err == nil {
		t.Fatal("expected JSON error")
	}
	if _, err := app.handleTraySetContextMenu(`[{"label":"NoID"}]`); err == nil || !strings.Contains(err.Error(), "id") {
		t.Fatalf("missing id error = %v", err)
	}
}
