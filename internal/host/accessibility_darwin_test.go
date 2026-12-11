//go:build darwin && !moejs

package host

import (
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/r1cardohj/vuedraw/internal/ui"
)

func TestDarwinAccessibilityAttributes(t *testing.T) {
	if err := loadCocoaFramework(); err != nil {
		t.Fatal(err)
	}
	pool := newAutoreleasePool()
	defer pool.Send(selector("drain"))

	element := &darwinAccessibilityElement{node: ui.AccessibleNode{
		Role: "textField", Label: "Name", Value: "Ada", Placeholder: "Display name",
		SelectionStart: 1, SelectionEnd: 3, Focused: true,
		Actions: []string{"focus", "setValue", "selectText"},
	}}
	if got := goString(element.attribute("AXRole")); got != "AXTextField" {
		t.Fatalf("role = %q", got)
	}
	if got := goString(element.attribute("AXDescription")); got != "Name" {
		t.Fatalf("label = %q", got)
	}
	if got := goString(element.attribute("AXValue")); got != "Ada" {
		t.Fatalf("value = %q", got)
	}
	if got := goString(element.attribute("AXSelectedText")); got != "da" {
		t.Fatalf("selected text = %q", got)
	}
	if got := objc.Send[bool](element.attribute("AXFocused"), selector("boolValue")); !got {
		t.Fatal("focused attribute is false")
	}
	if got := objc.Send[nsRange](element.attribute("AXSelectedTextRange"), selector("rangeValue")); got.Location != 1 || got.Length != 2 {
		t.Fatalf("selected range = %+v", got)
	}
	names := darwinAccessibilityAttributeNames(element)
	for _, required := range []string{"AXRole", "AXDescription", "AXValue", "AXChildren", "AXSelectedTextRange"} {
		found := false
		for _, name := range names {
			if name == required {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("attribute %q is missing from %v", required, names)
		}
	}

	object := objc.ID(objc.GetClass("NSObject")).Send(selector("new"))
	defer object.Send(selector("release"))
	darwinAccessibilityObjects.Store(object, element)
	defer darwinAccessibilityObjects.Delete(object)
	if !cocoaAccessibilitySelectorAllowed(object, 0, selector("accessibilityChildren")) {
		t.Fatal("children getter is not allowed")
	}
	if !cocoaAccessibilitySelectorAllowed(object, 0, selector("accessibilityAttributeValue:")) {
		t.Fatal("legacy attribute getter is not allowed")
	}
	if !cocoaAccessibilitySelectorAllowed(object, 0, selector("setAccessibilitySelectedTextRange:")) {
		t.Fatal("input selection setter is not allowed")
	}
	if cocoaAccessibilitySelectorAllowed(object, 0, selector("accessibilityPerformPress")) {
		t.Fatal("input accepted button press")
	}
}

func TestDarwinAccessibilityActionRunsOnLaterLifecycleTurn(t *testing.T) {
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
	app.process = &windowProcess{}
	renderNativeFixture(t, app, []*ui.Node{
		{ID: 1, Type: "button", Text: "Save", Style: ui.Style{Width: 100.0, Height: 40.0}, Accessibility: &ui.Accessibility{Focusable: true, TabStop: true}},
	})
	element := &darwinAccessibilityElement{
		host: &nativeWindow{app: app},
		node: ui.AccessibleNode{ID: 1, Role: "button", Actions: []string{"focus", "press"}},
	}
	if !performDarwinAccessibilityAction(element, "press", "") {
		t.Fatal("action was not queued")
	}
	if got := app.js.Get("accessibilityCalls").ToObject(app.js).Get("length").ToInteger(); got != 0 {
		t.Fatalf("action ran inline: %d calls", got)
	}
	app.process.drainLifecycle()
	calls := app.js.Get("accessibilityCalls").ToObject(app.js)
	if got := calls.Get("length").ToInteger(); got != 1 {
		t.Fatalf("queued calls = %d", got)
	}
	if got := calls.Get("0").ToObject(app.js).Get("1").String(); got != "press" {
		t.Fatalf("action = %q", got)
	}
}
