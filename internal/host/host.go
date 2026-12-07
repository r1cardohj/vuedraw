package host

import vuedrawnative "github.com/r1cardohj/vuedraw/native"

type Config struct {
	Title          string
	Width          int
	Height         int
	MinWidth       int
	MinHeight      int
	Resizable      *bool
	Commands       *vuedrawnative.Registry
	NativeFeatures []string
	WatchPath      string
	// Secondary marks a non-primary window session. Tray/app menu installs are
	// ignored for secondary runtimes so they cannot thrash process-wide chrome.
	Secondary bool
}

type App struct {
	app *application
}

func NewApp(bundleName, source string, config Config) (*App, error) {
	app, err := newApplicationConfigured(bundleName, source, config)
	if err != nil {
		return nil, err
	}
	return &App{app: app}, nil
}

func (a *App) Run() error {
	return runNativeWindow(a.app)
}
