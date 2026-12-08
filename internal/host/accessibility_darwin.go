//go:build darwin

package host

import (
	"encoding/json"
	"log"
	"sync"
	"unicode/utf16"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/r1cardohj/vuedraw/internal/ui"
)

type darwinAccessibilityElement struct {
	obj      objc.ID
	host     *nativeWindow
	node     ui.AccessibleNode
	children []int
}

type darwinAccessibility struct {
	host     *nativeWindow
	elements map[int]*darwinAccessibilityElement
	order    []*darwinAccessibilityElement
	topLevel objc.ID
	focus    int
}

var (
	darwinAccessibilityClassOnce sync.Once
	darwinAccessibilityClassErr  error
	darwinAccessibilityObjects   sync.Map
	darwinAccessibilityNotify    uintptr
)

func darwinElementOf(self objc.ID) *darwinAccessibilityElement {
	value, ok := darwinAccessibilityObjects.Load(self)
	if !ok {
		return nil
	}
	return value.(*darwinAccessibilityElement)
}

func nsIDArray(values ...objc.ID) objc.ID {
	array := objc.ID(objc.GetClass("NSMutableArray")).Send(selector("arrayWithCapacity:"), uintptr(len(values)))
	for _, value := range values {
		array.Send(selector("addObject:"), value)
	}
	return array
}

func nsNumber(value int) objc.ID {
	return objc.ID(objc.GetClass("NSNumber")).Send(selector("numberWithInt:"), int32(value))
}

func darwinAccessibilityRole(role string) (string, string) {
	switch role {
	case "text":
		return "AXStaticText", ""
	case "button":
		return "AXButton", ""
	case "link":
		return "AXLink", ""
	case "checkbox":
		return "AXCheckBox", ""
	case "switch":
		return "AXCheckBox", "AXSwitch"
	case "textField":
		return "AXTextField", ""
	case "image":
		return "AXImage", ""
	case "scroll":
		return "AXScrollArea", ""
	case "dialog":
		return "AXGroup", "AXDialog"
	}
	return "AXGroup", ""
}

func darwinAccessibilityTitle(role string) bool {
	switch role {
	case "button", "link", "checkbox", "switch":
		return true
	}
	return false
}

func darwinAccessibilityValue(element *darwinAccessibilityElement) objc.ID {
	node := element.node
	if node.Checked != nil {
		if *node.Checked {
			return nsNumber(1)
		}
		return nsNumber(0)
	}
	switch node.Role {
	case "text":
		return nsString(node.Label)
	case "textField":
		return nsString(node.Value)
	}
	if node.Value != "" {
		return nsString(node.Value)
	}
	return 0
}

func postDarwinAccessibilityNotification(object objc.ID, name string) {
	if object != 0 && darwinAccessibilityNotify != 0 {
		purego.SyscallN(darwinAccessibilityNotify, uintptr(object), uintptr(nsString(name)))
	}
}

func (element *darwinAccessibilityElement) apply(node ui.AccessibleNode, fresh bool) (bool, bool, bool) {
	previous := element.node
	element.node = node
	role, subrole := darwinAccessibilityRole(node.Role)
	element.obj.Send(selector("setAccessibilityRole:"), nsString(role))
	if subrole == "" {
		element.obj.Send(selector("setAccessibilitySubrole:"), objc.ID(0))
	} else {
		element.obj.Send(selector("setAccessibilitySubrole:"), nsString(subrole))
	}
	if darwinAccessibilityTitle(node.Role) {
		element.obj.Send(selector("setAccessibilityTitle:"), nsString(node.Label))
		element.obj.Send(selector("setAccessibilityLabel:"), objc.ID(0))
	} else {
		element.obj.Send(selector("setAccessibilityTitle:"), objc.ID(0))
		element.obj.Send(selector("setAccessibilityLabel:"), nsString(node.Label))
	}
	element.obj.Send(selector("setAccessibilityEnabled:"), !node.Disabled)
	if node.Description == "" {
		element.obj.Send(selector("setAccessibilityHelp:"), objc.ID(0))
	} else {
		element.obj.Send(selector("setAccessibilityHelp:"), nsString(node.Description))
	}
	if node.Placeholder == "" {
		element.obj.Send(selector("setAccessibilityPlaceholderValue:"), objc.ID(0))
	} else {
		element.obj.Send(selector("setAccessibilityPlaceholderValue:"), nsString(node.Placeholder))
	}
	valueChanged := !fresh && (previous.Value != node.Value || previous.Label != node.Label || !sameAccessibilityBool(previous.Checked, node.Checked))
	selectionChanged := !fresh && (previous.SelectionStart != node.SelectionStart || previous.SelectionEnd != node.SelectionEnd)
	return fresh, valueChanged, selectionChanged
}

func sameAccessibilityBool(a, b *bool) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func (host *nativeWindow) accessibilityScreenBounds(bounds ui.ClipRect) nsRect {
	viewBounds := objc.Send[nsRect](host.view, selector("bounds"))
	rect := nsRect{
		Origin: nsPoint{X: bounds.X, Y: viewBounds.Size.Height - bounds.Y - bounds.Height},
		Size:   nsSize{Width: bounds.Width, Height: bounds.Height},
	}
	windowRect := objc.Send[nsRect](host.view, selector("convertRect:toView:"), rect, objc.ID(0))
	return objc.Send[nsRect](host.view.Send(selector("window")), selector("convertRectToScreen:"), windowRect)
}

func cocoaAccessibilityFrame(self objc.ID, _ objc.SEL) nsRect {
	if element := darwinElementOf(self); element != nil {
		return element.host.accessibilityScreenBounds(element.node.Bounds)
	}
	return nsRect{}
}

func cocoaAccessibilityFocused(self objc.ID, _ objc.SEL) bool {
	element := darwinElementOf(self)
	return element != nil && element.node.Focused
}

func cocoaAccessibilityValue(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return darwinAccessibilityValue(element)
	}
	return 0
}

func cocoaAccessibilitySetValue(self objc.ID, _ objc.SEL, value objc.ID) {
	if element := darwinElementOf(self); element != nil && accessibilityActionSupported(element.node, "setValue") {
		_ = element.host.app.performAccessibilityAction(element.node.ID, "setValue", inputString(value))
	}
}

func cocoaAccessibilitySetFocused(self objc.ID, _ objc.SEL, focused bool) {
	if element := darwinElementOf(self); element != nil && focused && accessibilityActionSupported(element.node, "focus") {
		_ = element.host.app.performAccessibilityAction(element.node.ID, "focus", "")
	}
}

func cocoaAccessibilitySelectorAllowed(self objc.ID, _ objc.SEL, action objc.SEL) bool {
	element := darwinElementOf(self)
	if element == nil {
		return false
	}
	switch action {
	case selector("accessibilityPerformPress"), selector("accessibilityPerformAction:"):
		return accessibilityActionSupported(element.node, "press")
	case selector("setAccessibilityValue:"):
		return accessibilityActionSupported(element.node, "setValue")
	case selector("setAccessibilityFocused:"):
		return accessibilityActionSupported(element.node, "focus")
	case selector("setAccessibilitySelectedTextRange:"):
		return accessibilityActionSupported(element.node, "selectText")
	}
	return false
}

func cocoaAccessibilityPerformPress(self objc.ID, _ objc.SEL) bool {
	element := darwinElementOf(self)
	if element == nil || !accessibilityActionSupported(element.node, "press") {
		return false
	}
	return element.host.app.performAccessibilityAction(element.node.ID, "press", "") == nil
}

func cocoaAccessibilityActionNames(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil && accessibilityActionSupported(element.node, "press") {
		return nsIDArray(nsString("AXPress"))
	}
	return nsIDArray()
}

func cocoaAccessibilityPerformAction(self objc.ID, _ objc.SEL, action objc.ID) {
	if goString(action) == "AXPress" {
		cocoaAccessibilityPerformPress(self, 0)
	}
}

func cocoaAccessibilityNumberOfCharacters(self objc.ID, _ objc.SEL) uint {
	if element := darwinElementOf(self); element != nil {
		return uint(len(utf16.Encode([]rune(element.node.Value))))
	}
	return 0
}

func cocoaAccessibilitySelectedTextRange(self objc.ID, _ objc.SEL) nsRange {
	if element := darwinElementOf(self); element != nil {
		start := max(0, min(element.node.SelectionStart, element.node.SelectionEnd))
		end := max(element.node.SelectionStart, element.node.SelectionEnd)
		return nsRange{Location: uint(start), Length: uint(end - start)}
	}
	return nsRange{}
}

func cocoaAccessibilitySetSelectedTextRange(self objc.ID, _ objc.SEL, selection nsRange) {
	if element := darwinElementOf(self); element != nil && accessibilityActionSupported(element.node, "selectText") {
		payload, _ := json.Marshal(map[string]int{"start": int(selection.Location), "end": int(selection.Location + selection.Length)})
		_ = element.host.app.performAccessibilityAction(element.node.ID, "selectText", string(payload))
	}
}

func cocoaAccessibilityStringForRange(self objc.ID, _ objc.SEL, selection nsRange) objc.ID {
	if element := darwinElementOf(self); element != nil {
		units := utf16.Encode([]rune(element.node.Value))
		start := min(int(selection.Location), len(units))
		end := min(int(selection.Location+selection.Length), len(units))
		if end < start {
			end = start
		}
		return nsString(string(utf16.Decode(units[start:end])))
	}
	return nsString("")
}

func registerDarwinAccessibilityClass() error {
	darwinAccessibilityClassOnce.Do(func() {
		_, darwinAccessibilityClassErr = objc.RegisterClass(
			"VueDrawAccessibilityElement",
			objc.GetClass("NSAccessibilityElement"),
			nil,
			nil,
			[]objc.MethodDef{
				{Cmd: selector("accessibilityFrame"), Fn: cocoaAccessibilityFrame},
				{Cmd: selector("isAccessibilityFocused"), Fn: cocoaAccessibilityFocused},
				{Cmd: selector("accessibilityValue"), Fn: cocoaAccessibilityValue},
				{Cmd: selector("setAccessibilityValue:"), Fn: cocoaAccessibilitySetValue},
				{Cmd: selector("setAccessibilityFocused:"), Fn: cocoaAccessibilitySetFocused},
				{Cmd: selector("isAccessibilitySelectorAllowed:"), Fn: cocoaAccessibilitySelectorAllowed},
				{Cmd: selector("accessibilityPerformPress"), Fn: cocoaAccessibilityPerformPress},
				{Cmd: selector("accessibilityActionNames"), Fn: cocoaAccessibilityActionNames},
				{Cmd: selector("accessibilityPerformAction:"), Fn: cocoaAccessibilityPerformAction},
				{Cmd: selector("accessibilityNumberOfCharacters"), Fn: cocoaAccessibilityNumberOfCharacters},
				{Cmd: selector("accessibilitySelectedTextRange"), Fn: cocoaAccessibilitySelectedTextRange},
				{Cmd: selector("setAccessibilitySelectedTextRange:"), Fn: cocoaAccessibilitySetSelectedTextRange},
				{Cmd: selector("accessibilityStringForRange:"), Fn: cocoaAccessibilityStringForRange},
			},
		)
		if darwinAccessibilityClassErr != nil {
			return
		}
		framework, err := purego.Dlopen("/System/Library/Frameworks/Cocoa.framework/Cocoa", purego.RTLD_GLOBAL|purego.RTLD_NOW)
		if err != nil {
			darwinAccessibilityClassErr = err
			return
		}
		darwinAccessibilityNotify, darwinAccessibilityClassErr = purego.Dlsym(framework, "NSAccessibilityPostNotification")
	})
	return darwinAccessibilityClassErr
}

func newDarwinAccessibilityElement(host *nativeWindow, node ui.AccessibleNode) *darwinAccessibilityElement {
	obj := objc.ID(objc.GetClass("VueDrawAccessibilityElement")).Send(selector("alloc")).Send(selector("init"))
	element := &darwinAccessibilityElement{obj: obj, host: host}
	darwinAccessibilityObjects.Store(obj, element)
	element.apply(node, true)
	return element
}

func (host *nativeWindow) accessibilityRoot() *darwinAccessibility {
	if host.accessibility != nil {
		return host.accessibility
	}
	if err := registerDarwinAccessibilityClass(); err != nil {
		log.Printf("register accessibility provider: %v", err)
		return nil
	}
	host.accessibility = &darwinAccessibility{host: host, elements: make(map[int]*darwinAccessibilityElement)}
	if snapshot, err := host.app.accessibilitySnapshot(); err == nil {
		host.accessibility.update(snapshot)
	} else {
		host.accessibility.topLevel = nsIDArray().Send(selector("retain"))
	}
	return host.accessibility
}

func (host *nativeWindow) updateAccessibility(tree ui.AccessibilityTree) {
	if host.accessibility != nil {
		host.accessibility.update(tree)
	}
}

func (tree *darwinAccessibility) update(snapshot ui.AccessibilityTree) {
	previousFocus := tree.focus
	previousOrder := tree.order
	shapeChanged := len(previousOrder) != len(snapshot.Nodes)
	old := tree.elements
	tree.elements = make(map[int]*darwinAccessibilityElement, len(snapshot.Nodes))
	tree.order = make([]*darwinAccessibilityElement, 0, len(snapshot.Nodes))
	for index, node := range snapshot.Nodes {
		element := old[node.ID]
		fresh := element == nil
		if fresh {
			element = newDarwinAccessibilityElement(tree.host, node)
		} else {
			delete(old, node.ID)
		}
		if index >= len(previousOrder) || previousOrder[index].node.ID != node.ID || previousOrder[index].node.ParentID != node.ParentID {
			shapeChanged = true
		}
		_, valueChanged, selectionChanged := element.apply(node, fresh)
		tree.elements[node.ID] = element
		tree.order = append(tree.order, element)
		if valueChanged {
			postDarwinAccessibilityNotification(element.obj, "AXValueChanged")
		}
		if selectionChanged {
			postDarwinAccessibilityNotification(element.obj, "AXSelectedTextChanged")
		}
	}
	for _, element := range old {
		darwinAccessibilityObjects.Delete(element.obj)
		element.obj.Send(selector("release"))
	}
	top := make([]objc.ID, 0)
	for _, element := range tree.order {
		parent := tree.host.view
		if element.node.ParentID != 0 && tree.elements[element.node.ParentID] != nil {
			parent = tree.elements[element.node.ParentID].obj
		} else {
			top = append(top, element.obj)
		}
		element.obj.Send(selector("setAccessibilityParent:"), parent)
		children := make([]objc.ID, 0)
		for _, child := range tree.order {
			if child.node.ParentID == element.node.ID {
				children = append(children, child.obj)
			}
		}
		element.obj.Send(selector("setAccessibilityChildren:"), nsIDArray(children...))
	}
	if tree.topLevel != 0 {
		tree.topLevel.Send(selector("release"))
	}
	tree.topLevel = nsIDArray(top...).Send(selector("retain"))
	if shapeChanged {
		postDarwinAccessibilityNotification(tree.host.view, "AXLayoutChanged")
	}
	tree.focus = snapshot.FocusedID
	if previousFocus != tree.focus && tree.elements[tree.focus] != nil {
		postDarwinAccessibilityNotification(tree.elements[tree.focus].obj, "AXFocusedUIElementChanged")
	}
}

func (host *nativeWindow) destroyAccessibility() {
	if host.accessibility == nil {
		return
	}
	for _, element := range host.accessibility.elements {
		darwinAccessibilityObjects.Delete(element.obj)
		element.obj.Send(selector("release"))
	}
	if host.accessibility.topLevel != 0 {
		host.accessibility.topLevel.Send(selector("release"))
	}
	host.accessibility = nil
}

func cocoaAccessibilityChildren(self objc.ID, _ objc.SEL) objc.ID {
	host := cocoaHost(self)
	if host == nil {
		return nsIDArray()
	}
	if root := host.accessibilityRoot(); root != nil {
		return root.topLevel
	}
	return nsIDArray()
}

func cocoaAccessibilityFocusedUIElement(self objc.ID, _ objc.SEL) objc.ID {
	host := cocoaHost(self)
	if host == nil {
		return 0
	}
	if root := host.accessibilityRoot(); root != nil && root.elements[root.focus] != nil {
		return root.elements[root.focus].obj
	}
	return self
}

func cocoaAccessibilityHitTest(self objc.ID, _ objc.SEL, point nsPoint) objc.ID {
	host := cocoaHost(self)
	if host == nil {
		return self
	}
	root := host.accessibilityRoot()
	if root == nil {
		return self
	}
	windowRect := objc.Send[nsRect](host.window, selector("convertRectFromScreen:"), nsRect{Origin: point})
	local := objc.Send[nsRect](host.view, selector("convertRect:fromView:"), windowRect, objc.ID(0))
	bounds := objc.Send[nsRect](host.view, selector("bounds"))
	x, y := local.Origin.X, bounds.Size.Height-local.Origin.Y
	for index := len(root.order) - 1; index >= 0; index-- {
		element := root.order[index]
		rect := element.node.Bounds
		if x >= rect.X && y >= rect.Y && x < rect.X+rect.Width && y < rect.Y+rect.Height {
			return element.obj
		}
	}
	return self
}
