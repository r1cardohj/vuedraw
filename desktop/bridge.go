package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/dop251/goja"
)

type application struct {
	js              *goja.Runtime
	dispatchPointer goja.Callable
	keyDown         goja.Callable
	textInput       goja.Callable
	resize          goja.Callable
	renderer        *renderer
	invalidate      func()
	reloadChannel   <-chan string
}

func newApplication(bundlePath string) (*application, error) {
	bundle, err := os.ReadFile(bundlePath)
	if err != nil {
		return nil, fmt.Errorf("read application bundle %q: %w", bundlePath, err)
	}
	return newApplicationFromSource(bundlePath, string(bundle))
}

func newApplicationFromSource(bundleName, bundle string) (*application, error) {
	renderer, err := newRenderer()
	if err != nil {
		return nil, err
	}
	app := &application{renderer: renderer, invalidate: func() {}}
	if err := app.initializeJavaScript(bundleName, bundle); err != nil {
		return nil, err
	}
	return app, nil
}

func (app *application) initializeJavaScript(bundleName, bundle string) error {
	runtime := goja.New()
	app.js = runtime

	// Load Vue shared utilities first, then the HMR runtime.
	sharedPath := filepath.Join(filepath.Dir(bundleName), "..", "..", "..", "..", "node_modules", "@vue", "shared", "dist", "shared.cjs.js")
	if sharedSource, err := os.ReadFile(sharedPath); err == nil {
		wrapped := fmt.Sprintf(`(function(exports, require, module) { %s })(moduleExports, function(){}, {exports: moduleExports})`, string(sharedSource))
		runtime.Set("moduleExports", runtime.NewObject())
		if _, err := runtime.RunScript("shared.cjs.js", wrapped); err != nil {
			log.Printf("hmr: load vue shared: %v", err)
		}
	}
	hmrPath := filepath.Join(filepath.Dir(bundleName), "..", "..", "..", "..", "node_modules", "@vue", "runtime-core", "dist", "runtime-core.cjs.js")
	if hmrSource, err := os.ReadFile(hmrPath); err == nil {
		wrapped := fmt.Sprintf(`(function(exports, require, module) { %s })(moduleExports, function(){ return moduleExports }, {exports: moduleExports})`, string(hmrSource))
		if _, err := runtime.RunScript("runtime-core.cjs.js", wrapped); err != nil {
			log.Printf("hmr: load vue runtime: %v", err)
		}
	}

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
	app.keyDown = keyDown
	app.textInput = textInput
	app.resize = resize
	return nil
}
