//go:build windows

package host

import (
	"fmt"
	"strings"
	"sync"
	"syscall"
	"unicode"
	"unicode/utf16"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	mfString      = 0x00000000
	mfPopup       = 0x00000010
	mfSeparator   = 0x00000800
	mfGrayed      = 0x00000001
	wmCommand     = 0x0111
	wmMeasureItem = 0x002c
	wmDrawItem    = 0x002b
	wmInitMenuPopup = 0x0117
	wmEnterMenuLoop = 0x0211
	wmExitMenuLoop  = 0x0212
	wmCreate        = 0x0001
	wmNCDestroy     = 0x0082
	fvirtkey      = 0x01
	fshift        = 0x04
	fcontrol      = 0x08
	falt          = 0x10
	mimStyle      = 0x00000010
	mimBackground = 0x00000002
	mnsNoCheck    = 0x80000000
	miimState     = 0x00000001
	miimID        = 0x00000002
	miimSubMenu   = 0x00000004
	miimData      = 0x00000020
	miimFType     = 0x00000100
	mftOwnerDraw  = 0x00000100
	mftSeparator  = 0x00000800
	mfsDisabled   = 0x00000003
	odtMenu       = 1
	odsSelected   = 0x0001
	odsGrayed     = 0x0002
	odsDisabled   = 0x0004
	colorMenu     = 4
	colorMenuText = 7
	colorHighlight = 13
	colorHighlightText = 14
	colorGrayText = 17
	smCyMenu      = 15
	dtLeft        = 0x0000
	dtRight       = 0x0002
	dtVCenter     = 0x0004
	dtSingleLine  = 0x0020
	dtNoClip      = 0x0100
	transparent   = 1
	defaultGUIFont = 17
	nullPen       = 8
	psSolid       = 0
	whCallWndProc = 4
	gclStyle      = ^uintptr(25) // -26
	gcwAtom       = ^uintptr(31) // -32
	gwlpWndProc   = ^uintptr(3)  // -4
	menuClassAtom = 0x8000       // #32768
	csDropShadow  = 0x00020000
	dwmwaWindowCornerPreference = 33
	dwmwaBorderColor            = 34
	dwmwcpRound                 = 2
	spiGetHighContrast          = 0x0042
	spiGetNonClientMetrics      = 0x0029
	hcfHighContrastOn           = 0x0001
	clearTypeQuality            = 5

	// Typora / WinUI-like popup metrics (DIPs at 96 DPI; keep pixel-simple).
	menuItemHeight      = 28
	menuSeparatorHeight = 9
	menuInset           = 4  // hover / separator inset from menu sides
	menuItemMarginY     = 2  // hover inset from row top/bottom
	menuPadX            = 15 // label/accel padding inside the row
	menuAccelGap        = 28
	menuChevronW        = 12
	menuHoverRadius     = 4
)

// Light Fluent / Typora chrome palette as COLORREF (0x00BBGGRR).
// Hover uses macOS-style system selection blue (#007AFF), not Typora grey.
const (
	menuColorBack      uint32 = 0x00F9F9F9
	menuColorHover     uint32 = 0x00FF7A00 // #007AFF
	menuColorHoverText uint32 = 0x00FFFFFF
	menuColorText      uint32 = 0x001A1A1A
	menuColorSecondary uint32 = 0x005F5F5F
	menuColorDisabled  uint32 = 0x009F9F9F
	menuColorSeparator uint32 = 0x00E5E5E5
	menuColorBorder    uint32 = 0x00E0E0E0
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

type menuItemInfoW struct {
	Size         uint32
	Mask         uint32
	Type         uint32
	State        uint32
	ID           uint32
	SubMenu      uintptr
	BmpChecked   uintptr
	BmpUnchecked uintptr
	ItemData     uintptr
	TypeData     *uint16
	Cch          uint32
	BmpItem      uintptr
}

type measureItemStruct struct {
	CtlType    uint32
	CtlID      uint32
	ItemID     uint32
	ItemWidth  uint32
	ItemHeight uint32
	ItemData   uintptr
}

type drawItemStruct struct {
	CtlType    uint32
	CtlID      uint32
	ItemID     uint32
	ItemAction uint32
	ItemState  uint32
	HwndItem   uintptr
	HDC        uintptr
	RCItem     nativeRect
	ItemData   uintptr
}

type sizeStruct struct {
	CX int32
	CY int32
}

type accelEntry struct {
	FVirt uint8
	Pad   uint8
	Key   uint16
	Cmd   uint16
}

type highContrastW struct {
	Size   uint32
	Flags  uint32
	Scheme *uint16
}

// logFontW matches LOGFONTW.
type logFontW struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         uint8
	Underline      uint8
	StrikeOut      uint8
	CharSet        uint8
	OutPrecision   uint8
	ClipPrecision  uint8
	Quality        uint8
	PitchAndFamily uint8
	FaceName       [32]uint16
}

// nonClientMetricsW matches NONCLIENTMETRICSW (Vista+ with PaddedBorderWidth).
type nonClientMetricsW struct {
	Size             uint32
	BorderWidth      int32
	ScrollWidth      int32
	ScrollHeight     int32
	CaptionWidth     int32
	CaptionHeight    int32
	CaptionFont      logFontW
	SmCaptionWidth   int32
	SmCaptionHeight  int32
	SmCaptionFont    logFontW
	MenuWidth        int32
	MenuHeight       int32
	MenuFont         logFontW
	StatusFont       logFontW
	MessageFont      logFontW
	PaddedBorderWidth int32
}

type cwpStruct struct {
	LParam  uintptr
	WParam  uintptr
	Message uint32
	Hwnd    uintptr
}

// windowsMenuItemData is kept alive for owner-drawn popup items.
type windowsMenuItemData struct {
	label       string
	accelerator string
	separator   bool
	hasSubmenu  bool
	enabled     bool
}

type menuPaintPalette struct {
	back, hover, hoverText, text, secondary, disabled, separator, border uint32
	system                                                               bool
}

var (
	menuAPIsOnce            sync.Once
	menuAPIsErr             error
	createMenu              func() uintptr
	createPopupMenu         func() uintptr
	appendMenuW             func(uintptr, uint32, uintptr, *uint16) int32
	insertMenuItemW         func(uintptr, uint32, int32, *menuItemInfoW) int32
	getMenuItemCount        func(uintptr) int32
	destroyMenu             func(uintptr) int32
	setMenu                 func(uintptr, uintptr) int32
	drawMenuBar             func(uintptr) int32
	createAcceleratorTableW func(*accelEntry, int32) uintptr
	destroyAcceleratorTable func(uintptr) int32
	translateAcceleratorW   func(uintptr, uintptr, *nativeMessage) int32
	setMenuInfoW            func(uintptr, *menuInfoW) int32
	getSystemMetrics        func(int32) int32
	getSysColor             func(int32) uint32
	getSysColorBrush        func(int32) uintptr
	fillRect                func(uintptr, *nativeRect, uintptr) int32
	setTextColor            func(uintptr, uint32) uint32
	setBkMode               func(uintptr, int32) int32
	selectObject            func(uintptr, uintptr) uintptr
	getStockObject          func(int32) uintptr
	getTextExtentPoint32W   func(uintptr, *uint16, int32, *sizeStruct) int32
	drawTextW               func(uintptr, *uint16, int32, *nativeRect, uint32) int32
	excludeClipRect         func(uintptr, int32, int32, int32, int32) int32
	createSolidBrush        func(uint32) uintptr
	deleteObject            func(uintptr) int32
	createPen               func(int32, int32, uint32) uintptr
	roundRectGDI            func(uintptr, int32, int32, int32, int32, int32, int32) int32
	setWindowsHookExW       func(int32, uintptr, uintptr, uint32) uintptr
	unhookWindowsHookEx     func(uintptr) int32
	callNextHookEx          func(uintptr, int32, uintptr, uintptr) uintptr
	getClassLongPtrW        func(uintptr, uintptr) uintptr
	setClassLongPtrW        func(uintptr, uintptr, uintptr) uintptr
	setWindowLongPtrW       func(uintptr, uintptr, uintptr) uintptr
	callWindowProcW         func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr
	getCurrentThreadID      func() uint32
	dwmSetWindowAttribute    func(uintptr, uint32, uintptr, uint32) int32
	systemParametersInfoMenu func(uint32, uint32, uintptr, uint32) int32
	createFontIndirectW      func(*logFontW) uintptr

	menuBackBrush           uintptr
	menuHoverBrush          uintptr
	menuSepBrush            uintptr
	menuUIFont              uintptr
	menuChromeHook          uintptr
	menuChromeWindows       = map[uintptr]uintptr{}
	menuChromeClearedShadow bool
	menuChromeMu            sync.Mutex
	menuHookCallback        uintptr
	menuProcCallback        uintptr
)

func ensureMenuAPIs() error {
	menuAPIsOnce.Do(func() {
		user32, err := syscall.LoadLibrary("user32.dll")
		if err != nil {
			menuAPIsErr = err
			return
		}
		gdi32, err := syscall.LoadLibrary("gdi32.dll")
		if err != nil {
			menuAPIsErr = err
			return
		}
		kernel32, err := syscall.LoadLibrary("kernel32.dll")
		if err != nil {
			menuAPIsErr = err
			return
		}
		purego.RegisterLibFunc(&createMenu, uintptr(user32), "CreateMenu")
		purego.RegisterLibFunc(&createPopupMenu, uintptr(user32), "CreatePopupMenu")
		purego.RegisterLibFunc(&appendMenuW, uintptr(user32), "AppendMenuW")
		purego.RegisterLibFunc(&insertMenuItemW, uintptr(user32), "InsertMenuItemW")
		purego.RegisterLibFunc(&getMenuItemCount, uintptr(user32), "GetMenuItemCount")
		purego.RegisterLibFunc(&destroyMenu, uintptr(user32), "DestroyMenu")
		purego.RegisterLibFunc(&setMenu, uintptr(user32), "SetMenu")
		purego.RegisterLibFunc(&drawMenuBar, uintptr(user32), "DrawMenuBar")
		purego.RegisterLibFunc(&createAcceleratorTableW, uintptr(user32), "CreateAcceleratorTableW")
		purego.RegisterLibFunc(&destroyAcceleratorTable, uintptr(user32), "DestroyAcceleratorTable")
		purego.RegisterLibFunc(&translateAcceleratorW, uintptr(user32), "TranslateAcceleratorW")
		purego.RegisterLibFunc(&setMenuInfoW, uintptr(user32), "SetMenuInfo")
		purego.RegisterLibFunc(&getSystemMetrics, uintptr(user32), "GetSystemMetrics")
		purego.RegisterLibFunc(&getSysColor, uintptr(user32), "GetSysColor")
		purego.RegisterLibFunc(&getSysColorBrush, uintptr(user32), "GetSysColorBrush")
		purego.RegisterLibFunc(&fillRect, uintptr(user32), "FillRect")
		purego.RegisterLibFunc(&drawTextW, uintptr(user32), "DrawTextW")
		purego.RegisterLibFunc(&setWindowsHookExW, uintptr(user32), "SetWindowsHookExW")
		purego.RegisterLibFunc(&unhookWindowsHookEx, uintptr(user32), "UnhookWindowsHookEx")
		purego.RegisterLibFunc(&callNextHookEx, uintptr(user32), "CallNextHookEx")
		purego.RegisterLibFunc(&getClassLongPtrW, uintptr(user32), "GetClassLongPtrW")
		purego.RegisterLibFunc(&setClassLongPtrW, uintptr(user32), "SetClassLongPtrW")
		purego.RegisterLibFunc(&setWindowLongPtrW, uintptr(user32), "SetWindowLongPtrW")
		purego.RegisterLibFunc(&callWindowProcW, uintptr(user32), "CallWindowProcW")
		purego.RegisterLibFunc(&systemParametersInfoMenu, uintptr(user32), "SystemParametersInfoW")
		purego.RegisterLibFunc(&setTextColor, uintptr(gdi32), "SetTextColor")
		purego.RegisterLibFunc(&setBkMode, uintptr(gdi32), "SetBkMode")
		purego.RegisterLibFunc(&selectObject, uintptr(gdi32), "SelectObject")
		purego.RegisterLibFunc(&getStockObject, uintptr(gdi32), "GetStockObject")
		purego.RegisterLibFunc(&getTextExtentPoint32W, uintptr(gdi32), "GetTextExtentPoint32W")
		purego.RegisterLibFunc(&excludeClipRect, uintptr(gdi32), "ExcludeClipRect")
		purego.RegisterLibFunc(&createSolidBrush, uintptr(gdi32), "CreateSolidBrush")
		purego.RegisterLibFunc(&deleteObject, uintptr(gdi32), "DeleteObject")
		purego.RegisterLibFunc(&createPen, uintptr(gdi32), "CreatePen")
		purego.RegisterLibFunc(&roundRectGDI, uintptr(gdi32), "RoundRect")
		purego.RegisterLibFunc(&createFontIndirectW, uintptr(gdi32), "CreateFontIndirectW")
		purego.RegisterLibFunc(&getCurrentThreadID, uintptr(kernel32), "GetCurrentThreadId")
		purego.RegisterLibFunc(&releaseDC, uintptr(user32), "ReleaseDC")
		if dwmapi, err := syscall.LoadLibrary("dwmapi.dll"); err == nil {
			purego.RegisterLibFunc(&dwmSetWindowAttribute, uintptr(dwmapi), "DwmSetWindowAttribute")
		}
		menuHookCallback = syscall.NewCallback(menuChromeHookProc)
		menuProcCallback = syscall.NewCallback(menuChromeWndProc)
	})
	return menuAPIsErr
}

func windowsMenuHighContrast() bool {
	if systemParametersInfoMenu == nil {
		return false
	}
	var info highContrastW
	info.Size = uint32(unsafe.Sizeof(info))
	if systemParametersInfoMenu(spiGetHighContrast, info.Size, uintptr(unsafe.Pointer(&info)), 0) == 0 {
		return false
	}
	return info.Flags&hcfHighContrastOn != 0
}

func logFontFaceName(lf logFontW) string {
	var runes []uint16
	for _, u := range lf.FaceName {
		if u == 0 {
			break
		}
		runes = append(runes, u)
	}
	return strings.TrimSpace(string(utf16.Decode(runes)))
}

func isSerifMenuFallback(face string) bool {
	lower := strings.ToLower(strings.TrimSpace(face))
	if lower == "" {
		return true
	}
	// Classic CJK serif / bitmap UI faces that DEFAULT_GUI_FONT often resolves to.
	for _, bad := range []string{
		"simsun", "nsimsun", "song", "宋体", "新宋体",
		"mingliu", "pmingliu", "mingli",
		"batang", "gulim", "dotum",
		"ms serif", "roman", "times",
	} {
		if strings.Contains(lower, bad) {
			return true
		}
	}
	return false
}

func segoeUILogFont() logFontW {
	lf := logFontW{
		Height:  -12,
		Weight:  400,
		Quality: clearTypeQuality,
	}
	copy(lf.FaceName[:], utf16.Encode([]rune("Segoe UI")))
	return lf
}

// windowsMenuFont returns a cached HFONT for popup items: the system menu
// face from NONCLIENTMETRICS when it is a UI sans-serif, otherwise Segoe UI.
// Never use DEFAULT_GUI_FONT — on Chinese Windows it often resolves to SimSun.
func windowsMenuFont() uintptr {
	if menuUIFont != 0 {
		return menuUIFont
	}
	if createFontIndirectW == nil {
		if getStockObject != nil {
			return getStockObject(defaultGUIFont)
		}
		return 0
	}
	lf := segoeUILogFont()
	if systemParametersInfoMenu != nil {
		var ncm nonClientMetricsW
		ncm.Size = uint32(unsafe.Sizeof(ncm))
		if systemParametersInfoMenu(spiGetNonClientMetrics, ncm.Size, uintptr(unsafe.Pointer(&ncm)), 0) != 0 {
			face := logFontFaceName(ncm.MenuFont)
			if !isSerifMenuFallback(face) {
				lf = ncm.MenuFont
				if lf.Quality == 0 {
					lf.Quality = clearTypeQuality
				}
			}
		}
	}
	menuUIFont = createFontIndirectW(&lf)
	if menuUIFont == 0 {
		fallback := segoeUILogFont()
		menuUIFont = createFontIndirectW(&fallback)
	}
	if menuUIFont == 0 && getStockObject != nil {
		return getStockObject(defaultGUIFont)
	}
	return menuUIFont
}

func windowsMenuPalette() menuPaintPalette {
	if windowsMenuHighContrast() {
		return menuPaintPalette{
			back:      getSysColor(colorMenu),
			hover:     getSysColor(colorHighlight),
			hoverText: getSysColor(colorHighlightText),
			text:      getSysColor(colorMenuText),
			secondary: getSysColor(colorMenuText),
			disabled:  getSysColor(colorGrayText),
			separator: getSysColor(colorGrayText),
			border:    getSysColor(colorGrayText),
			system:    true,
		}
	}
	return menuPaintPalette{
		back:      menuColorBack,
		hover:     menuColorHover,
		hoverText: menuColorHoverText,
		text:      menuColorText,
		secondary: menuColorSecondary,
		disabled:  menuColorDisabled,
		separator: menuColorSeparator,
		border:    menuColorBorder,
	}
}

func ensureMenuBrushes(p menuPaintPalette) {
	if p.system {
		return
	}
	if menuBackBrush == 0 && createSolidBrush != nil {
		menuBackBrush = createSolidBrush(p.back)
	}
	if menuHoverBrush == 0 && createSolidBrush != nil {
		menuHoverBrush = createSolidBrush(p.hover)
	}
	if menuSepBrush == 0 && createSolidBrush != nil {
		menuSepBrush = createSolidBrush(p.separator)
	}
}

func styleWindowsPopupMenu(menu uintptr) {
	if menu == 0 || setMenuInfoW == nil {
		return
	}
	p := windowsMenuPalette()
	ensureMenuBrushes(p)
	info := menuInfoW{
		Size:  uint32(unsafe.Sizeof(menuInfoW{})),
		Mask:  mimStyle,
		Style: mnsNoCheck,
	}
	if !p.system && menuBackBrush != 0 {
		info.Mask |= mimBackground
		info.Background = menuBackBrush
	}
	setMenuInfoW(menu, &info)
}

type windowsMenuState struct {
	menu     uintptr
	accels   uintptr
	itemData []*windowsMenuItemData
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
		host.resetGPUContext()
		host.app.menuCommandIDs = nil
		return nil
	}

	state := &windowsMenuState{}
	ids := make(map[uint16]string)
	var accels []accelEntry
	nextID := uint16(menuCommandBase)
	menu, err := buildWindowsMenu(items, true, &nextID, ids, &accels, &state.itemData)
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
	host.resetGPUContext()
	state.menu = menu
	if len(accels) > 0 {
		table := createAcceleratorTableW(&accels[0], int32(len(accels)))
		if table != 0 {
			state.accels = table
		}
	}
	host.menuState = state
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

func (host *nativeWindow) handleMenuMeasureItem(lParam uintptr) bool {
	info := (*measureItemStruct)(unsafe.Pointer(lParam))
	if info.CtlType != odtMenu {
		return false
	}
	data := windowsMenuDataFrom(info.ItemData)
	if data == nil {
		return false
	}
	width, height := measureWindowsMenuItem(host.hwnd, data)
	info.ItemWidth = uint32(width)
	info.ItemHeight = uint32(height)
	return true
}

func (host *nativeWindow) handleMenuDrawItem(lParam uintptr) bool {
	info := (*drawItemStruct)(unsafe.Pointer(lParam))
	if info.CtlType != odtMenu {
		return false
	}
	data := windowsMenuDataFrom(info.ItemData)
	if data == nil {
		return false
	}
	drawWindowsMenuItem(info, data)
	return true
}

func (host *nativeWindow) handleMenuEnterLoop() {
	startWindowsMenuChrome()
}

func (host *nativeWindow) handleMenuExitLoop() {
	stopWindowsMenuChrome()
}

func (host *nativeWindow) handleMenuInitPopup(wParam uintptr) {
	styleWindowsPopupMenu(wParam)
}

func windowsMenuDataFrom(itemData uintptr) *windowsMenuItemData {
	if itemData == 0 {
		return nil
	}
	return (*windowsMenuItemData)(unsafe.Pointer(itemData))
}

func buildWindowsMenu(items []menuItem, topLevel bool, nextID *uint16, ids map[uint16]string, accels *[]accelEntry, itemData *[]*windowsMenuItemData) (uintptr, error) {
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
		// Drop unused check/icon gutter; owner-draw also omits the unused
		// submenu-arrow column on the right for leaf-only popups.
		styleWindowsPopupMenu(menu)
	}
	for _, item := range items {
		switch menuItemType(item) {
		case "separator":
			if topLevel {
				return menu, fmt.Errorf("separators are not valid top-level menu items")
			}
			data := &windowsMenuItemData{separator: true, enabled: true}
			*itemData = append(*itemData, data)
			if err := insertOwnerDrawMenuItem(menu, 0, 0, true, false, data); err != nil {
				return menu, err
			}
		case "submenu":
			sub, err := buildWindowsMenu(item.Submenu, false, nextID, ids, accels, itemData)
			if err != nil {
				if sub != 0 {
					destroyMenu(sub)
				}
				return menu, err
			}
			if topLevel {
				// Menu-bar labels stay system-drawn; only popup contents are owner-drawn.
				label, _ := syscall.UTF16PtrFromString(item.Label)
				flags := uint32(mfPopup | mfString)
				if !menuItemEnabled(item) {
					flags |= mfGrayed
				}
				if appendMenuW(menu, flags, sub, label) == 0 {
					destroyMenu(sub)
					return menu, fmt.Errorf("AppendMenu submenu failed")
				}
				break
			}
			data := &windowsMenuItemData{
				label:      item.Label,
				hasSubmenu: true,
				enabled:    menuItemEnabled(item),
			}
			*itemData = append(*itemData, data)
			if err := insertOwnerDrawMenuItem(menu, 0, sub, false, !data.enabled, data); err != nil {
				destroyMenu(sub)
				return menu, err
			}
		default:
			cmd := *nextID
			*nextID = cmd + 1
			ids[cmd] = item.ID
			accel := ""
			if item.Accelerator != "" {
				accel = formatWindowsAccelerator(item.Accelerator)
				if entry, ok := windowsAccelEntry(item.Accelerator, cmd); ok {
					*accels = append(*accels, entry)
				}
			}
			data := &windowsMenuItemData{
				label:       item.Label,
				accelerator: accel,
				enabled:     menuItemEnabled(item),
			}
			*itemData = append(*itemData, data)
			if topLevel {
				return menu, fmt.Errorf("top-level menu items must be submenus")
			}
			if err := insertOwnerDrawMenuItem(menu, cmd, 0, false, !data.enabled, data); err != nil {
				return menu, err
			}
		}
	}
	return menu, nil
}

func insertOwnerDrawMenuItem(menu uintptr, id uint16, submenu uintptr, separator, disabled bool, data *windowsMenuItemData) error {
	info := menuItemInfoW{
		Size:     uint32(unsafe.Sizeof(menuItemInfoW{})),
		Mask:     miimFType | miimData | miimState,
		Type:     mftOwnerDraw,
		ItemData: uintptr(unsafe.Pointer(data)),
	}
	if separator {
		info.Type |= mftSeparator
	} else {
		info.Mask |= miimID
		info.ID = uint32(id)
	}
	if submenu != 0 {
		info.Mask |= miimSubMenu
		info.SubMenu = submenu
	}
	if disabled {
		info.State = mfsDisabled
	}
	pos := uint32(0)
	if getMenuItemCount != nil {
		count := getMenuItemCount(menu)
		if count > 0 {
			pos = uint32(count)
		}
	}
	if insertMenuItemW(menu, pos, 1, &info) == 0 {
		return fmt.Errorf("InsertMenuItemW failed: %w", syscall.GetLastError())
	}
	return nil
}

func measureWindowsMenuItem(hwnd uintptr, data *windowsMenuItemData) (width, height int32) {
	height = menuItemHeight
	if sys := getSystemMetrics(smCyMenu); sys > height {
		height = sys
	}
	if data.separator {
		return menuPadX * 2, menuSeparatorHeight
	}
	dc := getDC(hwnd)
	if dc == 0 {
		return 180, height
	}
	font := windowsMenuFont()
	prev := selectObject(dc, font)
	labelW := textWidth(dc, data.label)
	accelW := int32(0)
	if data.accelerator != "" {
		accelW = menuAccelGap + textWidth(dc, data.accelerator)
	}
	chevron := int32(0)
	if data.hasSubmenu {
		chevron = menuChevronW + 4
	}
	selectObject(dc, prev)
	if releaseDC != nil {
		releaseDC(hwnd, dc)
	}
	width = menuInset + menuPadX + labelW + accelW + chevron + menuPadX + menuInset
	if width < 120 {
		width = 120
	}
	return width, height
}

func drawWindowsMenuItem(info *drawItemStruct, data *windowsMenuItemData) {
	p := windowsMenuPalette()
	ensureMenuBrushes(p)
	selected := info.ItemState&odsSelected != 0
	disabled := info.ItemState&(odsGrayed|odsDisabled) != 0 || !data.enabled
	rc := info.RCItem

	// Fill the row with the popup background (Typora soft plate).
	if p.system {
		fillRect(info.HDC, &rc, getSysColorBrush(colorMenu))
	} else if menuBackBrush != 0 {
		fillRect(info.HDC, &rc, menuBackBrush)
	} else {
		fillRect(info.HDC, &rc, getSysColorBrush(colorMenu))
	}

	if data.separator {
		mid := (rc.Top + rc.Bottom) / 2
		line := rc
		line.Left += menuInset + 4
		line.Right -= menuInset + 4
		line.Top = mid
		line.Bottom = mid + 1
		if p.system {
			fillRect(info.HDC, &line, getSysColorBrush(colorGrayText))
		} else if menuSepBrush != 0 {
			fillRect(info.HDC, &line, menuSepBrush)
		}
		return
	}

	if selected && !disabled {
		hover := rc
		hover.Left += menuInset
		hover.Right -= menuInset
		hover.Top += menuItemMarginY
		hover.Bottom -= menuItemMarginY
		fillRoundedMenuRect(info.HDC, hover, menuHoverRadius, p.hover)
	}

	fore := p.text
	secondary := p.secondary
	if selected && !disabled {
		// macOS-style blue selection: white label + shortcut on the hover plate.
		fore = p.hoverText
		secondary = p.hoverText
	}
	if disabled {
		fore = p.disabled
		secondary = p.disabled
	}

	font := windowsMenuFont()
	prev := selectObject(info.HDC, font)
	setBkMode(info.HDC, transparent)
	setTextColor(info.HDC, fore)

	labelRect := rc
	labelRect.Left += menuInset + menuPadX
	labelRect.Right -= menuInset + menuPadX
	if data.hasSubmenu {
		labelRect.Right -= menuChevronW
	}
	if data.accelerator != "" {
		accelRect := labelRect
		setTextColor(info.HDC, secondary)
		drawUTF16(info.HDC, data.accelerator, &accelRect, dtRight|dtVCenter|dtSingleLine|dtNoClip)
		labelRect.Right -= menuAccelGap + textWidth(info.HDC, data.accelerator)
		setTextColor(info.HDC, fore)
	}
	drawUTF16(info.HDC, data.label, &labelRect, dtLeft|dtVCenter|dtSingleLine|dtNoClip)
	if data.hasSubmenu {
		chevronRect := rc
		chevronRect.Left = rc.Right - menuInset - menuPadX - menuChevronW
		chevronRect.Right = rc.Right - menuInset - menuPadX
		setTextColor(info.HDC, secondary)
		drawUTF16(info.HDC, "›", &chevronRect, dtRight|dtVCenter|dtSingleLine|dtNoClip)
	}
	selectObject(info.HDC, prev)
	// Prevent Windows from painting the default submenu arrow over our item.
	if excludeClipRect != nil {
		excludeClipRect(info.HDC, rc.Left, rc.Top, rc.Right, rc.Bottom)
	}
}

func fillRoundedMenuRect(dc uintptr, rc nativeRect, radius int32, color uint32) {
	if rc.Right-rc.Left <= 0 || rc.Bottom-rc.Top <= 0 {
		return
	}
	if roundRectGDI == nil || createSolidBrush == nil || createPen == nil {
		if menuHoverBrush != 0 {
			fillRect(dc, &rc, menuHoverBrush)
		}
		return
	}
	brush := createSolidBrush(color)
	if brush == 0 {
		return
	}
	pen := createPen(psSolid, 1, color)
	if pen == 0 {
		deleteObject(brush)
		return
	}
	oldBrush := selectObject(dc, brush)
	oldPen := selectObject(dc, pen)
	diameter := radius * 2
	if diameter < 2 {
		diameter = 2
	}
	roundRectGDI(dc, rc.Left, rc.Top, rc.Right, rc.Bottom, diameter, diameter)
	selectObject(dc, oldBrush)
	selectObject(dc, oldPen)
	deleteObject(pen)
	deleteObject(brush)
}

func startWindowsMenuChrome() {
	if err := ensureMenuAPIs(); err != nil {
		return
	}
	menuChromeMu.Lock()
	defer menuChromeMu.Unlock()
	if menuChromeHook != 0 || setWindowsHookExW == nil || menuHookCallback == 0 {
		return
	}
	menuChromeHook = setWindowsHookExW(whCallWndProc, menuHookCallback, 0, getCurrentThreadID())
}

func stopWindowsMenuChrome() {
	menuChromeMu.Lock()
	defer menuChromeMu.Unlock()
	if menuChromeHook != 0 && unhookWindowsHookEx != nil {
		unhookWindowsHookEx(menuChromeHook)
		menuChromeHook = 0
	}
	var sample uintptr
	for hwnd, old := range menuChromeWindows {
		if sample == 0 {
			sample = hwnd
		}
		if setWindowLongPtrW != nil && old != 0 {
			setWindowLongPtrW(hwnd, gwlpWndProc, old)
		}
		delete(menuChromeWindows, hwnd)
	}
	if sample != 0 {
		restoreMenuClassDropShadow(sample)
	}
}

func restoreMenuClassDropShadow(hwnd uintptr) {
	if !menuChromeClearedShadow || setClassLongPtrW == nil || getClassLongPtrW == nil {
		return
	}
	style := getClassLongPtrW(hwnd, gclStyle)
	setClassLongPtrW(hwnd, gclStyle, style|csDropShadow)
	menuChromeClearedShadow = false
}

func menuChromeHookProc(code, wParam, lParam uintptr) uintptr {
	if int32(code) >= 0 && lParam != 0 {
		msg := (*cwpStruct)(unsafe.Pointer(lParam))
		if msg.Message == wmCreate && getClassLongPtrW != nil {
			if atom := getClassLongPtrW(msg.Hwnd, gcwAtom); atom == menuClassAtom {
				roundWindowsMenuWindow(msg.Hwnd)
				subclassWindowsMenuWindow(msg.Hwnd)
			}
		}
	}
	if callNextHookEx == nil {
		return 0
	}
	return callNextHookEx(0, int32(code), wParam, lParam)
}

func roundWindowsMenuWindow(hwnd uintptr) {
	p := windowsMenuPalette()
	if dwmSetWindowAttribute != nil && !p.system {
		pref := int32(dwmwcpRound)
		dwmSetWindowAttribute(hwnd, dwmwaWindowCornerPreference, uintptr(unsafe.Pointer(&pref)), 4)
		border := p.border
		dwmSetWindowAttribute(hwnd, dwmwaBorderColor, uintptr(unsafe.Pointer(&border)), 4)
	}
	if getClassLongPtrW != nil && setClassLongPtrW != nil {
		style := getClassLongPtrW(hwnd, gclStyle)
		if style&csDropShadow != 0 {
			// Drop the hard CS_DROPSHADOW band so DWM can supply a soft
			// shadow around the rounded menu window (Typora-like).
			setClassLongPtrW(hwnd, gclStyle, style&^csDropShadow)
			menuChromeMu.Lock()
			menuChromeClearedShadow = true
			menuChromeMu.Unlock()
		}
	}
}

func subclassWindowsMenuWindow(hwnd uintptr) {
	if setWindowLongPtrW == nil || menuProcCallback == 0 {
		return
	}
	menuChromeMu.Lock()
	defer menuChromeMu.Unlock()
	if _, ok := menuChromeWindows[hwnd]; ok {
		return
	}
	old := setWindowLongPtrW(hwnd, gwlpWndProc, menuProcCallback)
	if old == 0 {
		return
	}
	menuChromeWindows[hwnd] = old
}

func menuChromeWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	menuChromeMu.Lock()
	old := menuChromeWindows[hwnd]
	if msg == wmNCDestroy {
		delete(menuChromeWindows, hwnd)
		if len(menuChromeWindows) == 0 {
			restoreMenuClassDropShadow(hwnd)
		}
	}
	menuChromeMu.Unlock()
	if old == 0 || callWindowProcW == nil {
		if defWindowProcW != nil {
			return defWindowProcW(hwnd, msg, wParam, lParam)
		}
		return 0
	}
	return callWindowProcW(old, hwnd, msg, wParam, lParam)
}

func textWidth(dc uintptr, value string) int32 {
	if value == "" {
		return 0
	}
	encoded, err := syscall.UTF16FromString(value)
	if err != nil || len(encoded) == 0 {
		return 0
	}
	var size sizeStruct
	if getTextExtentPoint32W(dc, &encoded[0], int32(len(encoded)-1), &size) == 0 {
		return int32(len(value) * 7)
	}
	return size.CX
}

func drawUTF16(dc uintptr, value string, rect *nativeRect, format uint32) {
	if value == "" {
		return
	}
	ptr, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return
	}
	drawTextW(dc, ptr, -1, rect, format)
}

func formatWindowsAccelerator(value string) string {
	parsed, err := parseMenuAccelerator(value)
	if err != nil {
		return value
	}
	var parts []string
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

var releaseDC func(uintptr, uintptr) int32
