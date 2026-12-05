//go:build darwin

package host

import (
	"fmt"
	"structs"
	"sync"
	"unsafe"

	"github.com/dop251/goja"
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type nsPoint struct {
	_ structs.HostLayout
	X float64
	Y float64
}

type nsSize struct {
	_      structs.HostLayout
	Width  float64
	Height float64
}

type nsRect struct {
	_      structs.HostLayout
	Origin nsPoint
	Size   nsSize
}

type nsRange struct {
	_        structs.HostLayout
	Location uint
	Length   uint
}

var cocoaSelectors sync.Map
var cocoaFramework sync.Once
var cocoaFrameworkErr error
var cocoaRunLoopCommonModes objc.ID

func selector(name string) objc.SEL {
	value, _ := cocoaSelectors.LoadOrStore(name, objc.RegisterName(name))
	return value.(objc.SEL)
}

func loadCocoaFramework() error {
	cocoaFramework.Do(func() {
		_, cocoaFrameworkErr = purego.Dlopen(
			"/System/Library/Frameworks/Cocoa.framework/Cocoa",
			purego.RTLD_GLOBAL|purego.RTLD_NOW,
		)
		if cocoaFrameworkErr != nil {
			return
		}
		coreFoundation, err := purego.Dlopen(
			"/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation",
			purego.RTLD_GLOBAL|purego.RTLD_NOW,
		)
		if err != nil {
			cocoaFrameworkErr = err
			return
		}
		symbol, err := purego.Dlsym(coreFoundation, "kCFRunLoopCommonModes")
		if err != nil {
			cocoaFrameworkErr = err
			return
		}
		cocoaRunLoopCommonModes = **(**objc.ID)(unsafe.Pointer(&symbol))
	})
	return cocoaFrameworkErr
}

func nsString(value string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(selector("stringWithUTF8String:"), value+"\x00")
}

func goString(value objc.ID) string {
	if value == 0 {
		return ""
	}
	return objc.Send[string](value, selector("UTF8String"))
}

func inputString(value objc.ID) string {
	if value == 0 {
		return ""
	}
	if objc.Send[bool](value, selector("isKindOfClass:"), objc.GetClass("NSAttributedString")) {
		value = value.Send(selector("string"))
	}
	return goString(value)
}

func nsErrorString(nsError objc.ID) string {
	if nsError == 0 {
		return "unknown Objective-C error"
	}
	return goString(nsError.Send(selector("localizedDescription")))
}

func newAutoreleasePool() objc.ID {
	return objc.ID(objc.GetClass("NSAutoreleasePool")).Send(selector("new"))
}

func metalFramework() (uintptr, error) {
	handle, err := purego.Dlopen(
		"/System/Library/Frameworks/Metal.framework/Metal",
		purego.RTLD_GLOBAL|purego.RTLD_NOW,
	)
	if err != nil {
		return 0, fmt.Errorf("load Metal framework: %w", err)
	}
	return handle, nil
}

func dispatchTextInput(app *application, text string) error {
	_, err := app.textInput(goja.Undefined(), app.js.ToValue(text))
	return err
}

func platformReduceMotion() bool {
	workspace := objc.ID(objc.GetClass("NSWorkspace")).Send(selector("sharedWorkspace"))
	query := selector("accessibilityDisplayShouldReduceMotion")
	if !objc.Send[bool](workspace, selector("respondsToSelector:"), query) {
		return false
	}
	return objc.Send[bool](workspace, query)
}
