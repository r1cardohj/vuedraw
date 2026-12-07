//go:build !windows && !darwin

package host

import "fmt"

// unsupportedTrayController rejects tray operations on platforms without a
// native status-item / notify-icon backend (currently Linux and others).
type unsupportedTrayController struct{}

func platformInstallTray(app *application) {
	app.nativeTray = unsupportedTrayController{}
}

func (unsupportedTrayController) create(trayOptions) error {
	return fmt.Errorf("system tray unavailable on this platform")
}

func (unsupportedTrayController) setTooltip(string) error {
	return fmt.Errorf("system tray unavailable on this platform")
}

func (unsupportedTrayController) setImage(string) error {
	return fmt.Errorf("system tray unavailable on this platform")
}

func (unsupportedTrayController) setContextMenu([]menuItem) error {
	return fmt.Errorf("system tray unavailable on this platform")
}

func (unsupportedTrayController) destroy() error {
	return nil
}
