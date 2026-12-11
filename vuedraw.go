// Package vuedraw runs Vue application bundles in a native window rendered
// with OpenGL on Windows or Metal on macOS. Other platforms return an error
// from App.Run.
package vuedraw

import (
	"os"
	"runtime"

	"github.com/r1cardohj/vuedraw/internal/host"
	"github.com/r1cardohj/vuedraw/native"
)

// Options configures the application window and bundle loading.
type Options struct {
	// Title is the initial window title. Defaults to the application bundle's
	// configured title, then "VueDraw".
	Title string
	// Width and Height are the initial window size in pixels. Non-positive
	// values use the application bundle's configuration, then default to 800x600.
	Width  int
	Height int
	// MinWidth and MinHeight constrain interactive resizing in pixels.
	// Non-positive values leave the corresponding dimension unconstrained.
	MinWidth  int
	MinHeight int
	// Resizable controls whether the window can be resized or maximized.
	// Nil uses the application bundle's configuration, then defaults to true.
	Resizable *bool
	// Bundle selects the application JavaScript source.
	// The zero value prefers a bundle appended to the executable,
	// then an app.js file next to the executable.
	Bundle Bundle
	// Commands supplies application native commands.
	// Nil uses native.Default, which init-registered commands populate.
	Commands *native.Registry
	// NativeFeatures enables the optional fs, http, and markdown commands.
	// The http feature also allows http(s) image sources. Nil uses the
	// application bundle's configuration; an empty non-nil slice disables them.
	NativeFeatures []string
	// Watch reloads the application when the external bundle file changes.
	// It requires a file-based Bundle and returns an error otherwise.
	Watch bool
}

// App is a loaded application ready to open its window.
type App struct {
	host *host.App
}

// NewApp loads the bundle and initializes the JavaScript runtime.
// It returns an error if the bundle cannot be read or fails to evaluate.
func NewApp(options Options) (*App, error) {
	executablePath, err := os.Executable()
	if err != nil {
		return nil, err
	}
	name, source, watchPath, err := resolveBundle(options.Bundle, options.Watch, executablePath)
	if err != nil {
		return nil, err
	}
	loaded, err := host.NewApp(name, source, host.Config{
		Title:          options.Title,
		Width:          options.Width,
		Height:         options.Height,
		MinWidth:       options.MinWidth,
		MinHeight:      options.MinHeight,
		Resizable:      options.Resizable,
		Commands:       options.Commands,
		NativeFeatures: options.NativeFeatures,
		WatchPath:      watchPath,
	})
	if err != nil {
		return nil, err
	}
	return &App{host: loaded}, nil
}

// Run opens the window and blocks until it closes.
// It pins the calling goroutine to its OS thread; call it from main or a
// dedicated goroutine. It returns an error on unsupported platforms or when
// window creation fails.
func (a *App) Run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	return a.host.Run()
}
