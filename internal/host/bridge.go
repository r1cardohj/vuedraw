package host

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/dop251/goja"
	vuedrawnative "github.com/r1cardohj/vuedraw/native"
)

type windowConfiguration struct {
	Title  *string `json:"title"`
	Width  *int    `json:"width"`
	Height *int    `json:"height"`
}

type application struct {
	js              *goja.Runtime
	dispatchPointer goja.Callable
	keyDown         goja.Callable
	textInput       goja.Callable
	resize          goja.Callable
	renderer        *renderer
	invalidate      func()
	reloadChannel   <-chan string
	native          *nativeBridgeState
	commands        *vuedrawnative.Registry
	config          Config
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
	app := &application{renderer: renderer, invalidate: func() {}, native: newNativeBridgeState(), commands: vuedrawnative.NewRegistry(), config: config}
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
	if config.Title != nil && app.config.Title == "" {
		app.config.Title = *config.Title
	}
	return nil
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
	if err := native.Set("invoke", func(call goja.FunctionCall) goja.Value {
		return app.invokeNative(call.Argument(0).String(), call.Argument(1).String())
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
