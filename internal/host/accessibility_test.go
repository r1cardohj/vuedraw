//go:build !moejs

package host

import (
	"testing"

	"github.com/r1cardohj/vuedraw/internal/ui"
)

func TestAccessibilitySnapshotAndActions(t *testing.T) {
	app, err := newApplicationFromSource("app.js", `
globalThis.accessibilityCalls = [];
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {},
  accessibilityAction(id, action, value) { globalThis.accessibilityCalls.push([id, action, value]); }
};
`)
	if err != nil {
		t.Fatal(err)
	}
	renderNativeFixture(t, app, []*ui.Node{
		{ID: 1, Type: "button", Text: "Save", Style: ui.Style{Width: 100.0, Height: 40.0}, Accessibility: &ui.Accessibility{Focusable: true, TabStop: true}},
		{ID: 2, Type: "input", Value: "Ada", Accessibility: &ui.Accessibility{Label: "Name", Focusable: true, TabStop: true}},
		{ID: 3, Type: "button", Text: "Disabled", Accessibility: &ui.Accessibility{Disabled: true, Focusable: true}},
	})

	tree, err := app.accessibilitySnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(tree.Nodes) != 3 || tree.Nodes[0].Label != "Save" || tree.Nodes[1].Value != "Ada" {
		t.Fatalf("snapshot = %+v", tree)
	}
	if err := app.performAccessibilityAction(1, "press", ""); err != nil {
		t.Fatal(err)
	}
	if err := app.performAccessibilityAction(2, "setValue", "Grace"); err != nil {
		t.Fatal(err)
	}
	calls := app.js.Get("accessibilityCalls").ToObject(app.js)
	if calls.Get("length").ToInteger() != 2 || calls.Get("0").ToObject(app.js).Get("1").String() != "press" || calls.Get("1").ToObject(app.js).Get("2").String() != "Grace" {
		t.Fatalf("calls = %v", calls)
	}
	if err := app.performAccessibilityAction(3, "press", ""); err == nil {
		t.Fatal("disabled button accepted press")
	}
	if err := app.performAccessibilityAction(1, "setValue", "no"); err == nil {
		t.Fatal("button accepted unsupported setValue")
	}
	if err := app.performAccessibilityAction(99, "press", ""); err == nil {
		t.Fatal("missing node accepted press")
	}
}
