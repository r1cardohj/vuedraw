//go:build windows || darwin

package host

// On Windows and macOS the tray controller is installed when the native window
// is ready so early JS calls can stay pending until then.
func platformInstallTray(*application) {}
