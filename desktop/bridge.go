package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"

	"github.com/dop251/goja"
)

//go:embed assets/counter.js
var counterBundle string

type application struct {
	js            *goja.Runtime
	dispatchClick goja.Callable
	resize        goja.Callable
	renderer      *renderer
	invalidate    func()
}

func newApplication() (*application, error) {
	renderer, err := newRenderer()
	if err != nil {
		return nil, err
	}
	app := &application{renderer: renderer, invalidate: func() {}}
	if err := app.initializeJavaScript(); err != nil {
		return nil, err
	}
	return app, nil
}

func (app *application) initializeJavaScript() error {
	runtime := goja.New()
	app.js = runtime
	native := runtime.NewObject()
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
	if err := runtime.Set("__vuedrawNative", native); err != nil {
		return err
	}
	if _, err := runtime.RunScript("counter.js", counterBundle); err != nil {
		return fmt.Errorf("evaluate Vue bundle: %w", err)
	}

	desktop := runtime.Get("__vuedrawDesktop").ToObject(runtime)
	dispatchClick, ok := goja.AssertFunction(desktop.Get("dispatchClick"))
	if !ok {
		return fmt.Errorf("missing desktop click dispatcher")
	}
	resize, ok := goja.AssertFunction(desktop.Get("resize"))
	if !ok {
		return fmt.Errorf("missing desktop resize handler")
	}
	app.dispatchClick = dispatchClick
	app.resize = resize
	return nil
}
