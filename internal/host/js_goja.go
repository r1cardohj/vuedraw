//go:build !moejs

package host

import (
	"fmt"

	"github.com/dop251/goja"
)

type jsRuntime = *goja.Runtime

func newJSRuntime() jsRuntime {
	return goja.New()
}

func (app *application) jsSet(name string, value any) error {
	return app.js.Set(name, value)
}

func (app *application) jsRunScript(name, source string) error {
	_, err := app.js.RunScript(name, source)
	return err
}

func (app *application) jsFlushMicrotasks() error {
	_, err := app.js.RunString("")
	return err
}

func (app *application) jsNewPromise() (promise any, resolve, reject func(reason any) error) {
	p, res, rej := app.js.NewPromise()
	return app.js.ToValue(p), res, rej
}

func (app *application) jsToValue(v any) any {
	return app.js.ToValue(v)
}

func (app *application) jsGlobal(name string) goja.Value {
	return app.js.Get(name)
}

func (app *application) jsGlobalString(name string) string {
	return app.js.Get(name).String()
}

func (app *application) jsGlobalFloat(name string) float64 {
	return app.js.Get(name).ToFloat()
}

func (app *application) jsGlobalBool(name string) bool {
	return app.js.Get(name).ToBoolean()
}

func (app *application) wrapJSFunction(value goja.Value) (jsCallable, bool) {
	fn, ok := goja.AssertFunction(value)
	if !ok {
		return nil, false
	}
	runtime := app.js
	return func(args ...any) error {
		values := make([]goja.Value, len(args))
		for i, arg := range args {
			values[i] = runtime.ToValue(arg)
		}
		_, err := fn(goja.Undefined(), values...)
		return err
	}, true
}

func (app *application) wrapJSFunctionValue(value any) (jsCallable, bool) {
	v, ok := value.(goja.Value)
	if !ok {
		return nil, false
	}
	return app.wrapJSFunction(v)
}

func gojaNativeObject(runtime *goja.Runtime, app *application) (*goja.Object, error) {
	native := runtime.NewObject()
	if err := native.Set("configureWindow", func(call goja.FunctionCall) goja.Value {
		if err := app.configureWindow(call.Argument(0).String()); err != nil {
			panic(runtime.ToValue(err.Error()))
		}
		return goja.Undefined()
	}); err != nil {
		return nil, err
	}
	if err := native.Set("requestAnimationFrame", func(call goja.FunctionCall) goja.Value {
		callback, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			panic(runtime.ToValue("requestAnimationFrame requires a callback"))
		}
		wrapped := func(args ...any) error {
			values := make([]goja.Value, len(args))
			for i, arg := range args {
				values[i] = runtime.ToValue(arg)
			}
			_, err := callback(goja.Undefined(), values...)
			return err
		}
		id, err := app.requestAnimationFrame(wrapped)
		if err != nil {
			panic(runtime.ToValue(err.Error()))
		}
		return runtime.ToValue(id)
	}); err != nil {
		return nil, err
	}
	if err := native.Set("cancelAnimationFrame", func(call goja.FunctionCall) goja.Value {
		app.cancelAnimationFrame(int(call.Argument(0).ToInteger()))
		return goja.Undefined()
	}); err != nil {
		return nil, err
	}
	if err := native.Set("reduceMotion", func() bool {
		return app.nativeUI.ReduceMotion()
	}); err != nil {
		return nil, err
	}
	if err := native.Set("dragTo", func(call goja.FunctionCall) goja.Value {
		app.nativeUI.DragTo(int(call.Argument(0).ToInteger()), call.Argument(1).ToFloat(), call.Argument(2).ToFloat())
		return goja.Undefined()
	}); err != nil {
		return nil, err
	}
	if err := native.Set("setTimeout", func(call goja.FunctionCall) goja.Value {
		callback, ok := goja.AssertFunction(call.Argument(1))
		if !ok {
			panic(runtime.ToValue("setTimeout requires a callback"))
		}
		wrapped := func(args ...any) error {
			_, err := callback(goja.Undefined())
			return err
		}
		app.timerNextID++
		id := app.timerNextID
		app.timerCallbacks[id] = wrapped
		if app.scheduleTimer != nil {
			app.scheduleTimer(id, call.Argument(0).ToFloat())
		} else {
			app.pendingTimers[id] = call.Argument(0).ToFloat()
		}
		return runtime.ToValue(id)
	}); err != nil {
		return nil, err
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
		return nil, err
	}
	if err := native.Set("setCanvas", func(call goja.FunctionCall) goja.Value {
		app.setCanvas(int(call.Argument(0).ToInteger()), call.Argument(1).String())
		return goja.Undefined()
	}); err != nil {
		return nil, err
	}
	if err := native.Set("renderTree", func(call goja.FunctionCall) goja.Value {
		if err := app.renderNativeTree(call.Argument(0).String()); err != nil {
			panic(runtime.ToValue(err.Error()))
		}
		app.invalidate()
		return goja.Undefined()
	}); err != nil {
		return nil, err
	}
	if err := native.Set("patchTree", func(call goja.FunctionCall) goja.Value {
		if err := app.patchNativeTree(call.Argument(0).String()); err != nil {
			panic(runtime.ToValue(err.Error()))
		}
		app.invalidate()
		return goja.Undefined()
	}); err != nil {
		return nil, err
	}
	if err := native.Set("getViewport", func() string {
		encoded, _ := jsonMarshal(app.renderer.viewport)
		return string(encoded)
	}); err != nil {
		return nil, err
	}
	if err := native.Set("measureText", func(call goja.FunctionCall) goja.Value {
		return runtime.ToValue(app.renderer.measureText(
			call.Argument(0).String(),
			call.Argument(1).ToFloat(),
			call.Argument(2).Export(),
		))
	}); err != nil {
		return nil, err
	}
	if err := native.Set("graphemeBoundaries", func(call goja.FunctionCall) goja.Value {
		encoded, _ := jsonMarshal(graphemeBoundaries(call.Argument(0).String()))
		return runtime.ToValue(string(encoded))
	}); err != nil {
		return nil, err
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
		return nil, err
	}
	if err := native.Set("render", func(call goja.FunctionCall) goja.Value {
		var frame renderFrame
		if err := jsonUnmarshal([]byte(call.Argument(0).String()), &frame); err != nil {
			panic(runtime.ToValue(err.Error()))
		}
		app.renderer.frame = frame
		app.invalidate()
		return goja.Undefined()
	}); err != nil {
		return nil, err
	}
	if err := native.Set("log", func(level string, message string) {
		hostLog(fmt.Sprintf("[js:%s] %s", level, message))
	}); err != nil {
		return nil, err
	}
	if err := native.Set("invoke", func(call goja.FunctionCall) goja.Value {
		return app.invokeNative(call.Argument(0).String(), call.Argument(1).String()).(goja.Value)
	}); err != nil {
		return nil, err
	}
	return native, nil
}

func (app *application) initializeJavaScript(bundleName, bundle string) error {
	runtime := newJSRuntime()
	app.js = runtime
	native, err := gojaNativeObject(runtime, app)
	if err != nil {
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
	var ok bool
	if app.dispatchPointer, ok = app.wrapJSFunction(desktop.Get("dispatchPointer")); !ok {
		return fmt.Errorf("missing desktop pointer dispatcher")
	}
	if app.wheel, ok = app.wrapJSFunction(desktop.Get("wheel")); !ok {
		return fmt.Errorf("missing desktop wheel handler")
	}
	if app.keyDown, ok = app.wrapJSFunction(desktop.Get("keyDown")); !ok {
		return fmt.Errorf("missing desktop key handler")
	}
	if app.textInput, ok = app.wrapJSFunction(desktop.Get("textInput")); !ok {
		return fmt.Errorf("missing desktop text input handler")
	}
	if app.resize, ok = app.wrapJSFunction(desktop.Get("resize")); !ok {
		return fmt.Errorf("missing desktop resize handler")
	}
	app.layout, _ = app.wrapJSFunction(desktop.Get("layout"))
	app.transitionEnd, _ = app.wrapJSFunction(desktop.Get("transitionEnd"))
	app.dragEvent, _ = app.wrapJSFunction(desktop.Get("dragEvent"))
	app.accessibilityAction, _ = app.wrapJSFunction(desktop.Get("accessibilityAction"))
	app.menuClick, _ = app.wrapJSFunction(desktop.Get("menuClick"))
	if app.nativeEnabled {
		return app.renderNative()
	}
	return nil
}
