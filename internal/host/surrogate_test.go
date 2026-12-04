//go:build windows

package host

import (
	"testing"

	"github.com/dop251/goja"
)

func TestSurrogatePairTextInput(t *testing.T) {
	bundlePath := writeBundle(t, `
const native = globalThis.__vuedrawNative;
globalThis.value = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {},
  wheel() {},
  keyDown() {},
  textInput(text) {
    globalThis.value += text;
    native.renderTree(JSON.stringify({
      roots: [{ id: 1, type: "input", value: globalThis.value, cursor: globalThis.value.length, style: { width: 200, height: 30, fontSize: 16 }, children: [] }],
      focusedId: 1
    }));
  },
  resize() {},
  layout() {}
};
`)

	app, err := newApplication(bundlePath)
	if err != nil {
		t.Fatalf("newApplication: %v", err)
	}
	window := &nativeWindow{}
	if got := window.charText(0xD83D); got != "" {
		t.Fatalf("high surrogate dispatched %q, want it stored", got)
	}
	if got := window.charText(0xDE02); got != "😂" {
		t.Fatalf("surrogate pair joined to %q, want the emoji", got)
	}
	if got := window.charText('A'); got != "A" {
		t.Fatalf("plain char = %q, want A", got)
	}
	if got := window.charText(0x0D); got != "" {
		t.Fatalf("control char dispatched %q, want it left to keys", got)
	}
	if _, err := app.textInput(goja.Undefined(), app.js.ToValue("😂")); err != nil {
		t.Fatalf("textInput: %v", err)
	}

	if got := app.js.Get("value").String(); got != "😂" {
		t.Fatalf("javascript value = %q, want the joined surrogate pair", got)
	}
	box := app.nativeUI.FindBox(1)
	if box == nil {
		t.Fatal("input node missing from native tree")
	}
	if box.Node.Value != "😂" {
		t.Fatalf("native tree value = %q, want the joined surrogate pair", box.Node.Value)
	}
}
