//go:build !moejs

package host

import (
	"strings"
	"testing"
	"time"
)

func TestParseMenuItemsAcceptsWrappedAndArray(t *testing.T) {
	wrapped, err := parseMenuItems(`{"items":[{"label":"File","submenu":[{"id":"file.open","label":"Open"}]}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(wrapped) != 1 || wrapped[0].Label != "File" || len(wrapped[0].Submenu) != 1 {
		t.Fatalf("wrapped = %+v", wrapped)
	}
	array, err := parseMenuItems(`[{"label":"Help","submenu":[{"id":"help.about","label":"About"}]}]`)
	if err != nil {
		t.Fatal(err)
	}
	if len(array) != 1 || array[0].Label != "Help" {
		t.Fatalf("array = %+v", array)
	}
}

func TestValidateMenuItems(t *testing.T) {
	err := validateMenuItems([]menuItem{{
		Label: "File",
		Submenu: []menuItem{
			{ID: "file.open", Label: "Open", Accelerator: "CmdOrCtrl+O"},
			{Type: "separator"},
			{Label: "More", Submenu: []menuItem{{ID: "file.more", Label: "Nested"}}},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := validateMenuItems([]menuItem{{ID: "bare", Label: "Bare"}}); err == nil {
		t.Fatal("expected top-level leaf to fail")
	}
	if err := validateMenuItems([]menuItem{{Label: "File", Submenu: []menuItem{{Label: "NoID"}}}}); err == nil {
		t.Fatal("expected missing id to fail")
	}
	if err := validateMenuItems([]menuItem{{Label: "File", Submenu: []menuItem{{ID: "x", Label: "X", Accelerator: "Ctrl+"}}}}); err == nil {
		t.Fatal("expected bad accelerator to fail")
	}
}

func TestParseMenuAccelerator(t *testing.T) {
	parsed, err := parseMenuAccelerator("CmdOrCtrl+Shift+S")
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.Modifiers.Ctrl || !parsed.Modifiers.Meta || !parsed.Modifiers.Shift || parsed.Key != "S" {
		t.Fatalf("parsed = %+v", parsed)
	}
	if _, err := parseMenuAccelerator("Ctrl+"); err == nil {
		t.Fatal("expected missing key error")
	}
}

func TestMenuSetRegisteredAndUIThread(t *testing.T) {
	app, err := newApplicationConfigured("app.js", `
globalThis.nativeResult = "";
globalThis.nativeError = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
globalThis.nativePromise = globalThis.__vuedrawNative.invoke(
  "menu.set",
  JSON.stringify({items:[{label:"File",submenu:[{id:"file.open",label:"Open"}]}]})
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
		t.Fatal("menu.set should use the UI-thread queue, not background results")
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
		t.Fatalf("menu.set error = %q", got)
	}
	if got := app.js.Get("nativeResult").String(); got != "{}" {
		t.Fatalf("menu.set result = %q", got)
	}
	if len(app.pendingMenu) != 1 || app.pendingMenu[0].Label != "File" {
		t.Fatalf("pendingMenu = %+v", app.pendingMenu)
	}
}

func TestDispatchMenuClickUsesGlobal(t *testing.T) {
	app, err := newApplicationConfigured("app.js", `
globalThis.clicked = "";
globalThis.__vuedrawMenuClick = function(id) { globalThis.clicked = id; };
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`, Config{})
	if err != nil {
		t.Fatal(err)
	}
	app.dispatchMenuClick("file.open")
	if got := app.js.Get("clicked").String(); got != "file.open" {
		t.Fatalf("clicked = %q", got)
	}
}

func TestMenuSetRejectsInvalidPayload(t *testing.T) {
	app := &application{commands: nil}
	if _, err := app.handleMenuSet("{"); err == nil {
		t.Fatal("expected JSON error")
	}
	if _, err := app.handleMenuSet(`[{"label":"File","submenu":[]}]`); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("empty submenu error = %v", err)
	}
}
