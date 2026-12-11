package host

import (
	"fmt"
	"sync"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"
)

type jsRuntime = *moejs.Runtime

// Optional moejs JIT (default OFF):
//
//	go build -tags moejs_jit   # amd64/arm64; links the experimental JIT
//	MOEJS_JIT=1                # leave JIT on (moejs default once tagged)
//	MOEJS_JIT=0                # force interpreter even in a moejs_jit build
//
// Default CI / untagged builds use the pure-Go interpreter only
// (moejs.JITEnabled() == false). SetJIT must run before the first Runtime.
var configureMoejsOnce sync.Once

func newJSRuntime() jsRuntime {
	configureMoejsOnce.Do(func() {
		// moejs already applies MOEJS_JIT at process init when built with
		// -tags moejs_jit. Calling SetJIT here keeps the knob discoverable
		// from VueDraw and is a no-op in interpreter-only builds.
		switch getenvMoejsJIT() {
		case "0":
			moejs.SetJIT(false)
		case "1":
			moejs.SetJIT(true)
		}
	})
	return moejs.NewRuntime(moejs.Options{MutableIntrinsics: true})
}

func (app *application) jsGlobalObject() moejs.Value {
	return engine.ObjectValue(app.js.Realm().Global)
}

func (app *application) jsSet(name string, value any) error {
	return app.js.SetGlobal(name, value)
}

func (app *application) jsRunScript(name, source string) error {
	script, err := moejs.CompileScript(name, source)
	if err != nil {
		return err
	}
	_, err = app.js.RunScript(script)
	return err
}

func (app *application) jsFlushMicrotasks() error {
	// moejs drains promise jobs at the end of Call / CallFunction / settlers.
	return nil
}

func (app *application) jsNewPromise() (promise any, resolve, reject func(reason any) error) {
	p, res, rej := app.js.NewPromise()
	runtime := app.js
	return p, func(reason any) error {
		v, err := runtime.FromGo(reason)
		if err != nil {
			return err
		}
		return res(v)
	}, func(reason any) error {
		if errVal, ok := reason.(error); ok {
			if v, ok := runtime.ThrownValue(errVal); ok {
				return rej(v)
			}
		}
		v, err := runtime.FromGo(reason)
		if err != nil {
			return err
		}
		return rej(v)
	}
}

func (app *application) jsToValue(v any) any {
	out, err := app.js.FromGo(v)
	if err != nil {
		return moejs.Undefined()
	}
	return out
}

func (app *application) jsGlobal(name string) moejs.Value {
	v, err := app.js.Get(app.jsGlobalObject(), name)
	if err != nil {
		return moejs.Undefined()
	}
	return v
}

func (app *application) jsGlobalString(name string) string {
	v := app.jsGlobal(name)
	out, err := app.js.ToGo(v)
	if err != nil || out == nil {
		return v.String()
	}
	return fmt.Sprint(out)
}

func (app *application) jsGlobalFloat(name string) float64 {
	v := app.jsGlobal(name)
	out, err := app.js.ToGo(v)
	if err != nil {
		return 0
	}
	switch n := out.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	default:
		return 0
	}
}

func (app *application) jsGlobalBool(name string) bool {
	v := app.jsGlobal(name)
	out, err := app.js.ToGo(v)
	if err != nil {
		return false
	}
	b, _ := out.(bool)
	return b
}


func (app *application) jsGlobalInt(name string) int64 {
	return int64(app.jsGlobalFloat(name))
}

func (app *application) jsExport(name string) any {
	v := app.jsGlobal(name)
	if v.IsUndefined() || v.IsNull() {
		return nil
	}
	out, err := app.js.ToGo(v)
	if err != nil {
		return nil
	}
	return out
}

func (app *application) jsArray(name string) []any {
	out, _ := app.jsExport(name).([]any)
	return out
}

func (app *application) jsObject(name string) map[string]any {
	out, _ := app.jsExport(name).(map[string]any)
	return out
}

func (app *application) jsDefined(name string) bool {
	v := app.jsGlobal(name)
	return !v.IsUndefined() && !v.IsNull()
}

func asInt64(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	default:
		return 0
	}
}

func asString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func (app *application) wrapJSFunction(value moejs.Value) (jsCallable, bool) {
	if !engine.IsCallable(value) {
		return nil, false
	}
	runtime := app.js
	fn := value
	return func(args ...any) error {
		values := make([]moejs.Value, len(args))
		for i, arg := range args {
			v, err := runtime.FromGo(arg)
			if err != nil {
				return err
			}
			values[i] = v
		}
		_, err := runtime.CallFunction(fn, moejs.Undefined(), values...)
		return err
	}, true
}

func (app *application) wrapJSFunctionValue(value any) (jsCallable, bool) {
	v, ok := value.(moejs.Value)
	if !ok {
		return nil, false
	}
	return app.wrapJSFunction(v)
}

func moejsArgString(rt *moejs.Runtime, args []moejs.Value, i int) string {
	if i >= len(args) {
		return ""
	}
	out, err := rt.ToGo(args[i])
	if err != nil || out == nil {
		return args[i].String()
	}
	switch v := out.(type) {
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}

func moejsArgFloat(rt *moejs.Runtime, args []moejs.Value, i int) float64 {
	if i >= len(args) {
		return 0
	}
	out, err := rt.ToGo(args[i])
	if err != nil {
		return 0
	}
	switch n := out.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	default:
		return 0
	}
}

func moejsArgInt(rt *moejs.Runtime, args []moejs.Value, i int) int {
	return int(moejsArgFloat(rt, args, i))
}

func moejsArgExport(rt *moejs.Runtime, args []moejs.Value, i int) any {
	if i >= len(args) {
		return nil
	}
	out, err := rt.ToGo(args[i])
	if err != nil {
		return nil
	}
	return out
}

func (app *application) moejsNativeMap() map[string]any {
	rt := app.js
	return map[string]any{
		"configureWindow": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if err := app.configureWindow(moejsArgString(rt, args, 0)); err != nil {
				return moejs.Undefined(), err
			}
			return moejs.Undefined(), nil
		}),
		"requestAnimationFrame": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			callback := moejs.Arg(args, 0)
			if !engine.IsCallable(callback) {
				return moejs.Undefined(), fmt.Errorf("requestAnimationFrame requires a callback")
			}
			wrapped := func(callArgs ...any) error {
				values := make([]moejs.Value, len(callArgs))
				for i, arg := range callArgs {
					v, err := rt.FromGo(arg)
					if err != nil {
						return err
					}
					values[i] = v
				}
				_, err := rt.CallFunction(callback, moejs.Undefined(), values...)
				return err
			}
			id, err := app.requestAnimationFrame(wrapped)
			if err != nil {
				return moejs.Undefined(), err
			}
			return moejs.Int(int64(id)), nil
		}),
		"cancelAnimationFrame": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			app.cancelAnimationFrame(moejsArgInt(rt, args, 0))
			return moejs.Undefined(), nil
		}),
		"reduceMotion": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			return moejs.Bool(app.nativeUI.ReduceMotion()), nil
		}),
		"dragTo": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			app.nativeUI.DragTo(moejsArgInt(rt, args, 0), moejsArgFloat(rt, args, 1), moejsArgFloat(rt, args, 2))
			return moejs.Undefined(), nil
		}),
		"setTimeout": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			callback := moejs.Arg(args, 1)
			if !engine.IsCallable(callback) {
				return moejs.Undefined(), fmt.Errorf("setTimeout requires a callback")
			}
			wrapped := func(callArgs ...any) error {
				_, err := rt.CallFunction(callback, moejs.Undefined())
				return err
			}
			app.timerNextID++
			id := app.timerNextID
			app.timerCallbacks[id] = wrapped
			delay := moejsArgFloat(rt, args, 0)
			if app.scheduleTimer != nil {
				app.scheduleTimer(id, delay)
			} else {
				app.pendingTimers[id] = delay
			}
			return moejs.Int(int64(id)), nil
		}),
		"clearTimeout": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			id := moejsArgInt(rt, args, 0)
			delete(app.timerCallbacks, id)
			delete(app.pendingTimers, id)
			if app.cancelTimer != nil {
				app.cancelTimer(id)
			}
			return moejs.Undefined(), nil
		}),
		"setCanvas": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			app.setCanvas(moejsArgInt(rt, args, 0), moejsArgString(rt, args, 1))
			return moejs.Undefined(), nil
		}),
		"renderTree": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if err := app.renderNativeTree(moejsArgString(rt, args, 0)); err != nil {
				return moejs.Undefined(), err
			}
			app.invalidate()
			return moejs.Undefined(), nil
		}),
		"patchTree": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if err := app.patchNativeTree(moejsArgString(rt, args, 0)); err != nil {
				return moejs.Undefined(), err
			}
			app.invalidate()
			return moejs.Undefined(), nil
		}),
		"getViewport": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			encoded, _ := jsonMarshal(app.renderer.viewport)
			return moejs.String(string(encoded)), nil
		}),
		"measureText": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			return moejs.String(app.renderer.measureText(
				moejsArgString(rt, args, 0),
				moejsArgFloat(rt, args, 1),
				moejsArgExport(rt, args, 2),
			)), nil
		}),
		"graphemeBoundaries": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			encoded, _ := jsonMarshal(graphemeBoundaries(moejsArgString(rt, args, 0)))
			return moejs.String(string(encoded)), nil
		}),
		"textareaNavigate": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			return moejs.String(app.renderer.textareaNavigate(
				moejsArgString(rt, args, 0),
				moejsArgInt(rt, args, 1),
				moejsArgString(rt, args, 2),
				moejsArgFloat(rt, args, 3),
				moejsArgFloat(rt, args, 4),
				moejsArgFloat(rt, args, 5),
				moejsArgExport(rt, args, 6),
				moejsArgFloat(rt, args, 7),
			)), nil
		}),
		"render": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			var frame renderFrame
			if err := jsonUnmarshal([]byte(moejsArgString(rt, args, 0)), &frame); err != nil {
				return moejs.Undefined(), err
			}
			app.renderer.frame = frame
			app.invalidate()
			return moejs.Undefined(), nil
		}),
		"log": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			hostLog(fmt.Sprintf("[js:%s] %s", moejsArgString(rt, args, 0), moejsArgString(rt, args, 1)))
			return moejs.Undefined(), nil
		}),
		"invoke": moejs.NativeFunc(func(r *moejs.Realm, this moejs.Value, args []moejs.Value) (moejs.Value, error) {
			return app.invokeNative(moejsArgString(rt, args, 0), moejsArgString(rt, args, 1)).(moejs.Value), nil
		}),
	}
}

func (app *application) initializeJavaScript(bundleName, bundle string) error {
	runtime := newJSRuntime()
	app.js = runtime
	if err := runtime.SetGlobal("__vuedrawNative", app.moejsNativeMap()); err != nil {
		return err
	}
	windowID := "primary"
	if app.config.Secondary {
		windowID = "secondary"
	}
	if err := runtime.SetGlobal("__vuedrawWindowId", windowID); err != nil {
		return err
	}
	if err := app.jsRunScript(bundleName, bundle); err != nil {
		return fmt.Errorf("evaluate application bundle: %w", err)
	}

	desktop := app.jsGlobal("__vuedrawDesktop")
	if desktop.IsUndefined() || desktop.IsNull() {
		return fmt.Errorf("missing desktop global")
	}
	var ok bool
	dispatch, err := runtime.Get(desktop, "dispatchPointer")
	if err != nil {
		return fmt.Errorf("missing desktop pointer dispatcher: %w", err)
	}
	if app.dispatchPointer, ok = app.wrapJSFunction(dispatch); !ok {
		return fmt.Errorf("missing desktop pointer dispatcher")
	}
	wheel, err := runtime.Get(desktop, "wheel")
	if err != nil {
		return fmt.Errorf("missing desktop wheel handler: %w", err)
	}
	if app.wheel, ok = app.wrapJSFunction(wheel); !ok {
		return fmt.Errorf("missing desktop wheel handler")
	}
	keyDown, err := runtime.Get(desktop, "keyDown")
	if err != nil {
		return fmt.Errorf("missing desktop key handler: %w", err)
	}
	if app.keyDown, ok = app.wrapJSFunction(keyDown); !ok {
		return fmt.Errorf("missing desktop key handler")
	}
	textInput, err := runtime.Get(desktop, "textInput")
	if err != nil {
		return fmt.Errorf("missing desktop text input handler: %w", err)
	}
	if app.textInput, ok = app.wrapJSFunction(textInput); !ok {
		return fmt.Errorf("missing desktop text input handler")
	}
	resize, err := runtime.Get(desktop, "resize")
	if err != nil {
		return fmt.Errorf("missing desktop resize handler: %w", err)
	}
	if app.resize, ok = app.wrapJSFunction(resize); !ok {
		return fmt.Errorf("missing desktop resize handler")
	}
	if layout, err := runtime.Get(desktop, "layout"); err == nil {
		app.layout, _ = app.wrapJSFunction(layout)
	}
	if transitionEnd, err := runtime.Get(desktop, "transitionEnd"); err == nil {
		app.transitionEnd, _ = app.wrapJSFunction(transitionEnd)
	}
	if dragEvent, err := runtime.Get(desktop, "dragEvent"); err == nil {
		app.dragEvent, _ = app.wrapJSFunction(dragEvent)
	}
	if accessibilityAction, err := runtime.Get(desktop, "accessibilityAction"); err == nil {
		app.accessibilityAction, _ = app.wrapJSFunction(accessibilityAction)
	}
	if menuClick, err := runtime.Get(desktop, "menuClick"); err == nil {
		app.menuClick, _ = app.wrapJSFunction(menuClick)
	}
	if app.nativeEnabled {
		return app.renderNative()
	}
	return nil
}
