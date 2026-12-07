//go:build darwin

package host

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
)

const (
	nsEventTypeLeftMouseUp    = 2
	nsEventTypeRightMouseUp   = 4
	nsEventMaskLeftMouseUp    = 1 << nsEventTypeLeftMouseUp
	nsEventMaskRightMouseUp   = 1 << nsEventTypeRightMouseUp
	nsStatusItemLengthVar     = -1.0
)

type darwinTrayController struct {
	host       *nativeWindow
	statusItem objc.ID
	button     objc.ID
	menu       objc.ID
	ids        map[uintptr]string
	tooltip    string
	imagePath  string
}

func (host *nativeWindow) installTraySupport() {
	controller := &darwinTrayController{host: host}
	host.app.nativeTray = controller
	host.trayController = controller
	host.app.flushPendingTray()
}

func (t *darwinTrayController) create(opts trayOptions) error {
	if err := loadCocoaFramework(); err != nil {
		return err
	}
	pool := newAutoreleasePool()
	defer pool.Send(selector("drain"))

	_ = t.destroy()
	bar := objc.ID(objc.GetClass("NSStatusBar")).Send(selector("systemStatusBar"))
	item := bar.Send(selector("statusItemWithLength:"), nsStatusItemLengthVar)
	if item == 0 {
		return fmt.Errorf("create NSStatusItem")
	}
	item.Send(selector("retain"))
	button := item.Send(selector("button"))
	if button == 0 {
		item.Send(selector("release"))
		return fmt.Errorf("NSStatusItem button unavailable")
	}
	button.Send(selector("setTarget:"), t.host.delegate)
	button.Send(selector("setAction:"), selector("vuedrawTrayButtonAction:"))
	// Left and right mouse up so we can distinguish click vs context menu.
	button.Send(selector("sendActionOn:"), int64(nsEventMaskLeftMouseUp|nsEventMaskRightMouseUp))

	t.statusItem = item
	t.button = button
	t.tooltip = opts.Tooltip
	t.imagePath = opts.Image
	if err := t.applyTooltip(); err != nil {
		_ = t.destroy()
		return err
	}
	if err := t.applyImage(); err != nil {
		_ = t.destroy()
		return err
	}
	return nil
}

func (t *darwinTrayController) setTooltip(tooltip string) error {
	t.tooltip = tooltip
	if t.statusItem == 0 {
		return nil
	}
	return t.applyTooltip()
}

func (t *darwinTrayController) setImage(image string) error {
	t.imagePath = image
	if t.statusItem == 0 {
		return nil
	}
	return t.applyImage()
}

func (t *darwinTrayController) setContextMenu(items []menuItem) error {
	if err := loadCocoaFramework(); err != nil {
		return err
	}
	pool := newAutoreleasePool()
	defer pool.Send(selector("drain"))

	t.clearMenu()
	if len(items) == 0 {
		return nil
	}
	ids := make(map[uintptr]string)
	var nextTag uintptr = trayCommandBase
	menu, err := buildCocoaMenuWithAction(t.host, items, "Tray", &nextTag, ids, selector("vuedrawTrayMenuAction:"))
	if err != nil {
		return err
	}
	t.menu = menu
	t.ids = ids
	return nil
}

func (t *darwinTrayController) destroy() error {
	t.clearMenu()
	if t.statusItem != 0 {
		bar := objc.ID(objc.GetClass("NSStatusBar")).Send(selector("systemStatusBar"))
		bar.Send(selector("removeStatusItem:"), t.statusItem)
		t.statusItem.Send(selector("release"))
		t.statusItem = 0
		t.button = 0
	}
	t.tooltip = ""
	t.imagePath = ""
	return nil
}

func (t *darwinTrayController) applyTooltip() error {
	if t.button == 0 {
		return nil
	}
	t.button.Send(selector("setToolTip:"), nsString(t.tooltip))
	return nil
}

func (t *darwinTrayController) applyImage() error {
	if t.button == 0 {
		return nil
	}
	image, err := loadCocoaTrayImage(t.imagePath)
	if err != nil {
		return err
	}
	t.button.Send(selector("setImage:"), image)
	return nil
}

func (t *darwinTrayController) clearMenu() {
	if t.menu != 0 {
		t.menu.Send(selector("release"))
		t.menu = 0
	}
	t.ids = nil
}

func (t *darwinTrayController) handleButtonAction() {
	event := objc.ID(objc.GetClass("NSApp")).Send(selector("currentEvent"))
	if event == 0 {
		t.host.app.dispatchTrayClick()
		return
	}
	eventType := objc.Send[uint64](event, selector("type"))
	switch eventType {
	case nsEventTypeRightMouseUp:
		t.popUpMenu()
	default:
		t.host.app.dispatchTrayClick()
	}
}

func (t *darwinTrayController) popUpMenu() {
	if t.statusItem == 0 || t.menu == 0 {
		return
	}
	t.statusItem.Send(selector("popUpStatusItemMenu:"), t.menu)
}

func loadCocoaTrayImage(path string) (objc.ID, error) {
	if path != "" {
		image := objc.ID(objc.GetClass("NSImage")).Send(selector("alloc")).Send(selector("initWithContentsOfFile:"), nsString(path))
		if image == 0 {
			return 0, fmt.Errorf("load tray image %q", path)
		}
		image.Send(selector("setTemplate:"), true)
		return image, nil
	}
	image := objc.ID(objc.GetClass("NSImage")).Send(selector("imageNamed:"), nsString("NSApplicationIcon"))
	if image == 0 {
		app := objc.ID(objc.GetClass("NSApplication")).Send(selector("sharedApplication"))
		image = app.Send(selector("applicationIconImage"))
	}
	if image == 0 {
		return 0, fmt.Errorf("default tray image unavailable")
	}
	// Status bar icons should be small template-style marks when possible.
	copy := image.Send(selector("copy"))
	if copy != 0 {
		copy.Send(selector("setSize:"), nsSize{Width: 18, Height: 18})
		copy.Send(selector("setTemplate:"), true)
		return copy, nil
	}
	return image, nil
}

func cocoaTrayButtonAction(self objc.ID, _ objc.SEL, _ objc.ID) {
	host := cocoaHost(self)
	if host == nil || host.closed || host.trayController == nil {
		return
	}
	host.trayController.handleButtonAction()
}

func cocoaTrayMenuAction(self objc.ID, _ objc.SEL, sender objc.ID) {
	host := cocoaHost(self)
	if host == nil || host.closed || host.trayController == nil || sender == 0 {
		return
	}
	tag := uintptr(objc.Send[int](sender, selector("tag")))
	id, ok := host.trayController.ids[tag]
	if !ok {
		return
	}
	host.app.dispatchTrayMenuClick(id)
}
