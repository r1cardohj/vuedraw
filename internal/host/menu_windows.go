//go:build windows

package host

import (
	"fmt"
	"strings"
	"sync"
	"syscall"
	"unicode"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	mfString    = 0x00000000
	mfPopup     = 0x00000010
	mfSeparator = 0x00000800
	mfGrayed    = 0x00000001
	wmCommand   = 0x0111
	fvirtkey    = 0x01
	fshift      = 0x04
	fcontrol    = 0x08
	falt        = 0x10
	mimStyle    = 0x00000010
	mnsNoCheck  = 0x80000000
)

// menuInfoW matches Win32 MENUINFO for SetMenuInfo.
type menuInfoW struct {
	Size          uint32
	Mask          uint32
	Style         uint32
	MaxHeight     uint32
	Background    uintptr
	ContextHelpID uint32
	MenuData      uintptr
}

type accelEntry struct {
	FVirt uint8
	Pad   uint8
	Key   uint16
	Cmd   uint16
}

var (
	menuAPIsOnce            sync.Once
	menuAPIsErr             error
	createMenu              func() uintptr
	createPopupMenu         func() uintptr
	appendMenuW             func(uintptr, uint32, uintptr, *uint16) int32
	destroyMenu             func(uintptr) int32
	setMenu                 func(uintptr, uintptr) int32
	drawMenuBar             func(uintptr) int32
	createAcceleratorTableW func(*accelEntry, int32) uintptr
	destroyAcceleratorTable func(uintptr) int32
	translateAcceleratorW   func(uintptr, uintptr, *nativeMessage) int32
	setMenuInfoW            func(uintptr, *menuInfoW) int32
)

func ensureMenuAPIs() error {
	menuAPIsOnce.Do(func() {
		user32, err := syscall.LoadLibrary("user32.dll")
		if err != nil {
			menuAPIsErr = err
			return
		}
		purego.RegisterLibFunc(&createMenu, uintptr(user32), "CreateMenu")
		purego.RegisterLibFunc(&createPopupMenu, uintptr(user32), "CreatePopupMenu")
		purego.RegisterLibFunc(&appendMenuW, uintptr(user32), "AppendMenuW")
		purego.RegisterLibFunc(&destroyMenu, uintptr(user32), "DestroyMenu")
		purego.RegisterLibFunc(&setMenu, uintptr(user32), "SetMenu")
		purego.RegisterLibFunc(&drawMenuBar, uintptr(user32), "DrawMenuBar")
		purego.RegisterLibFunc(&createAcceleratorTableW, uintptr(user32), "CreateAcceleratorTableW")
		purego.RegisterLibFunc(&destroyAcceleratorTable, uintptr(user32), "DestroyAcceleratorTable")
		purego.RegisterLibFunc(&translateAcceleratorW, uintptr(user32), "TranslateAcceleratorW")
		purego.RegisterLibFunc(&setMenuInfoW, uintptr(user32), "SetMenuInfo")
	})
	return menuAPIsErr
}

// disableWindowsMenuCheckColumn drops the unused check/icon gutter on popup
// menus (File/Edit dropdowns). Menu-bar CreateMenu handles are left alone.
func disableWindowsMenuCheckColumn(menu uintptr) {
	if menu == 0 || setMenuInfoW == nil {
		return
	}
	info := menuInfoW{
		Size:  uint32(unsafe.Sizeof(menuInfoW{})),
		Mask:  mimStyle,
		Style: mnsNoCheck,
	}
	setMenuInfoW(menu, &info)
}

type windowsMenuState struct {
	menu   uintptr
	accels uintptr
}

func (host *nativeWindow) installMenuSupport() {
	host.app.applyNativeMenu = func(items []menuItem) error {
		return host.applyWindowsMenu(items)
	}
	host.app.flushPendingMenu()
}

func (host *nativeWindow) applyWindowsMenu(items []menuItem) error {
	if err := ensureMenuAPIs(); err != nil {
		return err
	}
	if host.hwnd == 0 {
		return fmt.Errorf("window handle unavailable for menu")
	}
	host.clearWindowsMenu()
	if len(items) == 0 {
		setMenu(host.hwnd, 0)
		drawMenuBar(host.hwnd)
		host.app.menuCommandIDs = nil
		return nil
	}

	ids := make(map[uint16]string)
	var accels []accelEntry
	nextID := uint16(menuCommandBase)
	menu, err := buildWindowsMenu(items, true, &nextID, ids, &accels)
	if err != nil {
		if menu != 0 {
			destroyMenu(menu)
		}
		return err
	}
	if setMenu(host.hwnd, menu) == 0 {
		destroyMenu(menu)
		return fmt.Errorf("SetMenu failed: %w", syscall.GetLastError())
	}
	drawMenuBar(host.hwnd)
	host.menuState = &windowsMenuState{menu: menu}
	if len(accels) > 0 {
		table := createAcceleratorTableW(&accels[0], int32(len(accels)))
		if table != 0 {
			host.menuState.accels = table
		}
	}
	host.app.menuCommandIDs = ids
	return nil
}

func (host *nativeWindow) clearWindowsMenu() {
	if host.menuState == nil {
		return
	}
	if host.menuState.accels != 0 && destroyAcceleratorTable != nil {
		destroyAcceleratorTable(host.menuState.accels)
	}
	if host.hwnd != 0 && setMenu != nil {
		setMenu(host.hwnd, 0)
	}
	if host.menuState.menu != 0 && destroyMenu != nil {
		destroyMenu(host.menuState.menu)
	}
	host.menuState = nil
}

func (host *nativeWindow) translateMenuAccelerator(message *nativeMessage) bool {
	if host.menuState == nil || host.menuState.accels == 0 || translateAcceleratorW == nil {
		return false
	}
	return translateAcceleratorW(host.hwnd, host.menuState.accels, message) != 0
}

func (host *nativeWindow) handleMenuCommand(wParam uintptr) bool {
	id := uint16(wParam & 0xffff)
	itemID, ok := host.app.menuCommandIDs[id]
	if !ok {
		return false
	}
	host.app.dispatchMenuClick(itemID)
	return true
}

func buildWindowsMenu(items []menuItem, topLevel bool, nextID *uint16, ids map[uint16]string, accels *[]accelEntry) (uintptr, error) {
	var menu uintptr
	if topLevel {
		menu = createMenu()
	} else {
		menu = createPopupMenu()
	}
	if menu == 0 {
		return 0, fmt.Errorf("CreateMenu failed: %w", syscall.GetLastError())
	}
	if !topLevel {
		// Popup dropdowns reserve a check/bitmap column by default; we never
		// use checks/icons, so drop that gutter (MNS_NOCHECK).
		disableWindowsMenuCheckColumn(menu)
	}
	for _, item := range items {
		switch menuItemType(item) {
		case "separator":
			if appendMenuW(menu, mfSeparator, 0, nil) == 0 {
				return menu, fmt.Errorf("AppendMenu separator failed")
			}
		case "submenu":
			sub, err := buildWindowsMenu(item.Submenu, false, nextID, ids, accels)
			if err != nil {
				if sub != 0 {
					destroyMenu(sub)
				}
				return menu, err
			}
			label, _ := syscall.UTF16PtrFromString(item.Label)
			flags := uint32(mfPopup | mfString)
			if !menuItemEnabled(item) {
				flags |= mfGrayed
			}
			if appendMenuW(menu, flags, sub, label) == 0 {
				destroyMenu(sub)
				return menu, fmt.Errorf("AppendMenu submenu failed")
			}
		default:
			cmd := *nextID
			*nextID = cmd + 1
			ids[cmd] = item.ID
			labelText := item.Label
			if item.Accelerator != "" {
				labelText = item.Label + "\t" + formatWindowsAccelerator(item.Accelerator)
				if accel, ok := windowsAccelEntry(item.Accelerator, cmd); ok {
					*accels = append(*accels, accel)
				}
			}
			label, _ := syscall.UTF16PtrFromString(labelText)
			flags := uint32(mfString)
			if !menuItemEnabled(item) {
				flags |= mfGrayed
			}
			if appendMenuW(menu, flags, uintptr(cmd), label) == 0 {
				return menu, fmt.Errorf("AppendMenu item failed")
			}
		}
	}
	return menu, nil
}

func formatWindowsAccelerator(value string) string {
	parsed, err := parseMenuAccelerator(value)
	if err != nil {
		return value
	}
	var parts []string
	// CmdOrCtrl maps to Ctrl on Windows.
	if parsed.Modifiers.Ctrl || parsed.Modifiers.Meta {
		parts = append(parts, "Ctrl")
	}
	if parsed.Modifiers.Alt {
		parts = append(parts, "Alt")
	}
	if parsed.Modifiers.Shift {
		parts = append(parts, "Shift")
	}
	parts = append(parts, strings.ToUpper(parsed.Key))
	return strings.Join(parts, "+")
}

func windowsAccelEntry(value string, cmd uint16) (accelEntry, bool) {
	parsed, err := parseMenuAccelerator(value)
	if err != nil {
		return accelEntry{}, false
	}
	key, ok := windowsVirtKey(parsed.Key)
	if !ok {
		return accelEntry{}, false
	}
	fvirt := uint8(fvirtkey)
	if parsed.Modifiers.Ctrl || parsed.Modifiers.Meta {
		fvirt |= fcontrol
	}
	if parsed.Modifiers.Alt {
		fvirt |= falt
	}
	if parsed.Modifiers.Shift {
		fvirt |= fshift
	}
	return accelEntry{FVirt: fvirt, Key: key, Cmd: cmd}, true
}

func windowsVirtKey(key string) (uint16, bool) {
	if len(key) == 1 {
		r := unicode.ToUpper(rune(key[0]))
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return uint16(r), true
		}
	}
	switch strings.ToLower(key) {
	case "f1":
		return 0x70, true
	case "f2":
		return 0x71, true
	case "f3":
		return 0x72, true
	case "f4":
		return 0x73, true
	case "f5":
		return 0x74, true
	case "f6":
		return 0x75, true
	case "f7":
		return 0x76, true
	case "f8":
		return 0x77, true
	case "f9":
		return 0x78, true
	case "f10":
		return 0x79, true
	case "f11":
		return 0x7a, true
	case "f12":
		return 0x7b, true
	case "enter", "return":
		return 0x0d, true
	case "esc", "escape":
		return 0x1b, true
	case "tab":
		return 0x09, true
	case "backspace":
		return 0x08, true
	case "delete", "del":
		return 0x2e, true
	default:
		return 0, false
	}
}
