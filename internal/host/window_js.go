//go:build js

package host

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"syscall/js"
	"time"

	"github.com/dop251/goja"
)

func platformReduceMotion() bool { return false }

// RunBrowserApp evaluates the bundle and mounts it onto the canvas with
// the given DOM id. Any number of applications can run side by side, each
// with its own goja runtime and canvas. Drawing goes through the page's
// vuedrawPresent(canvasID, frameJSON); text measures via vuedrawMeasureRuns.
func RunBrowserApp(canvasID, source string) error {
	app, err := newApplicationFromSource(canvasID+".js", source)
	if err != nil {
		return err
	}
	app.browserCanvasID = canvasID
	return runNativeWindow(app)
}

type browserSurface struct {
	app          *application
	started      time.Time
	canvasID     string
	canvas       js.Value
	framePending bool
	frameDirty   bool
}

func oneShotBrowserCallback(callback func()) js.Func {
	var fn js.Func
	fn = js.FuncOf(func(js.Value, []js.Value) any {
		defer fn.Release()
		callback()
		return nil
	})
	return fn
}

func runNativeWindow(app *application) error {
	canvasID := app.browserCanvasID
	newWindowProcess(app, app.bundleName, app.bundleSource)
	surface := &browserSurface{app: app, started: time.Now(), canvasID: canvasID}
	app.nativeSurface = surface
	app.invalidate = surface.invalidate
	app.scheduleFrame = surface.scheduleFrame
	app.cancelFrame = func(int) {}
	app.scheduleTimer = surface.scheduleTimer
	app.cancelTimer = func(int) {}
	app.frameTimestamp = func() float64 {
		return float64(time.Since(surface.started).Microseconds()) / 1000
	}
	app.native.notify = func() {
		// notify can fire inside a goja call stack; drain on a later turn.
		js.Global().Call("setTimeout", oneShotBrowserCallback(func() {
			if err := app.processNativeResults(); err != nil {
				log.Printf("process native results: %v", err)
			}
		}), 0)
	}

	canvas := js.Global().Get("document").Call("getElementById", canvasID)
	if canvas.IsNull() || canvas.IsUndefined() {
		return fmt.Errorf("page has no canvas with id %q", canvasID)
	}
	surface.canvas = canvas
	// Browser presenter replays canvas recordings; skip host raster→image.
	app.renderer.presentCanvasOps = true
	canvas.Set("tabIndex", 0)
	canvas.Get("style").Set("outline", "none")
	surface.resizeCanvas()
	surface.bindPointerEvents()
	surface.bindWheelEvents()
	surface.bindKeyEvents()
	js.Global().Call("addEventListener", "resize", js.FuncOf(func(js.Value, []js.Value) any {
		if surface.canvas.Get("isConnected").Bool() {
			surface.resizeCanvas()
		}
		return nil
	}))
	app.flushPendingTimers()
	app.flushPendingFrames()
	app.native.notify()
	surface.invalidate()
	return nil
}

// resizeCanvas sizes the CSS box and the device-pixel backing store.
// Layout/hit-testing stay in CSS pixels; the presenter scales by DPR.
func (s *browserSurface) resizeCanvas() {
	width := s.canvas.Get("clientWidth").Float()
	height := s.canvas.Get("clientHeight").Float()
	if width <= 0 || height <= 0 {
		return
	}
	dpr := js.Global().Get("devicePixelRatio").Float()
	if dpr <= 0 {
		dpr = 1
	}
	s.canvas.Set("width", int(math.Round(width*dpr)))
	s.canvas.Set("height", int(math.Round(height*dpr)))
	s.canvas.Get("style").Set("width", fmt.Sprintf("%.0fpx", width))
	s.canvas.Get("style").Set("height", fmt.Sprintf("%.0fpx", height))
	app := s.app
	app.renderer.viewport = size{Width: width, Height: height}
	if app.nativeEnabled {
		if err := app.renderNative(); err != nil {
			log.Printf("resize native UI: %v", err)
		}
		s.invalidate()
	} else if app.resize != nil {
		if _, err := app.resize(goja.Undefined()); err != nil {
			log.Printf("resize JavaScript application: %v", err)
		}
	}
}

func (s *browserSurface) invalidate() {
	if s.framePending {
		s.frameDirty = true
		return
	}
	s.framePending = true
	js.Global().Call("requestAnimationFrame", oneShotBrowserCallback(func() {
		s.framePending = false
		presentAgain := s.frameDirty
		s.frameDirty = false
		frame := s.app.renderer.frame
		data, err := json.Marshal(frame)
		if err != nil {
			log.Printf("marshal frame: %v", err)
			return
		}
		js.Global().Call("vuedrawPresent", s.canvasID, string(data))
		if presentAgain {
			s.invalidate()
		}
	}))
}

func (s *browserSurface) scheduleFrame(id int) {
	js.Global().Call("requestAnimationFrame", oneShotBrowserCallback(func() {
		if err := s.app.runAnimationFrame(id); err != nil {
			log.Printf("animation frame: %v", err)
		}
	}))
}

func (s *browserSurface) scheduleTimer(id int, ms float64) {
	if ms < 0 {
		ms = 0
	}
	js.Global().Call("setTimeout", oneShotBrowserCallback(func() {
		if err := s.app.runTimer(id); err != nil {
			log.Printf("timer: %v", err)
		}
	}), int(ms))
}

func (s *browserSurface) eventPosition(event js.Value) (float64, float64) {
	rect := s.canvas.Call("getBoundingClientRect")
	x := event.Get("clientX").Float() - rect.Get("left").Float()
	y := event.Get("clientY").Float() - rect.Get("top").Float()
	return x, y
}

func (s *browserSurface) bindPointerEvents() {
	for _, eventType := range []string{"pointermove", "pointerdown", "pointerup"} {
		s.canvas.Call("addEventListener", eventType, js.FuncOf(func(_ js.Value, args []js.Value) any {
			x, y := s.eventPosition(args[0])
			if eventType == "pointerdown" {
				options := js.Global().Get("Object").New()
				options.Set("preventScroll", true)
				s.canvas.Call("focus", options)
			}
			s.app.dispatchBrowserPointer(eventType, x, y)
			if eventType == "pointerup" {
				s.app.dispatchBrowserPointer("click", x, y)
			}
			return nil
		}))
	}
}

func (s *browserSurface) bindKeyEvents() {
	s.canvas.Call("addEventListener", "keydown", js.FuncOf(func(_ js.Value, args []js.Value) any {
		event := args[0]
		if _, err := s.app.keyDown(
			goja.Undefined(),
			s.app.js.ToValue(event.Get("key").String()),
			s.app.js.ToValue(event.Get("ctrlKey").Bool()),
			s.app.js.ToValue(event.Get("metaKey").Bool()),
			s.app.js.ToValue(event.Get("shiftKey").Bool()),
		); err != nil {
			log.Printf("dispatch key event: %v", err)
		}
		return nil
	}))
}

func (s *browserSurface) bindWheelEvents() {
	opts := js.Global().Get("Object").New()
	opts.Set("passive", false)
	s.canvas.Call("addEventListener", "wheel", js.FuncOf(func(_ js.Value, args []js.Value) any {
		event := args[0]
		event.Call("preventDefault")
		if !s.app.nativeEnabled {
			return nil
		}
		x, y := s.eventPosition(event)
		delta, immediate, ok := browserWheelIntent(
			event.Get("deltaX").Float(),
			event.Get("deltaY").Float(),
			event.Get("deltaMode").Int(),
			s.canvas.Get("clientHeight").Float(),
			event.Get("ctrlKey").Bool(),
		)
		if !ok {
			return nil
		}
		box := s.app.nativeUI.HitTest(x, y)
		if immediate {
			s.app.nativeUI.WheelImmediate(box, delta)
		} else {
			s.app.nativeUI.Wheel(box, delta)
		}
		return nil
	}), opts)
}

func (app *application) dispatchBrowserPointer(eventType string, x, y float64) {
	target := 0
	textOffset := -1
	if app.nativeEnabled {
		box := app.nativeUI.HitTest(x, y)
		if box != nil {
			target = box.Node.ID
		}
		if offset, ok := app.nativeUI.InputPointerOffset(box, eventType, x, y); ok {
			textOffset = offset
		} else if eventType == "click" || eventType == "pointerdown" {
			if offset, ok := app.nativeUI.TextPointerOffset(box, x, y); ok {
				textOffset = offset
			}
		}
		app.nativeUI.Pointer(box, eventType, x, y)
		if eventType == "click" && app.nativeUI.ConsumeTextSelectionClick() {
			return
		}
	}
	if _, err := app.dispatchPointer(
		goja.Undefined(), app.js.ToValue(eventType), app.js.ToValue(int(x)),
		app.js.ToValue(int(y)), app.js.ToValue(target), app.js.ToValue(textOffset), app.js.ToValue(1),
	); err != nil {
		log.Printf("dispatch pointer event: %v", err)
	}
}
