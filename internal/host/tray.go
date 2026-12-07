package host

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/dop251/goja"
	vuedrawnative "github.com/r1cardohj/vuedraw/native"
)

const trayCommandBase = 6000

type trayOptions struct {
	Tooltip string `json:"tooltip"`
	Image   string `json:"image"`
}

type trayTooltipPayload struct {
	Tooltip string `json:"tooltip"`
}

type trayImagePayload struct {
	Image string `json:"image"`
}

type trayContextMenuPayload struct {
	Items []menuItem `json:"items"`
}

type nativeTrayController interface {
	create(opts trayOptions) error
	setTooltip(tooltip string) error
	setImage(image string) error
	setContextMenu(items []menuItem) error
	destroy() error
}

func (app *application) registerTrayCommands() {
	platformInstallTray(app)
	app.commands.MustRegister("tray.create", vuedrawnative.StringHandler(app.handleTrayCreate))
	app.commands.MustRegister("tray.setTooltip", vuedrawnative.StringHandler(app.handleTraySetTooltip))
	app.commands.MustRegister("tray.setImage", vuedrawnative.StringHandler(app.handleTraySetImage))
	app.commands.MustRegister("tray.setContextMenu", vuedrawnative.StringHandler(app.handleTraySetContextMenu))
	app.commands.MustRegister("tray.destroy", vuedrawnative.StringHandler(app.handleTrayDestroy))
}

func parseTrayOptions(payload string) (trayOptions, error) {
	var opts trayOptions
	if payload == "" || payload == "null" {
		return opts, nil
	}
	if err := json.Unmarshal([]byte(payload), &opts); err != nil {
		return trayOptions{}, err
	}
	return opts, nil
}

func (app *application) handleTrayCreate(payload string) (string, error) {
	opts, err := parseTrayOptions(payload)
	if err != nil {
		return "", err
	}
	// Tray is process-wide and owned by the primary window.
	if app.config.Secondary || (app.process != nil && app != app.process.primaryApp) {
		return "{}", nil
	}
	owner := app.shellApp()
	owner.pendingTray = &opts
	if owner.nativeTray == nil {
		return "{}", nil
	}
	if err := owner.nativeTray.create(opts); err != nil {
		return "", err
	}
	return "{}", nil
}

func (app *application) handleTraySetTooltip(payload string) (string, error) {
	var body trayTooltipPayload
	if payload != "" && payload != "null" {
		if err := json.Unmarshal([]byte(payload), &body); err != nil {
			return "", err
		}
	}
	if app.config.Secondary || (app.process != nil && app != app.process.primaryApp) {
		return "{}", nil
	}
	owner := app.shellApp()
	if owner.nativeTray == nil {
		if owner.pendingTray != nil {
			owner.pendingTray.Tooltip = body.Tooltip
		}
		return "{}", nil
	}
	if err := owner.nativeTray.setTooltip(body.Tooltip); err != nil {
		return "", err
	}
	return "{}", nil
}

func (app *application) handleTraySetImage(payload string) (string, error) {
	var body trayImagePayload
	if payload != "" && payload != "null" {
		if err := json.Unmarshal([]byte(payload), &body); err != nil {
			return "", err
		}
	}
	if app.config.Secondary || (app.process != nil && app != app.process.primaryApp) {
		return "{}", nil
	}
	owner := app.shellApp()
	if owner.nativeTray == nil {
		if owner.pendingTray != nil {
			owner.pendingTray.Image = body.Image
		}
		return "{}", nil
	}
	if err := owner.nativeTray.setImage(body.Image); err != nil {
		return "", err
	}
	return "{}", nil
}

func (app *application) handleTraySetContextMenu(payload string) (string, error) {
	items, err := parseTrayMenuItems(payload)
	if err != nil {
		return "", err
	}
	if err := validateContextMenuItems(items); err != nil {
		return "", err
	}
	if app.config.Secondary || (app.process != nil && app != app.process.primaryApp) {
		return "{}", nil
	}
	owner := app.shellApp()
	owner.pendingTrayMenu = items
	if owner.nativeTray == nil {
		return "{}", nil
	}
	if err := owner.nativeTray.setContextMenu(items); err != nil {
		return "", err
	}
	return "{}", nil
}

func (app *application) handleTrayDestroy(string) (string, error) {
	if app.config.Secondary || (app.process != nil && app != app.process.primaryApp) {
		return "{}", nil
	}
	owner := app.shellApp()
	owner.pendingTray = nil
	owner.pendingTrayMenu = nil
	if owner.nativeTray == nil {
		return "{}", nil
	}
	if err := owner.nativeTray.destroy(); err != nil {
		return "", err
	}
	return "{}", nil
}

func parseTrayMenuItems(payload string) ([]menuItem, error) {
	if payload == "" || payload == "null" {
		return nil, nil
	}
	var wrapped trayContextMenuPayload
	if err := json.Unmarshal([]byte(payload), &wrapped); err == nil && (wrapped.Items != nil || payload == `{"items":null}`) {
		return wrapped.Items, nil
	}
	var items []menuItem
	if err := json.Unmarshal([]byte(payload), &items); err != nil {
		return nil, fmt.Errorf("tray.setContextMenu payload: %w", err)
	}
	return items, nil
}

// validateContextMenuItems allows leaf items and separators at the top level
// (unlike the application menu bar, which requires top-level submenus).
func validateContextMenuItems(items []menuItem) error {
	for i := range items {
		if err := validateMenuItem(&items[i], false); err != nil {
			return err
		}
	}
	return nil
}

func (app *application) dispatchTrayClick() {
	value := app.js.Get("__vuedrawTrayClick")
	if fn, ok := goja.AssertFunction(value); ok {
		if _, err := fn(goja.Undefined()); err != nil {
			log.Printf("tray click: %v", err)
		}
	}
}

func (app *application) dispatchTrayMenuClick(id string) {
	if id == "" {
		return
	}
	value := app.js.Get("__vuedrawTrayMenuClick")
	if fn, ok := goja.AssertFunction(value); ok {
		if _, err := fn(goja.Undefined(), app.js.ToValue(id)); err != nil {
			log.Printf("tray menu click %q: %v", id, err)
		}
		return
	}
	// Fall back to the shared menu click bridge when no tray-specific listener exists.
	app.dispatchMenuClick(id)
}

func (app *application) flushPendingTray() {
	owner := app.shellApp()
	if owner.nativeTray == nil {
		return
	}
	if owner.pendingTray != nil {
		if err := owner.nativeTray.create(*owner.pendingTray); err != nil {
			log.Printf("apply pending tray: %v", err)
		}
	}
	if owner.pendingTrayMenu != nil {
		if err := owner.nativeTray.setContextMenu(owner.pendingTrayMenu); err != nil {
			log.Printf("apply pending tray menu: %v", err)
		}
	}
}
