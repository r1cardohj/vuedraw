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
	darwinAccessibilityClassOnce        sync.Once
	darwinAccessibilityClassErr         error
	darwinAccessibilityObjects          sync.Map
	darwinAccessibilityNotify           uintptr
	darwinAccessibilityUnregisterUnique uintptr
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

func nsBool(value bool) objc.ID {
	if value {
		return nsNumber(1)
	}
	return nsNumber(0)
}

func nsStringArray(values ...string) objc.ID {
	objects := make([]objc.ID, len(values))
	for index, value := range values {
		objects[index] = nsString(value)
	}
	return nsIDArray(objects...)
}

func nsPointValue(value nsPoint) objc.ID {
	return objc.ID(objc.GetClass("NSValue")).Send(selector("valueWithPoint:"), value)
}

func nsSizeValue(value nsSize) objc.ID {
	return objc.ID(objc.GetClass("NSValue")).Send(selector("valueWithSize:"), value)
}

func nsRectValue(value nsRect) objc.ID {
	return objc.ID(objc.GetClass("NSValue")).Send(selector("valueWithRect:"), value)
}

func nsRangeValue(value nsRange) objc.ID {
	return objc.ID(objc.GetClass("NSValue")).Send(selector("valueWithRange:"), value)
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

func unregisterDarwinAccessibilityUniqueID(object objc.ID) {
	if object != 0 && darwinAccessibilityUnregisterUnique != 0 {
		purego.SyscallN(darwinAccessibilityUnregisterUnique, uintptr(object))
	}
}

func (element *darwinAccessibilityElement) apply(node ui.AccessibleNode, fresh bool) (bool, bool, bool) {
	previous := element.node
	element.node = node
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

func darwinAccessibilityAttributeNames(element *darwinAccessibilityElement) []string {
	node := element.node
	_, subrole := darwinAccessibilityRole(node.Role)
	names := []string{"AXRole", "AXEnabled", "AXChildren", "AXParent", "AXWindow", "AXTopLevelUIElement", "AXPosition", "AXSize", "AXFrame", "AXFocused"}
	if subrole != "" {
		names = append(names, "AXSubrole")
	}
	if darwinAccessibilityTitle(node.Role) {
		names = append(names, "AXTitle")
	} else {
		names = append(names, "AXDescription")
	}
	if node.Description != "" {
		names = append(names, "AXHelp")
	}
	if node.Placeholder != "" {
		names = append(names, "AXPlaceholderValue")
	}
	if node.Checked != nil || node.Role == "text" || node.Role == "textField" || node.Value != "" {
		names = append(names, "AXValue")
	}
	if node.Role == "textField" {
		names = append(names, "AXNumberOfCharacters", "AXSelectedText", "AXSelectedTextRange")
	}
	return names
}

func (element *darwinAccessibilityElement) parentObject() objc.ID {
	if tree := element.host.accessibility; tree != nil && element.node.ParentID != 0 {
		if parent := tree.elements[element.node.ParentID]; parent != nil {
			return parent.obj
		}
	}
	return element.host.view
}

func (element *darwinAccessibilityElement) childObjects() objc.ID {
	children := make([]objc.ID, 0, len(element.children))
	if tree := element.host.accessibility; tree != nil {
		for _, id := range element.children {
			if child := tree.elements[id]; child != nil {
				children = append(children, child.obj)
			}
		}
	}
	return nsIDArray(children...)
}

func (element *darwinAccessibilityElement) selectedRange() nsRange {
	start := max(0, min(element.node.SelectionStart, element.node.SelectionEnd))
	end := max(element.node.SelectionStart, element.node.SelectionEnd)
	return nsRange{Location: uint(start), Length: uint(end - start)}
}

func (element *darwinAccessibilityElement) stringForRange(selection nsRange) string {
	units := utf16.Encode([]rune(element.node.Value))
	start := min(int(selection.Location), len(units))
	end := min(int(selection.Location+selection.Length), len(units))
	if end < start {
		end = start
	}
	return string(utf16.Decode(units[start:end]))
}

func (element *darwinAccessibilityElement) attribute(name string) objc.ID {
	node := element.node
	role, subrole := darwinAccessibilityRole(node.Role)
	switch name {
	case "AXRole":
		return nsString(role)
	case "AXSubrole":
		if subrole != "" {
			return nsString(subrole)
		}
	case "AXTitle":
		if darwinAccessibilityTitle(node.Role) {
			return nsString(node.Label)
		}
	case "AXDescription":
		if !darwinAccessibilityTitle(node.Role) {
			return nsString(node.Label)
		}
	case "AXEnabled":
		return nsBool(!node.Disabled)
	case "AXHelp":
		if node.Description != "" {
			return nsString(node.Description)
		}
	case "AXPlaceholderValue":
		if node.Placeholder != "" {
			return nsString(node.Placeholder)
		}
	case "AXValue":
		return darwinAccessibilityValue(element)
	case "AXFocused":
		return nsBool(node.Focused)
	case "AXChildren":
		return element.childObjects()
	case "AXParent":
		return element.parentObject()
	case "AXWindow", "AXTopLevelUIElement":
		return element.host.window
	case "AXPosition":
		return nsPointValue(element.host.accessibilityScreenBounds(node.Bounds).Origin)
	case "AXSize":
		return nsSizeValue(element.host.accessibilityScreenBounds(node.Bounds).Size)
	case "AXFrame":
		return nsRectValue(element.host.accessibilityScreenBounds(node.Bounds))
	case "AXNumberOfCharacters":
		return nsNumber(len(utf16.Encode([]rune(node.Value))))
	case "AXSelectedText":
		return nsString(element.stringForRange(element.selectedRange()))
	case "AXSelectedTextRange":
		return nsRangeValue(element.selectedRange())
	}
	return 0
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

func cocoaIsAccessibilityElement(self objc.ID, _ objc.SEL) bool {
	return darwinElementOf(self) != nil
}

func cocoaAccessibilityShouldUseUniqueID(self objc.ID, _ objc.SEL) bool {
	return darwinElementOf(self) != nil
}

func cocoaAccessibilityRole(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return element.attribute("AXRole")
	}
	return 0
}

func cocoaAccessibilitySubrole(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return element.attribute("AXSubrole")
	}
	return 0
}

func cocoaAccessibilityTitle(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return element.attribute("AXTitle")
	}
	return 0
}

func cocoaAccessibilityLabel(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return element.attribute("AXDescription")
	}
	return 0
}

func cocoaAccessibilityEnabled(self objc.ID, _ objc.SEL) bool {
	element := darwinElementOf(self)
	return element != nil && !element.node.Disabled
}

func cocoaAccessibilityHelp(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return element.attribute("AXHelp")
	}
	return 0
}

func cocoaAccessibilityPlaceholder(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return element.attribute("AXPlaceholderValue")
	}
	return 0
}

func cocoaAccessibilityElementChildren(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return element.childObjects()
	}
	return nsIDArray()
}

func cocoaAccessibilityElementParent(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return element.parentObject()
	}
	return 0
}

func cocoaAccessibilityElementWindow(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return element.host.window
	}
	return 0
}

func cocoaAccessibilityAttributeNames(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return nsStringArray(darwinAccessibilityAttributeNames(element)...)
	}
	return nsIDArray()
}

func cocoaAccessibilityAttributeValue(self objc.ID, _ objc.SEL, name objc.ID) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return element.attribute(goString(name))
	}
	return 0
}

func cocoaAccessibilityIgnored(self objc.ID, _ objc.SEL) bool {
	return darwinElementOf(self) == nil
}

func cocoaAccessibilityParameterizedAttributeNames(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil && element.node.Role == "textField" {
		return nsStringArray("AXStringForRange")
	}
	return nsIDArray()
}

func cocoaAccessibilityAttributeValueForParameter(self objc.ID, _ objc.SEL, name, parameter objc.ID) objc.ID {
	element := darwinElementOf(self)
	if element == nil || goString(name) != "AXStringForRange" || parameter == 0 {
		return 0
	}
	selection := objc.Send[nsRange](parameter, selector("rangeValue"))
	return nsString(element.stringForRange(selection))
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

func performDarwinAccessibilityAction(element *darwinAccessibilityElement, action, value string) bool {
	if element == nil || !accessibilityActionSupported(element.node, action) {
		return false
	}
	app := element.host.app
	id := element.node.ID
	if app.process != nil {
		return app.process.postLifecycle(func() {
			if err := app.performAccessibilityAction(id, action, value); err != nil {
				log.Printf("perform accessibility action: %v", err)
			}
		})
	}
	return app.performAccessibilityAction(id, action, value) == nil
}

func cocoaAccessibilitySetValue(self objc.ID, _ objc.SEL, value objc.ID) {
	if element := darwinElementOf(self); element != nil {
		performDarwinAccessibilityAction(element, "setValue", inputString(value))
	}
}

func cocoaAccessibilitySetFocused(self objc.ID, _ objc.SEL, focused bool) {
	if element := darwinElementOf(self); element != nil && focused {
		performDarwinAccessibilityAction(element, "focus", "")
	}
}

func cocoaAccessibilityAttributeSettable(self objc.ID, _ objc.SEL, name objc.ID) bool {
	element := darwinElementOf(self)
	if element == nil {
		return false
	}
	switch goString(name) {
	case "AXValue":
		return accessibilityActionSupported(element.node, "setValue")
	case "AXFocused":
		return accessibilityActionSupported(element.node, "focus")
	case "AXSelectedTextRange":
		return accessibilityActionSupported(element.node, "selectText")
	}
	return false
}

func cocoaAccessibilitySetAttributeValue(self objc.ID, _ objc.SEL, value, name objc.ID) {
	element := darwinElementOf(self)
	if element == nil {
		return
	}
	switch goString(name) {
	case "AXValue":
		cocoaAccessibilitySetValue(self, 0, value)
	case "AXFocused":
		cocoaAccessibilitySetFocused(self, 0, objc.Send[bool](value, selector("boolValue")))
	case "AXSelectedTextRange":
		cocoaAccessibilitySetSelectedTextRange(self, 0, objc.Send[nsRange](value, selector("rangeValue")))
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
	case selector("accessibilitySetValue:forAttribute:"):
		return accessibilityActionSupported(element.node, "focus") || accessibilityActionSupported(element.node, "setValue") || accessibilityActionSupported(element.node, "selectText")
	case selector("accessibilityFrame"), selector("isAccessibilityElement"), selector("accessibilityShouldUseUniqueId"),
		selector("accessibilityIsIgnored"), selector("accessibilityRole"), selector("accessibilitySubrole"),
		selector("accessibilityTitle"), selector("accessibilityLabel"), selector("isAccessibilityEnabled"),
		selector("accessibilityHelp"), selector("accessibilityPlaceholderValue"), selector("accessibilityChildren"),
		selector("accessibilityChildrenInNavigationOrder"), selector("accessibilityParent"), selector("accessibilityWindow"),
		selector("accessibilityTopLevelUIElement"), selector("accessibilityAttributeNames"), selector("accessibilityAttributeValue:"),
		selector("accessibilityIsAttributeSettable:"), selector("accessibilityParameterizedAttributeNames"),
		selector("accessibilityAttributeValue:forParameter:"), selector("isAccessibilityFocused"), selector("accessibilityValue"),
		selector("accessibilityActionNames"), selector("accessibilityNumberOfCharacters"), selector("accessibilitySelectedText"),
		selector("accessibilitySelectedTextRange"), selector("accessibilityStringForRange:"):
		return true
	}
	return false
}

func cocoaAccessibilityPerformPress(self objc.ID, _ objc.SEL) bool {
	return performDarwinAccessibilityAction(darwinElementOf(self), "press", "")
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

func cocoaAccessibilitySelectedText(self objc.ID, _ objc.SEL) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return nsString(element.stringForRange(element.selectedRange()))
	}
	return 0
}

func cocoaAccessibilitySelectedTextRange(self objc.ID, _ objc.SEL) nsRange {
	if element := darwinElementOf(self); element != nil {
		return element.selectedRange()
	}
	return nsRange{}
}

func cocoaAccessibilitySetSelectedTextRange(self objc.ID, _ objc.SEL, selection nsRange) {
	if element := darwinElementOf(self); element != nil {
		payload, _ := json.Marshal(map[string]int{"start": int(selection.Location), "end": int(selection.Location + selection.Length)})
		performDarwinAccessibilityAction(element, "selectText", string(payload))
	}
}

func cocoaAccessibilityStringForRange(self objc.ID, _ objc.SEL, selection nsRange) objc.ID {
	if element := darwinElementOf(self); element != nil {
		return nsString(element.stringForRange(selection))
	}
	return nsString("")
}

func registerDarwinAccessibilityClass() error {
	darwinAccessibilityClassOnce.Do(func() {
		_, darwinAccessibilityClassErr = objc.RegisterClass(
			"VueDrawAccessibilityElement",
			objc.GetClass("NSObject"),
			nil,
			nil,
			[]objc.MethodDef{
				{Cmd: selector("accessibilityFrame"), Fn: cocoaAccessibilityFrame},
				{Cmd: selector("isAccessibilityElement"), Fn: cocoaIsAccessibilityElement},
				{Cmd: selector("accessibilityShouldUseUniqueId"), Fn: cocoaAccessibilityShouldUseUniqueID},
				{Cmd: selector("accessibilityIsIgnored"), Fn: cocoaAccessibilityIgnored},
				{Cmd: selector("accessibilityRole"), Fn: cocoaAccessibilityRole},
				{Cmd: selector("accessibilitySubrole"), Fn: cocoaAccessibilitySubrole},
				{Cmd: selector("accessibilityTitle"), Fn: cocoaAccessibilityTitle},
				{Cmd: selector("accessibilityLabel"), Fn: cocoaAccessibilityLabel},
				{Cmd: selector("isAccessibilityEnabled"), Fn: cocoaAccessibilityEnabled},
				{Cmd: selector("accessibilityHelp"), Fn: cocoaAccessibilityHelp},
				{Cmd: selector("accessibilityPlaceholderValue"), Fn: cocoaAccessibilityPlaceholder},
				{Cmd: selector("accessibilityChildren"), Fn: cocoaAccessibilityElementChildren},
				{Cmd: selector("accessibilityChildrenInNavigationOrder"), Fn: cocoaAccessibilityElementChildren},
				{Cmd: selector("accessibilityParent"), Fn: cocoaAccessibilityElementParent},
				{Cmd: selector("accessibilityWindow"), Fn: cocoaAccessibilityElementWindow},
				{Cmd: selector("accessibilityTopLevelUIElement"), Fn: cocoaAccessibilityElementWindow},
				{Cmd: selector("accessibilityAttributeNames"), Fn: cocoaAccessibilityAttributeNames},
				{Cmd: selector("accessibilityAttributeValue:"), Fn: cocoaAccessibilityAttributeValue},
				{Cmd: selector("accessibilityIsAttributeSettable:"), Fn: cocoaAccessibilityAttributeSettable},
				{Cmd: selector("accessibilitySetValue:forAttribute:"), Fn: cocoaAccessibilitySetAttributeValue},
				{Cmd: selector("accessibilityParameterizedAttributeNames"), Fn: cocoaAccessibilityParameterizedAttributeNames},
				{Cmd: selector("accessibilityAttributeValue:forParameter:"), Fn: cocoaAccessibilityAttributeValueForParameter},
				{Cmd: selector("isAccessibilityFocused"), Fn: cocoaAccessibilityFocused},
				{Cmd: selector("accessibilityValue"), Fn: cocoaAccessibilityValue},
				{Cmd: selector("setAccessibilityValue:"), Fn: cocoaAccessibilitySetValue},
				{Cmd: selector("setAccessibilityFocused:"), Fn: cocoaAccessibilitySetFocused},
				{Cmd: selector("isAccessibilitySelectorAllowed:"), Fn: cocoaAccessibilitySelectorAllowed},
				{Cmd: selector("accessibilityPerformPress"), Fn: cocoaAccessibilityPerformPress},
				{Cmd: selector("accessibilityActionNames"), Fn: cocoaAccessibilityActionNames},
				{Cmd: selector("accessibilityPerformAction:"), Fn: cocoaAccessibilityPerformAction},
				{Cmd: selector("accessibilityNumberOfCharacters"), Fn: cocoaAccessibilityNumberOfCharacters},
				{Cmd: selector("accessibilitySelectedText"), Fn: cocoaAccessibilitySelectedText},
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
		if darwinAccessibilityClassErr != nil {
			return
		}
		darwinAccessibilityUnregisterUnique, darwinAccessibilityClassErr = purego.Dlsym(framework, "NSAccessibilityUnregisterUniqueIdForUIElement")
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
		unregisterDarwinAccessibilityUniqueID(element.obj)
		darwinAccessibilityObjects.Delete(element.obj)
		element.obj.Send(selector("release"))
	}
	top := make([]objc.ID, 0)
	for _, element := range tree.order {
		if element.node.ParentID == 0 || tree.elements[element.node.ParentID] == nil {
			top = append(top, element.obj)
		}
		element.children = element.children[:0]
		for _, child := range tree.order {
			if child.node.ParentID == element.node.ID {
				element.children = append(element.children, child.node.ID)
			}
		}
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
		unregisterDarwinAccessibilityUniqueID(element.obj)
		darwinAccessibilityObjects.Delete(element.obj)
		element.obj.Send(selector("release"))
	}
	if host.accessibility.topLevel != 0 {
		host.accessibility.topLevel.Send(selector("release"))
	}
	host.accessibility = nil
}

func cocoaAccessibilityViewElement(self objc.ID, _ objc.SEL) bool {
	return cocoaHost(self) != nil
}

func cocoaAccessibilityViewRole(self objc.ID, _ objc.SEL) objc.ID {
	return nsString("AXGroup")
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
