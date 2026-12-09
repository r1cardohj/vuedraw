//go:build windows

package host

import (
	"fmt"
	"image"
	"log"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/dop251/goja"
	"github.com/ebitengine/purego"
)

const (
	wmDestroy                  = 0x0002
	wmGetObject                = 0x003d
	wmSize                     = 0x0005
	wmGetMinMaxInfo            = 0x0024
	wmPaint                    = 0x000f
	wmClose                    = 0x0010
	wmEraseBkgnd               = 0x0014
	wmKeyDown                  = 0x0100
	wmChar                     = 0x0102
	vkShift                    = 0x10
	vkControl                  = 0x11
	vkLWin                     = 0x5b
	vkRWin                     = 0x5c
	cfUnicodeText              = 0x000d
	gmemMoveable               = 0x0002
	wmIMEComposition           = 0x010f
	wmIMEStartComposition      = 0x010d
	wmIMEEndComposition        = 0x010e
	wmIMESetContext            = 0x0281
	wmIMEChar                  = 0x0286
	wmAppReload                = 0x8000
	wmAppNativeResult          = 0x8001
	wmAppFrame                 = 0x8002
	wmAppTimer                 = 0x8003
	wmAppPresent               = 0x8004
	wmAppLifecycle             = 0x8006 // keep clear of wmAppTray (0x8005)
	gcsResultStr               = 0x0800
	gcsCompStr                 = 0x0008
	iscShowUICompositionWindow = 0x80000000
	spiGetWheelScrollLines     = 0x0068
	windowsFrameInterval       = 16 * time.Millisecond
	cfsPoint                   = 0x0002
	cfsExclude                 = 0x0080
	wmMouseMove                = 0x0200
	wmLButtonDown              = 0x0201
	wmLButtonUp                = 0x0202
	wmLButtonDblClk            = 0x0203
	wmRButtonUp                = 0x0205
	wmMouseWheel               = 0x020a
	wmDisplayChange            = 0x007e
	wmExitSizeMove             = 0x0232
	wmActivate                 = 0x0006
	wmMouseActivate            = 0x0021
	wmCaptureChanged           = 0x0215
	monitorDefaultToNearest    = 2
	enumCurrentSettings        = 0xffffffff
	pmRemove                   = 0x0001
	wsCaption                  = 0x00c00000
	wsSysMenu                  = 0x00080000
	wsThickFrame               = 0x00040000
	wsMinimizeBox              = 0x00020000
	wsMaximizeBox              = 0x00010000
	wsVisible                  = 0x10000000
	csDoubleClicks             = 0x0008
	csOwnDC                    = 0x0020
	swShow                     = 5
	swRestore                  = 9
	waInactive                 = 0
	maActivate                 = 1
	cwUseDefault               = -2147483648
)

var (
	registerClassExW         func(*nativeWindowClass) uint16
	createWindowExW          func(uint32, *uint16, *uint16, uint32, int32, int32, int32, int32, uintptr, uintptr, uintptr, uintptr) uintptr
	defWindowProcW           func(uintptr, uintptr, uintptr, uintptr) uintptr
	showWindow               func(uintptr, int32) int32
	setForegroundWindow      func(uintptr) int32
	isIconic                 func(uintptr) int32
	updateWindow             func(uintptr) int32
	getMessageW              func(*nativeMessage, uintptr, uint32, uint32) int32
	peekMessageW             func(*nativeMessage, uintptr, uint32, uint32, uint32) int32
	translateMessage         func(*nativeMessage) int32
	dispatchMessageW         func(*nativeMessage) uintptr
	destroyWindow            func(uintptr) int32
	postQuitMessage          func(int32)
	postMessageW             func(uintptr, uintptr, uintptr, uintptr) int32
	setCapture               func(uintptr) uintptr
	releaseCapture           func() int32
	getCapture               func() uintptr
	setFocus                 func(uintptr) uintptr
	getWindowRect            func(uintptr, *nativeRect) int32
	clientToScreen           func(uintptr, *nativePoint) int32
	screenToClient           func(uintptr, *nativePoint) int32
	invalidateRect           func(uintptr, uintptr, int32) int32
	beginPaint               func(uintptr, *nativePaint) uintptr
	endPaint                 func(uintptr, *nativePaint) int32
	loadCursorW              func(uintptr, uintptr) uintptr
	loadWindowImageW         func(uintptr, uintptr, uint32, int32, int32, uint32) uintptr
	loadWindowIconW          func(uintptr, uintptr) uintptr
	getKeyState              func(int32) int16
	systemParametersInfoW    func(uint32, uint32, uintptr, uint32) int32
	monitorFromWindow        func(uintptr, uint32) uintptr
	getMonitorInfoW          func(uintptr, *nativeMonitorInfo) int32
	enumDisplaySettingsW     func(*uint16, uint32, *nativeDevMode) int32
	openClipboard            func(uintptr) int32
	closeClipboard           func() int32
	emptyClipboard           func() int32
	setClipboardData         func(uint32, uintptr) uintptr
	getClipboardData         func(uint32) uintptr
	getDC                    func(uintptr) uintptr
	choosePixelFormat        func(uintptr, *pixelFormatDescriptor) int32
	setPixelFormat           func(uintptr, int32, *pixelFormatDescriptor) int32
	swapBuffers              func(uintptr) int32
	getModuleHandleW         func(*uint16) uintptr
	globalAlloc              func(uint32, uintptr) uintptr
	globalFree               func(uintptr) uintptr
	globalLock               func(uintptr) uintptr
	globalUnlock             func(uintptr) int32
	globalSize               func(uintptr) uintptr
	immGetContext            func(uintptr) uintptr
	immReleaseContext        func(uintptr, uintptr) int32
	immGetCompositionStringW func(uintptr, uint32, uintptr, uint32) int32
	immSetCompositionWindow  func(uintptr, *compositionForm) int32
	immSetCandidateWindow    func(uintptr, *candidateForm) int32
)

type nativeRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type nativePoint struct {
	X int32
	Y int32
}

type nativeMonitorInfo struct {
	Size    uint32
	Monitor nativeRect
	Work    nativeRect
	Flags   uint32
	Device  [32]uint16
}

type nativeDevMode struct {
	DeviceName         [32]uint16
	SpecVersion        uint16
	DriverVersion      uint16
	Size               uint16
	DriverExtra        uint16
	Fields             uint32
	Position           nativePoint
	DisplayOrientation uint32
	DisplayFixedOutput uint32
	Color              int16
	Duplex             int16
	YResolution        int16
	TTOption           int16
	Collate            int16
	FormName           [32]uint16
	LogPixels          uint16
	BitsPerPel         uint32
	PelsWidth          uint32
	PelsHeight         uint32
	DisplayFlags       uint32
	DisplayFrequency   uint32
	ICMMethod          uint32
	ICMIntent          uint32
	MediaType          uint32
	DitherType         uint32
	Reserved1          uint32
	Reserved2          uint32
	PanningWidth       uint32
	PanningHeight      uint32
}

type nativeMinMaxInfo struct {
	Reserved     nativePoint
	MaxSize      nativePoint
	MaxPosition  nativePoint
	MinTrackSize nativePoint
	MaxTrackSize nativePoint
}

type compositionForm struct {
	Style uint32
	Point nativePoint
	Area  nativeRect
}

type candidateForm struct {
	Index uint32
	Style uint32
	Point nativePoint
	Area  nativeRect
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
	app            *application
	hwnd           uintptr
	primary        bool
	gpu            *gpuContext
	composition    string
	high           uint16
	reloadPending  chan string
	started        time.Time
	lastFrameStart time.Time
	lastPresent    time.Time
	frameInterval  time.Duration
	frameTimers    map[int]*time.Timer
	jsTimers       map[int]*time.Timer
	presentTimer   *time.Timer
	frameDirty     bool
	frameScheduled bool
	menuState      *windowsMenuState
	accessibility  *windowsAccessibility
}

var (
	windowsHosts     sync.Map // hwnd -> *nativeWindow
	windowsClassOnce sync.Once
	windowsClassErr  error
	windowsCreating  *nativeWindow
	windowsClassName *uint16

	// Process-owned hidden HWND (mygo appHwnd): lifecycle create/show/close
	// drains here, never inside a visible window's WndProc.
	windowsAppOnce    sync.Once
	windowsAppErr     error
	windowsAppHwnd    uintptr
	windowsAppClass   *uint16
	windowsAppProcess *windowProcess
	windowsLifeSignal atomic.Bool
)

var _ platformWindow = (*nativeWindow)(nil)

func (host *nativeWindow) installWindowOps() {
	host.app.showNativeWindow = host.showAndFocus
	host.app.quitNativeApp = host.requestQuit
}

func sharedWindowsProc(hwnd uintptr, message uintptr, wParam uintptr, lParam uintptr) uintptr {
	if value, ok := windowsHosts.Load(hwnd); ok {
		return value.(*nativeWindow).windowProc(hwnd, message, wParam, lParam)
	}
	if windowsCreating != nil {
		return windowsCreating.windowProc(hwnd, message, wParam, lParam)
	}
	if defWindowProcW != nil {
		return defWindowProcW(hwnd, message, wParam, lParam)
	}
	return 0
}

func windowsWindowIcons(instance uintptr) (uintptr, uintptr) {
	large := loadWindowImageW(instance, 1, imageIcon, getSystemMetrics(11), getSystemMetrics(12), lrShared)
	small := loadWindowImageW(instance, 1, imageIcon, getSystemMetrics(49), getSystemMetrics(50), lrShared)
	if large == 0 && small == 0 {
		fallback := loadWindowIconW(0, idiApplication)
		return fallback, fallback
	}
	if large == 0 {
		large = small
	}
	if small == 0 {
		small = large
	}
	return large, small
}

func ensureWindowsWindowClass() error {
	windowsClassOnce.Do(func() {
		className, err := syscall.UTF16PtrFromString("VueDrawWindow")
		if err != nil {
			windowsClassErr = err
			return
		}
		windowsClassName = className
		instance := getModuleHandleW(nil)
		cursor := loadCursorW(0, 32512)
		icon, iconSmall := windowsWindowIcons(instance)
		class := nativeWindowClass{
			Style:     csDoubleClicks | csOwnDC,
			WndProc:   purego.NewCallback(sharedWindowsProc),
			Instance:  instance,
			Icon:      icon,
			IconSmall: iconSmall,
			Cursor:    cursor,
			ClassName: className,
		}
		class.Size = uint32(unsafe.Sizeof(class))
		if registerClassExW(&class) == 0 {
			windowsClassErr = fmt.Errorf("RegisterClassExW: %w", syscall.GetLastError())
		}
	})
	return windowsClassErr
}

// ensureWindowsAppHwnd creates the process-owned hidden window mygo uses as
// appHwnd: PostMessage(wmAppLifecycle) wakes it, and CreateWindowEx for
// secondaries runs from that WndProc — never from the primary's input/notify
// handler, which nested create was corrupting.
func ensureWindowsAppHwnd(proc *windowProcess) error {
	windowsAppOnce.Do(func() {
		if err := registerNativeFunctions(); err != nil {
			windowsAppErr = err
			return
		}
		className, err := syscall.UTF16PtrFromString("VueDrawApp")
		if err != nil {
			windowsAppErr = err
			return
		}
		windowsAppClass = className
		instance := getModuleHandleW(nil)
		class := nativeWindowClass{
			WndProc:   purego.NewCallback(windowsAppWndProc),
			Instance:  instance,
			ClassName: className,
		}
		class.Size = uint32(unsafe.Sizeof(class))
		if registerClassExW(&class) == 0 {
			windowsAppErr = fmt.Errorf("RegisterClassExW(VueDrawApp): %w", syscall.GetLastError())
			return
		}
		// Hidden 0×0 process window (mygo appHwnd); never shown.
		hwnd := createWindowExW(0, className, className, 0, 0, 0, 0, 0, 0, 0, instance, 0)
		if hwnd == 0 {
			windowsAppErr = fmt.Errorf("CreateWindowExW(VueDrawApp): %w", syscall.GetLastError())
			return
		}
		windowsAppHwnd = hwnd
	})
	if windowsAppErr != nil {
		return windowsAppErr
	}
	windowsAppProcess = proc
	return nil
}

func windowsAppWndProc(hwnd uintptr, message uintptr, wParam uintptr, lParam uintptr) uintptr {
	switch message {
	case wmAppLifecycle:
		// mygo wmAppDispatch: clear coalesce flag, then drain postMain.
		windowsLifeSignal.Store(false)
		if windowsAppProcess != nil {
			windowsAppProcess.drainLifecycle()
		}
		return 0
	case wmDestroy:
		if hwnd == windowsAppHwnd {
			windowsAppHwnd = 0
		}
		return 0
	default:
		if defWindowProcW != nil {
			return defWindowProcW(hwnd, message, wParam, lParam)
		}
		return 0
	}
}

func signalWindowsLifecycle() {
	if windowsAppHwnd == 0 || postMessageW == nil {
		return
	}
	// mygo Backend.Signal: coalesce while a dispatch is already pending.
	if !windowsLifeSignal.CompareAndSwap(false, true) {
		return
	}
	postMessageW(windowsAppHwnd, wmAppLifecycle, 0, 0)
}

func (host *nativeWindow) showAndFocus() error {
	if host.hwnd == 0 {
		return fmt.Errorf("window handle unavailable")
	}
	// Drop any capture held by another VueDraw window before activating this
	// one — a lingering SetCapture after open/close steals clicks with no
	// button press feedback on the window the user is looking at.
	if releaseCapture != nil {
		releaseCapture()
	}
	if isIconic != nil && isIconic(host.hwnd) != 0 {
		showWindow(host.hwnd, swRestore)
	} else {
		showWindow(host.hwnd, swShow)
	}
	// mygo Show: ShowWindow + SetForegroundWindow. Also SetFocus so the next
	// click on this HWND is not spent only on activation.
	if setForegroundWindow != nil {
		setForegroundWindow(host.hwnd)
	}
	if setFocus != nil {
		setFocus(host.hwnd)
	}
	host.invalidate()
	return nil
}

// refreshForInput restores click hit-testing after another window's GL/lifecycle
// work: release capture, clear native button press, and present immediately so
// the painted frame matches HitTest boxes again.
func (host *nativeWindow) refreshForInput() {
	if host == nil || host.hwnd == 0 {
		return
	}
	if releaseCapture != nil {
		releaseCapture()
	}
	if host.app != nil && host.app.nativeEnabled && host.app.nativeUI != nil {
		host.app.nativeUI.Pointer(nil, "pointerup", -1, -1)
	}
	host.invalidate()
	host.presentNow()
}

// SetMenu changes the client origin of an existing HWND DC.
func (host *nativeWindow) resetGPUContext() {
	if host == nil || host.gpu == nil {
		return
	}
	host.gpu.close()
	if releaseDC != nil {
		releaseDC(host.hwnd, host.gpu.dc)
	}
	host.gpu = nil
	host.app.renderer.evictImage = nil
	host.app.renderer.refreshImage = nil
	host.invalidate()
}

func (host *nativeWindow) secondaryCreateOrigin() (x, y int32, ok bool) {
	if host == nil || host.primary || host.app == nil || host.app.process == nil || getWindowRect == nil {
		return 0, 0, false
	}
	primary, castOK := host.app.process.primaryApp.nativeSurface.(*nativeWindow)
	if !castOK || primary == nil || primary.hwnd == 0 {
		return 0, 0, false
	}
	var rect nativeRect
	if getWindowRect(primary.hwnd, &rect) == 0 {
		return 0, 0, false
	}
	return rect.Left + 48, rect.Top + 48, true
}

func (host *nativeWindow) requestQuit() error {
	if host.app != nil && host.app.process != nil {
		return host.app.process.quitAllWindows()
	}
	if host.hwnd == 0 {
		return fmt.Errorf("window handle unavailable")
	}
	// WM_CLOSE → DestroyWindow → WM_DESTROY (tray teardown) → PostQuitMessage.
	if postMessageW(host.hwnd, wmClose, 0, 0) == 0 {
		return fmt.Errorf("PostMessageW(WM_CLOSE): %w", syscall.GetLastError())
	}
	return nil
}

func (host *nativeWindow) destroySurface() error {
	if host.hwnd == 0 {
		return nil
	}
	if releaseCapture != nil && getCapture != nil && getCapture() == host.hwnd {
		releaseCapture()
	}
	if destroyWindow(host.hwnd) == 0 {
		return fmt.Errorf("DestroyWindow: %w", syscall.GetLastError())
	}
	return nil
}

func initialWindowSize(config Config) (int32, int32) {
	width := config.Width
	if width <= 0 {
		width = 800
	}
	height := config.Height
	if height <= 0 {
		height = 600
	}
	return int32(max(width, config.MinWidth)), int32(max(height, config.MinHeight))
}

func nativeWindowStyle(config Config, visible bool) uint32 {
	style := uint32(wsCaption | wsSysMenu | wsMinimizeBox)
	if visible {
		style |= wsVisible
	}
	if config.Resizable == nil || *config.Resizable {
		style |= wsThickFrame | wsMaximizeBox
	}
	return style
}

func applyMinimumWindowSize(info *nativeMinMaxInfo, config Config) {
	if config.MinWidth > 0 {
		info.MinTrackSize.X = int32(config.MinWidth)
	}
	if config.MinHeight > 0 {
		info.MinTrackSize.Y = int32(config.MinHeight)
	}
}

func runNativeWindow(app *application) error {
	// Bind Win32 entry points before any AfterFunc can PostMessage; Markdown
	// and Canvas schedule frames during JS init, before the HWND exists.
	if err := registerNativeFunctions(); err != nil {
		return err
	}
	proc := newWindowProcess(app, app.bundleName, app.bundleSource)
	proc.createNative = createWindowsNativeWindow
	proc.closeNative = closeWindowsNativeWindow
	proc.showNative = showWindowsNativeWindow
	proc.quitNative = func() error {
		proc.shutdownLifecycle()
		return proc.quitAllWindows()
	}

	host := &nativeWindow{app: app, primary: true, started: time.Now(), frameInterval: windowsFrameInterval}
	bindWindowsApplication(app, host)
	if err := ensureWindowsAppHwnd(proc); err != nil {
		return err
	}
	// mygo appHwnd: lifecycle create/show/close drain on the hidden process
	// window, independent of primary/secondary HWNDs.
	proc.signalLifecycle = signalWindowsLifecycle
	if app.config.WatchPath != "" {
		go watchBundle(app.config.WatchPath, host)
	}
	return host.runLoop()
}

func bindWindowsApplication(app *application, host *nativeWindow) {
	app.nativeSurface = host
	app.writeClipboard = func(text string) error { return writeWindowsClipboard(host.hwnd, text) }
	app.invalidate = host.invalidate
	app.scheduleFrame = host.scheduleFrame
	app.cancelFrame = host.cancelFrame
	app.scheduleTimer = host.scheduleTimer
	app.cancelTimer = host.cancelTimer
	app.frameTimestamp = host.frameTimestamp
	app.native.notify = func() {
		if host.hwnd != 0 {
			postMessageW(host.hwnd, wmAppNativeResult, 0, 0)
		}
	}
	app.showNativeWindow = host.showAndFocus
	app.quitNativeApp = host.requestQuit
}

func createWindowsNativeWindow(app *application, primary bool) error {
	host := &nativeWindow{
		app:           app,
		primary:       primary,
		started:       time.Now(),
		frameInterval: windowsFrameInterval,
		frameTimers:   make(map[int]*time.Timer),
		jsTimers:      make(map[int]*time.Timer),
	}
	bindWindowsApplication(app, host)
	// Secondary windows stay hidden until settleShow (mygo NewWindow + postMain).
	return host.createSurface(!primary)
}

func closeWindowsNativeWindow(app *application) error {
	host, ok := app.nativeSurface.(*nativeWindow)
	if !ok || host == nil {
		return fmt.Errorf("window surface unavailable")
	}
	return host.destroySurface()
}

func showWindowsNativeWindow(app *application) error {
	host, ok := app.nativeSurface.(*nativeWindow)
	if !ok || host == nil {
		return fmt.Errorf("window surface unavailable")
	}
	return host.showAndFocus()
}

func (proc *windowProcess) quitAllWindows() error {
	var hosts []*nativeWindow
	proc.forEachSession(func(session *windowSession) {
		if host, ok := session.app.nativeSurface.(*nativeWindow); ok && host != nil && host.hwnd != 0 {
			hosts = append(hosts, host)
		}
	})
	for _, host := range hosts {
		if host.app != nil && host.app.nativeTray != nil {
			_ = host.app.nativeTray.destroy()
		}
		_ = host.destroySurface()
	}
	if windowsAppHwnd != 0 && destroyWindow != nil {
		_ = destroyWindow(windowsAppHwnd)
		windowsAppHwnd = 0
	}
	windowsAppProcess = nil
	postQuitMessage(0)
	return nil
}

func registerNativeFunctions() error {
	libraries := map[string]string{
		"user32":   "user32.dll",
		"gdi32":    "gdi32.dll",
		"kernel32": "kernel32.dll",
		"imm32":    "imm32.dll",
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
		{"user32", &setForegroundWindow, "SetForegroundWindow"},
		{"user32", &isIconic, "IsIconic"},
		{"user32", &updateWindow, "UpdateWindow"},
		{"user32", &getMessageW, "GetMessageW"},
		{"user32", &peekMessageW, "PeekMessageW"},
		{"user32", &translateMessage, "TranslateMessage"},
		{"user32", &dispatchMessageW, "DispatchMessageW"},
		{"user32", &destroyWindow, "DestroyWindow"},
		{"user32", &postQuitMessage, "PostQuitMessage"},
		{"user32", &postMessageW, "PostMessageW"},
		{"user32", &setCapture, "SetCapture"},
		{"user32", &releaseCapture, "ReleaseCapture"},
		{"user32", &getCapture, "GetCapture"},
		{"user32", &setFocus, "SetFocus"},
		{"user32", &getWindowRect, "GetWindowRect"},
		{"user32", &clientToScreen, "ClientToScreen"},
		{"user32", &screenToClient, "ScreenToClient"},
		{"user32", &invalidateRect, "InvalidateRect"},
		{"user32", &beginPaint, "BeginPaint"},
		{"user32", &endPaint, "EndPaint"},
		{"user32", &loadCursorW, "LoadCursorW"},
		{"user32", &loadWindowImageW, "LoadImageW"},
		{"user32", &loadWindowIconW, "LoadIconW"},
		{"user32", &getSystemMetrics, "GetSystemMetrics"},
		{"user32", &getKeyState, "GetKeyState"},
		{"user32", &systemParametersInfoW, "SystemParametersInfoW"},
		{"user32", &monitorFromWindow, "MonitorFromWindow"},
		{"user32", &getMonitorInfoW, "GetMonitorInfoW"},
		{"user32", &enumDisplaySettingsW, "EnumDisplaySettingsW"},
		{"user32", &openClipboard, "OpenClipboard"},
		{"user32", &closeClipboard, "CloseClipboard"},
		{"user32", &emptyClipboard, "EmptyClipboard"},
		{"user32", &setClipboardData, "SetClipboardData"},
		{"user32", &getClipboardData, "GetClipboardData"},
		{"user32", &getDC, "GetDC"},
		{"gdi32", &choosePixelFormat, "ChoosePixelFormat"},
		{"gdi32", &setPixelFormat, "SetPixelFormat"},
		{"gdi32", &swapBuffers, "SwapBuffers"},
		{"kernel32", &getModuleHandleW, "GetModuleHandleW"},
		{"kernel32", &globalAlloc, "GlobalAlloc"},
		{"kernel32", &globalFree, "GlobalFree"},
		{"kernel32", &globalLock, "GlobalLock"},
		{"kernel32", &globalUnlock, "GlobalUnlock"},
		{"kernel32", &globalSize, "GlobalSize"},
		{"imm32", &immGetContext, "ImmGetContext"},
		{"imm32", &immReleaseContext, "ImmReleaseContext"},
		{"imm32", &immGetCompositionStringW, "ImmGetCompositionStringW"},
		{"imm32", &immSetCompositionWindow, "ImmSetCompositionWindow"},
		{"imm32", &immSetCandidateWindow, "ImmSetCandidateWindow"},
	}
	for _, binding := range bindings {
		purego.RegisterLibFunc(binding.target, handles[binding.library], binding.name)
	}
	return nil
}

func (host *nativeWindow) createSurface(deferShow bool) error {
	if err := ensureWindowsWindowClass(); err != nil {
		return err
	}
	windowTitle := host.app.config.Title
	if windowTitle == "" {
		windowTitle = "VueDraw"
	}
	title, _ := syscall.UTF16PtrFromString(windowTitle)
	width, height := initialWindowSize(host.app.config)
	instance := getModuleHandleW(nil)

	x, y := int32(cwUseDefault), int32(0)
	if originX, originY, ok := host.secondaryCreateOrigin(); ok {
		// Place secondary beside the primary so it does not sit on top of the
		// toolbar and silently eat clicks (no press darkening on the primary).
		x, y = originX, originY
	}
	windowsCreating = host
	hwnd := createWindowExW(
		0,
		windowsClassName,
		title,
		nativeWindowStyle(host.app.config, !deferShow),
		x,
		y,
		width,
		height,
		0,
		0,
		instance,
		0,
	)
	windowsCreating = nil
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW: %w", syscall.GetLastError())
	}
	host.hwnd = hwnd
	windowsHosts.Store(hwnd, host)
	host.app.dialogOwner = hwnd
	if host.primary {
		host.installMenuSupport()
		host.installTraySupport()
	}
	host.installWindowOps()
	host.frameInterval = host.displayFrameInterval()
	// Drain frames/timers queued during JS init now that PostMessage has a target.
	host.app.flushPendingTimers()
	host.app.flushPendingFrames()
	host.app.native.notify()
	if !deferShow {
		showWindow(hwnd, swShow)
		updateWindow(hwnd)
	}
	return nil
}

func (host *nativeWindow) runLoop() error {
	if err := host.createSurface(false); err != nil {
		return err
	}
	var message nativeMessage
	for {
		if host.app.reloadChannel != nil {
			select {
			case source := <-host.app.reloadChannel:
				if err := host.app.reloadFromSource(source); err != nil {
					log.Printf("reload: %v", err)
				}
			default:
			}
		}
		// Drain UI-thread promise/notify work between messages. Lifecycle
		// create/show runs on the hidden appHwnd (mygo), not here.
		if err := host.app.processNativeResults(); err != nil {
			log.Printf("process native result: %v", err)
		}
		result := getMessageW(&message, 0, 0, 0)
		if result == -1 {
			return fmt.Errorf("GetMessageW: %w", syscall.GetLastError())
		}
		if result == 0 {
			return nil
		}
		// Accelerators belong to the primary menu; only translate when the
		// message targets the primary window so secondary input is not stolen.
		if message.Window == host.hwnd && host.translateMenuAccelerator(&message) {
			continue
		}
		translateMessage(&message)
		dispatchMessageW(&message)
	}
}

func (host *nativeWindow) run() error {
	return host.runLoop()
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

func windowsKeyPressed(key int32) bool {
	return uint16(getKeyState(key))&0x8000 != 0
}

func writeWindowsClipboard(hwnd uintptr, text string) error {
	if openClipboard(hwnd) == 0 {
		return fmt.Errorf("OpenClipboard: %w", syscall.GetLastError())
	}
	defer closeClipboard()
	if emptyClipboard() == 0 {
		return fmt.Errorf("EmptyClipboard: %w", syscall.GetLastError())
	}
	units := utf16.Encode([]rune(text))
	handle := globalAlloc(gmemMoveable, uintptr(len(units)+1)*2)
	if handle == 0 {
		return fmt.Errorf("GlobalAlloc: %w", syscall.GetLastError())
	}
	pointer := globalLock(handle)
	if pointer == 0 {
		globalFree(handle)
		return fmt.Errorf("GlobalLock: %w", syscall.GetLastError())
	}
	buffer := unsafe.Slice((*uint16)(unsafe.Pointer(pointer)), len(units)+1)
	copy(buffer, units)
	buffer[len(units)] = 0
	globalUnlock(handle)
	if setClipboardData(cfUnicodeText, handle) == 0 {
		globalFree(handle)
		return fmt.Errorf("SetClipboardData: %w", syscall.GetLastError())
	}
	return nil
}

func readWindowsClipboard(hwnd uintptr) (string, error) {
	if openClipboard(hwnd) == 0 {
		return "", fmt.Errorf("OpenClipboard: %w", syscall.GetLastError())
	}
	defer closeClipboard()
	handle := getClipboardData(cfUnicodeText)
	if handle == 0 {
		return "", nil
	}
	pointer := globalLock(handle)
	if pointer == 0 {
		return "", fmt.Errorf("GlobalLock: %w", syscall.GetLastError())
	}
	defer globalUnlock(handle)
	count := int(globalSize(handle) / 2)
	if count == 0 {
		return "", nil
	}
	units := unsafe.Slice((*uint16)(unsafe.Pointer(pointer)), count)
	length := 0
	for length < count && units[length] != 0 {
		length++
	}
	return string(utf16.Decode(units[:length])), nil
}

func (host *nativeWindow) clipboardShortcut(key uintptr) bool {
	switch key {
	case 0x43, 0x58:
		text := host.app.nativeUI.SelectedText()
		if text != "" {
			if err := writeWindowsClipboard(host.hwnd, text); err != nil {
				log.Printf("write clipboard: %v", err)
				return true
			}
			// Cut only edits focused inputs; read-only text selection is copy-only.
			if key == 0x58 && !host.app.nativeUI.HasTextSelection() {
				if _, err := host.app.keyDown(goja.Undefined(), host.app.js.ToValue("Backspace"), host.app.js.ToValue(false), host.app.js.ToValue(false), host.app.js.ToValue(false)); err != nil {
					log.Printf("dispatch JavaScript cut event: %v", err)
					postQuitMessage(1)
				}
			}
		}
	case 0x56:
		text, err := readWindowsClipboard(host.hwnd)
		if err != nil {
			log.Printf("read clipboard: %v", err)
			return true
		}
		host.dispatchText(text)
	default:
		return false
	}
	return true
}

func (host *nativeWindow) pointer(eventType string, lParam uintptr) {
	host.pointerClickCount(eventType, lParam, 1)
}

func (host *nativeWindow) pointerClickCount(eventType string, lParam uintptr, clickCount int) {
	x := int16(lParam & 0xffff)
	y := int16((lParam >> 16) & 0xffff)
	target := 0
	textOffset := -1
	if host.app.nativeEnabled {
		box := host.app.nativeUI.HitTest(float64(x), float64(y))
		if box != nil {
			target = box.Node.ID
		}
		if eventType != "contextmenu" {
			if offset, ok := host.app.nativeUI.InputPointerOffset(box, eventType, float64(x), float64(y)); ok {
				textOffset = offset
			} else if eventType == "click" || eventType == "pointerdown" {
				if offset, ok := host.app.nativeUI.TextPointerOffset(box, float64(x), float64(y)); ok {
					textOffset = offset
				}
			}
			host.app.nativeUI.Pointer(box, eventType, float64(x), float64(y))
			if eventType == "click" && host.app.nativeUI.ConsumeTextSelectionClick() {
				return
			}
		}
	}
	if _, err := host.app.dispatchPointer(
		goja.Undefined(), host.app.js.ToValue(eventType), host.app.js.ToValue(x),
		host.app.js.ToValue(y), host.app.js.ToValue(target), host.app.js.ToValue(textOffset), host.app.js.ToValue(clickCount),
	); err != nil {
		log.Printf("dispatch JavaScript pointer event: %v", err)
		postQuitMessage(1)
	}
}

func windowsFrameDelay(elapsed, interval time.Duration) uint32 {
	remaining := interval - elapsed
	if remaining <= 0 {
		return 0
	}
	return uint32((remaining + time.Millisecond - 1) / time.Millisecond)
}

func frameIntervalForFrequency(hertz uint32) time.Duration {
	if hertz <= 1 {
		return windowsFrameInterval
	}
	return time.Second / time.Duration(hertz)
}

func (host *nativeWindow) displayFrameInterval() time.Duration {
	monitor := monitorFromWindow(host.hwnd, monitorDefaultToNearest)
	if monitor == 0 {
		return windowsFrameInterval
	}
	var info nativeMonitorInfo
	info.Size = uint32(unsafe.Sizeof(info))
	if getMonitorInfoW(monitor, &info) == 0 {
		return windowsFrameInterval
	}
	var mode nativeDevMode
	mode.Size = uint16(unsafe.Sizeof(mode))
	if enumDisplaySettingsW(&info.Device[0], enumCurrentSettings, &mode) == 0 {
		return windowsFrameInterval
	}
	return frameIntervalForFrequency(mode.DisplayFrequency)
}

func (host *nativeWindow) scheduleFrame(id int) {
	if host.hwnd == 0 {
		host.app.pendingFrames[id] = struct{}{}
		return
	}
	elapsed := host.frameInterval
	if !host.lastFrameStart.IsZero() {
		elapsed = time.Since(host.lastFrameStart)
	}
	delay := time.Duration(windowsFrameDelay(elapsed, host.frameInterval)) * time.Millisecond
	if host.frameTimers == nil {
		host.frameTimers = make(map[int]*time.Timer)
	}
	if delay == 0 {
		// AfterFunc(0) still hops through the timer goroutine; post now so
		// springs and scroll frames stay on the UI thread's next turn.
		if host.hwnd != 0 && postMessageW != nil {
			postMessageW(host.hwnd, wmAppFrame, uintptr(id), 0)
		}
		return
	}
	host.frameTimers[id] = time.AfterFunc(delay, func() {
		if host.hwnd == 0 || postMessageW == nil {
			return
		}
		postMessageW(host.hwnd, wmAppFrame, uintptr(id), 0)
	})
}

func (host *nativeWindow) cancelFrame(id int) {
	if timer := host.frameTimers[id]; timer != nil {
		timer.Stop()
		delete(host.frameTimers, id)
	}
}

func (host *nativeWindow) scheduleTimer(id int, ms float64) {
	if host.hwnd == 0 {
		if ms < 0 {
			ms = 0
		}
		host.app.pendingTimers[id] = ms
		return
	}
	if ms < 0 {
		ms = 0
	}
	if host.jsTimers == nil {
		host.jsTimers = make(map[int]*time.Timer)
	}
	host.jsTimers[id] = time.AfterFunc(time.Duration(ms*float64(time.Millisecond)), func() {
		if host.hwnd == 0 || postMessageW == nil {
			return
		}
		postMessageW(host.hwnd, wmAppTimer, uintptr(id), 0)
	})
}

func (host *nativeWindow) cancelTimer(id int) {
	if timer := host.jsTimers[id]; timer != nil {
		timer.Stop()
		delete(host.jsTimers, id)
	}
}

func (host *nativeWindow) frameTimestamp() float64 {
	return float64(time.Since(host.started).Microseconds()) / 1000
}

func wheelDelta(wParam uintptr, lines int) (float64, bool) {
	delta := float64(int16((wParam >> 16) & 0xffff))
	if lines <= 0 {
		lines = 3
	}
	return -delta / 120 * float64(lines) * 33, int(delta)%120 != 0
}

func windowsWheelLines() int {
	lines := uint32(3)
	if systemParametersInfoW(spiGetWheelScrollLines, 0, uintptr(unsafe.Pointer(&lines)), 0) == 0 {
		return 3
	}
	return int(lines)
}

func (host *nativeWindow) wheel(hwnd uintptr, wParam, lParam uintptr) {
	point := nativePoint{X: int32(int16(lParam & 0xffff)), Y: int32(int16((lParam >> 16) & 0xffff))}
	screenToClient(hwnd, &point)
	delta, precise := wheelDelta(wParam, windowsWheelLines())
	target := 0
	maximum := 0.0
	current := 0.0
	if host.app.nativeEnabled {
		box := host.app.nativeUI.HitTest(float64(point.X), float64(point.Y))
		if box != nil {
			target = box.Node.ID
			maximum = box.MaxScrollY
			current = box.ScrollTop
			if precise {
				host.app.nativeUI.WheelImmediate(box, delta)
			} else {
				host.app.nativeUI.Wheel(box, delta)
			}
		}
	}
	if _, err := host.app.wheel(goja.Undefined(), host.app.js.ToValue(delta), host.app.js.ToValue(point.X), host.app.js.ToValue(point.Y), host.app.js.ToValue(target), host.app.js.ToValue(maximum), host.app.js.ToValue(current)); err != nil {
		log.Printf("dispatch JavaScript wheel event: %v", err)
		postQuitMessage(1)
	}
}

func (host *nativeWindow) windowProc(hwnd uintptr, message uintptr, wParam, lParam uintptr) uintptr {
	switch message {
	case wmGetObject:
		if result, ok := host.getAccessibilityObject(wParam, lParam); ok {
			return result
		}
		return defWindowProcW(hwnd, message, wParam, lParam)
	case wmGetMinMaxInfo:
		// WM_GETMINMAXINFO supplies lParam as a MINMAXINFO pointer.
		info := (*nativeMinMaxInfo)(unsafe.Add(unsafe.Pointer(nil), lParam))
		applyMinimumWindowSize(info, host.app.config)
		return 0
	case wmSize:
		width := int(lParam & 0xffff)
		height := int((lParam >> 16) & 0xffff)
		if width > 0 && height > 0 {
			host.app.renderer.viewport = size{Width: float64(width), Height: float64(height)}
			if host.app.nativeEnabled {
				if err := host.app.renderNative(); err != nil {
					log.Printf("resize native UI: %v", err)
				}
				host.invalidate()
				return 0
			}
			if host.app.resize != nil {
				if _, err := host.app.resize(goja.Undefined()); err != nil {
					log.Printf("resize JavaScript application: %v", err)
					postQuitMessage(1)
				}
			}
		}
		return 0
	case wmMouseActivate:
		// Activate and deliver the click (do not MA_ACTIVATEANDEAT). Without
		// this, an inactive primary after openWindow can look dead: no press
		// darkening and no toolbar action on the first click.
		return maActivate
	case wmActivate:
		if int(wParam&0xffff) == waInactive {
			if releaseCapture != nil && getCapture != nil && getCapture() == hwnd {
				releaseCapture()
			}
			if host.app != nil && host.app.nativeEnabled && host.app.nativeUI != nil {
				host.app.nativeUI.Pointer(nil, "pointerup", -1, -1)
			}
		} else {
			// Resync paint with HitTest after focus returns from a secondary.
			host.invalidate()
			host.presentNow()
		}
		return defWindowProcW(hwnd, message, wParam, lParam)
	case wmCaptureChanged:
		if lParam != hwnd && host.app != nil && host.app.nativeEnabled && host.app.nativeUI != nil {
			host.app.nativeUI.Pointer(nil, "pointerup", -1, -1)
		}
		return 0
	case wmMouseMove:
		// Collapse queued moves so drag ReposeDrag keeps the latest cursor
		// instead of replaying a backlog that starves presents.
		if peekMessageW != nil {
			var more nativeMessage
			for peekMessageW(&more, hwnd, wmMouseMove, wmMouseMove, pmRemove) != 0 {
				lParam = more.LParam
			}
		}
		host.pointer("pointermove", lParam)
		host.flushPresent()
		return 0
	case wmLButtonDown:
		setCapture(hwnd)
		host.pointer("pointerdown", lParam)
		// Press darkening must show in this turn — frame-interval deferral
		// lets pointerup clear the press before the user ever sees it.
		host.presentNow()
		return 0
	case wmLButtonDblClk:
		setCapture(hwnd)
		host.pointerClickCount("pointerdown", lParam, 2)
		host.presentNow()
		return 0
	case wmLButtonUp:
		host.pointer("pointerup", lParam)
		host.pointer("click", lParam)
		releaseCapture()
		host.presentNow()
		// Wake the run loop to drain UI invokes (window.open) between
		// messages — do not create windows re-entrantly inside WM_LBUTTONUP.
		if host.app != nil && host.app.native != nil {
			host.app.native.notify()
		}
		return 0
	case wmRButtonUp:
		host.pointer("contextmenu", lParam)
		host.presentNow()
		return 0
	case wmMouseWheel:
		host.wheel(hwnd, wParam, lParam)
		host.flushPresent()
		return 0
	case wmDisplayChange, wmExitSizeMove:
		host.frameInterval = host.displayFrameInterval()
		return 0
	case wmAppFrame:
		delete(host.frameTimers, int(wParam))
		host.lastFrameStart = time.Now()
		if err := host.app.runAnimationFrame(int(wParam)); err != nil {
			log.Printf("dispatch animation frame: %v", err)
			postQuitMessage(1)
		}
		// Springs already paced their RAF; present in this turn instead of
		// waiting for another AfterFunc/PostMessage hop.
		host.flushPresent()
		return 0
	case wmAppPresent:
		host.presentScheduledFrame()
		return 0
	case wmAppTimer:
		delete(host.jsTimers, int(wParam))
		if err := host.app.runTimer(int(wParam)); err != nil {
			log.Printf("dispatch timer: %v", err)
			postQuitMessage(1)
		}
		return 0
	case wmKeyDown:
		ctrl := windowsKeyPressed(vkControl)
		meta := windowsKeyPressed(vkLWin) || windowsKeyPressed(vkRWin)
		shift := windowsKeyPressed(vkShift)
		if (ctrl || meta) && host.clipboardShortcut(wParam) {
			return 0
		}
		key := virtualKeyName(wParam)
		if key == "" && (ctrl || meta) {
			switch wParam {
			case 0x41:
				key = "a"
			case 0x59:
				key = "y"
			case 0x5a:
				key = "z"
			}
		}
		if key != "" {
			if _, err := host.app.keyDown(goja.Undefined(), host.app.js.ToValue(key), host.app.js.ToValue(ctrl), host.app.js.ToValue(meta), host.app.js.ToValue(shift)); err != nil {
				log.Printf("dispatch JavaScript key event: %v", err)
				postQuitMessage(1)
			}
		}
		return 0
	case wmChar:
		if text := host.charText(uint16(wParam)); text != "" {
			ctrl := windowsKeyPressed(vkControl)
			meta := windowsKeyPressed(vkLWin) || windowsKeyPressed(vkRWin)
			shift := windowsKeyPressed(vkShift)
			if _, err := host.app.keyDown(goja.Undefined(), host.app.js.ToValue(text), host.app.js.ToValue(ctrl), host.app.js.ToValue(meta), host.app.js.ToValue(shift)); err != nil {
				log.Printf("dispatch JavaScript key event: %v", err)
				postQuitMessage(1)
			}
			host.dispatchText(text)
		}
		return 0
	case wmIMESetContext:
		return defWindowProcW(hwnd, message, wParam, lParam&^iscShowUICompositionWindow)
	case wmIMEStartComposition:
		host.positionIME(hwnd)
		return 0
	case wmIMEComposition:
		host.positionIME(hwnd)
		if lParam&gcsResultStr != 0 {
			host.composition = ""
			host.imeResult(hwnd)
			host.invalidate()
			return 0
		}
		host.composition = string(utf16.Decode(host.imeString(hwnd, gcsCompStr)))
		host.invalidate()
		return 0
	case wmIMEEndComposition:
		host.composition = ""
		host.invalidate()
		return 0
	case wmIMEChar:
		return 0
	case wmPaint:
		var paint nativePaint
		dc := beginPaint(hwnd, &paint)
		host.frameScheduled = false
		if host.presentTimer != nil {
			host.presentTimer.Stop()
			host.presentTimer = nil
		}
		if err := host.present(dc); err != nil {
			endPaint(hwnd, &paint)
			host.schedulePresent()
			return 0
		}
		host.frameDirty = false
		host.lastPresent = time.Now()
		endPaint(hwnd, &paint)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmEnterMenuLoop:
		host.handleMenuEnterLoop()
		return defWindowProcW(hwnd, message, wParam, lParam)
	case wmExitMenuLoop:
		host.handleMenuExitLoop()
		return defWindowProcW(hwnd, message, wParam, lParam)
	case wmInitMenuPopup:
		host.handleMenuInitPopup(wParam)
		return defWindowProcW(hwnd, message, wParam, lParam)
	case wmMeasureItem:
		if host.handleMenuMeasureItem(lParam) {
			return 1
		}
		return defWindowProcW(hwnd, message, wParam, lParam)
	case wmDrawItem:
		if host.handleMenuDrawItem(lParam) {
			return 1
		}
		return defWindowProcW(hwnd, message, wParam, lParam)
	case wmCommand:
		if host.handleTrayCommand(wParam) {
			return 0
		}
		if host.handleMenuCommand(wParam) {
			return 0
		}
		return defWindowProcW(hwnd, message, wParam, lParam)
	case wmClose:
		if host.primary && host.app.process != nil && host.app.process.sessionCount() > 1 {
			_ = host.app.process.quit()
			return 0
		}
		if host.app.process != nil {
			host.app.process.dispatchWindowClose(host.app.windowID)
		}
		destroyWindow(hwnd)
		return 0
	case wmAppTray:
		if controller, ok := host.app.shellApp().nativeTray.(*windowsTrayController); ok && controller != nil {
			controller.handleCallback(lParam)
		}
		return 0
	case wmAppNativeResult:
		// Queue UI invokes / wake lifecycle onto appHwnd — never create windows
		// inside this visible-window WndProc (mygo drains on appHwnd only).
		if err := host.app.processNativeResults(); err != nil {
			log.Printf("process native result: %v", err)
		}
		return 0
	case wmAppReload:
		if host.reloadPending != nil {
			select {
			case source := <-host.reloadPending:
				if err := host.app.reloadFromSource(source); err != nil {
					log.Printf("reload: %v", err)
				}
			default:
			}
		}
		return 0
	case wmDestroy:
		windowsHosts.Delete(hwnd)
		host.destroyAccessibility()
		host.hwnd = 0
		if host.primary {
			if host.app.nativeTray != nil {
				_ = host.app.nativeTray.destroy()
			}
			host.clearWindowsMenu()
		}
		host.app.cancelAnimationFrames()
		host.app.cancelTimers()
		if host.presentTimer != nil {
			host.presentTimer.Stop()
			host.presentTimer = nil
		}
		host.frameScheduled = false
		host.frameDirty = false
		host.app.nativeUI.Close()
		if host.gpu != nil {
			host.gpu.close()
			host.gpu = nil
		}
		quitProcess := true
		if host.app.process != nil {
			host.app.process.removeSession(host.app.windowID)
			quitProcess = host.primary || host.app.process.sessionCount() == 0
		}
		if quitProcess {
			postQuitMessage(0)
		}
		return 0
	default:
		return defWindowProcW(hwnd, message, wParam, lParam)
	}
}

func (host *nativeWindow) positionIME(hwnd uintptr) {
	caret := host.app.renderer.frame.Caret
	if caret == nil {
		return
	}
	himc := immGetContext(hwnd)
	if himc == 0 {
		return
	}
	defer immReleaseContext(hwnd, himc)
	point := nativePoint{X: int32(caret.X), Y: int32(caret.Y)}
	line := nativeRect{
		Left:   point.X,
		Top:    point.Y,
		Right:  point.X + 1,
		Bottom: point.Y + int32(caret.Height),
	}
	immSetCompositionWindow(himc, &compositionForm{Style: cfsPoint, Point: point, Area: line})
	immSetCandidateWindow(himc, &candidateForm{Index: 0, Style: cfsExclude, Point: point, Area: line})
}

func (host *nativeWindow) imeString(hwnd uintptr, index uint32) []uint16 {
	himc := immGetContext(hwnd)
	if himc == 0 {
		return nil
	}
	defer immReleaseContext(hwnd, himc)
	needed := immGetCompositionStringW(himc, index, 0, 0)
	if needed <= 0 {
		return nil
	}
	buf := make([]uint16, needed/2+1)
	immGetCompositionStringW(himc, index, uintptr(unsafe.Pointer(&buf[0])), uint32(needed))
	end := 0
	for end < len(buf) && buf[end] != 0 {
		end++
	}
	return buf[:end]
}

// charText pairs surrogates across WM_CHAR messages and drops control
// characters, which arrive as keys: it returns the text to dispatch, or ""
// for a stored high surrogate and for what keys already carry.
func (host *nativeWindow) charText(c uint16) string {
	switch {
	case utf16.IsSurrogate(rune(c)) && c < 0xDC00:
		host.high = c
		return ""
	case utf16.IsSurrogate(rune(c)):
		r := utf16.DecodeRune(rune(host.high), rune(c))
		host.high = 0
		return string(r)
	case c < 0x20 || c == 0x7F:
		return ""
	}
	return string(rune(c))
}

func (host *nativeWindow) dispatchText(text string) {
	if _, err := host.app.textInput(goja.Undefined(), host.app.js.ToValue(text)); err != nil {
		log.Printf("dispatch JavaScript text input: %v", err)
		postQuitMessage(1)
	}
}

func (host *nativeWindow) imeResult(hwnd uintptr) {
	if text := string(utf16.Decode(host.imeString(hwnd, gcsResultStr))); text != "" {
		host.dispatchText(text)
	}
}

func (host *nativeWindow) present(_ uintptr) error {
	if host.gpu == nil {
		dc := getDC(host.hwnd)
		if dc == 0 {
			err := fmt.Errorf("GetDC failed: %w", syscall.GetLastError())
			log.Printf("%v", err)
			postQuitMessage(1)
			return err
		}
		gpu, err := newGPUContext(dc, host.app.renderer)
		if err != nil {
			log.Printf("initialize GPU backend: %v", err)
			postQuitMessage(1)
			return err
		}
		host.gpu = gpu
		host.app.renderer.evictImage = gpu.evictImage
		host.app.renderer.refreshImage = gpu.refreshImage
	}
	// Multi-window: each HWND has its own GL context; always make it current
	// before drawing so the primary is not left rendering into the secondary.
	if err := host.gpu.makeCurrent(); err != nil {
		log.Printf("activate GPU context: %v", err)
		return err
	}
	if host.composition != "" && host.app.renderer.frame.Caret != nil {
		if err := host.gpu.render(withComposition(host.app.renderer, host.composition, host.app.renderer.frame)); err != nil {
			log.Printf("render GPU frame: %v", err)
			postQuitMessage(1)
			return err
		}
		return nil
	}
	if err := host.gpu.render(host.app.renderer.frame); err != nil {
		log.Printf("render GPU frame: %v", err)
		postQuitMessage(1)
		return err
	}
	return nil
}

func (host *nativeWindow) invalidate() {
	if host.hwnd == 0 {
		return
	}
	// Do not InvalidateRect here: WM_PAINT waits until the queue has no input,
	// so continuous mouse/frame messages starve presents. Post a present that
	// interleaves with input; pointer/frame handlers also flushPresent() in
	// the same turn to avoid an extra message of latency.
	host.frameDirty = true
	host.schedulePresent()
}

func (host *nativeWindow) schedulePresent() {
	host.ensurePresentScheduled(0)
}

func (host *nativeWindow) ensurePresentScheduled(delay time.Duration) {
	if host.frameScheduled || host.hwnd == 0 || postMessageW == nil {
		return
	}
	host.frameScheduled = true
	if delay <= 0 {
		postMessageW(host.hwnd, wmAppPresent, 0, 0)
		return
	}
	host.presentTimer = time.AfterFunc(delay, func() {
		if host.hwnd == 0 || postMessageW == nil {
			return
		}
		postMessageW(host.hwnd, wmAppPresent, 0, 0)
	})
}

// flushPresent shows a dirty frame now when the refresh budget allows.
// Animation frames are already paced, so this must not add another full-frame
// delay after RAF; rapid mouse moves keep ReposeDrag live and present at most
// once per display interval.
func (host *nativeWindow) flushPresent() {
	if host.hwnd == 0 || !host.frameDirty {
		return
	}
	if !host.lastPresent.IsZero() {
		if elapsed := time.Since(host.lastPresent); elapsed < host.frameInterval {
			host.ensurePresentScheduled(host.frameInterval - elapsed)
			return
		}
	}
	host.presentNow()
}

func (host *nativeWindow) presentNow() {
	if host.presentTimer != nil {
		host.presentTimer.Stop()
		host.presentTimer = nil
	}
	host.frameScheduled = false
	if host.hwnd == 0 || !host.frameDirty {
		return
	}
	// Keep frameDirty until present succeeds. Clearing first left HitTest boxes
	// ahead of the painted frame after multi-window WGL makeCurrent failures —
	// clicks looked dead (no press darkening, no toolbar action).
	if err := host.present(0); err != nil {
		host.schedulePresent()
		return
	}
	host.frameDirty = false
	host.lastPresent = time.Now()
	if host.frameDirty {
		host.schedulePresent()
	}
}

func (host *nativeWindow) presentScheduledFrame() {
	if host.presentTimer != nil {
		host.presentTimer.Stop()
		host.presentTimer = nil
	}
	host.frameScheduled = false
	host.flushPresent()
}

func (host *nativeWindow) requestReload(source string) {
	if host.reloadPending == nil {
		host.reloadPending = make(chan string, 1)
	}
	select {
	case host.reloadPending <- source:
	default:
	}
	if host.hwnd != 0 && postMessageW != nil {
		postMessageW(host.hwnd, wmAppReload, 0, 0)
	}
}

func platformReduceMotion() bool {
	return false
}
