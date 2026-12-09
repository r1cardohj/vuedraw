//go:build windows

package host

import (
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/r1cardohj/vuedraw/internal/ui"
)

const (
	uiaSimple = iota
	uiaFragment
	uiaRoot
	uiaInvoke
	uiaToggle
	uiaValue
	uiaText
	uiaInterfaceCount

	uiaRootObjectID = -25
	uiaObjectClient = -4

	uiaControlTypeProperty         = 30003
	uiaLocalizedControlProperty    = 30004
	uiaNameProperty                = 30005
	uiaHasKeyboardFocusProperty    = 30008
	uiaIsKeyboardFocusableProperty = 30009
	uiaIsEnabledProperty           = 30010
	uiaHelpTextProperty            = 30013
	uiaIsOffscreenProperty         = 30022
	uiaFrameworkIDProperty         = 30024
	uiaFullDescriptionProperty     = 30159
	uiaValueProperty               = 30045
	uiaToggleStateProperty         = 30086
	uiaIsDialogProperty            = 30174

	uiaFocusChangedEvent         = 20005
	uiaTextSelectionChangedEvent = 20014
	uiaTextChangedEvent          = 20015

	uiaVTI4   = 3
	uiaVTBSTR = 8
	uiaVTBOOL = 11

	uiaSOK                          = 0
	uiaENoInterface                 = 0x80004002
	uiaEInvalidOperation            = 0x80131509
	uiaENotAvailable                = 0x80040201
	uiaStructureChildrenInvalidated = 2
)

var (
	uiaCoreDLL = syscall.NewLazyDLL("uiautomationcore.dll")
	uiaOLEDLL  = syscall.NewLazyDLL("oleaut32.dll")

	uiaReturnRawElementProvider            = uiaCoreDLL.NewProc("UiaReturnRawElementProvider")
	uiaHostProviderFromHwnd                = uiaCoreDLL.NewProc("UiaHostProviderFromHwnd")
	uiaRaiseAutomationEvent                = uiaCoreDLL.NewProc("UiaRaiseAutomationEvent")
	uiaRaiseAutomationPropertyChangedEvent = uiaCoreDLL.NewProc("UiaRaiseAutomationPropertyChangedEvent")
	uiaRaiseStructureChangedEvent          = uiaCoreDLL.NewProc("UiaRaiseStructureChangedEvent")
	uiaDisconnectProvider                  = uiaCoreDLL.NewProc("UiaDisconnectProvider")
	uiaSafeArrayCreateVector               = uiaOLEDLL.NewProc("SafeArrayCreateVector")
	uiaSafeArrayPutElement                 = uiaOLEDLL.NewProc("SafeArrayPutElement")
	uiaSysAllocString                      = uiaOLEDLL.NewProc("SysAllocString")
	uiaVariantClear                        = uiaOLEDLL.NewProc("VariantClear")

	uiaInitOnce                 sync.Once
	windowsUiaFromPointCallback uintptr
	uiaVtables                  [uiaInterfaceCount][]uintptr
	uiaLive                     = map[*windowsAccessibilityElement]bool{}

	windowsUiaPropertyChanged = func(provider uintptr, property int, before, after *windowsVariant) {
		uiaRaiseAutomationPropertyChangedEvent.Call(provider, uintptr(property), uintptr(unsafe.Pointer(before)), uintptr(unsafe.Pointer(after)))
	}
	windowsUiaAutomationEvent = func(provider uintptr, event int) {
		uiaRaiseAutomationEvent.Call(provider, uintptr(event))
	}
)

type windowsGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

func windowsGUIDFromString(value string) windowsGUID {
	hex := func(part string) uint64 {
		var result uint64
		for _, char := range part {
			result <<= 4
			switch {
			case char >= '0' && char <= '9':
				result |= uint64(char - '0')
			case char >= 'a' && char <= 'f':
				result |= uint64(char-'a') + 10
			case char >= 'A' && char <= 'F':
				result |= uint64(char-'A') + 10
			}
		}
		return result
	}
	guid := windowsGUID{Data1: uint32(hex(value[0:8])), Data2: uint16(hex(value[9:13])), Data3: uint16(hex(value[14:18]))}
	guid.Data4[0], guid.Data4[1] = byte(hex(value[19:21])), byte(hex(value[21:23]))
	for index := 0; index < 6; index++ {
		guid.Data4[2+index] = byte(hex(value[24+2*index : 26+2*index]))
	}
	return guid
}

var (
	uiaIUnknownIID = windowsGUIDFromString("00000000-0000-0000-c000-000000000046")
	uiaIIDs        = [uiaInterfaceCount]windowsGUID{
		windowsGUIDFromString("d6dd68d1-86fd-4332-8666-9abedea2d24c"),
		windowsGUIDFromString("f7063da8-8359-439c-9297-bbc5299a7d87"),
		windowsGUIDFromString("620ce2a5-ab8f-40a9-86cb-de3c75599b58"),
		windowsGUIDFromString("54fcb24b-e18e-47a2-b4d3-eccbe77599a2"),
		windowsGUIDFromString("56d00bd0-c4f4-433c-a836-1a52a57e0892"),
		windowsGUIDFromString("c7935180-6fb3-4201-b174-7df73adbf64a"),
		windowsGUIDFromString("3589c92c-63f3-4367-99bb-ada653b77cf2"),
	}
)

type windowsVariant struct {
	VT  uint16
	_   [3]uint16
	Val uint64
	_   uintptr
}

type windowsUiaRect struct {
	Left   float64
	Top    float64
	Width  float64
	Height float64
}

type windowsAccessibilityIface struct {
	vtable  *uintptr
	element *windowsAccessibilityElement
}

type windowsAccessibilityElement struct {
	ifaces   [uiaInterfaceCount]windowsAccessibilityIface
	refs     int32
	tree     *windowsAccessibility
	root     bool
	dead     bool
	node     ui.AccessibleNode
	parent   *windowsAccessibilityElement
	children []*windowsAccessibilityElement
}

type windowsAccessibility struct {
	host   *nativeWindow
	root   *windowsAccessibilityElement
	nodes  map[int]*windowsAccessibilityElement
	order  []*windowsAccessibilityElement
	focus  int
	shaped bool
}

func uiaElementOf(this uintptr) *windowsAccessibilityElement {
	return (*windowsAccessibilityIface)(unsafe.Pointer(this)).element
}

func (e *windowsAccessibilityElement) pointer(iface int) uintptr {
	return uintptr(unsafe.Pointer(&e.ifaces[iface]))
}

func newWindowsAccessibilityElement(tree *windowsAccessibility, root bool) *windowsAccessibilityElement {
	e := &windowsAccessibilityElement{tree: tree, root: root, refs: 1}
	for index := range e.ifaces {
		e.ifaces[index] = windowsAccessibilityIface{vtable: &uiaVtables[index][0], element: e}
	}
	uiaLive[e] = true
	return e
}

func (e *windowsAccessibilityElement) addRef() int32 {
	return atomic.AddInt32(&e.refs, 1)
}

func (e *windowsAccessibilityElement) release() int32 {
	refs := atomic.AddInt32(&e.refs, -1)
	if refs == 0 {
		delete(uiaLive, e)
	}
	return refs
}

func (e *windowsAccessibilityElement) disconnect() {
	e.dead = true
	uiaDisconnectProvider.Call(e.pointer(uiaSimple))
	e.release()
}

func windowsUiaOut(target uintptr, e *windowsAccessibilityElement, iface int) uintptr {
	if e == nil {
		*(*uintptr)(unsafe.Pointer(target)) = 0
		return uiaSOK
	}
	e.addRef()
	*(*uintptr)(unsafe.Pointer(target)) = e.pointer(iface)
	return uiaSOK
}

func windowsUiaLive(this uintptr) (*windowsAccessibilityElement, uintptr) {
	e := uiaElementOf(this)
	if e.dead {
		return nil, uiaENotAvailable
	}
	return e, uiaSOK
}

func windowsUiaBool(target uintptr, value bool) {
	*(*int32)(unsafe.Pointer(target)) = 0
	if value {
		*(*int32)(unsafe.Pointer(target)) = 1
	}
}

func (e *windowsAccessibilityElement) supports(iface int) bool {
	switch iface {
	case uiaSimple, uiaFragment:
		return true
	case uiaRoot:
		return e.root
	}
	if e.root {
		return false
	}
	switch iface {
	case uiaInvoke:
		return e.node.Role != "checkbox" && e.node.Role != "switch" && accessibilityActionSupported(e.node, "press")
	case uiaToggle:
		return (e.node.Role == "checkbox" || e.node.Role == "switch") && accessibilityActionSupported(e.node, "press")
	case uiaValue:
		return e.node.Role == "textField" && accessibilityActionSupported(e.node, "setValue")
	case uiaText:
		return e.node.Role == "textField" && !e.node.Multiline && accessibilityActionSupported(e.node, "selectText")
	}
	return false
}

func windowsUiaBoolVariant(value bool) windowsVariant {
	if value {
		return windowsVariant{VT: uiaVTBOOL, Val: 0xffff}
	}
	return windowsVariant{VT: uiaVTBOOL}
}

func windowsUiaBSTR(value string) uintptr {
	if value == "" {
		return 0
	}
	encoded, _ := syscall.UTF16PtrFromString(value)
	result, _, _ := uiaSysAllocString.Call(uintptr(unsafe.Pointer(encoded)))
	return result
}

func windowsUiaString(pointer uintptr) string {
	if pointer == 0 {
		return ""
	}
	return syscall.UTF16ToString((*[1 << 20]uint16)(unsafe.Pointer(pointer))[:])
}

func windowsUiaStringVariant(value string) windowsVariant {
	return windowsVariant{VT: uiaVTBSTR, Val: uint64(windowsUiaBSTR(value))}
}

func (e *windowsAccessibilityElement) notifyChanges(previous ui.AccessibleNode) {
	current := e.node
	changed := func(property int, before, after windowsVariant) {
		windowsUiaPropertyChanged(e.pointer(uiaSimple), property, &before, &after)
		uiaVariantClear.Call(uintptr(unsafe.Pointer(&before)))
		uiaVariantClear.Call(uintptr(unsafe.Pointer(&after)))
	}
	if previous.Label != current.Label {
		changed(uiaNameProperty, windowsUiaStringVariant(previous.Label), windowsUiaStringVariant(current.Label))
	}
	if previous.Description != current.Description {
		changed(uiaFullDescriptionProperty, windowsUiaStringVariant(previous.Description), windowsUiaStringVariant(current.Description))
	}
	if previous.Disabled != current.Disabled {
		changed(uiaIsEnabledProperty, windowsUiaBoolVariant(!previous.Disabled), windowsUiaBoolVariant(!current.Disabled))
	}
	if previous.Focusable != current.Focusable {
		changed(uiaIsKeyboardFocusableProperty, windowsUiaBoolVariant(previous.Focusable), windowsUiaBoolVariant(current.Focusable))
	}
	if previous.Offscreen != current.Offscreen {
		changed(uiaIsOffscreenProperty, windowsUiaBoolVariant(previous.Offscreen), windowsUiaBoolVariant(current.Offscreen))
	}
	if previous.Role != current.Role {
		changed(uiaControlTypeProperty, windowsVariant{VT: uiaVTI4, Val: uint64(windowsControlType(previous.Role))}, windowsVariant{VT: uiaVTI4, Val: uint64(windowsControlType(current.Role))})
	}
	if e.supports(uiaValue) && previous.Value != current.Value {
		changed(uiaValueProperty, windowsUiaStringVariant(previous.Value), windowsUiaStringVariant(current.Value))
	}
	if e.supports(uiaText) {
		if previous.Value != current.Value {
			windowsUiaAutomationEvent(e.pointer(uiaSimple), uiaTextChangedEvent)
		}
		if previous.SelectionStart != current.SelectionStart || previous.SelectionEnd != current.SelectionEnd {
			windowsUiaAutomationEvent(e.pointer(uiaSimple), uiaTextSelectionChangedEvent)
		}
	}
	if e.supports(uiaToggle) {
		before, after := int32(0), int32(0)
		if previous.Checked != nil && *previous.Checked {
			before = 1
		}
		if current.Checked != nil && *current.Checked {
			after = 1
		}
		if before != after {
			changed(uiaToggleStateProperty, windowsVariant{VT: uiaVTI4, Val: uint64(before)}, windowsVariant{VT: uiaVTI4, Val: uint64(after)})
		}
	}
}

func (e *windowsAccessibilityElement) runtimeID() []int32 {
	if e.root {
		return nil
	}
	return []int32{3, int32(e.node.ID)}
}

func (e *windowsAccessibilityElement) screenBounds(bounds ui.ClipRect) windowsUiaRect {
	rect := windowsUiaRect{Left: bounds.X, Top: bounds.Y, Width: bounds.Width, Height: bounds.Height}
	if clientToScreen == nil || e.tree.host.hwnd == 0 {
		return rect
	}
	origin := nativePoint{}
	clientToScreen(e.tree.host.hwnd, &origin)
	rect.Left += float64(origin.X)
	rect.Top += float64(origin.Y)
	return rect
}

func (e *windowsAccessibilityElement) screenRect() windowsUiaRect {
	return e.screenBounds(e.node.Bounds)
}

func windowsControlType(role string) int32 {
	switch role {
	case "button", "switch":
		return 50000
	case "checkbox":
		return 50002
	case "textField":
		return 50004
	case "link":
		return 50005
	case "image":
		return 50006
	case "text":
		return 50020
	case "group":
		return 50026
	case "scroll", "dialog":
		return 50033
	}
	return 50026
}

func (e *windowsAccessibilityElement) property(id int, value *windowsVariant) {
	if e.root {
		return
	}
	stringValue := func(text string) {
		if text != "" {
			*value = windowsVariant{VT: uiaVTBSTR, Val: uint64(windowsUiaBSTR(text))}
		}
	}
	switch id {
	case uiaControlTypeProperty:
		*value = windowsVariant{VT: uiaVTI4, Val: uint64(windowsControlType(e.node.Role))}
	case uiaLocalizedControlProperty:
		if e.node.Role == "switch" {
			stringValue("toggle switch")
		} else if e.node.Role == "dialog" {
			stringValue("dialog")
		}
	case uiaNameProperty:
		stringValue(e.node.Label)
	case uiaHasKeyboardFocusProperty:
		*value = windowsUiaBoolVariant(e.node.Focused)
	case uiaIsKeyboardFocusableProperty:
		*value = windowsUiaBoolVariant(e.node.Focusable)
	case uiaIsEnabledProperty:
		*value = windowsUiaBoolVariant(!e.node.Disabled)
	case uiaHelpTextProperty:
		if e.node.Placeholder != "" {
			stringValue(e.node.Placeholder)
		} else {
			stringValue(e.node.Description)
		}
	case uiaFullDescriptionProperty:
		stringValue(e.node.Description)
	case uiaFrameworkIDProperty:
		stringValue("VueDraw")
	case uiaIsOffscreenProperty:
		*value = windowsUiaBoolVariant(e.node.Offscreen)
	case uiaIsDialogProperty:
		*value = windowsUiaBoolVariant(e.node.Role == "dialog")
	case uiaValueProperty:
		if e.supports(uiaValue) {
			stringValue(e.node.Value)
		}
	case uiaToggleStateProperty:
		if e.node.Checked != nil {
			*value = windowsVariant{VT: uiaVTI4}
			if *e.node.Checked {
				value.Val = 1
			}
		}
	}
}

func windowsUiaFromPointThunk()
func windowsUiaThunks() uintptr

func windowsUiaPerformAction(this uintptr, action, value string) uintptr {
	e, result := windowsUiaLive(this)
	if e == nil {
		return result
	}
	if err := e.tree.host.app.performAccessibilityAction(e.node.ID, action, value); err != nil {
		return uiaEInvalidOperation
	}
	return uiaSOK
}

func initWindowsAccessibility() {
	callback := purego.NewCallback
	unknown := []uintptr{
		callback(func(this, iid, target uintptr) uintptr {
			e := uiaElementOf(this)
			id := *(*windowsGUID)(unsafe.Pointer(iid))
			if id == uiaIUnknownIID {
				return windowsUiaOut(target, e, uiaSimple)
			}
			for index, candidate := range uiaIIDs {
				if id == candidate && e.supports(index) {
					return windowsUiaOut(target, e, index)
				}
			}
			*(*uintptr)(unsafe.Pointer(target)) = 0
			return uiaENoInterface
		}),
		callback(func(this uintptr) uintptr { return uintptr(uiaElementOf(this).addRef()) }),
		callback(func(this uintptr) uintptr { return uintptr(uiaElementOf(this).release()) }),
	}
	vtable := func(methods ...uintptr) []uintptr {
		return append(slices.Clone(unknown), methods...)
	}
	uiaVtables[uiaSimple] = vtable(
		callback(func(this, target uintptr) uintptr {
			*(*int32)(unsafe.Pointer(target)) = 0x2 | 0x20
			return uiaSOK
		}),
		callback(func(this, pattern, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			if e == nil {
				return result
			}
			iface := -1
			switch pattern {
			case 10000:
				iface = uiaInvoke
			case 10015:
				iface = uiaToggle
			case 10002:
				iface = uiaValue
			case 10014:
				iface = uiaText
			}
			if iface >= 0 && e.supports(iface) {
				return windowsUiaOut(target, e, iface)
			}
			return windowsUiaOut(target, nil, 0)
		}),
		callback(func(this, property, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			value := (*windowsVariant)(unsafe.Pointer(target))
			*value = windowsVariant{}
			if e == nil {
				return result
			}
			e.property(int(property), value)
			return uiaSOK
		}),
		callback(func(this, target uintptr) uintptr {
			e := uiaElementOf(this)
			if e.root && !e.dead {
				result, _, _ := uiaHostProviderFromHwnd.Call(e.tree.host.hwnd, target)
				return result
			}
			return windowsUiaOut(target, nil, 0)
		}),
	)
	uiaVtables[uiaFragment] = vtable(
		callback(func(this, direction, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			if e == nil {
				return result
			}
			var next *windowsAccessibilityElement
			sibling := func(delta int) *windowsAccessibilityElement {
				if e.root {
					return nil
				}
				index := slices.Index(e.parent.children, e) + delta
				if index >= 0 && index < len(e.parent.children) {
					return e.parent.children[index]
				}
				return nil
			}
			switch direction {
			case 0:
				if !e.root {
					next = e.parent
				}
			case 1:
				next = sibling(1)
			case 2:
				next = sibling(-1)
			case 3:
				if len(e.children) > 0 {
					next = e.children[0]
				}
			case 4:
				if len(e.children) > 0 {
					next = e.children[len(e.children)-1]
				}
			}
			return windowsUiaOut(target, next, uiaFragment)
		}),
		callback(func(this, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			*(*uintptr)(unsafe.Pointer(target)) = 0
			if e == nil {
				return result
			}
			id := e.runtimeID()
			if len(id) == 0 {
				return uiaSOK
			}
			array, _, _ := uiaSafeArrayCreateVector.Call(uiaVTI4, 0, uintptr(len(id)))
			for index := range id {
				position := int32(index)
				uiaSafeArrayPutElement.Call(array, uintptr(unsafe.Pointer(&position)), uintptr(unsafe.Pointer(&id[index])))
			}
			*(*uintptr)(unsafe.Pointer(target)) = array
			return uiaSOK
		}),
		callback(func(this, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			*(*windowsUiaRect)(unsafe.Pointer(target)) = windowsUiaRect{}
			if e == nil {
				return result
			}
			if !e.root {
				*(*windowsUiaRect)(unsafe.Pointer(target)) = e.screenRect()
			}
			return uiaSOK
		}),
		callback(func(this, target uintptr) uintptr {
			*(*uintptr)(unsafe.Pointer(target)) = 0
			return uiaSOK
		}),
		callback(func(this uintptr) uintptr {
			e, result := windowsUiaLive(this)
			if e == nil {
				return result
			}
			if setFocus != nil && e.tree.host.hwnd != 0 {
				setFocus(e.tree.host.hwnd)
			}
			if !e.root {
				if err := e.tree.host.app.performAccessibilityAction(e.node.ID, "focus", ""); err != nil {
					return uiaENotAvailable
				}
			}
			return uiaSOK
		}),
		callback(func(this, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			if e == nil {
				return result
			}
			return windowsUiaOut(target, e.tree.root, uiaRoot)
		}),
	)
	windowsUiaFromPointCallback = callback(func(this, x, y, target uintptr) uintptr {
		e, result := windowsUiaLive(this)
		if e == nil {
			return result
		}
		xFloat := math.Float64frombits(uint64(x))
		yFloat := math.Float64frombits(uint64(y))
		var found *windowsAccessibilityElement
		for index := len(e.tree.order) - 1; index >= 0; index-- {
			candidate := e.tree.order[index]
			rect := candidate.screenRect()
			if xFloat >= rect.Left && yFloat >= rect.Top && xFloat < rect.Left+rect.Width && yFloat < rect.Top+rect.Height {
				found = candidate
				break
			}
		}
		return windowsUiaOut(target, found, uiaFragment)
	})
	uiaVtables[uiaRoot] = vtable(
		windowsUiaThunks(),
		callback(func(this, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			if e == nil {
				return result
			}
			return windowsUiaOut(target, e.tree.nodes[e.tree.focus], uiaFragment)
		}),
	)
	initWindowsTextProvider()
	uiaVtables[uiaInvoke] = vtable(
		callback(func(this uintptr) uintptr { return windowsUiaPerformAction(this, "press", "") }),
	)
	uiaVtables[uiaToggle] = vtable(
		callback(func(this uintptr) uintptr { return windowsUiaPerformAction(this, "press", "") }),
		callback(func(this, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			*(*int32)(unsafe.Pointer(target)) = 0
			if e == nil {
				return result
			}
			if e.node.Checked != nil && *e.node.Checked {
				*(*int32)(unsafe.Pointer(target)) = 1
			}
			return uiaSOK
		}),
	)
	uiaVtables[uiaText] = vtable(windowsTextProviderMethods()...)
	uiaVtables[uiaValue] = vtable(
		callback(func(this, value uintptr) uintptr {
			return windowsUiaPerformAction(this, "setValue", windowsUiaString(value))
		}),
		callback(func(this, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			*(*uintptr)(unsafe.Pointer(target)) = 0
			if e == nil {
				return result
			}
			*(*uintptr)(unsafe.Pointer(target)) = windowsUiaBSTR(e.node.Value)
			return uiaSOK
		}),
		callback(func(this, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			windowsUiaBool(target, true)
			if e == nil {
				return result
			}
			windowsUiaBool(target, e.node.Disabled || !accessibilityActionSupported(e.node, "setValue"))
			return uiaSOK
		}),
	)
}

func (host *nativeWindow) accessibilityRoot() *windowsAccessibilityElement {
	uiaInitOnce.Do(initWindowsAccessibility)
	if host.accessibility == nil {
		tree := &windowsAccessibility{host: host, nodes: make(map[int]*windowsAccessibilityElement)}
		tree.root = newWindowsAccessibilityElement(tree, true)
		host.accessibility = tree
		if snapshot, err := host.app.accessibilitySnapshot(); err == nil {
			tree.update(snapshot)
		}
	}
	return host.accessibility.root
}

func (host *nativeWindow) getAccessibilityObject(wParam, lParam uintptr) (uintptr, bool) {
	id := int32(uint32(lParam))
	if id < 0 && id != uiaRootObjectID && id != uiaObjectClient {
		return 0, false
	}
	root := host.accessibilityRoot()
	result, _, _ := uiaReturnRawElementProvider.Call(host.hwnd, wParam, lParam, root.pointer(uiaSimple))
	return result, true
}

func (host *nativeWindow) updateAccessibility(tree ui.AccessibilityTree) {
	if host.accessibility != nil {
		host.accessibility.update(tree)
	}
}

func (tree *windowsAccessibility) update(snapshot ui.AccessibilityTree) {
	previousFocus := tree.focus
	notify := tree.shaped
	shapeChanged := tree.shaped && accessibilityShapeChanged(tree.order, snapshot.Nodes)
	old := tree.nodes
	tree.nodes = make(map[int]*windowsAccessibilityElement, len(snapshot.Nodes))
	tree.order = make([]*windowsAccessibilityElement, 0, len(snapshot.Nodes))
	for _, node := range snapshot.Nodes {
		e := old[node.ID]
		if e == nil {
			e = newWindowsAccessibilityElement(tree, false)
		} else {
			delete(old, node.ID)
		}
		previous := e.node
		e.node = node
		if notify && previous.ID != 0 {
			e.notifyChanges(previous)
		}
		e.children = nil
		tree.nodes[node.ID] = e
		tree.order = append(tree.order, e)
	}
	tree.root.children = nil
	for _, e := range tree.order {
		e.parent = tree.root
		if e.node.ParentID != 0 && tree.nodes[e.node.ParentID] != nil {
			e.parent = tree.nodes[e.node.ParentID]
		}
		e.parent.children = append(e.parent.children, e)
	}
	for _, e := range old {
		e.disconnect()
	}
	if shapeChanged {
		uiaRaiseStructureChangedEvent.Call(tree.root.pointer(uiaSimple), uiaStructureChildrenInvalidated, 0, 0)
	}
	tree.shaped = true
	tree.focus = snapshot.FocusedID
	if previousFocus != tree.focus && tree.nodes[tree.focus] != nil {
		windowsUiaAutomationEvent(tree.nodes[tree.focus].pointer(uiaSimple), uiaFocusChangedEvent)
	}
}

func accessibilityShapeChanged(order []*windowsAccessibilityElement, nodes []ui.AccessibleNode) bool {
	if len(order) != len(nodes) {
		return true
	}
	for index, e := range order {
		if e.node.ID != nodes[index].ID || e.node.ParentID != nodes[index].ParentID {
			return true
		}
	}
	return false
}

func (host *nativeWindow) destroyAccessibility() {
	if host.accessibility == nil {
		return
	}
	tree := host.accessibility
	host.accessibility = nil
	uiaReturnRawElementProvider.Call(host.hwnd, 0, 0, 0)
	for _, e := range tree.order {
		e.disconnect()
	}
	tree.root.disconnect()
	tree.nodes = nil
	tree.order = nil
}

func windowsAccessibilityComCall(object uintptr, method int, args ...uintptr) uintptr {
	vtable := *(*uintptr)(unsafe.Pointer(object))
	fn := *(*uintptr)(unsafe.Add(unsafe.Pointer(vtable), method*int(unsafe.Sizeof(uintptr(0)))))
	var values [8]uintptr
	values[0] = object
	count := copy(values[1:], args)
	result, _, _ := syscall.SyscallN(fn, values[:count+1]...)
	return result
}

func windowsAccessibilityQuery(object uintptr, iid *windowsGUID) uintptr {
	var result uintptr
	hr := windowsAccessibilityComCall(object, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&result)))
	if int32(uint32(hr)) < 0 {
		return 0
	}
	return result
}
