package host

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
	"strings"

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

func (app *application) registerNativeCommands() {
	app.commands.MustRegister("os.getInfo", vuedrawnative.StringHandler(func(string) (string, error) {
		encoded, err := json.Marshal(map[string]string{
			"platform":     runtime.GOOS,
			"architecture": runtime.GOARCH,
		})
		return string(encoded), err
	}))
	app.commands.MustRegister("os.openURL", vuedrawnative.StringHandler(func(payload string) (string, error) {
		var args struct {
			URL string `json:"url"`
		}
		if err := json.Unmarshal([]byte(payload), &args); err != nil {
			return "", err
		}
		u, err := url.Parse(args.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "mailto") {
			return "", fmt.Errorf("unsupported URL scheme")
		}
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("open", args.URL)
		case "windows":
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", args.URL)
		default:
			cmd = exec.Command("xdg-open", args.URL)
		}
		if err := cmd.Start(); err != nil {
			return "", err
		}
		return "{}", nil
	}))
	app.commands.MustRegister("image.load", vuedrawnative.StringHandler(func(payload string) (string, error) {
		var args struct {
			Src string `json:"src"`
		}
		if err := json.Unmarshal([]byte(payload), &args); err != nil {
			return "", err
		}
		img, err := loadImage(args.Src)
		if err != nil {
			return "", err
		}
		encoded, err := json.Marshal(map[string]int{"width": img.Bounds().Dx(), "height": img.Bounds().Dy()})
		return string(encoded), err
	}))
	app.commands.MustRegister("clipboard.write", vuedrawnative.StringHandler(func(payload string) (string, error) {
		var args struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal([]byte(payload), &args); err != nil {
			return "", err
		}
		if app.writeClipboard == nil {
			return "", fmt.Errorf("clipboard unavailable on this platform")
		}
		if err := app.writeClipboard(args.Text); err != nil {
			return "", err
		}
		return "{}", nil
	}))
	commands := app.config.Commands
	if commands == nil {
		commands = vuedrawnative.Default
	}
	if err := app.commands.Merge(commands); err != nil {
		panic(err)
	}
}

func nativeMethodFeature(method string) string {
	for _, feature := range []string{"fs", "http", "markdown"} {
		if strings.HasPrefix(method, feature+".") {
			return feature
		}
	}
	return ""
}

func (app *application) executeNativeMethod(method, payload string) (string, error) {
	feature := nativeMethodFeature(method)
	if feature != "" && !app.nativeFeatures[feature] {
		return "", fmt.Errorf("native feature %q is disabled", feature)
	}
	result, err := app.commands.Invoke(context.Background(), method, json.RawMessage(payload))
	return string(result), err
}
