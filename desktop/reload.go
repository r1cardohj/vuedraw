//go:build windows

package main

import (
	"log"
	"os"
	"time"

	"github.com/dop251/goja"
)

// watchBundle polls the bundle file and requests an in-process reload when it changes.
// The application is re-created on the UI thread; the window and GPU state survive.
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

func (app *application) reloadFromSource(source string) error {
	log.Printf("hmr: reloadFromSource called, %d bytes", len(source))
	// Re-execute the bundle in the existing runtime so component records survive.
	app.js.Set("__vuedrawHMR", true)
	app.js.Set("__vuedrawNewComponents", app.js.NewObject())
	if _, err := app.js.RunScript("app.js", source); err != nil {
		log.Printf("hmr: RunScript error: %v", err)
		return err
	}
	app.js.Set("__vuedrawHMR", false)

	registry := app.js.Get("__VUE_HMR_RUNTIME__")
	if registry == nil || goja.IsUndefined(registry) || goja.IsNull(registry) {
		log.Printf("hmr: no __VUE_HMR_RUNTIME__, falling back to invalidate")
		app.invalidate()
		return nil
	}
	newComponents := app.js.Get("__vuedrawNewComponents").ToObject(app.js)
	log.Printf("hmr: found %d new components", len(newComponents.Keys()))
	for _, id := range newComponents.Keys() {
		newComp := newComponents.Get(id)
		reload := registry.ToObject(app.js).Get("reload")
		if fn, ok := goja.AssertFunction(reload); ok {
			log.Printf("hmr: calling reload for %s", id)
			if _, err := fn(goja.Undefined(), app.js.ToValue(id), newComp); err != nil {
				log.Printf("hmr: reload %s: %v", id, err)
			}
		}
	}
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
