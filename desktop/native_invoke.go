package main

import (
	"encoding/json"
	"fmt"
	"runtime"

	"github.com/dop251/goja"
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

func (app *application) executeNativeMethod(method, payload string) (string, error) {
	switch method {
	case "fs.readFile", "fs.writeFile", "fs.readDirectory", "fs.mkdir", "fs.remove", "fs.exists":
		return executeNativeFileMethod(method, payload)
	case "http.fetch":
		return executeNativeFetch(payload)
	case "os.getInfo":
		encoded, err := json.Marshal(map[string]string{
			"platform":     runtime.GOOS,
			"architecture": runtime.GOARCH,
		})
		return string(encoded), err
	default:
		return "", fmt.Errorf("unknown native method %q", method)
	}
}
