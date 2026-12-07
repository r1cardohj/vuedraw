package host

import (
	"encoding/json"
	"fmt"

	vuedrawnative "github.com/r1cardohj/vuedraw/native"
)

type windowShowPayload struct {
	ID string `json:"id"`
}

type windowClosePayload struct {
	ID string `json:"id"`
}

func (app *application) registerWindowCommands() {
	app.commands.MustRegister("window.show", vuedrawnative.StringHandler(app.handleWindowShow))
	app.commands.MustRegister("window.open", vuedrawnative.StringHandler(app.handleWindowOpen))
	app.commands.MustRegister("window.close", vuedrawnative.StringHandler(app.handleWindowClose))
	app.commands.MustRegister("window.focus", vuedrawnative.StringHandler(app.handleWindowShow))
	app.commands.MustRegister("app.quit", vuedrawnative.StringHandler(app.handleAppQuit))
}

func (app *application) handleWindowShow(payload string) (string, error) {
	id := ""
	if payload != "" && payload != "null" {
		var body windowShowPayload
		if err := json.Unmarshal([]byte(payload), &body); err != nil {
			return "", err
		}
		id = body.ID
	}
	if app.process != nil {
		if err := app.process.showWindow(id); err != nil {
			return "", err
		}
		return "{}", nil
	}
	if id != "" && id != "primary" && id != app.windowID {
		return "", fmt.Errorf("unknown window %q", id)
	}
	if app.showNativeWindow == nil {
		return "", errWindowOpsUnavailable
	}
	if err := app.showNativeWindow(); err != nil {
		return "", err
	}
	return "{}", nil
}

func (app *application) handleWindowOpen(payload string) (string, error) {
	var opts openWindowOptions
	if payload != "" && payload != "null" {
		if err := json.Unmarshal([]byte(payload), &opts); err != nil {
			return "", err
		}
	}
	if app.process == nil {
		return "", fmt.Errorf("multi-window unavailable until the native process is running")
	}
	id, err := app.process.openWindow(opts)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(map[string]string{"id": id})
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func (app *application) handleWindowClose(payload string) (string, error) {
	id := app.windowID
	if payload != "" && payload != "null" {
		var body windowClosePayload
		if err := json.Unmarshal([]byte(payload), &body); err != nil {
			return "", err
		}
		if body.ID != "" {
			id = body.ID
		}
	}
	if id == "" {
		id = "primary"
	}
	if app.process != nil {
		if err := app.process.closeWindow(id); err != nil {
			return "", err
		}
		return "{}", nil
	}
	if app.quitNativeApp == nil {
		return "", errWindowOpsUnavailable
	}
	if err := app.quitNativeApp(); err != nil {
		return "", err
	}
	return "{}", nil
}

func (app *application) handleAppQuit(string) (string, error) {
	if app.process != nil {
		if err := app.process.quit(); err != nil {
			return "", err
		}
		return "{}", nil
	}
	if app.quitNativeApp == nil {
		return "", errWindowOpsUnavailable
	}
	if err := app.quitNativeApp(); err != nil {
		return "", err
	}
	return "{}", nil
}
