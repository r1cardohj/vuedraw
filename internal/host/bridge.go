package host

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/dop251/goja"
	"github.com/r1cardohj/vuedraw/internal/ui"
	vuedrawnative "github.com/r1cardohj/vuedraw/native"
)

type windowConfiguration struct {
	Title     *string `json:"title"`
	Width     *int    `json:"width"`
	Height    *int    `json:"height"`
	MinWidth  *int    `json:"minWidth"`
	MinHeight *int    `json:"minHeight"`
	Resizable *bool   `json:"resizable"`
	Native    *struct {
		Features []string `json:"features"`
	} `json:"native"`
}

type application struct {
	js                    *goja.Runtime
	dispatchPointer       goja.Callable
	wheel                 goja.Callable
	keyDown               goja.Callable
	textInput             goja.Callable
	resize                goja.Callable
	layout                goja.Callable
	transitionEnd         goja.Callable
	dragEvent             goja.Callable
	accessibilityAction   goja.Callable
	menuClick             goja.Callable
	renderer              *renderer
	invalidate            func()
	reloadChannel         <-chan string
	native                *nativeBridgeState
	commands              *vuedrawnative.Registry
	config                Config
	process               *windowProcess
	windowID              string
	bundleName            string
	bundleSource          string
	nativeSurface         any    // *nativeWindow on desktop platforms
	browserCanvasID       string // js/wasm only
	animationFrames       map[int]goja.Callable
	animationNextID       int
	scheduleFrame         func(int)
	cancelFrame           func(int)
	frameTimestamp        func() float64
	writeClipboard        func(string) error
	showNativeWindow      func() error
	quitNativeApp         func() error
	dialogOwner           uintptr // HWND on Windows; unused elsewhere
	applyNativeMenu       func([]menuItem) error
	pendingMenu           []menuItem
	menuCommandIDs        map[uint16]string
	nativeTray            nativeTrayController
	pendingTray           *trayOptions
	pendingTrayMenu       []menuItem
	trayCommandIDs        map[uint16]string
	nativeUI              *ui.Engine
	nativeRoots           []*ui.Node
	nativeNodes           map[int]*ui.Node
	nativeEnabled         bool
	nativeFocusedID       int
	nativeFocusVisibleID  int
	nativeLayouts         map[int]nativeLayoutSignature
	nativeAnimationFrames map[int]func(float64)
	timerCallbacks        map[int]goja.Callable
	timerNextID           int
	pendingTimers         map[int]float64
	pendingFrames         map[int]struct{}
	scheduleTimer         func(int, float64)
	cancelTimer           func(int)
	nativeFeatures        map[string]bool
	nativeFeaturesSet     bool
	canvasPayloads        map[int]string
	// layoutDirty forces layout work; paintOnly allows RenderPaint when
	// layout stayed clean across the latest patchTree. dirtyIDs lists
	// layout-dirty node ids for RenderPartial.
	layoutDirty bool
	paintOnly   bool
	dirtyIDs    []int
	// uiDrainDepth tracks nested processNativeResults. Invokes queued while
	// draining must not assume the outer loop already saw them — the drain
	// loop rechecks after promise flushes, and notify() is still posted.
	uiDrainDepth int
}

func newApplication(bundlePath string) (*application, error) {
	bundle, err := os.ReadFile(bundlePath)
	if err != nil {
		return nil, fmt.Errorf("read application bundle %q: %w", bundlePath, err)
	}
	return newApplicationFromSource(bundlePath, string(bundle))
}

func newApplicationFromSource(bundleName, bundle string) (*application, error) {
	return newApplicationConfigured(bundleName, bundle, Config{})
}

func newApplicationConfigured(bundleName, bundle string, config Config) (*application, error) {
	renderer, err := newRenderer()
	if err != nil {
		return nil, err
	}
	app := &application{
		renderer: renderer, invalidate: func() {}, native: newNativeBridgeState(), commands: vuedrawnative.NewRegistry(), config: config,
		canvasPayloads:  make(map[int]string),
		animationFrames: make(map[int]goja.Callable), animationNextID: 1,
		timerCallbacks: make(map[int]goja.Callable), timerNextID: 1,
		pendingTimers: make(map[int]float64), pendingFrames: make(map[int]struct{}),
	}
	app.nativeLayouts = make(map[int]nativeLayoutSignature)
	app.nativeAnimationFrames = make(map[int]func(float64))
	app.nativeFeatures = make(map[string]bool)
	renderer.repaint = func() { app.invalidate() }
	if config.NativeFeatures != nil {
		app.nativeFeaturesSet = true
		if err := app.setNativeFeatures(config.NativeFeatures); err != nil {
			return nil, err
		}
	}
	app.nativeUI = ui.NewEngine(nativeMeasurer{renderer: renderer})
	app.nativeUI.SetFrameScheduler(app.requestNativeAnimationFrame, app.cancelAnimationFrame, func() float64 {
		if app.frameTimestamp == nil {
			return 0
		}
		return app.frameTimestamp()
	})
	app.nativeUI.SetOnChange(func() {
		if err := app.renderNative(); err != nil {
			log.Printf("render native UI: %v", err)
		}
		app.invalidate()
	})
	app.nativeUI.SetReduceMotion(platformReduceMotion())
	app.bundleName = bundleName
	app.bundleSource = bundle
	app.registerNativeCommands()
	if err := app.initializeJavaScript(bundleName, bundle); err != nil {
		return nil, err
	}
	return app, nil
}

func (app *application) configureWindow(source string) error {
	var config windowConfiguration
	if err := json.Unmarshal([]byte(source), &config); err != nil {
		return fmt.Errorf("parse window configuration: %w", err)
	}
	if config.Width != nil {
		if *config.Width <= 0 {
			return fmt.Errorf("window width must be positive")
		}
		if app.config.Width == 0 {
			app.config.Width = *config.Width
		}
	}
	if config.Height != nil {
		if *config.Height <= 0 {
			return fmt.Errorf("window height must be positive")
		}
		if app.config.Height == 0 {
			app.config.Height = *config.Height
		}
	}
	if config.MinWidth != nil {
		if *config.MinWidth <= 0 {
			return fmt.Errorf("window minimum width must be positive")
		}
		if app.config.MinWidth == 0 {
			app.config.MinWidth = *config.MinWidth
		}
	}
	if config.MinHeight != nil {
		if *config.MinHeight <= 0 {
			return fmt.Errorf("window minimum height must be positive")
		}
		if app.config.MinHeight == 0 {
			app.config.MinHeight = *config.MinHeight
		}
	}
	if config.Resizable != nil && app.config.Resizable == nil {
		app.config.Resizable = config.Resizable
	}
	if config.Title != nil && app.config.Title == "" {
		app.config.Title = *config.Title
	}
	if config.Native != nil && !app.nativeFeaturesSet {
		if err := app.setNativeFeatures(config.Native.Features); err != nil {
			return err
		}
	}
	return nil
}

func (app *application) setNativeFeatures(features []string) error {
	if app.nativeFeatures == nil {
		app.nativeFeatures = make(map[string]bool)
	}
	clear(app.nativeFeatures)
	for _, feature := range features {
		switch feature {
		case "fs", "http", "markdown":
			app.nativeFeatures[feature] = true
		default:
			return fmt.Errorf("unknown native feature %q", feature)
		}
	}
	return nil
}

func (app *application) requestAnimationFrame(callback goja.Callable) (int, error) {
	id := app.animationNextID
	app.animationNextID++
	app.animationFrames[id] = callback
	if app.scheduleFrame != nil {
		app.scheduleFrame(id)
	} else {
		app.pendingFrames[id] = struct{}{}
	}
	return id, nil
}

func (app *application) cancelAnimationFrame(id int) {
	delete(app.animationFrames, id)
	delete(app.nativeAnimationFrames, id)
	delete(app.pendingFrames, id)
	if app.cancelFrame != nil {
		app.cancelFrame(id)
	}
}

func (app *application) runAnimationFrame(id int) error {
	if callback := app.nativeAnimationFrames[id]; callback != nil {
		delete(app.nativeAnimationFrames, id)
		timestamp := 0.0
		if app.frameTimestamp != nil {
			timestamp = app.frameTimestamp()
		}
		callback(timestamp)
		return nil
	}
	callback := app.animationFrames[id]
	if callback == nil {
		return nil
	}
	delete(app.animationFrames, id)
	timestamp := 0.0
	if app.frameTimestamp != nil {
		timestamp = app.frameTimestamp()
	}
	_, err := callback(goja.Undefined(), app.js.ToValue(timestamp))
	return err
}

func (app *application) cancelAnimationFrames() {
	for id := range app.animationFrames {
		app.cancelAnimationFrame(id)
	}
	for id := range app.nativeAnimationFrames {
		app.cancelAnimationFrame(id)
	}
}

func (app *application) runTimer(id int) error {
	callback := app.timerCallbacks[id]
	if callback == nil {
		return nil
	}
	delete(app.timerCallbacks, id)
	_, err := callback(goja.Undefined())
	return err
}

func (app *application) cancelTimers() {
	for id := range app.timerCallbacks {
		delete(app.timerCallbacks, id)
		if app.cancelTimer != nil {
			app.cancelTimer(id)
		}
	}
	for id := range app.pendingTimers {
		delete(app.pendingTimers, id)
	}
}

func (app *application) flushPendingTimers() {
	if app.scheduleTimer == nil {
		return
	}
	for id, ms := range app.pendingTimers {
		delete(app.pendingTimers, id)
		if _, ok := app.timerCallbacks[id]; ok {
			app.scheduleTimer(id, ms)
		}
	}
}

func (app *application) flushPendingFrames() {
	if app.scheduleFrame == nil {
		return
	}
	for id := range app.pendingFrames {
		delete(app.pendingFrames, id)
		_, jsCallback := app.animationFrames[id]
		_, nativeCallback := app.nativeAnimationFrames[id]
		if jsCallback || nativeCallback {
			app.scheduleFrame(id)
		}
	}
}

func (app *application) initializeJavaScript(bundleName, bundle string) error {
	runtime := goja.New()
	app.js = runtime
	native := runtime.NewObject()
	if err := native.Set("configureWindow", func(call goja.FunctionCall) goja.Value {
		if err := app.configureWindow(call.Argument(0).String()); err != nil {
			panic(runtime.ToValue(err.Error()))
		}
		return goja.Undefined()
	}); err != nil {
		return err
	}
	if err := native.Set("requestAnimationFrame", func(call goja.FunctionCall) goja.Value {
		callback, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			panic(runtime.ToValue("requestAnimationFrame requires a callback"))
		}
		id, err := app.requestAnimationFrame(callback)
		if err != nil {
			panic(runtime.ToValue(err.Error()))
		}
		return runtime.ToValue(id)
	}); err != nil {
		return err
	}
	if err := native.Set("cancelAnimationFrame", func(call goja.FunctionCall) goja.Value {
		app.cancelAnimationFrame(int(call.Argument(0).ToInteger()))
		return goja.Undefined()
	}); err != nil {
		return err
	}
	if err := native.Set("reduceMotion", func() bool {
		return app.nativeUI.ReduceMotion()
	}); err != nil {
		return err
	}
	if err := native.Set("dragTo", func(call goja.FunctionCall) goja.Value {
		app.nativeUI.DragTo(int(call.Argument(0).ToInteger()), call.Argument(1).ToFloat(), call.Argument(2).ToFloat())
		return goja.Undefined()
	}); err != nil {
		return err
	}
	if err := native.Set("setTimeout", func(call goja.FunctionCall) goja.Value {
		callback, ok := goja.AssertFunction(call.Argument(1))
		if !ok {
			panic(runtime.ToValue("setTimeout requires a callback"))
		}
		app.timerNextID++
		id := app.timerNextID
		app.timerCallbacks[id] = callback
		if app.scheduleTimer != nil {
			app.scheduleTimer(id, call.Argument(0).ToFloat())
		} else {
			app.pendingTimers[id] = call.Argument(0).ToFloat()
		}
		return runtime.ToValue(id)
	}); err != nil {
		return err
	}
	if err := native.Set("clearTimeout", func(call goja.FunctionCall) goja.Value {
		id := int(call.Argument(0).ToInteger())
		delete(app.timerCallbacks, id)
		delete(app.pendingTimers, id)
		if app.cancelTimer != nil {
			app.cancelTimer(id)
		}
		return goja.Undefined()
	}); err != nil {
		return err
	}
	if err := native.Set("setCanvas", func(call goja.FunctionCall) goja.Value {
		app.setCanvas(int(call.Argument(0).ToInteger()), call.Argument(1).String())
		return goja.Undefined()
	}); err != nil {
		return err
	}
	if err := native.Set("parseSvg", func(call goja.FunctionCall) goja.Value {
		id, w, h, err := parseSvg(call.Argument(0).String())
		if err != nil {
			panic(runtime.ToValue(err.Error()))
		}
		encoded, _ := json.Marshal(map[string]any{"id": id, "width": w, "height": h})
		return runtime.ToValue(string(encoded))
	}); err != nil {
		return err
	}
	if err := native.Set("renderTree", func(call goja.FunctionCall) goja.Value {
		if err := app.renderNativeTree(call.Argument(0).String()); err != nil {
			panic(runtime.ToValue(err.Error()))
		}
		app.invalidate()
		return goja.Undefined()
	}); err != nil {
		return err
	}
	if err := native.Set("patchTree", func(call goja.FunctionCall) goja.Value {
		if err := app.patchNativeTree(call.Argument(0).String()); err != nil {
			panic(runtime.ToValue(err.Error()))
		}
		app.invalidate()
		return goja.Undefined()
	}); err != nil {
		return err
	}
	if err := native.Set("getViewport", func() string {
		encoded, _ := json.Marshal(app.renderer.viewport)
		return string(encoded)
	}); err != nil {
		return err
	}
	if err := native.Set("measureText", func(call goja.FunctionCall) goja.Value {
		return runtime.ToValue(app.renderer.measureText(
			call.Argument(0).String(),
			call.Argument(1).ToFloat(),
			call.Argument(2).Export(),
		))
	}); err != nil {
		return err
	}
	if err := native.Set("graphemeBoundaries", func(call goja.FunctionCall) goja.Value {
		encoded, _ := json.Marshal(graphemeBoundaries(call.Argument(0).String()))
		return runtime.ToValue(string(encoded))
	}); err != nil {
		return err
	}
	if err := native.Set("textareaNavigate", func(call goja.FunctionCall) goja.Value {
		return runtime.ToValue(app.renderer.textareaNavigate(
			call.Argument(0).String(),
			int(call.Argument(1).ToInteger()),
			call.Argument(2).String(),
			call.Argument(3).ToFloat(),
			call.Argument(4).ToFloat(),
			call.Argument(5).ToFloat(),
			call.Argument(6).Export(),
			call.Argument(7).ToFloat(),
		))
	}); err != nil {
		return err
	}
	if err := native.Set("render", func(call goja.FunctionCall) goja.Value {
		var frame renderFrame
		if err := json.Unmarshal([]byte(call.Argument(0).String()), &frame); err != nil {
			panic(runtime.ToValue(err.Error()))
		}
		app.renderer.frame = frame
		app.invalidate()
		return goja.Undefined()
	}); err != nil {
		return err
	}
	if err := native.Set("log", func(level string, message string) {
		log.Printf("[js:%s] %s", level, message)
	}); err != nil {
		return err
	}
	if err := native.Set("invoke", func(call goja.FunctionCall) goja.Value {
		return app.invokeNative(call.Argument(0).String(), call.Argument(1).String())
	}); err != nil {
		return err
	}
	if err := runtime.Set("__vuedrawNative", native); err != nil {
		return err
	}
	windowID := "primary"
	if app.config.Secondary {
		windowID = "secondary"
	}
	if err := runtime.Set("__vuedrawWindowId", windowID); err != nil {
		return err
	}
	if _, err := runtime.RunScript(bundleName, bundle); err != nil {
		return fmt.Errorf("evaluate application bundle: %w", err)
	}

	desktopValue := runtime.Get("__vuedrawDesktop")
	if desktopValue == nil || goja.IsUndefined(desktopValue) || goja.IsNull(desktopValue) {
		return fmt.Errorf("missing desktop global")
	}
	desktop := desktopValue.ToObject(runtime)
	dispatchPointer, ok := goja.AssertFunction(desktop.Get("dispatchPointer"))
	if !ok {
		return fmt.Errorf("missing desktop pointer dispatcher")
	}
	wheel, ok := goja.AssertFunction(desktop.Get("wheel"))
	if !ok {
		return fmt.Errorf("missing desktop wheel handler")
	}
	keyDown, ok := goja.AssertFunction(desktop.Get("keyDown"))
	if !ok {
		return fmt.Errorf("missing desktop key handler")
	}
	textInput, ok := goja.AssertFunction(desktop.Get("textInput"))
	if !ok {
		return fmt.Errorf("missing desktop text input handler")
	}
	resize, ok := goja.AssertFunction(desktop.Get("resize"))
	if !ok {
		return fmt.Errorf("missing desktop resize handler")
	}
	app.dispatchPointer = dispatchPointer
	app.wheel = wheel
	app.keyDown = keyDown
	app.textInput = textInput
	app.resize = resize
	app.layout, _ = goja.AssertFunction(desktop.Get("layout"))
	app.transitionEnd, _ = goja.AssertFunction(desktop.Get("transitionEnd"))
	app.dragEvent, _ = goja.AssertFunction(desktop.Get("dragEvent"))
	app.accessibilityAction, _ = goja.AssertFunction(desktop.Get("accessibilityAction"))
	app.menuClick, _ = goja.AssertFunction(desktop.Get("menuClick"))
	if app.nativeEnabled {
		return app.renderNative()
	}
	return nil
}
