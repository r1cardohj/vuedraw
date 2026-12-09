//go:build windows

package host

import (
	"encoding/json"
	"math"
	"strings"
	"sync/atomic"
	"unicode"
	"unicode/utf16"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	uiaTextUnitCharacter = iota
	uiaTextUnitFormat
	uiaTextUnitWord
	uiaTextUnitLine
	uiaTextUnitParagraph
	uiaTextUnitPage
	uiaTextUnitDocument

	uiaVTR8      = 5
	uiaVTUnknown = 13
)

var (
	uiaTextRangeIID                 = windowsGUIDFromString("5347ad7b-c355-46f8-aff5-909033582f63")
	uiaTextRangeVtable              []uintptr
	uiaTextRanges                   = map[*windowsTextRange]bool{}
	uiaNotSupportedValue            = uiaCoreDLL.NewProc("UiaGetReservedNotSupportedValue")
	uiaSafeArrayGetElement          = uiaOLEDLL.NewProc("SafeArrayGetElement")
	windowsUiaTextFromPointCallback uintptr
)

type windowsTextRange struct {
	vtable  *uintptr
	refs    int32
	element *windowsAccessibilityElement
	start   int
	end     int
}

func windowsUiaTextFromPointThunk()
func windowsUiaTextFromPointAddress() uintptr

func newWindowsTextRange(element *windowsAccessibilityElement, start, end int) *windowsTextRange {
	r := &windowsTextRange{vtable: &uiaTextRangeVtable[0], refs: 1, element: element, start: start, end: end}
	r.clamp()
	element.addRef()
	uiaTextRanges[r] = true
	return r
}

func windowsTextRangeOf(this uintptr) *windowsTextRange {
	return (*windowsTextRange)(unsafe.Pointer(this))
}

func (r *windowsTextRange) pointer() uintptr {
	return uintptr(unsafe.Pointer(r))
}

func (r *windowsTextRange) addRef() int32 {
	return atomic.AddInt32(&r.refs, 1)
}

func (r *windowsTextRange) release() int32 {
	refs := atomic.AddInt32(&r.refs, -1)
	if refs == 0 {
		delete(uiaTextRanges, r)
		r.element.release()
	}
	return refs
}

func (r *windowsTextRange) units() []uint16 {
	return utf16.Encode([]rune(r.element.node.Value))
}

func (r *windowsTextRange) clamp() {
	length := len(r.units())
	r.start = max(0, min(r.start, length))
	r.end = max(0, min(r.end, length))
	if r.end < r.start {
		r.end = r.start
	}
}

func (r *windowsTextRange) live() (*windowsTextRange, uintptr) {
	if r.element.dead {
		return nil, uiaENotAvailable
	}
	r.clamp()
	return r, uiaSOK
}

func windowsUiaOutRange(target uintptr, r *windowsTextRange) uintptr {
	if r == nil {
		*(*uintptr)(unsafe.Pointer(target)) = 0
		return uiaSOK
	}
	*(*uintptr)(unsafe.Pointer(target)) = r.pointer()
	return uiaSOK
}

func windowsUiaRangeArray(ranges ...*windowsTextRange) uintptr {
	array, _, _ := uiaSafeArrayCreateVector.Call(uiaVTUnknown, 0, uintptr(len(ranges)))
	for index, r := range ranges {
		position := int32(index)
		uiaSafeArrayPutElement.Call(array, uintptr(unsafe.Pointer(&position)), r.pointer())
		r.release()
	}
	return array
}

func windowsWordClass(char rune) int {
	switch {
	case unicode.IsLetter(char) || unicode.IsDigit(char) || char == '_':
		return 1
	case unicode.IsSpace(char):
		return 0
	}
	return 2
}

func windowsTextUnitBoundary(units []uint16, index, unit int) bool {
	if index <= 0 || index >= len(units) {
		return true
	}
	if unit != uiaTextUnitWord {
		return unit <= uiaTextUnitFormat
	}
	before := utf16.Decode(units[:index])
	after := utf16.Decode(units[index:])
	if len(before) == 0 || len(after) == 0 {
		return true
	}
	a, b := before[len(before)-1], after[0]
	return !unicode.IsSpace(b) && (unicode.IsSpace(a) || windowsWordClass(a) != windowsWordClass(b))
}

func windowsNextTextUnit(units []uint16, index, unit int) int {
	if index >= len(units) {
		return len(units)
	}
	if unit >= uiaTextUnitLine {
		return len(units)
	}
	for index++; index < len(units); index++ {
		if windowsTextUnitBoundary(units, index, unit) {
			break
		}
	}
	return min(index, len(units))
}

func windowsPreviousTextUnit(units []uint16, index, unit int) int {
	if index <= 0 {
		return 0
	}
	if unit >= uiaTextUnitLine {
		return 0
	}
	for index--; index > 0; index-- {
		if windowsTextUnitBoundary(units, index, unit) {
			break
		}
	}
	return max(index, 0)
}

func (r *windowsTextRange) moveEndpoint(end bool, unit, count int) int {
	units := r.units()
	at := r.start
	if end {
		at = r.end
	}
	moved := 0
	for count > 0 && at < len(units) {
		at = windowsNextTextUnit(units, at, unit)
		moved++
		count--
	}
	for count < 0 && at > 0 {
		at = windowsPreviousTextUnit(units, at, unit)
		moved--
		count++
	}
	if end {
		r.end = at
		r.start = min(r.start, at)
	} else {
		r.start = at
		r.end = max(r.end, at)
	}
	return moved
}

func windowsTextProviderMethods() []uintptr {
	callback := purego.NewCallback
	return []uintptr{
		callback(func(this, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			if e == nil {
				*(*uintptr)(unsafe.Pointer(target)) = 0
				return result
			}
			*(*uintptr)(unsafe.Pointer(target)) = windowsUiaRangeArray(newWindowsTextRange(e, e.node.SelectionStart, e.node.SelectionEnd))
			return uiaSOK
		}),
		callback(func(this, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			if e == nil {
				*(*uintptr)(unsafe.Pointer(target)) = 0
				return result
			}
			*(*uintptr)(unsafe.Pointer(target)) = windowsUiaRangeArray(newWindowsTextRange(e, 0, len(utf16.Encode([]rune(e.node.Value)))))
			return uiaSOK
		}),
		callback(func(this, child, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			if e == nil {
				*(*uintptr)(unsafe.Pointer(target)) = 0
				return result
			}
			return windowsUiaOutRange(target, newWindowsTextRange(e, 0, len(utf16.Encode([]rune(e.node.Value)))))
		}),
		windowsUiaTextFromPointAddress(),
		callback(func(this, target uintptr) uintptr {
			e, result := windowsUiaLive(this)
			if e == nil {
				*(*uintptr)(unsafe.Pointer(target)) = 0
				return result
			}
			return windowsUiaOutRange(target, newWindowsTextRange(e, 0, len(utf16.Encode([]rune(e.node.Value)))))
		}),
		callback(func(this, target uintptr) uintptr {
			*(*int32)(unsafe.Pointer(target)) = 1
			return uiaSOK
		}),
	}
}

func initWindowsTextRanges() {
	callback := purego.NewCallback
	other := func(pointer uintptr) *windowsTextRange {
		if pointer == 0 {
			return nil
		}
		r := windowsTextRangeOf(pointer)
		if !uiaTextRanges[r] {
			return nil
		}
		return r
	}
	endpoint := func(r *windowsTextRange, end uintptr) int {
		if end != 0 {
			return r.end
		}
		return r.start
	}
	uiaTextRangeVtable = []uintptr{
		callback(func(this, iid, target uintptr) uintptr {
			id := *(*windowsGUID)(unsafe.Pointer(iid))
			if id == uiaIUnknownIID || id == uiaTextRangeIID {
				r := windowsTextRangeOf(this)
				r.addRef()
				*(*uintptr)(unsafe.Pointer(target)) = this
				return uiaSOK
			}
			*(*uintptr)(unsafe.Pointer(target)) = 0
			return uiaENoInterface
		}),
		callback(func(this uintptr) uintptr { return uintptr(windowsTextRangeOf(this).addRef()) }),
		callback(func(this uintptr) uintptr { return uintptr(windowsTextRangeOf(this).release()) }),
		callback(func(this, target uintptr) uintptr {
			r := windowsTextRangeOf(this)
			return windowsUiaOutRange(target, newWindowsTextRange(r.element, r.start, r.end))
		}),
		callback(func(this, otherRange, target uintptr) uintptr {
			r, o := windowsTextRangeOf(this), other(otherRange)
			windowsUiaBool(target, o != nil && o.element == r.element && o.start == r.start && o.end == r.end)
			return uiaSOK
		}),
		callback(func(this, endpointID, otherRange, otherEndpoint, target uintptr) uintptr {
			r, o := windowsTextRangeOf(this), other(otherRange)
			if o == nil {
				return uiaEInvalidOperation
			}
			*(*int32)(unsafe.Pointer(target)) = int32(endpoint(r, endpointID) - endpoint(o, otherEndpoint))
			return uiaSOK
		}),
		callback(func(this, unit uintptr) uintptr {
			r, result := windowsTextRangeOf(this).live()
			if r == nil {
				return result
			}
			if unit == uiaTextUnitWord {
				units := r.units()
				start := r.start
				if start >= len(units) && len(units) > 0 {
					start = len(units) - 1
				}
				if !windowsTextUnitBoundary(units, start, uiaTextUnitWord) {
					start = windowsPreviousTextUnit(units, start, uiaTextUnitWord)
				}
				r.start = start
				r.end = windowsNextTextUnit(units, start, uiaTextUnitWord)
			} else if unit >= uiaTextUnitLine {
				r.start, r.end = 0, len(r.units())
			}
			return uiaSOK
		}),
		callback(func(this, attribute, value, backward, target uintptr) uintptr {
			*(*uintptr)(unsafe.Pointer(target)) = 0
			return uiaSOK
		}),
		callback(func(this, text, backward, ignoreCase, target uintptr) uintptr {
			r, result := windowsTextRangeOf(this).live()
			if r == nil {
				*(*uintptr)(unsafe.Pointer(target)) = 0
				return result
			}
			units := r.units()
			haystack := string(utf16.Decode(units[r.start:r.end]))
			needle := windowsUiaString(text)
			if ignoreCase != 0 {
				haystack, needle = strings.ToLower(haystack), strings.ToLower(needle)
			}
			index := strings.Index(haystack, needle)
			if backward != 0 {
				index = strings.LastIndex(haystack, needle)
			}
			if needle == "" || index < 0 {
				return windowsUiaOutRange(target, nil)
			}
			start := r.start + len(utf16.Encode([]rune(haystack[:index])))
			return windowsUiaOutRange(target, newWindowsTextRange(r.element, start, start+len(utf16.Encode([]rune(needle)))))
		}),
		callback(func(this, attribute, target uintptr) uintptr {
			value := (*windowsVariant)(unsafe.Pointer(target))
			*value = windowsVariant{}
			var reserved uintptr
			uiaNotSupportedValue.Call(uintptr(unsafe.Pointer(&reserved)))
			*value = windowsVariant{VT: uiaVTUnknown, Val: uint64(reserved)}
			return uiaSOK
		}),
		callback(func(this, target uintptr) uintptr {
			r, result := windowsTextRangeOf(this).live()
			*(*uintptr)(unsafe.Pointer(target)) = 0
			if r == nil {
				return result
			}
			bounds := r.element.tree.host.app.nativeUI.InputRangeBounds(r.element.node.ID, r.start, r.end)
			values := make([]float64, 0, len(bounds)*4)
			for _, bound := range bounds {
				rect := r.element.screenBounds(bound)
				values = append(values, rect.Left, rect.Top, rect.Width, rect.Height)
			}
			array, _, _ := uiaSafeArrayCreateVector.Call(uiaVTR8, 0, uintptr(len(values)))
			for index := range values {
				position := int32(index)
				uiaSafeArrayPutElement.Call(array, uintptr(unsafe.Pointer(&position)), uintptr(unsafe.Pointer(&values[index])))
			}
			*(*uintptr)(unsafe.Pointer(target)) = array
			return uiaSOK
		}),
		callback(func(this, target uintptr) uintptr {
			return windowsUiaOut(target, windowsTextRangeOf(this).element, uiaSimple)
		}),
		callback(func(this, maxLength, target uintptr) uintptr {
			r, result := windowsTextRangeOf(this).live()
			if r == nil {
				*(*uintptr)(unsafe.Pointer(target)) = 0
				return result
			}
			units := r.units()[r.start:r.end]
			if length := int32(maxLength); length >= 0 && int(length) < len(units) {
				units = units[:length]
			}
			*(*uintptr)(unsafe.Pointer(target)) = windowsUiaBSTR(string(utf16.Decode(units)))
			return uiaSOK
		}),
		callback(func(this, unit, count, target uintptr) uintptr {
			r, result := windowsTextRangeOf(this).live()
			if r == nil {
				return result
			}
			moved := 0
			if unit <= uiaTextUnitWord {
				if r.start != r.end {
					if int(int32(count)) > 0 {
						r.start = r.end
					} else {
						r.end = r.start
					}
				}
				moved = r.moveEndpoint(false, int(unit), int(int32(count)))
				r.end = r.start
			}
			*(*int32)(unsafe.Pointer(target)) = int32(moved)
			return uiaSOK
		}),
		callback(func(this, endpointID, unit, count, target uintptr) uintptr {
			r, result := windowsTextRangeOf(this).live()
			if r == nil {
				return result
			}
			moved := 0
			if unit <= uiaTextUnitWord {
				moved = r.moveEndpoint(endpointID != 0, int(unit), int(int32(count)))
			}
			*(*int32)(unsafe.Pointer(target)) = int32(moved)
			return uiaSOK
		}),
		callback(func(this, endpointID, otherRange, otherEndpoint uintptr) uintptr {
			r, o := windowsTextRangeOf(this), other(otherRange)
			if o == nil {
				return uiaEInvalidOperation
			}
			at := endpoint(o, otherEndpoint)
			if endpointID != 0 {
				r.end, r.start = at, min(r.start, at)
			} else {
				r.start, r.end = at, max(r.end, at)
			}
			return uiaSOK
		}),
		callback(func(this uintptr) uintptr {
			r, result := windowsTextRangeOf(this).live()
			if r == nil {
				return result
			}
			selection, _ := json.Marshal(map[string]int{"start": r.start, "end": r.end})
			return windowsUiaPerformAction(r.element.pointer(uiaSimple), "selectText", string(selection))
		}),
		callback(func(this uintptr) uintptr { return uiaEInvalidOperation }),
		callback(func(this uintptr) uintptr { return uiaEInvalidOperation }),
		callback(func(this, top uintptr) uintptr {
			r, result := windowsTextRangeOf(this).live()
			if r == nil {
				return result
			}
			return windowsUiaPerformAction(r.element.pointer(uiaSimple), "focus", "")
		}),
		callback(func(this, target uintptr) uintptr {
			array, _, _ := uiaSafeArrayCreateVector.Call(uiaVTUnknown, 0, 0)
			*(*uintptr)(unsafe.Pointer(target)) = array
			return uiaSOK
		}),
	}
}

func initWindowsTextProvider() {
	windowsUiaTextFromPointCallback = purego.NewCallback(func(this, x, y, target uintptr) uintptr {
		e, result := windowsUiaLive(this)
		if e == nil {
			*(*uintptr)(unsafe.Pointer(target)) = 0
			return result
		}
		offset, ok := e.tree.host.app.nativeUI.InputOffsetAtPoint(e.node.ID, math.Float64frombits(uint64(x)), math.Float64frombits(uint64(y)))
		if !ok {
			return windowsUiaOutRange(target, nil)
		}
		return windowsUiaOutRange(target, newWindowsTextRange(e, offset, offset))
	})
	initWindowsTextRanges()
}
