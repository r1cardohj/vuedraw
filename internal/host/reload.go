//go:build windows

package host

import (
	"encoding/json"
	"log"
	"os"
	"strings"
	"time"
)

// watchBundle polls the bundle file and requests an in-process reload when it changes.
// Reloads run on the UI thread; the window and GPU state survive.
func watchBundle(path string, host *nativeWindow) {
	var lastMod time.Time
	for {
		info, err := os.Stat(path)
		if err == nil {
			mod := info.ModTime()
			if !lastMod.IsZero() && !mod.Equal(lastMod) {
				// Wait for Vite to finish writing.
				time.Sleep(100 * time.Millisecond)
				if data, err := os.ReadFile(path); err == nil {
					host.requestReload(string(data))
				} else {
					log.Printf("reload: read bundle: %v", err)
				}
			}
			lastMod = mod
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func hotReloadRequested(source string) bool {
	line, _, _ := strings.Cut(source, "\n")
	const prefix = "//# vuedraw-hmr "
	if !strings.HasPrefix(line, prefix) {
		return false
	}
	var manifest struct {
		FullReload bool `json:"fullReload"`
	}
	if err := json.Unmarshal([]byte(strings.TrimPrefix(line, prefix)), &manifest); err != nil {
		return false
	}
	return !manifest.FullReload
}

func (app *application) reloadFromSource(source string) error {
	if hotReloadRequested(source) {
		if _, err := app.js.RunScript("app.js", source); err != nil {
			return err
		}
		app.invalidate()
		return nil
	}

	app.cancelAnimationFrames()
	app.nativeUI.Close()
	fresh, err := newApplicationConfigured("app.js", source, app.config)
	if err != nil {
		return err
	}
	fresh.invalidate = app.invalidate
	fresh.native = app.native
	fresh.scheduleFrame = app.scheduleFrame
	fresh.cancelFrame = app.cancelFrame
	fresh.frameTimestamp = app.frameTimestamp
	app.renderer = fresh.renderer
	app.animationFrames = fresh.animationFrames
	app.animationNextID = fresh.animationNextID
	app.nativeAnimationFrames = fresh.nativeAnimationFrames
	app.nativeUI = fresh.nativeUI
	app.nativeRoots = fresh.nativeRoots
	app.nativeEnabled = fresh.nativeEnabled
	app.nativeFocusedID = fresh.nativeFocusedID
	app.nativeLayouts = fresh.nativeLayouts
	app.js = fresh.js
	app.dispatchPointer = fresh.dispatchPointer
	app.wheel = fresh.wheel
	app.keyDown = fresh.keyDown
	app.textInput = fresh.textInput
	app.resize = fresh.resize
	app.layout = fresh.layout
	app.invalidate()
	return nil
}

// requestReload posts a message to wake the UI thread's message loop.
func (host *nativeWindow) requestReload(source string) {
	if host.reloadPending == nil {
		host.reloadPending = make(chan string, 1)
	}
	select {
	case host.reloadPending <- source:
	default:
	}
	postMessageW(host.hwnd, wmAppReload, 0, 0)
}
