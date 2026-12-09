//go:build darwin

package host

import (
	"fmt"
	"log"
	"runtime"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/dop251/goja"
	"github.com/ebitengine/purego/objc"
)

const (
	nsWindowStyleTitled            = 1 << 0
	nsWindowStyleClosable          = 1 << 1
	nsWindowStyleMiniaturizable    = 1 << 2
	nsWindowStyleResizable         = 1 << 3
	nsBackingStoreBuffered         = 2
	nsApplicationActivationRegular = 0
)

func init() {
	// AppKit requires the process's original main thread, not just a locked OS thread.
	runtime.LockOSThread()
}

var cocoaHosts sync.Map
var cocoaClasses sync.Once
var cocoaClassesErr error

type nativeWindow struct {
	app            *application
	primary        bool
	nsApplication  objc.ID
	window         objc.ID
	view           objc.ID
	layer          objc.ID
	delegate       objc.ID
	gpu            *gpuContext
	composition    string
	markedRange    nsRange
	selectedRange  nsRange
	reloadPending  chan string
	started        time.Time
	timers         map[int]objc.ID
	jsTimers       map[int]objc.ID
	displayLink    objc.ID
	presentTimer   objc.ID
	frameDirty     bool
	frameScheduled bool
	scale          float64
	closed         bool
	menuState      *darwinMenuState
	trayController *darwinTrayController
	accessibility  *darwinAccessibility
}

var darwinAppDelegate objc.ID

func cocoaHost(self objc.ID) *nativeWindow {
	value, ok := cocoaHosts.Load(self)
	if !ok {
		return nil
	}
	return value.(*nativeWindow)
}

func registerCocoaClasses() error {
	cocoaClasses.Do(func() {
		_, err := objc.RegisterClass(
			"VueDrawView",
			objc.GetClass("NSView"),
			[]*objc.Protocol{objc.GetProtocol("NSTextInputClient")},
			nil,
			[]objc.MethodDef{
				{Cmd: selector("drawRect:"), Fn: cocoaDrawRect},
				{Cmd: selector("acceptsFirstResponder"), Fn: cocoaAcceptsFirstResponder},
				{Cmd: selector("acceptsFirstMouse:"), Fn: cocoaAcceptsFirstMouse},
				{Cmd: selector("mouseDown:"), Fn: cocoaMouseDown},
				{Cmd: selector("mouseUp:"), Fn: cocoaMouseUp},
				{Cmd: selector("rightMouseDown:"), Fn: cocoaRightMouseDown},
				{Cmd: selector("rightMouseUp:"), Fn: cocoaRightMouseUp},
				{Cmd: selector("mouseMoved:"), Fn: cocoaMouseMoved},
				{Cmd: selector("mouseDragged:"), Fn: cocoaMouseMoved},
				{Cmd: selector("scrollWheel:"), Fn: cocoaScrollWheel},
				{Cmd: selector("keyDown:"), Fn: cocoaKeyDown},
				{Cmd: selector("insertText:replacementRange:"), Fn: cocoaInsertText},
				{Cmd: selector("setMarkedText:selectedRange:replacementRange:"), Fn: cocoaSetMarkedText},
				{Cmd: selector("unmarkText"), Fn: cocoaUnmarkText},
				{Cmd: selector("hasMarkedText"), Fn: cocoaHasMarkedText},
				{Cmd: selector("markedRange"), Fn: cocoaMarkedRange},
				{Cmd: selector("selectedRange"), Fn: cocoaSelectedRange},
				{Cmd: selector("validAttributesForMarkedText"), Fn: cocoaValidAttributes},
				{Cmd: selector("attributedSubstringForProposedRange:actualRange:"), Fn: cocoaAttributedSubstring},
				{Cmd: selector("characterIndexForPoint:"), Fn: cocoaCharacterIndex},
				{Cmd: selector("firstRectForCharacterRange:actualRange:"), Fn: cocoaFirstRect},
				{Cmd: selector("doCommandBySelector:"), Fn: cocoaDoCommand},
				{Cmd: selector("isAccessibilityElement"), Fn: cocoaAccessibilityViewElement},
				{Cmd: selector("accessibilityRole"), Fn: cocoaAccessibilityViewRole},
				{Cmd: selector("accessibilityChildren"), Fn: cocoaAccessibilityChildren},
				{Cmd: selector("accessibilityChildrenInNavigationOrder"), Fn: cocoaAccessibilityChildren},
				{Cmd: selector("accessibilityFocusedUIElement"), Fn: cocoaAccessibilityFocusedUIElement},
				{Cmd: selector("accessibilityHitTest:"), Fn: cocoaAccessibilityHitTest},
			},
		)
		if err != nil {
			cocoaClassesErr = err
			return
		}
		_, cocoaClassesErr = objc.RegisterClass(
			"VueDrawWindowDelegate",
			objc.GetClass("NSObject"),
			nil,
			nil,
			[]objc.MethodDef{
				{Cmd: selector("windowDidResize:"), Fn: cocoaWindowDidResize},
				{Cmd: selector("windowDidChangeBackingProperties:"), Fn: cocoaWindowDidChangeBacking},
				{Cmd: selector("windowDidChangeOcclusionState:"), Fn: cocoaWindowDidChangeOcclusion},
				{Cmd: selector("windowDidBecomeKey:"), Fn: cocoaWindowDidBecomeKey},
				{Cmd: selector("windowDidResignKey:"), Fn: cocoaWindowDidResignKey},
				{Cmd: selector("windowWillClose:"), Fn: cocoaWindowWillClose},
				{Cmd: selector("applicationShouldTerminateAfterLastWindowClosed:"), Fn: cocoaTerminateAfterLastWindow},
				{Cmd: selector("vuedrawAnimationFrame:"), Fn: cocoaAnimationFrame},
				{Cmd: selector("vuedrawTimer:"), Fn: cocoaTimerFire},
				{Cmd: selector("vuedrawPresentFrame:"), Fn: cocoaPresentFrame},
				{Cmd: selector("vuedrawDrawableReady"), Fn: cocoaDrawableReady},
				{Cmd: selector("vuedrawNativeResults"), Fn: cocoaNativeResults},
				{Cmd: selector("vuedrawLifecycle"), Fn: cocoaLifecycle},
				{Cmd: selector("vuedrawReload"), Fn: cocoaReload},
				{Cmd: selector("vuedrawMenuAction:"), Fn: cocoaMenuAction},
				{Cmd: selector("vuedrawTrayButtonAction:"), Fn: cocoaTrayButtonAction},
				{Cmd: selector("vuedrawTrayMenuAction:"), Fn: cocoaTrayMenuAction},
			},
		)
	})
	return cocoaClassesErr
}

func cocoaInitialWindowSize(config Config) (float64, float64) {
	width := config.Width
	if width <= 0 {
		width = 800
	}
	height := config.Height
	if height <= 0 {
		height = 600
	}
	return float64(max(width, config.MinWidth)), float64(max(height, config.MinHeight))
}

func cocoaWindowStyle(config Config) uint {
	style := uint(nsWindowStyleTitled | nsWindowStyleClosable | nsWindowStyleMiniaturizable)
	if config.Resizable == nil || *config.Resizable {
		style |= nsWindowStyleResizable
	}
	return style
}

func runNativeWindow(app *application) error {
	if err := loadCocoaFramework(); err != nil {
		return fmt.Errorf("load Cocoa framework: %w", err)
	}
	if err := registerCocoaClasses(); err != nil {
		return err
	}
	pool := newAutoreleasePool()
	defer pool.Send(selector("drain"))

	proc := newWindowProcess(app, app.bundleName, app.bundleSource)
	proc.createNative = createDarwinNativeWindow
	proc.closeNative = closeDarwinNativeWindow
	proc.showNative = showDarwinNativeWindow
	proc.quitNative = func() error {
		proc.shutdownLifecycle()
		return quitDarwinNativeApp()
	}

	host := &nativeWindow{
		app:           app,
		primary:       true,
		started:       time.Now(),
		timers:        make(map[int]objc.ID),
		jsTimers:      make(map[int]objc.ID),
		reloadPending: make(chan string, 1),
		scale:         1,
	}
	host.nsApplication = objc.ID(objc.GetClass("NSApplication")).Send(selector("sharedApplication"))
	if err := host.createSurface(true, false); err != nil {
		return err
	}
	proc.signalLifecycle = func() {
		if host.delegate != 0 {
			host.delegate.Send(
				selector("performSelectorOnMainThread:withObject:waitUntilDone:"),
				selector("vuedrawLifecycle"), objc.ID(0), false,
			)
		}
	}
	if app.config.WatchPath != "" {
		go watchBundle(app.config.WatchPath, host)
	}

	host.nsApplication.Send(selector("run"))
	host.close()
	host.teardownSurface()
	return nil
}

func bindDarwinApplication(app *application, host *nativeWindow) {
	app.nativeSurface = host
	app.writeClipboard = writeCocoaClipboard
	app.invalidate = host.invalidate
	app.scheduleFrame = host.scheduleFrame
	app.cancelFrame = host.cancelFrame
	app.scheduleTimer = host.scheduleTimer
	app.cancelTimer = host.cancelTimer
	app.frameTimestamp = host.frameTimestamp
	app.native.notify = func() {
		if host.delegate != 0 {
			host.delegate.Send(
				selector("performSelectorOnMainThread:withObject:waitUntilDone:"),
				selector("vuedrawNativeResults"), objc.ID(0), false,
			)
		}
	}
	app.showNativeWindow = host.showAndFocus
	app.quitNativeApp = host.requestQuit
	app.flushPendingTimers()
	app.flushPendingFrames()
}

func createDarwinNativeWindow(app *application, primary bool) error {
	host := &nativeWindow{
		app:           app,
		primary:       primary,
		started:       time.Now(),
		timers:        make(map[int]objc.ID),
		jsTimers:      make(map[int]objc.ID),
		reloadPending: make(chan string, 1),
		scale:         1,
	}
	host.nsApplication = objc.ID(objc.GetClass("NSApplication")).Send(selector("sharedApplication"))
	// Secondary: create native surface but defer makeKeyAndOrderFront (mygo settleShow).
	return host.createSurface(primary, !primary)
}

func closeDarwinNativeWindow(app *application) error {
	host, ok := app.nativeSurface.(*nativeWindow)
	if !ok || host == nil {
		return fmt.Errorf("window surface unavailable")
	}
	if host.window != 0 {
		host.window.Send(selector("close"))
	}
	return nil
}

func showDarwinNativeWindow(app *application) error {
	host, ok := app.nativeSurface.(*nativeWindow)
	if !ok || host == nil {
		return fmt.Errorf("window surface unavailable")
	}
	return host.showAndFocus()
}

func quitDarwinNativeApp() error {
	app := objc.ID(objc.GetClass("NSApplication")).Send(selector("sharedApplication"))
	if darwinAppDelegate != 0 {
		if host := cocoaHost(darwinAppDelegate); host != nil && host.app != nil && host.app.nativeTray != nil {
			_ = host.app.nativeTray.destroy()
		}
	}
	app.Send(selector("terminate:"), objc.ID(0))
	return nil
}

func (host *nativeWindow) createSurface(primary bool, deferShow bool) error {
	host.delegate = objc.ID(objc.GetClass("VueDrawWindowDelegate")).Send(selector("new"))
	cocoaHosts.Store(host.delegate, host)
	bindDarwinApplication(host.app, host)

	if primary {
		host.installMenuSupport()
		host.installTraySupport()
		darwinAppDelegate = host.delegate
		host.nsApplication.Send(selector("setDelegate:"), host.delegate)
		objc.Send[bool](host.nsApplication, selector("setActivationPolicy:"), int(nsApplicationActivationRegular))
		host.nsApplication.Send(selector("finishLaunching"))
	}
	host.installWindowOps()
	host.app.native.notify()

	title := host.app.config.Title
	if title == "" {
		title = "VueDraw"
	}
	width, height := cocoaInitialWindowSize(host.app.config)
	contentRect := nsRect{Size: nsSize{Width: width, Height: height}}
	host.window = objc.ID(objc.GetClass("NSWindow")).Send(selector("alloc")).Send(
		selector("initWithContentRect:styleMask:backing:defer:"),
		contentRect, cocoaWindowStyle(host.app.config), uint(nsBackingStoreBuffered), false,
	)
	if host.window == 0 {
		return fmt.Errorf("create NSWindow")
	}
	host.window.Send(selector("setReleasedWhenClosed:"), false)
	host.window.Send(selector("setTitle:"), nsString(title))
	host.window.Send(selector("setAcceptsMouseMovedEvents:"), true)
	if host.app.config.MinWidth > 0 || host.app.config.MinHeight > 0 {
		host.window.Send(selector("setContentMinSize:"), nsSize{
			Width: float64(max(0, host.app.config.MinWidth)), Height: float64(max(0, host.app.config.MinHeight)),
		})
	}

	host.view = objc.ID(objc.GetClass("VueDrawView")).Send(selector("alloc")).Send(selector("initWithFrame:"), contentRect)
	if host.view == 0 {
		return fmt.Errorf("create VueDrawView")
	}
	cocoaHosts.Store(host.view, host)
	host.layer = objc.ID(objc.GetClass("CAMetalLayer")).Send(selector("layer"))
	if host.layer == 0 {
		return fmt.Errorf("create CAMetalLayer")
	}
	host.view.Send(selector("setWantsLayer:"), true)
	host.view.Send(selector("setLayer:"), host.layer)
	host.window.Send(selector("setContentView:"), host.view)
	host.view.Send(selector("release"))
	host.window.Send(selector("setDelegate:"), host.delegate)
	host.initializeFrameScheduling()

	host.resize(width, height)
	host.updateBackingScale()
	if primary {
		host.window.Send(selector("center"))
	} else {
		// Offset from the primary so the secondary does not cover the primary
		// toolbar and steal clicks (no press darkening on the window beneath).
		host.placeBesidePrimary()
	}
	if !deferShow {
		host.window.Send(selector("makeKeyAndOrderFront:"), objc.ID(0))
		host.window.Send(selector("makeFirstResponder:"), host.view)
		host.nsApplication.Send(selector("activateIgnoringOtherApps:"), true)
	}
	return nil
}

func (host *nativeWindow) placeBesidePrimary() {
	if host == nil || host.window == 0 || host.app == nil || host.app.process == nil {
		host.window.Send(selector("center"))
		return
	}
	primary, ok := host.app.process.primaryApp.nativeSurface.(*nativeWindow)
	if !ok || primary == nil || primary.window == 0 {
		host.window.Send(selector("center"))
		return
	}
	primaryFrame := objc.Send[nsRect](primary.window, selector("frame"))
	frame := objc.Send[nsRect](host.window, selector("frame"))
	frame.Origin.X = primaryFrame.Origin.X + 48
	frame.Origin.Y = primaryFrame.Origin.Y - 48
	host.window.Send(selector("setFrame:display:"), frame, false)
}

// refreshForInput restores click hit-testing after secondary create/destroy.
func (host *nativeWindow) refreshForInput() {
	if host == nil || host.closed || host.window == 0 {
		return
	}
	if host.app != nil && host.app.nativeEnabled && host.app.nativeUI != nil {
		host.app.nativeUI.Pointer(nil, "pointerup", -1, -1)
	}
	host.invalidate()
	host.presentScheduledFrame()
}

func (host *nativeWindow) teardownSurface() {
	for id, timer := range host.timers {
		timer.Send(selector("invalidate"))
		delete(host.timers, id)
	}
	for id, timer := range host.jsTimers {
		timer.Send(selector("invalidate"))
		delete(host.jsTimers, id)
	}
	if host.view != 0 {
		cocoaHosts.Delete(host.view)
	}
	if host.delegate != 0 {
		cocoaHosts.Delete(host.delegate)
	}
	if host.window != 0 {
		host.window.Send(selector("setDelegate:"), objc.ID(0))
		host.window.Send(selector("release"))
		host.window = 0
	}
	if host.primary && host.nsApplication != 0 {
		host.nsApplication.Send(selector("setDelegate:"), objc.ID(0))
		darwinAppDelegate = 0
	}
	if host.delegate != 0 {
		host.delegate.Send(selector("release"))
		host.delegate = 0
	}
}

func (host *nativeWindow) installWindowOps() {
	host.app.showNativeWindow = host.showAndFocus
	host.app.quitNativeApp = host.requestQuit
}

func (host *nativeWindow) showAndFocus() error {
	if host.window == 0 {
		return fmt.Errorf("window unavailable")
	}
	pool := newAutoreleasePool()
	defer pool.Send(selector("drain"))
	if objc.Send[bool](host.window, selector("isMiniaturized")) {
		host.window.Send(selector("deminiaturize:"), objc.ID(0))
	}
	host.window.Send(selector("makeKeyAndOrderFront:"), objc.ID(0))
	if host.view != 0 {
		host.window.Send(selector("makeFirstResponder:"), host.view)
	}
	host.nsApplication.Send(selector("activateIgnoringOtherApps:"), true)
	return nil
}

func (host *nativeWindow) requestQuit() error {
	if host.app != nil && host.app.process != nil {
		return host.app.process.quit()
	}
	return quitDarwinNativeApp()
}

func (host *nativeWindow) close() {
	if host.closed {
		return
	}
	host.closed = true
	if host.primary {
		if host.app.nativeTray != nil {
			_ = host.app.nativeTray.destroy()
		}
		host.clearCocoaMenu()
	}
	if host.displayLink != 0 {
		host.displayLink.Send(selector("invalidate"))
		host.displayLink.Send(selector("release"))
		host.displayLink = 0
	}
	if host.presentTimer != 0 {
		host.presentTimer.Send(selector("invalidate"))
		host.presentTimer = 0
	}
	host.frameScheduled = false
	host.frameDirty = false
	host.app.cancelAnimationFrames()
	host.app.cancelTimers()
	host.destroyAccessibility()
	host.app.nativeUI.Close()
	if host.gpu != nil {
		host.gpu.close()
		host.gpu = nil
	}
	if host.app.process != nil && !host.primary {
		host.app.process.removeSession(host.app.windowID)
	}
}

func (host *nativeWindow) fatal(message string, err error) {
	log.Printf("%s: %v", message, err)
	host.close()
	host.nsApplication.Send(selector("terminate:"), objc.ID(0))
}

func (host *nativeWindow) resize(width, height float64) {
	if width <= 0 || height <= 0 {
		return
	}
	host.app.renderer.viewport = size{Width: width, Height: height}
	if host.layer != 0 {
		if host.gpu != nil {
			host.gpu.presenter.prepareLayerChange()
		}
		host.layer.Send(selector("setDrawableSize:"), nsSize{Width: width * host.scale, Height: height * host.scale})
	}
	if host.app.nativeEnabled {
		if err := host.app.renderNative(); err != nil {
			log.Printf("resize native UI: %v", err)
		}
	} else if host.app.resize != nil {
		if _, err := host.app.resize(goja.Undefined()); err != nil {
			host.fatal("resize JavaScript application", err)
		}
	}
	host.invalidate()
}

func (host *nativeWindow) updateBackingScale() {
	if host.window == 0 || host.layer == 0 {
		return
	}
	scale := objc.Send[float64](host.window, selector("backingScaleFactor"))
	if scale <= 0 {
		scale = 1
	}
	host.scale = scale
	host.app.renderer.scale = scale
	host.app.renderer.resetCanvases()
	if host.app.nativeEnabled {
		if err := host.app.renderNative(); err != nil {
			log.Printf("resize native UI: %v", err)
		}
	}
	if host.gpu != nil {
		host.gpu.presenter.prepareLayerChange()
	}
	host.layer.Send(selector("setContentsScale:"), scale)
	viewport := host.app.renderer.viewport
	host.layer.Send(selector("setDrawableSize:"), nsSize{Width: viewport.Width * scale, Height: viewport.Height * scale})
	if host.gpu != nil {
		host.gpu.scale = scale
	}
}

func (host *nativeWindow) contentSize() nsSize {
	if host.view == 0 {
		return nsSize{}
	}
	return objc.Send[nsRect](host.view, selector("bounds")).Size
}

func (host *nativeWindow) initializeFrameScheduling() {
	linkSelector := selector("displayLinkWithTarget:selector:")
	if !objc.Send[bool](host.view, selector("respondsToSelector:"), linkSelector) {
		return
	}
	link := host.view.Send(linkSelector, host.delegate, selector("vuedrawPresentFrame:"))
	if link == 0 {
		return
	}
	host.displayLink = link.Send(selector("retain"))
	host.displayLink.Send(
		selector("addToRunLoop:forMode:"),
		objc.ID(objc.GetClass("NSRunLoop")).Send(selector("mainRunLoop")), cocoaRunLoopCommonModes,
	)
	host.displayLink.Send(selector("setPaused:"), true)
}

func (host *nativeWindow) invalidate() {
	if host.view == 0 || host.closed {
		return
	}
	host.frameDirty = true
	host.schedulePresent()
}

func (host *nativeWindow) schedulePresent() {
	if host.frameScheduled || host.closed {
		return
	}
	host.frameScheduled = true
	if host.displayLink != 0 {
		host.displayLink.Send(selector("setPaused:"), false)
		return
	}
	host.presentTimer = objc.ID(objc.GetClass("NSTimer")).Send(
		selector("timerWithTimeInterval:target:selector:userInfo:repeats:"),
		float64(1)/60, host.delegate, selector("vuedrawPresentFrame:"), objc.ID(0), false,
	)
	objc.ID(objc.GetClass("NSRunLoop")).Send(selector("mainRunLoop")).Send(
		selector("addTimer:forMode:"), host.presentTimer, cocoaRunLoopCommonModes,
	)
}

func (host *nativeWindow) presentScheduledFrame() {
	host.frameScheduled = false
	host.presentTimer = 0
	if host.closed {
		return
	}
	if !host.frameDirty {
		if host.displayLink != 0 {
			host.displayLink.Send(selector("setPaused:"), true)
		}
		return
	}
	host.frameDirty = false
	host.present()
	if host.closed {
		return
	}
	if host.frameDirty {
		host.schedulePresent()
	} else if host.displayLink != 0 {
		host.displayLink.Send(selector("setPaused:"), true)
	}
}

func (host *nativeWindow) present() {
	if host.closed {
		return
	}
	if host.gpu == nil {
		gpu, err := newGPUContext(host.layer, host.app.renderer, host.scale, host.drawableReady)
		if err != nil {
			host.fatal("initialize Metal backend", err)
			return
		}
		host.gpu = gpu
		host.app.renderer.evictImage = gpu.evictImage
		host.app.renderer.refreshImage = gpu.refreshImage
		host.app.renderer.scale = host.scale
	}
	frame := host.app.renderer.frame
	if host.composition != "" && frame.Caret != nil {
		frame = withComposition(host.app.renderer, host.composition, frame)
	}
	if err := host.gpu.render(frame); err != nil {
		host.fatal("render Metal frame", err)
	}
}

func (host *nativeWindow) drawableReady() {
	if host.closed {
		return
	}
	host.delegate.Send(
		selector("performSelectorOnMainThread:withObject:waitUntilDone:"),
		selector("vuedrawDrawableReady"), objc.ID(0), false,
	)
}

func (host *nativeWindow) scheduleFrame(id int) {
	if host.closed || host.delegate == 0 {
		return
	}
	number := objc.ID(objc.GetClass("NSNumber")).Send(selector("numberWithInt:"), int32(id))
	timer := objc.ID(objc.GetClass("NSTimer")).Send(
		selector("timerWithTimeInterval:target:selector:userInfo:repeats:"),
		float64(16)/1000, host.delegate, selector("vuedrawAnimationFrame:"), number, false,
	)
	objc.ID(objc.GetClass("NSRunLoop")).Send(selector("mainRunLoop")).Send(
		selector("addTimer:forMode:"), timer, cocoaRunLoopCommonModes,
	)
	host.timers[id] = timer
}

func (host *nativeWindow) cancelFrame(id int) {
	if timer := host.timers[id]; timer != 0 {
		timer.Send(selector("invalidate"))
		delete(host.timers, id)
	}
}

func (host *nativeWindow) scheduleTimer(id int, ms float64) {
	if host.closed || host.delegate == 0 {
		return
	}
	if ms < 0 {
		ms = 0
	}
	number := objc.ID(objc.GetClass("NSNumber")).Send(selector("numberWithInt:"), int32(id))
	timer := objc.ID(objc.GetClass("NSTimer")).Send(
		selector("timerWithTimeInterval:target:selector:userInfo:repeats:"),
		ms/1000, host.delegate, selector("vuedrawTimer:"), number, false,
	)
	objc.ID(objc.GetClass("NSRunLoop")).Send(selector("mainRunLoop")).Send(
		selector("addTimer:forMode:"), timer, cocoaRunLoopCommonModes,
	)
	host.jsTimers[id] = timer
}

func (host *nativeWindow) cancelTimer(id int) {
	if timer := host.jsTimers[id]; timer != 0 {
		timer.Send(selector("invalidate"))
		delete(host.jsTimers, id)
	}
}

func (host *nativeWindow) frameTimestamp() float64 {
	return float64(time.Since(host.started).Microseconds()) / 1000
}

func (host *nativeWindow) requestReload(source string) {
	select {
	case host.reloadPending <- source:
	default:
	}
	host.delegate.Send(
		selector("performSelectorOnMainThread:withObject:waitUntilDone:"),
		selector("vuedrawReload"), objc.ID(0), false,
	)
}

func (host *nativeWindow) pointer(view objc.ID, event objc.ID, eventType string) {
	location := objc.Send[nsPoint](event, selector("locationInWindow"))
	point := objc.Send[nsPoint](view, selector("convertPoint:fromView:"), location, objc.ID(0))
	bounds := objc.Send[nsRect](view, selector("bounds"))
	x := point.X
	y := bounds.Size.Height - point.Y
	target := 0
	textOffset := -1
	if host.app.nativeEnabled {
		box := host.app.nativeUI.HitTest(x, y)
		if box != nil {
			target = box.Node.ID
		}
		if eventType != "contextmenu" {
			if offset, ok := host.app.nativeUI.InputPointerOffset(box, eventType, x, y); ok {
				textOffset = offset
			} else if eventType == "click" || eventType == "pointerdown" {
				if offset, ok := host.app.nativeUI.TextPointerOffset(box, x, y); ok {
					textOffset = offset
				}
			}
			host.app.nativeUI.Pointer(box, eventType, x, y)
			if eventType == "click" && host.app.nativeUI.ConsumeTextSelectionClick() {
				return
			}
		}
	}
	clickCount := objc.Send[int](event, selector("clickCount"))
	if _, err := host.app.dispatchPointer(
		goja.Undefined(), host.app.js.ToValue(eventType), host.app.js.ToValue(x),
		host.app.js.ToValue(y), host.app.js.ToValue(target), host.app.js.ToValue(textOffset), host.app.js.ToValue(clickCount),
	); err != nil {
		host.fatal("dispatch JavaScript pointer event", err)
	}
}

func cocoaScrollDelta(delta float64, precise bool) float64 {
	if precise {
		return -delta
	}
	return -delta * 32
}

func (host *nativeWindow) wheel(view objc.ID, event objc.ID) {
	location := objc.Send[nsPoint](event, selector("locationInWindow"))
	point := objc.Send[nsPoint](view, selector("convertPoint:fromView:"), location, objc.ID(0))
	bounds := objc.Send[nsRect](view, selector("bounds"))
	x := point.X
	y := bounds.Size.Height - point.Y
	precise := objc.Send[bool](event, selector("hasPreciseScrollingDeltas"))
	delta := cocoaScrollDelta(
		objc.Send[float64](event, selector("scrollingDeltaY")), precise,
	)
	target := 0
	maximum := 0.0
	current := 0.0
	if host.app.nativeEnabled {
		box := host.app.nativeUI.HitTest(x, y)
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
	if _, err := host.app.wheel(
		goja.Undefined(), host.app.js.ToValue(delta), host.app.js.ToValue(x), host.app.js.ToValue(y),
		host.app.js.ToValue(target), host.app.js.ToValue(maximum), host.app.js.ToValue(current),
	); err != nil {
		host.fatal("dispatch JavaScript wheel event", err)
	}
}

func cocoaKeyName(keyCode uint16) string {
	switch keyCode {
	case 51:
		return "Backspace"
	case 48:
		return "Tab"
	case 36, 76:
		return "Enter"
	case 53:
		return "Escape"
	case 119:
		return "End"
	case 115:
		return "Home"
	case 123:
		return "ArrowLeft"
	case 126:
		return "ArrowUp"
	case 124:
		return "ArrowRight"
	case 125:
		return "ArrowDown"
	case 117:
		return "Delete"
	default:
		return ""
	}
}

func writeCocoaClipboard(text string) error {
	board := objc.ID(objc.GetClass("NSPasteboard")).Send(selector("generalPasteboard"))
	board.Send(selector("clearContents"))
	if !objc.Send[bool](board, selector("setString:forType:"), nsString(text), nsString("public.utf8-plain-text")) {
		return fmt.Errorf("NSPasteboard setString:forType: failed")
	}
	return nil
}

func readCocoaClipboard() string {
	board := objc.ID(objc.GetClass("NSPasteboard")).Send(selector("generalPasteboard"))
	return goString(board.Send(selector("stringForType:"), nsString("public.utf8-plain-text")))
}

func (host *nativeWindow) clipboardShortcut(keyCode uint16) bool {
	switch keyCode {
	case 8, 7:
		text := host.app.nativeUI.SelectedText()
		if text != "" {
			if err := writeCocoaClipboard(text); err != nil {
				log.Printf("write clipboard: %v", err)
				return true
			}
			// Cut only edits focused inputs; read-only text selection is copy-only.
			if keyCode == 7 && !host.app.nativeUI.HasTextSelection() {
				host.keyDown("Backspace", false, false, false)
			}
		}
	case 9:
		if err := dispatchTextInput(host.app, readCocoaClipboard()); err != nil {
			host.fatal("dispatch JavaScript paste event", err)
		}
		host.invalidate()
	default:
		return false
	}
	return true
}

func (host *nativeWindow) keyDown(key string, ctrl, meta, shift bool) {
	if _, err := host.app.keyDown(
		goja.Undefined(), host.app.js.ToValue(key), host.app.js.ToValue(ctrl),
		host.app.js.ToValue(meta), host.app.js.ToValue(shift),
	); err != nil {
		host.fatal("dispatch JavaScript key event", err)
	}
}

func cocoaDrawRect(self objc.ID, _ objc.SEL, _ nsRect) {
	if host := cocoaHost(self); host != nil {
		host.frameDirty = false
		host.present()
	}
}

func cocoaAcceptsFirstResponder(_ objc.ID, _ objc.SEL) bool { return true }

// acceptsFirstMouse lets a background VueDraw window receive the activating
// click instead of swallowing it, so the primary stays interactive after a
// secondary window takes key status.
func cocoaAcceptsFirstMouse(_ objc.ID, _ objc.SEL, _ objc.ID) bool { return true }

func cocoaMouseDown(self objc.ID, _ objc.SEL, event objc.ID) {
	if host := cocoaHost(self); host != nil {
		self.Send(selector("window")).Send(selector("makeFirstResponder:"), self)
		if objc.Send[uint64](event, selector("modifierFlags"))&nsEventModifierFlagControl != 0 {
			host.pointer(self, event, "contextmenu")
			host.presentScheduledFrame()
			return
		}
		host.pointer(self, event, "pointerdown")
		// Show press darkening in this turn before any deferred lifecycle work.
		host.presentScheduledFrame()
	}
}

func cocoaMouseUp(self objc.ID, _ objc.SEL, event objc.ID) {
	if host := cocoaHost(self); host != nil {
		if objc.Send[uint64](event, selector("modifierFlags"))&nsEventModifierFlagControl != 0 {
			return
		}
		host.pointer(self, event, "pointerup")
		host.pointer(self, event, "click")
		host.presentScheduledFrame()
		// Ensure UI-thread work queued by the click (e.g. window.open) is
		// scheduled after this mouse-up returns — never create windows
		// re-entrantly inside the AppKit event.
		host.app.native.notify()
	}
}

func cocoaRightMouseDown(self objc.ID, _ objc.SEL, event objc.ID) {
	if host := cocoaHost(self); host != nil {
		self.Send(selector("window")).Send(selector("makeFirstResponder:"), self)
		host.pointer(self, event, "contextmenu")
	}
}

func cocoaRightMouseUp(_ objc.ID, _ objc.SEL, _ objc.ID) {}

func cocoaMouseMoved(self objc.ID, _ objc.SEL, event objc.ID) {
	if host := cocoaHost(self); host != nil {
		host.pointer(self, event, "pointermove")
	}
}

func cocoaScrollWheel(self objc.ID, _ objc.SEL, event objc.ID) {
	if host := cocoaHost(self); host != nil {
		host.wheel(self, event)
	}
}

func cocoaKeyDown(self objc.ID, _ objc.SEL, event objc.ID) {
	host := cocoaHost(self)
	if host == nil {
		return
	}
	keyCode := objc.Send[uint16](event, selector("keyCode"))
	flags := objc.Send[uint](event, selector("modifierFlags"))
	ctrl := flags&(1<<18) != 0
	meta := flags&(1<<20) != 0
	shift := flags&(1<<17) != 0
	if host.composition == "" && (ctrl || meta) && host.clipboardShortcut(keyCode) {
		return
	}
	key := cocoaKeyName(keyCode)
	if key == "" && (ctrl || meta) {
		switch keyCode {
		case 0:
			key = "a"
		case 6:
			key = "z"
		case 16:
			key = "y"
		}
	}
	if host.composition == "" && key != "" {
		host.keyDown(key, ctrl, meta, shift)
		return
	}
	// Printable keys dispatch keydown as the web does, then still produce
	// text input through interpretKeyEvents.
	if host.composition == "" {
		if char := inputString(objc.Send[objc.ID](event, selector("charactersIgnoringModifiers"))); char != "" {
			host.keyDown(char, ctrl, meta, shift)
		}
	}
	array := objc.ID(objc.GetClass("NSArray")).Send(selector("arrayWithObject:"), event)
	self.Send(selector("interpretKeyEvents:"), array)
}

func cocoaInsertText(self objc.ID, _ objc.SEL, value objc.ID, _ nsRange) {
	host := cocoaHost(self)
	if host == nil {
		return
	}
	host.composition = ""
	host.markedRange = nsRange{}
	host.selectedRange = nsRange{}
	if err := dispatchTextInput(host.app, inputString(value)); err != nil {
		host.fatal("dispatch JavaScript text input", err)
	}
	host.invalidate()
}

func cocoaSetMarkedText(self objc.ID, _ objc.SEL, value objc.ID, selected nsRange, _ nsRange) {
	host := cocoaHost(self)
	if host == nil {
		return
	}
	host.composition = inputString(value)
	host.markedRange = nsRange{Location: 0, Length: uint(len(utf16.Encode([]rune(host.composition))))}
	host.selectedRange = selected
	host.invalidate()
}

func cocoaUnmarkText(self objc.ID, _ objc.SEL) {
	if host := cocoaHost(self); host != nil {
		host.composition = ""
		host.markedRange = nsRange{}
		host.invalidate()
	}
}

func cocoaHasMarkedText(self objc.ID, _ objc.SEL) bool {
	host := cocoaHost(self)
	return host != nil && host.composition != ""
}

func cocoaMarkedRange(self objc.ID, _ objc.SEL) nsRange {
	if host := cocoaHost(self); host != nil && host.composition != "" {
		return host.markedRange
	}
	return nsRange{Location: ^uint(0)}
}

func cocoaSelectedRange(self objc.ID, _ objc.SEL) nsRange {
	if host := cocoaHost(self); host != nil {
		return host.selectedRange
	}
	return nsRange{}
}

func cocoaValidAttributes(_ objc.ID, _ objc.SEL) objc.ID {
	return objc.ID(objc.GetClass("NSArray")).Send(selector("array"))
}

func cocoaAttributedSubstring(self objc.ID, _ objc.SEL, _ nsRange, _ *nsRange) objc.ID {
	host := cocoaHost(self)
	if host == nil || host.composition == "" {
		return 0
	}
	value := objc.ID(objc.GetClass("NSAttributedString")).Send(selector("alloc")).Send(
		selector("initWithString:"), nsString(host.composition),
	)
	return value.Send(selector("autorelease"))
}

func cocoaCharacterIndex(_ objc.ID, _ objc.SEL, _ nsPoint) uint { return 0 }

func cocoaFirstRect(self objc.ID, _ objc.SEL, _ nsRange, _ *nsRange) nsRect {
	host := cocoaHost(self)
	if host == nil || host.app.renderer.frame.Caret == nil {
		return nsRect{}
	}
	caret := host.app.renderer.frame.Caret
	bounds := objc.Send[nsRect](self, selector("bounds"))
	rect := nsRect{
		Origin: nsPoint{X: caret.X, Y: bounds.Size.Height - caret.Y - caret.Height},
		Size:   nsSize{Width: 1, Height: caret.Height},
	}
	windowRect := objc.Send[nsRect](self, selector("convertRect:toView:"), rect, objc.ID(0))
	return objc.Send[nsRect](self.Send(selector("window")), selector("convertRectToScreen:"), windowRect)
}

func cocoaDoCommand(_ objc.ID, _ objc.SEL, _ objc.SEL) {}

func cocoaWindowDidResize(self objc.ID, _ objc.SEL, _ objc.ID) {
	if host := cocoaHost(self); host != nil {
		content := host.contentSize()
		host.resize(content.Width, content.Height)
	}
}

func cocoaWindowDidChangeBacking(self objc.ID, _ objc.SEL, _ objc.ID) {
	if host := cocoaHost(self); host != nil {
		host.updateBackingScale()
		host.invalidate()
	}
}

func cocoaWindowDidChangeOcclusion(self objc.ID, _ objc.SEL, _ objc.ID) {
	if host := cocoaHost(self); host != nil && objc.Send[uint](host.window, selector("occlusionState"))&(1<<1) != 0 {
		host.invalidate()
	}
}

func cocoaWindowDidBecomeKey(self objc.ID, _ objc.SEL, _ objc.ID) {
	if host := cocoaHost(self); host != nil {
		host.invalidate()
		host.presentScheduledFrame()
	}
}

func cocoaWindowDidResignKey(self objc.ID, _ objc.SEL, _ objc.ID) {
	if host := cocoaHost(self); host != nil && host.app != nil && host.app.nativeEnabled && host.app.nativeUI != nil {
		host.app.nativeUI.Pointer(nil, "pointerup", -1, -1)
		host.invalidate()
	}
}

func cocoaWindowWillClose(self objc.ID, _ objc.SEL, _ objc.ID) {
	host := cocoaHost(self)
	if host == nil {
		return
	}
	if host.primary && host.app.process != nil && host.app.process.sessionCount() > 1 {
		_ = host.app.process.quit()
		return
	}
	// closeWindow may have already removed the session and notified JS; only
	// dispatch when this close still came from the title-bar / AppKit path.
	if host.app.process != nil && host.app.process.lookup(host.app.windowID) != nil {
		host.app.process.dispatchWindowClose(host.app.windowID)
	}
	host.close()
	if !host.primary {
		host.teardownSurface()
	}
}

func cocoaTerminateAfterLastWindow(_ objc.ID, _ objc.SEL, _ objc.ID) bool { return true }

func cocoaAnimationFrame(self objc.ID, _ objc.SEL, timer objc.ID) {
	host := cocoaHost(self)
	if host == nil {
		return
	}
	number := timer.Send(selector("userInfo"))
	id := int(objc.Send[int32](number, selector("intValue")))
	delete(host.timers, id)
	if err := host.app.runAnimationFrame(id); err != nil {
		host.fatal("dispatch animation frame", err)
	}
}

func cocoaTimerFire(self objc.ID, _ objc.SEL, timer objc.ID) {
	host := cocoaHost(self)
	if host == nil {
		return
	}
	number := timer.Send(selector("userInfo"))
	id := int(objc.Send[int32](number, selector("intValue")))
	delete(host.jsTimers, id)
	if err := host.app.runTimer(id); err != nil {
		host.fatal("dispatch timer", err)
	}
}

func cocoaPresentFrame(self objc.ID, _ objc.SEL, _ objc.ID) {
	if host := cocoaHost(self); host != nil {
		host.presentScheduledFrame()
	}
}

func cocoaDrawableReady(self objc.ID, _ objc.SEL) {
	if host := cocoaHost(self); host != nil && !host.closed && host.gpu != nil && host.gpu.awaitingDrawable.Load() {
		host.invalidate()
	}
}

func cocoaNativeResults(self objc.ID, _ objc.SEL) {
	if host := cocoaHost(self); host != nil && !host.closed {
		// Queue / settle promises only. Lifecycle runs on a later
		// vuedrawLifecycle turn (mygo postMain), not inside this callback.
		if err := host.app.processNativeResults(); err != nil {
			log.Printf("process native result: %v", err)
		}
	}
}

func cocoaLifecycle(self objc.ID, _ objc.SEL) {
	// mygo postMain drain: until empty on the process wake turn (not inside
	// vuedrawNativeResults / mouse handlers).
	if host := cocoaHost(self); host != nil && host.app != nil && host.app.process != nil {
		host.app.process.drainLifecycle()
	}
}

func cocoaReload(self objc.ID, _ objc.SEL) {
	host := cocoaHost(self)
	if host == nil || host.closed {
		return
	}
	select {
	case source := <-host.reloadPending:
		if err := host.app.reloadFromSource(source); err != nil {
			log.Printf("reload: %v", err)
		}
	default:
	}
}
