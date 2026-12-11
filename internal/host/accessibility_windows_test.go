//go:build windows

package host

import (
	"encoding/json"
	"slices"
	"testing"
	"unsafe"

	"github.com/r1cardohj/vuedraw/internal/ui"
)

func windowsAccessibilityProperty(t *testing.T, element uintptr, property int) windowsVariant {
	t.Helper()
	var value windowsVariant
	hr := windowsAccessibilityComCall(element, 5, uintptr(property), uintptr(unsafe.Pointer(&value)))
	if int32(uint32(hr)) < 0 {
		t.Fatalf("GetPropertyValue(%d) failed: %#x", property, hr)
	}
	return value
}

func TestWindowsAccessibilityPatterns(t *testing.T) {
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
	host := &nativeWindow{app: app}
	checked := false
	renderNativeFixture(t, app, []*ui.Node{
		{ID: 1, Type: "button", Text: "Save", Accessibility: &ui.Accessibility{Focusable: true, TabStop: true}},
		{ID: 2, Type: "view", Accessibility: &ui.Accessibility{Role: "checkbox", Label: "Terms", Checked: &checked, Focusable: true, TabStop: true}},
		{ID: 3, Type: "input", Value: "Ada", Accessibility: &ui.Accessibility{Label: "Name", Focusable: true, TabStop: true}},
	})
	host.accessibilityRoot()
	defer host.destroyAccessibility()

	invoke := windowsAccessibilityQuery(host.accessibility.nodes[1].pointer(uiaSimple), &uiaIIDs[uiaInvoke])
	if invoke == 0 {
		t.Fatal("button has no Invoke pattern")
	}
	if hr := windowsAccessibilityComCall(invoke, 3); int32(uint32(hr)) < 0 {
		t.Fatalf("Invoke failed: %#x", hr)
	}

	toggle := windowsAccessibilityQuery(host.accessibility.nodes[2].pointer(uiaSimple), &uiaIIDs[uiaToggle])
	if toggle == 0 {
		t.Fatal("checkbox has no Toggle pattern")
	}
	var state int32
	if hr := windowsAccessibilityComCall(toggle, 4, uintptr(unsafe.Pointer(&state))); int32(uint32(hr)) < 0 || state != 0 {
		t.Fatalf("ToggleState = %d, hr %#x", state, hr)
	}
	if hr := windowsAccessibilityComCall(toggle, 3); int32(uint32(hr)) < 0 {
		t.Fatalf("Toggle failed: %#x", hr)
	}

	value := windowsAccessibilityQuery(host.accessibility.nodes[3].pointer(uiaSimple), &uiaIIDs[uiaValue])
	if value == 0 {
		t.Fatal("input has no Value pattern")
	}
	var text uintptr
	if hr := windowsAccessibilityComCall(value, 4, uintptr(unsafe.Pointer(&text))); int32(uint32(hr)) < 0 || windowsUiaString(text) != "Ada" {
		t.Fatalf("Value = %q, hr %#x", windowsUiaString(text), hr)
	}
	next := windowsUiaBSTR("Grace")
	if hr := windowsAccessibilityComCall(value, 3, next); int32(uint32(hr)) < 0 {
		t.Fatalf("SetValue failed: %#x", hr)
	}

	calls := app.jsArray("accessibilityCalls")
	if len(calls) != 3 {
		t.Fatalf("calls = %v", calls)
	}
	third, _ := calls[2].([]any)
	if asString(third[2]) != "Grace" {
		t.Fatalf("calls = %v", calls)
	}

	var properties []int
	originalNotify := windowsUiaPropertyChanged
	windowsUiaPropertyChanged = func(_ uintptr, property int, _, _ *windowsVariant) {
		properties = append(properties, property)
	}
	defer func() { windowsUiaPropertyChanged = originalNotify }()
	var events []int
	originalEvent := windowsUiaAutomationEvent
	windowsUiaAutomationEvent = func(_ uintptr, event int) { events = append(events, event) }
	defer func() { windowsUiaAutomationEvent = originalEvent }()
	app.nativeRoots[0].Text = "Save document"
	app.nativeRoots[2].Value = "Grace"
	app.nativeRoots[2].SelectionEnd = 2
	*app.nativeRoots[1].Accessibility.Checked = true
	app.nativeUI.Render(app.nativeRoots, 0)
	host.updateAccessibility(app.nativeUI.AccessibilityTree())
	for _, want := range []int{uiaNameProperty, uiaValueProperty, uiaToggleStateProperty} {
		if !slices.Contains(properties, want) {
			t.Fatalf("property %d not reported; changes = %v", want, properties)
		}
	}
	for _, want := range []int{uiaTextChangedEvent, uiaTextSelectionChangedEvent} {
		if !slices.Contains(events, want) {
			t.Fatalf("event %d not reported; events = %v", want, events)
		}
	}
	count := len(properties)
	eventCount := len(events)
	host.updateAccessibility(app.nativeUI.AccessibilityTree())
	if len(properties) != count {
		t.Fatalf("unchanged tree reported properties %v", properties[count:])
	}
	if len(events) != eventCount {
		t.Fatalf("unchanged tree reported events %v", events[eventCount:])
	}
}

func TestWindowsAccessibilityTree(t *testing.T) {
	app := newNativeTestApplication(t)
	host := &nativeWindow{app: app}
	renderNativeFixture(t, app, []*ui.Node{
		{ID: 1, Type: "button", Text: "Save", Style: ui.Style{Width: 100.0, Height: 40.0}, Accessibility: &ui.Accessibility{Focusable: true, TabStop: true}},
		{ID: 2, Type: "input", Value: "Ada", Accessibility: &ui.Accessibility{Label: "Name", Focusable: true, TabStop: true}},
	})
	root := host.accessibilityRoot()
	defer host.destroyAccessibility()
	if len(host.accessibility.order) != 2 {
		t.Fatalf("provider nodes = %d, want 2", len(host.accessibility.order))
	}

	fragment := windowsAccessibilityQuery(root.pointer(uiaSimple), &uiaIIDs[uiaFragment])
	if fragment == 0 {
		t.Fatal("root does not implement IRawElementProviderFragment")
	}
	var child uintptr
	hr := windowsAccessibilityComCall(fragment, 3, 3, uintptr(unsafe.Pointer(&child)))
	if int32(uint32(hr)) < 0 || child == 0 {
		t.Fatalf("Navigate(first child) failed: %#x", hr)
	}
	if got := uiaElementOf(child).node.ID; got != 1 {
		t.Fatalf("first child id = %d, want 1", got)
	}
	childSimple := windowsAccessibilityQuery(child, &uiaIIDs[uiaSimple])
	name := windowsAccessibilityProperty(t, childSimple, uiaNameProperty)
	if got := windowsUiaString(uintptr(name.Val)); got != "Save" {
		t.Fatalf("button name = %q, want Save", got)
	}
	bounds := windowsUiaRect{}
	hr = windowsAccessibilityComCall(child, 5, uintptr(unsafe.Pointer(&bounds)))
	if int32(uint32(hr)) < 0 || bounds.Width != 100 || bounds.Height != 40 {
		t.Fatalf("BoundingRectangle = %+v, hr %#x", bounds, hr)
	}

	var next uintptr
	hr = windowsAccessibilityComCall(child, 3, 1, uintptr(unsafe.Pointer(&next)))
	if int32(uint32(hr)) < 0 || next == 0 || uiaElementOf(next).node.ID != 2 {
		t.Fatalf("Navigate(next sibling) = %x, hr %#x", next, hr)
	}
	nextSimple := windowsAccessibilityQuery(next, &uiaIIDs[uiaSimple])
	if got := windowsUiaString(uintptr(windowsAccessibilityProperty(t, nextSimple, uiaNameProperty).Val)); got != "Name" {
		t.Fatalf("input name = %q, want Name", got)
	}

	app.nativeUI.Render(app.nativeRoots, 2)
	host.updateAccessibility(app.nativeUI.AccessibilityTree())
	rootProvider := windowsAccessibilityQuery(root.pointer(uiaSimple), &uiaIIDs[uiaRoot])
	var focused uintptr
	hr = windowsAccessibilityComCall(rootProvider, 4, uintptr(unsafe.Pointer(&focused)))
	if int32(uint32(hr)) < 0 || focused == 0 || uiaElementOf(focused).node.ID != 2 {
		t.Fatalf("GetFocus = %x, hr %#x", focused, hr)
	}
}

func TestWindowsAccessibilityTextPattern(t *testing.T) {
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
	host := &nativeWindow{app: app}
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "input", Value: "A😀B", Style: ui.Style{Width: 100.0, Height: 30.0, FontSize: 16},
		Accessibility: &ui.Accessibility{Label: "Name", Focusable: true, TabStop: true},
	}})
	host.accessibilityRoot()
	defer host.destroyAccessibility()
	provider := windowsAccessibilityQuery(host.accessibility.nodes[1].pointer(uiaSimple), &uiaIIDs[uiaText])
	if provider == 0 {
		t.Fatal("input has no Text pattern")
	}

	var document uintptr
	if hr := windowsAccessibilityComCall(provider, 7, uintptr(unsafe.Pointer(&document))); int32(uint32(hr)) < 0 || document == 0 {
		t.Fatalf("DocumentRange failed: %#x", hr)
	}
	readRange := func(r uintptr) string {
		var text uintptr
		hr := windowsAccessibilityComCall(r, 12, uintptr(^uint32(0)), uintptr(unsafe.Pointer(&text)))
		if int32(uint32(hr)) < 0 {
			t.Fatalf("GetText failed: %#x", hr)
		}
		return windowsUiaString(text)
	}
	if got := readRange(document); got != "A😀B" {
		t.Fatalf("document text = %q", got)
	}

	var moved int32
	hr := windowsAccessibilityComCall(document, 14, 0, 0, 1, uintptr(unsafe.Pointer(&moved)))
	if int32(uint32(hr)) < 0 || moved != 1 {
		t.Fatalf("move start = %d, hr %#x", moved, hr)
	}
	hr = windowsAccessibilityComCall(document, 14, 1, 0, ^uintptr(0), uintptr(unsafe.Pointer(&moved)))
	if int32(uint32(hr)) < 0 || moved != -1 {
		t.Fatalf("move end = %d, hr %#x", moved, hr)
	}
	if got := readRange(document); got != "😀" {
		t.Fatalf("selected text = %q, want emoji", got)
	}
	if hr := windowsAccessibilityComCall(document, 16); int32(uint32(hr)) < 0 {
		t.Fatalf("Select failed: %#x", hr)
	}
	calls := app.jsArray("accessibilityCalls")
	if len(calls) == 0 {
		t.Fatal("expected accessibilityCalls")
	}
	selection, _ := calls[0].([]any)
	var selected struct {
		Start int `json:"start"`
		End   int `json:"end"`
	}
	if err := json.Unmarshal([]byte(asString(selection[2])), &selected); err != nil {
		t.Fatal(err)
	}
	if asString(selection[1]) != "selectText" || selected.Start != 1 || selected.End != 3 {
		t.Fatalf("selection action = %v", selection)
	}

	if hr := windowsAccessibilityComCall(document, 6, 6); int32(uint32(hr)) < 0 {
		t.Fatalf("ExpandToEnclosingUnit failed: %#x", hr)
	}
	needle := windowsUiaBSTR("B")
	var found uintptr
	hr = windowsAccessibilityComCall(document, 8, needle, 0, 0, uintptr(unsafe.Pointer(&found)))
	if int32(uint32(hr)) < 0 || found == 0 || readRange(found) != "B" {
		t.Fatalf("FindText = %q, hr %#x", readRange(found), hr)
	}
	var rectangles uintptr
	if hr := windowsAccessibilityComCall(found, 10, uintptr(unsafe.Pointer(&rectangles))); int32(uint32(hr)) < 0 || rectangles == 0 {
		t.Fatalf("GetBoundingRectangles failed: %#x", hr)
	}

	app.nativeRoots[0].SelectionStart = 1
	app.nativeRoots[0].SelectionEnd = 3
	app.nativeUI.Render(app.nativeRoots, 1)
	host.updateAccessibility(app.nativeUI.AccessibilityTree())
	var selections uintptr
	if hr := windowsAccessibilityComCall(provider, 3, uintptr(unsafe.Pointer(&selections))); int32(uint32(hr)) < 0 || selections == 0 {
		t.Fatalf("GetSelection failed: %#x", hr)
	}
	index := int32(0)
	var selectedRange uintptr
	if hr, _, _ := uiaSafeArrayGetElement.Call(selections, uintptr(unsafe.Pointer(&index)), uintptr(unsafe.Pointer(&selectedRange))); int32(uint32(hr)) < 0 || selectedRange == 0 {
		t.Fatalf("selection range failed: %#x", hr)
	}
	if got := readRange(selectedRange); got != "😀" {
		t.Fatalf("current selection = %q, want emoji", got)
	}
}

func TestWindowsAccessibilityFocusSurvivesWindowDeactivation(t *testing.T) {
	app := newNativeTestApplication(t)
	host := &nativeWindow{app: app}
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "input", Value: "Ada", Accessibility: &ui.Accessibility{Focusable: true, TabStop: true},
	}})
	host.accessibilityRoot()
	defer host.destroyAccessibility()
	app.nativeFocusedID = 1
	app.nativeUI.Render(app.nativeRoots, 1)
	host.updateAccessibility(app.nativeUI.AccessibilityTree())

	originalDefWindowProc := defWindowProcW
	defWindowProcW = func(uintptr, uintptr, uintptr, uintptr) uintptr { return 0 }
	defer func() { defWindowProcW = originalDefWindowProc }()
	host.windowProc(1, wmActivate, waInactive, 0)
	if app.nativeFocusedID != 1 || host.accessibility.focus != 1 || !host.accessibility.nodes[1].node.Focused {
		t.Fatalf("focus cleared on deactivation: native %d, UIA %d", app.nativeFocusedID, host.accessibility.focus)
	}

	host.windowProc(1, wmActivate, 1, 0)
	if app.nativeFocusedID != 1 || host.accessibility.focus != 1 || !host.accessibility.nodes[1].node.Focused {
		t.Fatalf("focus not restored on activation: native %d, UIA %d", app.nativeFocusedID, host.accessibility.focus)
	}
}

func TestWindowsTextRangeWordMovement(t *testing.T) {
	app := newNativeTestApplication(t)
	host := &nativeWindow{app: app}
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "input", Value: "one two three", Accessibility: &ui.Accessibility{Focusable: true, TabStop: true},
	}})
	host.accessibilityRoot()
	defer host.destroyAccessibility()
	provider := windowsAccessibilityQuery(host.accessibility.nodes[1].pointer(uiaSimple), &uiaIIDs[uiaText])
	var document uintptr
	if hr := windowsAccessibilityComCall(provider, 7, uintptr(unsafe.Pointer(&document))); int32(uint32(hr)) < 0 || document == 0 {
		t.Fatalf("DocumentRange failed: %#x", hr)
	}

	var moved int32
	hr := windowsAccessibilityComCall(document, 14, 0, uiaTextUnitWord, 1, uintptr(unsafe.Pointer(&moved)))
	if int32(uint32(hr)) < 0 || moved != 1 || windowsTextRangeOf(document).start != 4 {
		t.Fatalf("move one word forward = start %d, moved %d, hr %#x", windowsTextRangeOf(document).start, moved, hr)
	}
	hr = windowsAccessibilityComCall(document, 14, 1, uiaTextUnitWord, ^uintptr(0), uintptr(unsafe.Pointer(&moved)))
	if int32(uint32(hr)) < 0 || moved != -1 || windowsTextRangeOf(document).end != 8 {
		t.Fatalf("move one word backward = end %d, moved %d, hr %#x", windowsTextRangeOf(document).end, moved, hr)
	}
	if hr := windowsAccessibilityComCall(document, 6, uiaTextUnitWord); int32(uint32(hr)) < 0 {
		t.Fatalf("ExpandToEnclosingUnit(Word) failed: %#x", hr)
	}
	r := windowsTextRangeOf(document)
	if r.start != 4 || r.end != 8 {
		t.Fatalf("expanded word range = [%d,%d], want [4,8]", r.start, r.end)
	}
}
