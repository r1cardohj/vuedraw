package host

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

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
	js                    jsRuntime
	dispatchPointer       jsCallable
	wheel                 jsCallable
	keyDown               jsCallable
	textInput             jsCallable
	resize                jsCallable
	layout                jsCallable
	transitionEnd         jsCallable
	dragEvent             jsCallable
	accessibilityAction   jsCallable
	menuClick             jsCallable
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
	animationFrames       map[int]jsCallable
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
	timerCallbacks        map[int]jsCallable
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
		animationFrames: make(map[int]jsCallable), animationNextID: 1,
		timerCallbacks: make(map[int]jsCallable), timerNextID: 1,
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

func (app *application) requestAnimationFrame(callback jsCallable) (int, error) {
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
	return callJS(callback, timestamp)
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
	return callJS(callback)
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
