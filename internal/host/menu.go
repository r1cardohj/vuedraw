package host

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"unicode"

	"github.com/dop251/goja"
	vuedrawnative "github.com/r1cardohj/vuedraw/native"
)

type menuItem struct {
	ID          string     `json:"id"`
	Label       string     `json:"label"`
	Type        string     `json:"type"` // normal | separator | submenu
	Accelerator string     `json:"accelerator"`
	Enabled     *bool      `json:"enabled"`
	Submenu     []menuItem `json:"submenu"`
}

type menuSetPayload struct {
	Items []menuItem `json:"items"`
}

type menuAccel struct {
	Modifiers menuModifiers
	Key       string
	VirtKey   bool
}

type menuModifiers struct {
	Ctrl  bool
	Alt   bool
	Shift bool
	Meta  bool
}

const menuCommandBase = 1000

func (app *application) registerMenuCommands() {
	app.commands.MustRegister("menu.set", vuedrawnative.StringHandler(app.handleMenuSet))
}

func (app *application) handleMenuSet(payload string) (string, error) {
	items, err := parseMenuItems(payload)
	if err != nil {
		return "", err
	}
	if err := validateMenuItems(items); err != nil {
		return "", err
	}
	// Application menu is process-wide and owned by the primary window.
	// Ignore installs from secondary runtimes so they cannot rebuild/tear down
	// the primary menu while the user is interacting with it.
	if app.config.Secondary || (app.process != nil && app != app.process.primaryApp) {
		return "{}", nil
	}
	owner := app.shellApp()
	owner.pendingMenu = items
	if owner.applyNativeMenu == nil {
		// Window not up yet; apply when the native window starts.
		return "{}", nil
	}
	if err := owner.applyNativeMenu(items); err != nil {
		return "", err
	}
	return "{}", nil
}

func parseMenuItems(payload string) ([]menuItem, error) {
	if payload == "" || payload == "null" {
		return nil, nil
	}
	var wrapped menuSetPayload
	if err := json.Unmarshal([]byte(payload), &wrapped); err == nil && wrapped.Items != nil {
		return wrapped.Items, nil
	}
	var items []menuItem
	if err := json.Unmarshal([]byte(payload), &items); err != nil {
		return nil, fmt.Errorf("menu.set payload: %w", err)
	}
	return items, nil
}

func validateMenuItems(items []menuItem) error {
	for i := range items {
		if err := validateMenuItem(&items[i], true); err != nil {
			return err
		}
	}
	return nil
}

func validateMenuItem(item *menuItem, topLevel bool) error {
	itemType := menuItemType(*item)
	switch itemType {
	case "separator":
		if len(item.Submenu) > 0 {
			return fmt.Errorf("separator menu items cannot have a submenu")
		}
		return nil
	case "submenu":
		if item.Label == "" {
			return fmt.Errorf("submenu items require a label")
		}
		if len(item.Submenu) == 0 {
			return fmt.Errorf("submenu %q is empty", item.Label)
		}
		for i := range item.Submenu {
			if err := validateMenuItem(&item.Submenu[i], false); err != nil {
				return err
			}
		}
		return nil
	default:
		if len(item.Submenu) > 0 {
			item.Type = "submenu"
			return validateMenuItem(item, topLevel)
		}
		if topLevel {
			return fmt.Errorf("top-level menu items must be submenus (got %q)", item.Label)
		}
		if item.Label == "" {
			return fmt.Errorf("menu items require a label")
		}
		if item.ID == "" {
			return fmt.Errorf("menu item %q requires an id", item.Label)
		}
		if item.Accelerator != "" {
			if _, err := parseMenuAccelerator(item.Accelerator); err != nil {
				return fmt.Errorf("menu item %q accelerator: %w", item.Label, err)
			}
		}
		return nil
	}
}

func menuItemType(item menuItem) string {
	if item.Type != "" {
		return item.Type
	}
	if item.Submenu != nil {
		return "submenu"
	}
	if item.Label == "" && item.ID == "" {
		return "separator"
	}
	return "normal"
}

func menuItemEnabled(item menuItem) bool {
	if item.Enabled == nil {
		return true
	}
	return *item.Enabled
}

func parseMenuAccelerator(value string) (menuAccel, error) {
	parts := strings.Split(value, "+")
	if len(parts) == 0 {
		return menuAccel{}, fmt.Errorf("empty accelerator")
	}
	var mods menuModifiers
	key := ""
	for _, part := range parts {
		token := strings.TrimSpace(part)
		lower := strings.ToLower(token)
		switch lower {
		case "ctrl", "control":
			mods.Ctrl = true
		case "cmdorctrl", "commandorcontrol":
			mods.Ctrl = true
			mods.Meta = true
		case "cmd", "command", "meta", "super":
			mods.Meta = true
		case "alt", "option":
			mods.Alt = true
		case "shift":
			mods.Shift = true
		default:
			if key != "" {
				return menuAccel{}, fmt.Errorf("unexpected token %q", token)
			}
			key = token
		}
	}
	if key == "" {
		return menuAccel{}, fmt.Errorf("missing key")
	}
	virt := len(key) > 1 || unicode.IsLetter(rune(key[0])) || unicode.IsDigit(rune(key[0]))
	return menuAccel{Modifiers: mods, Key: key, VirtKey: virt}, nil
}

func (app *application) dispatchMenuClick(id string) {
	if id == "" {
		return
	}
	value := app.js.Get("__vuedrawMenuClick")
	if fn, ok := goja.AssertFunction(value); ok {
		if _, err := fn(goja.Undefined(), app.js.ToValue(id)); err != nil {
			log.Printf("menu click %q: %v", id, err)
		}
		return
	}
	if app.menuClick != nil {
		if _, err := app.menuClick(goja.Undefined(), app.js.ToValue(id)); err != nil {
			log.Printf("menu click %q: %v", id, err)
		}
	}
}

func (app *application) flushPendingMenu() {
	owner := app.shellApp()
	if owner.applyNativeMenu == nil || owner.pendingMenu == nil {
		return
	}
	if err := owner.applyNativeMenu(owner.pendingMenu); err != nil {
		log.Printf("apply pending menu: %v", err)
	}
}
