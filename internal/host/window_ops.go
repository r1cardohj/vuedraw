package host

import (
	vuedrawnative "github.com/r1cardohj/vuedraw/native"
)

func (app *application) registerWindowCommands() {
	app.commands.MustRegister("window.show", vuedrawnative.StringHandler(app.handleWindowShow))
	app.commands.MustRegister("app.quit", vuedrawnative.StringHandler(app.handleAppQuit))
}

func (app *application) handleWindowShow(string) (string, error) {
	if app.showNativeWindow == nil {
		return "", errWindowOpsUnavailable
	}
	if err := app.showNativeWindow(); err != nil {
		return "", err
	}
	return "{}", nil
}

func (app *application) handleAppQuit(string) (string, error) {
	if app.quitNativeApp == nil {
		return "", errWindowOpsUnavailable
	}
	if err := app.quitNativeApp(); err != nil {
		return "", err
	}
	return "{}", nil
}
