//go:build windows

package host

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	wmAppTray           = 0x8005
	nimAdd              = 0x00000000
	nimModify           = 0x00000001
	nimDelete           = 0x00000002
	nifMessage          = 0x00000001
	nifIcon             = 0x00000002
	nifTip              = 0x00000004
	trayIconID          = 1
	idiApplication      = 32512
	imageIcon           = 1
	lrLoadFromFile      = 0x0010
	lrDefaultSize       = 0x0040
	lrShared            = 0x8000
	tpmRightButton = 0x0002
	tpmReturnCmd   = 0x0100
	wmNull         = 0x0000
	wmContextMenu  = 0x007b
)

type notifyIconDataW struct {
	Size            uint32
	Wnd             uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
}

type windowsTrayController struct {
	host       *nativeWindow
	added      bool
	icon       uintptr
	ownedIcon  bool
	tooltip    string
	menu       uintptr
	itemData   []*windowsMenuItemData
	commandIDs map[uint16]string
}

var (
	trayAPIsOnce        sync.Once
	trayAPIsErr         error
	shellNotifyIconW    func(uint32, *notifyIconDataW) int32
	loadIconW           func(uintptr, uintptr) uintptr
	loadImageW          func(uintptr, *uint16, uint32, int32, int32, uint32) uintptr
	destroyIcon         func(uintptr) int32
	trackPopupMenu      func(uintptr, uint32, int32, int32, int32, uintptr, uintptr) int32
	setForegroundWindow func(uintptr) int32
	getCursorPos        func(*nativePoint) int32
)

func ensureTrayAPIs() error {
	if err := ensureMenuAPIs(); err != nil {
		return err
	}
	trayAPIsOnce.Do(func() {
		shell32, err := syscall.LoadLibrary("shell32.dll")
		if err != nil {
			trayAPIsErr = err
			return
		}
		user32, err := syscall.LoadLibrary("user32.dll")
		if err != nil {
			trayAPIsErr = err
			return
		}
		purego.RegisterLibFunc(&shellNotifyIconW, uintptr(shell32), "Shell_NotifyIconW")
		purego.RegisterLibFunc(&loadIconW, uintptr(user32), "LoadIconW")
		purego.RegisterLibFunc(&loadImageW, uintptr(user32), "LoadImageW")
		purego.RegisterLibFunc(&destroyIcon, uintptr(user32), "DestroyIcon")
		purego.RegisterLibFunc(&trackPopupMenu, uintptr(user32), "TrackPopupMenu")
		purego.RegisterLibFunc(&setForegroundWindow, uintptr(user32), "SetForegroundWindow")
		purego.RegisterLibFunc(&getCursorPos, uintptr(user32), "GetCursorPos")
	})
	return trayAPIsErr
}

func (host *nativeWindow) installTraySupport() {
	controller := &windowsTrayController{host: host}
	host.app.nativeTray = controller
	host.app.flushPendingTray()
}

func (t *windowsTrayController) create(opts trayOptions) error {
	if err := ensureTrayAPIs(); err != nil {
		return err
	}
	if t.host.hwnd == 0 {
		return fmt.Errorf("window handle unavailable for tray")
	}
	if t.added {
		_ = t.destroy()
	}
	icon, owned, err := loadWindowsTrayIcon(opts.Image)
	if err != nil {
		return err
	}
	t.icon = icon
	t.ownedIcon = owned
	t.tooltip = opts.Tooltip
	if err := t.notify(nimAdd); err != nil {
		t.clearIcon()
		return err
	}
	t.added = true
	return nil
}

func (t *windowsTrayController) setTooltip(tooltip string) error {
	t.tooltip = tooltip
	if !t.added {
		return nil
	}
	return t.notify(nimModify)
}

func (t *windowsTrayController) setImage(image string) error {
	icon, owned, err := loadWindowsTrayIcon(image)
	if err != nil {
		return err
	}
	t.clearIcon()
	t.icon = icon
	t.ownedIcon = owned
	if !t.added {
		return nil
	}
	return t.notify(nimModify)
}

func (t *windowsTrayController) setContextMenu(items []menuItem) error {
	if err := ensureTrayAPIs(); err != nil {
		return err
	}
	t.clearMenu()
	if len(items) == 0 {
		t.host.app.trayCommandIDs = nil
		return nil
	}
	ids := make(map[uint16]string)
	var accels []accelEntry
	var itemData []*windowsMenuItemData
	nextID := uint16(trayCommandBase)
	menu, err := buildWindowsMenu(items, false, &nextID, ids, &accels, &itemData)
	if err != nil {
		if menu != 0 {
			destroyMenu(menu)
		}
		return err
	}
	t.menu = menu
	t.itemData = itemData
	t.commandIDs = ids
	t.host.app.trayCommandIDs = ids
	return nil
}

func (t *windowsTrayController) destroy() error {
	if t.added {
		_ = t.notify(nimDelete)
		t.added = false
	}
	t.clearMenu()
	t.clearIcon()
	t.host.app.trayCommandIDs = nil
	return nil
}

func (t *windowsTrayController) notify(action uint32) error {
	data := notifyIconDataW{
		Size:            uint32(unsafe.Sizeof(notifyIconDataW{})),
		Wnd:             t.host.hwnd,
		ID:              trayIconID,
		Flags:           nifMessage | nifIcon | nifTip,
		CallbackMessage: wmAppTray,
		Icon:            t.icon,
	}
	copyUTF16Tip(&data.Tip, t.tooltip)
	if shellNotifyIconW(action, &data) == 0 {
		return fmt.Errorf("Shell_NotifyIconW failed: %w", syscall.GetLastError())
	}
	return nil
}

func (t *windowsTrayController) clearIcon() {
	if t.ownedIcon && t.icon != 0 && destroyIcon != nil {
		destroyIcon(t.icon)
	}
	t.icon = 0
	t.ownedIcon = false
}

func (t *windowsTrayController) clearMenu() {
	if t.menu != 0 && destroyMenu != nil {
		destroyMenu(t.menu)
	}
	t.menu = 0
	t.itemData = nil
	t.commandIDs = nil
}

func (t *windowsTrayController) handleCallback(lParam uintptr) {
	switch uint32(lParam) {
	case wmLButtonUp, wmLButtonDblClk:
		t.host.app.dispatchTrayClick()
	case wmRButtonUp, wmContextMenu:
		t.showContextMenu()
	}
}

func (t *windowsTrayController) showContextMenu() {
	if t.menu == 0 || trackPopupMenu == nil {
		return
	}
	var point nativePoint
	getCursorPos(&point)
	setForegroundWindow(t.host.hwnd)
	cmd := trackPopupMenu(t.menu, tpmRightButton|tpmReturnCmd, point.X, point.Y, 0, t.host.hwnd, 0)
	postMessageW(t.host.hwnd, wmNull, 0, 0)
	if cmd == 0 {
		return
	}
	id, ok := t.commandIDs[uint16(cmd)]
	if !ok {
		return
	}
	t.host.app.dispatchTrayMenuClick(id)
}

func (host *nativeWindow) handleTrayCommand(wParam uintptr) bool {
	id := uint16(wParam & 0xffff)
	itemID, ok := host.app.trayCommandIDs[id]
	if !ok {
		return false
	}
	host.app.dispatchTrayMenuClick(itemID)
	return true
}

func loadWindowsTrayIcon(path string) (uintptr, bool, error) {
	if path != "" {
		ptr, err := syscall.UTF16PtrFromString(path)
		if err != nil {
			return 0, false, err
		}
		icon := loadImageW(0, ptr, imageIcon, 0, 0, lrLoadFromFile|lrDefaultSize)
		if icon == 0 {
			return 0, false, fmt.Errorf("LoadImageW %q failed: %w", path, syscall.GetLastError())
		}
		return icon, true, nil
	}
	icon := loadIconW(0, idiApplication)
	if icon == 0 {
		return 0, false, fmt.Errorf("LoadIconW failed: %w", syscall.GetLastError())
	}
	return icon, false, nil
}

func copyUTF16Tip(dst *[128]uint16, tip string) {
	encoded, err := syscall.UTF16FromString(tip)
	if err != nil {
		dst[0] = 0
		return
	}
	n := len(encoded)
	if n > len(dst) {
		n = len(dst)
		encoded[n-1] = 0
	}
	copy(dst[:], encoded[:n])
}
