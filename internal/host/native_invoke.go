package host

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"sync"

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

type pendingUIInvoke struct {
	id      uint64
	method  string
	payload string
}

// uiThreadMethods must run on the platform UI thread (Win32 message pump /
// Cocoa main queue). Expand this set as more modal/native-UI APIs land.
var uiThreadMethods = map[string]struct{}{
	"dialog.openFile":       {},
	"dialog.saveFile":       {},
	"dialog.openDirectory":  {},
	"menu.set":              {},
	"tray.create":           {},
	"tray.setTooltip":       {},
	"tray.setImage":         {},
	"tray.setContextMenu":   {},
	"tray.destroy":          {},
	"window.show":           {},
	"window.open":           {},
	"window.close":          {},
	"window.focus":          {},
	"app.quit":              {},
}

func runsOnUIThread(method string) bool {
	_, ok := uiThreadMethods[method]
	return ok
}

type nativeBridgeState struct {
	nextID    uint64
	pending   map[uint64]pendingNativeInvoke
	results   chan nativeInvokeResult
	uiMu      sync.Mutex
	uiPending []pendingUIInvoke
	notify    func()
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
	if runsOnUIThread(method) {
		state.uiMu.Lock()
		state.uiPending = append(state.uiPending, pendingUIInvoke{id: id, method: method, payload: payload})
		state.uiMu.Unlock()
		if app.uiDrainDepth > 0 {
			// Already draining; the outer processNativeResults loop will
			// continue until uiPending is empty.
			return app.js.ToValue(promise)
		}
		if app.uiInlineDrain {
			// Run on this stack so click → openWindow does not depend on a
			// posted notify message that can be delayed or ordered behind
			// presents.
			if err := app.processNativeResults(); err != nil {
				log.Printf("ui invoke: %v", err)
			}
			return app.js.ToValue(promise)
		}
		state.notify()
		return app.js.ToValue(promise)
	}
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

func (app *application) drainUIThreadInvokes() {
	state := app.native
	state.uiMu.Lock()
	pending := state.uiPending
	state.uiPending = nil
	state.uiMu.Unlock()
	for _, inv := range pending {
		result, err := app.executeNativeMethod(inv.method, inv.payload)
		app.completeNativeResult(nativeInvokeResult{id: inv.id, result: result, err: err})
	}
}

func (app *application) hasUIThreadWork() bool {
	app.native.uiMu.Lock()
	pending := len(app.native.uiPending) > 0
	app.native.uiMu.Unlock()
	return pending
}

func (app *application) processNativeResults() error {
	if app.uiDrainDepth > 0 {
		// Nested call (e.g. posted notify while already draining). The outer
		// loop keeps going until queues are idle.
		return nil
	}
	app.uiDrainDepth++
	defer func() { app.uiDrainDepth-- }()
	for {
		app.drainUIThreadInvokes()
		select {
		case result := <-app.native.results:
			app.completeNativeResult(result)
			continue
		default:
		}
		// Promise callbacks may have queued more UI-thread work without a
		// reliable posted wakeup — keep draining until idle.
		if app.hasUIThreadWork() {
			continue
		}
		_, err := app.js.RunString("")
		return err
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
	app.registerDialogCommands()
	app.registerMenuCommands()
	app.registerTrayCommands()
	app.registerWindowCommands()
	platformInstallWindowOps(app)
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
