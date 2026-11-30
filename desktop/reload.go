//go:build windows

package main

import (
	"log"
	"os"
	"time"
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
	fresh, err := newApplicationFromSource("app.js", source)
	if err != nil {
		return err
	}
	fresh.invalidate = app.invalidate
	app.renderer.frame = fresh.renderer.frame
	app.js = fresh.js
	app.dispatchPointer = fresh.dispatchPointer
	app.keyDown = fresh.keyDown
	app.textInput = fresh.textInput
	app.resize = fresh.resize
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
