package host

import (
	"encoding/json"
	"log"
	"os"
	"strings"
	"time"
)

type bundleReloadTarget interface {
	requestReload(string)
}

// watchBundle polls the bundle file and requests an in-process reload when it changes.
// Reloads run on the UI thread; the window and GPU state survive.
func watchBundle(path string, host bundleReloadTarget) {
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
	app.cancelTimers()
	app.nativeUI.Close()
	fresh, err := newApplicationConfigured("app.js", source, app.config)
	if err != nil {
		return err
	}
	fresh.invalidate = app.invalidate
	fresh.native = app.native
	fresh.scheduleFrame = app.scheduleFrame
	fresh.cancelFrame = app.cancelFrame
	fresh.scheduleTimer = app.scheduleTimer
	fresh.cancelTimer = app.cancelTimer
	fresh.frameTimestamp = app.frameTimestamp
	app.renderer = fresh.renderer
	app.animationFrames = fresh.animationFrames
	app.animationNextID = fresh.animationNextID
	app.timerCallbacks = fresh.timerCallbacks
	app.timerNextID = fresh.timerNextID
	app.nativeAnimationFrames = fresh.nativeAnimationFrames
	app.nativeUI = fresh.nativeUI
	app.nativeRoots = fresh.nativeRoots
	app.nativeNodes = fresh.nativeNodes
	app.nativeEnabled = fresh.nativeEnabled
	app.nativeFocusedID = fresh.nativeFocusedID
	app.nativeFocusVisibleID = fresh.nativeFocusVisibleID
	app.nativeLayouts = fresh.nativeLayouts
	app.canvasPayloads = fresh.canvasPayloads
	app.nativeFeatures = fresh.nativeFeatures
	app.nativeFeaturesSet = fresh.nativeFeaturesSet
	app.js = fresh.js
	app.dispatchPointer = fresh.dispatchPointer
	app.wheel = fresh.wheel
	app.keyDown = fresh.keyDown
	app.textInput = fresh.textInput
	app.resize = fresh.resize
	app.accessibilityAction = fresh.accessibilityAction
	app.layout = fresh.layout
	app.menuClick = fresh.menuClick
	app.invalidate()
	return nil
}
