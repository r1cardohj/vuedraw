//go:build darwin

package host

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/ebitengine/purego/objc"
)

const (
	nsEventModifierFlagControl = 1 << 18
	nsEventModifierFlagOption  = 1 << 19
	nsEventModifierFlagShift   = 1 << 17
	nsEventModifierFlagCommand = 1 << 20
)

type darwinMenuState struct {
	mainMenu objc.ID
	ids      map[uintptr]string
}

func (host *nativeWindow) installMenuSupport() {
	host.app.applyNativeMenu = func(items []menuItem) error {
		return host.applyCocoaMenu(items)
	}
	host.app.flushPendingMenu()
}

func (host *nativeWindow) applyCocoaMenu(items []menuItem) error {
	if err := loadCocoaFramework(); err != nil {
		return err
	}
	pool := newAutoreleasePool()
	defer pool.Send(selector("drain"))

	host.clearCocoaMenu()
	if len(items) == 0 {
		host.nsApplication.Send(selector("setMainMenu:"), objc.ID(0))
		host.app.menuCommandIDs = nil
		return nil
	}

	ids := make(map[uintptr]string)
	var nextTag uintptr = menuCommandBase
	mainMenu := objc.ID(objc.GetClass("NSMenu")).Send(selector("alloc")).Send(selector("initWithTitle:"), nsString("MainMenu"))
	if mainMenu == 0 {
		return fmt.Errorf("create NSMenu")
	}
	for _, item := range items {
		if menuItemType(item) != "submenu" {
			return fmt.Errorf("top-level cocoa menus must be submenus")
		}
		submenu, err := buildCocoaMenu(host, item.Submenu, item.Label, &nextTag, ids)
		if err != nil {
			mainMenu.Send(selector("release"))
			return err
		}
		menuItem := objc.ID(objc.GetClass("NSMenuItem")).Send(selector("alloc")).Send(
			selector("initWithTitle:action:keyEquivalent:"),
			nsString(item.Label), objc.SEL(0), nsString(""),
		)
		menuItem.Send(selector("setSubmenu:"), submenu)
		mainMenu.Send(selector("addItem:"), menuItem)
		menuItem.Send(selector("release"))
		submenu.Send(selector("release"))
	}
	host.nsApplication.Send(selector("setMainMenu:"), mainMenu)
	host.menuState = &darwinMenuState{mainMenu: mainMenu, ids: ids}
	// Keep uint16 map in sync for shared dispatch helpers/tests.
	commandIDs := make(map[uint16]string, len(ids))
	for tag, id := range ids {
		commandIDs[uint16(tag)] = id
	}
	host.app.menuCommandIDs = commandIDs
	return nil
}

func (host *nativeWindow) clearCocoaMenu() {
	if host.menuState == nil {
		return
	}
	host.nsApplication.Send(selector("setMainMenu:"), objc.ID(0))
	if host.menuState.mainMenu != 0 {
		host.menuState.mainMenu.Send(selector("release"))
	}
	host.menuState = nil
}

func buildCocoaMenu(host *nativeWindow, items []menuItem, title string, nextTag *uintptr, ids map[uintptr]string) (objc.ID, error) {
	return buildCocoaMenuWithAction(host, items, title, nextTag, ids, selector("vuedrawMenuAction:"))
}

func buildCocoaMenuWithAction(host *nativeWindow, items []menuItem, title string, nextTag *uintptr, ids map[uintptr]string, action objc.SEL) (objc.ID, error) {
	menu := objc.ID(objc.GetClass("NSMenu")).Send(selector("alloc")).Send(selector("initWithTitle:"), nsString(title))
	if menu == 0 {
		return 0, fmt.Errorf("create NSMenu %q", title)
	}
	for _, item := range items {
		switch menuItemType(item) {
		case "separator":
			menu.Send(selector("addItem:"), objc.ID(objc.GetClass("NSMenuItem")).Send(selector("separatorItem")))
		case "submenu":
			submenu, err := buildCocoaMenuWithAction(host, item.Submenu, item.Label, nextTag, ids, action)
			if err != nil {
				menu.Send(selector("release"))
				return 0, err
			}
			menuItem := objc.ID(objc.GetClass("NSMenuItem")).Send(selector("alloc")).Send(
				selector("initWithTitle:action:keyEquivalent:"),
				nsString(item.Label), objc.SEL(0), nsString(""),
			)
			menuItem.Send(selector("setSubmenu:"), submenu)
			menuItem.Send(selector("setEnabled:"), menuItemEnabled(item))
			menu.Send(selector("addItem:"), menuItem)
			menuItem.Send(selector("release"))
			submenu.Send(selector("release"))
		default:
			key, mask := cocoaKeyEquivalent(item.Accelerator)
			menuItem := objc.ID(objc.GetClass("NSMenuItem")).Send(selector("alloc")).Send(
				selector("initWithTitle:action:keyEquivalent:"),
				nsString(item.Label), action, nsString(key),
			)
			if mask != 0 {
				menuItem.Send(selector("setKeyEquivalentModifierMask:"), mask)
			}
			tag := *nextTag
			*nextTag = tag + 1
			ids[tag] = item.ID
			menuItem.Send(selector("setTag:"), int(tag))
			menuItem.Send(selector("setTarget:"), host.delegate)
			menuItem.Send(selector("setEnabled:"), menuItemEnabled(item))
			menu.Send(selector("addItem:"), menuItem)
			menuItem.Send(selector("release"))
		}
	}
	return menu, nil
}

func cocoaKeyEquivalent(accel string) (string, uint) {
	if accel == "" {
		return "", 0
	}
	parsed, err := parseMenuAccelerator(accel)
	if err != nil {
		return "", 0
	}
	key := strings.ToLower(parsed.Key)
	if len(key) != 1 {
		switch key {
		case "enter", "return":
			key = "\r"
		case "esc", "escape":
			key = "\x1b"
		case "tab":
			key = "\t"
		case "backspace":
			key = "\x7f"
		default:
			// Function keys need special NSEvent constants; skip for MVP.
			return "", 0
		}
	} else {
		key = string(unicode.ToLower(rune(key[0])))
	}
	var mask uint
	// CmdOrCtrl → Command on macOS.
	if parsed.Modifiers.Meta || parsed.Modifiers.Ctrl {
		mask |= nsEventModifierFlagCommand
	}
	if parsed.Modifiers.Alt {
		mask |= nsEventModifierFlagOption
	}
	if parsed.Modifiers.Shift {
		mask |= nsEventModifierFlagShift
	}
	// If only Ctrl was requested without CmdOrCtrl meta bit... parseMenuAccelerator
	// sets both for CmdOrCtrl. Plain Ctrl maps to control modifier.
	if parsed.Modifiers.Ctrl && !parsed.Modifiers.Meta {
		mask = (mask &^ nsEventModifierFlagCommand) | nsEventModifierFlagControl
	}
	if mask == 0 {
		mask = nsEventModifierFlagCommand
	}
	return key, mask
}

func cocoaMenuAction(self objc.ID, _ objc.SEL, sender objc.ID) {
	host := cocoaHost(self)
	if host == nil || host.closed || sender == 0 {
		return
	}
	tag := uintptr(objc.Send[int](sender, selector("tag")))
	if host.menuState == nil {
		return
	}
	id, ok := host.menuState.ids[tag]
	if !ok {
		return
	}
	host.app.dispatchMenuClick(id)
}
