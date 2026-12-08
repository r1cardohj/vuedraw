//go:build windows

package host

import (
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
