package host

import (
	"context"
	"encoding/json"
	"runtime"

	"github.com/dop251/goja"
	vuedrawnative "github.com/r1cardohj/vuedraw/native"
)

type pendingNativeInvoke struct {
	resolve func(reason interface{}) error
	reject  func(reason interface{}) error
}

type nativeInvokeResult struct {
	id     uint64
	result string
	err    error
}

type nativeBridgeState struct {
	nextID  uint64
	pending map[uint64]pendingNativeInvoke
	results chan nativeInvokeResult
	notify  func()
}

func newNativeBridgeState() *nativeBridgeState {
	return &nativeBridgeState{
		pending: make(map[uint64]pendingNativeInvoke),
		results: make(chan nativeInvokeResult, 64),
		notify:  func() {},
	}
}

func (app *application) invokeNative(method, payload string) goja.Value {
	promise, resolve, reject := app.js.NewPromise()
	state := app.native
	state.nextID++
	id := state.nextID
	state.pending[id] = pendingNativeInvoke{resolve: resolve, reject: reject}
	go func() {
		result, err := app.executeNativeMethod(method, payload)
		state.results <- nativeInvokeResult{id: id, result: result, err: err}
		state.notify()
	}()
	return app.js.ToValue(promise)
}

func (app *application) completeNativeResult(result nativeInvokeResult) {
	pending, ok := app.native.pending[result.id]
	if !ok {
		return
	}
	delete(app.native.pending, result.id)
	if result.err != nil {
		_ = pending.reject(result.err.Error())
	} else {
		_ = pending.resolve(result.result)
	}
}

func (app *application) processNativeResults() error {
	for {
		select {
		case result := <-app.native.results:
			app.completeNativeResult(result)
		default:
			_, err := app.js.RunString("")
			return err
		}
	}
}

func nativeStringCommand(handler func(string) (string, error)) vuedrawnative.Handler {
	return func(ctx context.Context, payload json.RawMessage) (json.RawMessage, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		result, err := handler(string(payload))
		return json.RawMessage(result), err
	}
}

func (app *application) registerNativeCommands() {
	app.commands.MustRegister("os.getInfo", nativeStringCommand(func(string) (string, error) {
		encoded, err := json.Marshal(map[string]string{
			"platform":     runtime.GOOS,
			"architecture": runtime.GOARCH,
		})
		return string(encoded), err
	}))
	for _, method := range []string{"fs.readFile", "fs.writeFile", "fs.readDirectory", "fs.mkdir", "fs.remove", "fs.exists"} {
		method := method
		app.commands.MustRegister(method, nativeStringCommand(func(payload string) (string, error) {
			return executeNativeFileMethod(method, payload)
		}))
	}
	app.commands.MustRegister("http.fetch", nativeStringCommand(executeNativeFetch))
	commands := app.config.Commands
	if commands == nil {
		commands = vuedrawnative.Default
	}
	if err := app.commands.Merge(commands); err != nil {
		panic(err)
	}
}

func (app *application) executeNativeMethod(method, payload string) (string, error) {
	result, err := app.commands.Invoke(context.Background(), method, json.RawMessage(payload))
	return string(result), err
}
