//go:build windows

package main

import (
	"fmt"
	"image"
	"log"
	"syscall"
	"unsafe"

	"github.com/dop251/goja"
	"github.com/ebitengine/purego"
)

const (
	wmDestroy      = 0x0002
	wmSize         = 0x0005
	wmPaint        = 0x000f
	wmClose        = 0x0010
	wmEraseBkgnd   = 0x0014
	wmKeyDown      = 0x0100
	wmChar         = 0x0102
	wmMouseMove    = 0x0200
	wmLButtonDown  = 0x0201
	wmLButtonUp    = 0x0202
	wsCaption      = 0x00c00000
	wsSysMenu      = 0x00080000
	wsThickFrame   = 0x00040000
	wsMinimizeBox  = 0x00020000
	wsMaximizeBox  = 0x00010000
	wsVisible      = 0x10000000
	csDoubleClicks = 0x0008
	csOwnDC        = 0x0020
	swShow         = 5
)

var (
	registerClassExW  func(*nativeWindowClass) uint16
	createWindowExW   func(uint32, *uint16, *uint16, uint32, int32, int32, int32, int32, uintptr, uintptr, uintptr, uintptr) uintptr
	defWindowProcW    func(uintptr, uintptr, uintptr, uintptr) uintptr
	showWindow        func(uintptr, int32) int32
	updateWindow      func(uintptr) int32
	getMessageW       func(*nativeMessage, uintptr, uint32, uint32) int32
	translateMessage  func(*nativeMessage) int32
	dispatchMessageW  func(*nativeMessage) uintptr
	destroyWindow     func(uintptr) int32
	postQuitMessage   func(int32)
	invalidateRect    func(uintptr, uintptr, int32) int32
	beginPaint        func(uintptr, *nativePaint) uintptr
	endPaint          func(uintptr, *nativePaint) int32
	loadCursorW       func(uintptr, uintptr) uintptr
	getDC             func(uintptr) uintptr
	choosePixelFormat func(uintptr, *pixelFormatDescriptor) int32
	setPixelFormat    func(uintptr, int32, *pixelFormatDescriptor) int32
	swapBuffers       func(uintptr) int32
	getModuleHandleW  func(*uint16) uintptr
)

type nativeRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type nativePaint struct {
	DC        uintptr
	Erase     int32
	Paint     nativeRect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

type nativeMessage struct {
	Window  uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Point   image.Point
	Private uint32
}

type nativeWindowClass struct {
	Size        uint32
	Style       uint32
	WndProc     uintptr
	ClassExtra  int32
	WindowExtra int32
	Instance    uintptr
	Icon        uintptr
	Cursor      uintptr
	Background  uintptr
	MenuName    *uint16
	ClassName   *uint16
	IconSmall   uintptr
}

type nativeWindow struct {
	app  *application
	hwnd uintptr
	gpu  *gpuContext
}

var _ platformWindow = (*nativeWindow)(nil)

func runNativeWindow(app *application) error {
	host := &nativeWindow{app: app}
	app.invalidate = host.invalidate
	return host.run()
}

func registerNativeFunctions() error {
	libraries := map[string]string{
		"user32":   "user32.dll",
		"gdi32":    "gdi32.dll",
		"kernel32": "kernel32.dll",
	}
	handles := make(map[string]uintptr, len(libraries))
	for name, path := range libraries {
		handle, err := syscall.LoadLibrary(path)
		if err != nil {
			return err
		}
		handles[name] = uintptr(handle)
	}
	bindings := []struct {
		library string
		target  any
		name    string
	}{
		{"user32", &registerClassExW, "RegisterClassExW"},
		{"user32", &createWindowExW, "CreateWindowExW"},
		{"user32", &defWindowProcW, "DefWindowProcW"},
		{"user32", &showWindow, "ShowWindow"},
		{"user32", &updateWindow, "UpdateWindow"},
		{"user32", &getMessageW, "GetMessageW"},
		{"user32", &translateMessage, "TranslateMessage"},
		{"user32", &dispatchMessageW, "DispatchMessageW"},
		{"user32", &destroyWindow, "DestroyWindow"},
		{"user32", &postQuitMessage, "PostQuitMessage"},
		{"user32", &invalidateRect, "InvalidateRect"},
		{"user32", &beginPaint, "BeginPaint"},
		{"user32", &endPaint, "EndPaint"},
		{"user32", &loadCursorW, "LoadCursorW"},
		{"user32", &getDC, "GetDC"},
		{"gdi32", &choosePixelFormat, "ChoosePixelFormat"},
		{"gdi32", &setPixelFormat, "SetPixelFormat"},
		{"gdi32", &swapBuffers, "SwapBuffers"},
		{"kernel32", &getModuleHandleW, "GetModuleHandleW"},
	}
	for _, binding := range bindings {
		purego.RegisterLibFunc(binding.target, handles[binding.library], binding.name)
	}
	return nil
}

func (host *nativeWindow) run() error {
	if err := registerNativeFunctions(); err != nil {
		return err
	}
	className, _ := syscall.UTF16PtrFromString("VueDrawWindow")
	title, _ := syscall.UTF16PtrFromString("VueDraw")
	instance := getModuleHandleW(nil)
	cursor := loadCursorW(0, 32512)
	class := nativeWindowClass{
		Style:     csDoubleClicks | csOwnDC,
		WndProc:   purego.NewCallback(host.windowProc),
		Instance:  instance,
		Cursor:    cursor,
		ClassName: className,
	}
	class.Size = uint32(unsafe.Sizeof(class))
	if registerClassExW(&class) == 0 {
		return fmt.Errorf("RegisterClassExW: %w", syscall.GetLastError())
	}

	hwnd := createWindowExW(
		0,
		className,
		title,
		wsCaption|wsSysMenu|wsThickFrame|wsMinimizeBox|wsMaximizeBox|wsVisible,
		-2147483648,
		0,
		800,
		600,
		0,
		0,
		instance,
		0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW: %w", syscall.GetLastError())
	}
	host.hwnd = hwnd
	showWindow(hwnd, swShow)
	updateWindow(hwnd)

	var message nativeMessage
	for {
		result := getMessageW(&message, 0, 0, 0)
		if result == -1 {
			return fmt.Errorf("GetMessageW: %w", syscall.GetLastError())
		}
		if result == 0 {
			return nil
		}
		translateMessage(&message)
		dispatchMessageW(&message)
	}
}

func virtualKeyName(key uintptr) string {
	switch key {
	case 0x08:
		return "Backspace"
	case 0x09:
		return "Tab"
	case 0x0d:
		return "Enter"
	case 0x1b:
		return "Escape"
	case 0x23:
		return "End"
	case 0x24:
		return "Home"
	case 0x25:
		return "ArrowLeft"
	case 0x26:
		return "ArrowUp"
	case 0x27:
		return "ArrowRight"
	case 0x28:
		return "ArrowDown"
	case 0x2e:
		return "Delete"
	default:
		return ""
	}
}

func (host *nativeWindow) pointer(eventType string, lParam uintptr) {
	x := int16(lParam & 0xffff)
	y := int16((lParam >> 16) & 0xffff)
	if _, err := host.app.dispatchPointer(goja.Undefined(), host.app.js.ToValue(eventType), host.app.js.ToValue(x), host.app.js.ToValue(y)); err != nil {
		log.Printf("dispatch JavaScript pointer event: %v", err)
		postQuitMessage(1)
	}
}

func (host *nativeWindow) windowProc(hwnd uintptr, message uintptr, wParam, lParam uintptr) uintptr {
	switch message {
	case wmSize:
		width := int(lParam & 0xffff)
		height := int((lParam >> 16) & 0xffff)
		if width > 0 && height > 0 {
			host.app.renderer.viewport = size{Width: float64(width), Height: float64(height)}
			if host.app.resize != nil {
				if _, err := host.app.resize(goja.Undefined()); err != nil {
					log.Printf("resize JavaScript application: %v", err)
					postQuitMessage(1)
				}
			}
		}
		return 0
	case wmMouseMove:
		host.pointer("pointermove", lParam)
		return 0
	case wmLButtonDown:
		host.pointer("pointerdown", lParam)
		return 0
	case wmLButtonUp:
		host.pointer("pointerup", lParam)
		host.pointer("click", lParam)
		return 0
	case wmKeyDown:
		if key := virtualKeyName(wParam); key != "" {
			if _, err := host.app.keyDown(goja.Undefined(), host.app.js.ToValue(key)); err != nil {
				log.Printf("dispatch JavaScript key event: %v", err)
				postQuitMessage(1)
			}
		}
		return 0
	case wmChar:
		if _, err := host.app.textInput(goja.Undefined(), host.app.js.ToValue(uint16(wParam))); err != nil {
			log.Printf("dispatch JavaScript text input: %v", err)
			postQuitMessage(1)
		}
		return 0
	case wmPaint:
		var paint nativePaint
		dc := beginPaint(hwnd, &paint)
		host.present(dc)
		endPaint(hwnd, &paint)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmClose:
		destroyWindow(hwnd)
		return 0
	case wmDestroy:
		if host.gpu != nil {
			host.gpu.close()
		}
		postQuitMessage(0)
		return 0
	default:
		return defWindowProcW(hwnd, message, wParam, lParam)
	}
}

func (host *nativeWindow) present(_ uintptr) {
	dc := getDC(host.hwnd)
	if host.gpu == nil {
		gpu, err := newGPUContext(dc, host.app.renderer)
		if err != nil {
			log.Printf("initialize GPU backend: %v", err)
			postQuitMessage(1)
			return
		}
		host.gpu = gpu
	}
	if err := host.gpu.render(host.app.renderer.frame); err != nil {
		log.Printf("render GPU frame: %v", err)
		postQuitMessage(1)
	}
}

func (host *nativeWindow) invalidate() {
	if host.hwnd != 0 {
		invalidateRect(host.hwnd, 0, 0)
	}
}
