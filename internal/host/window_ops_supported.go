//go:build windows || darwin

package host

import "fmt"

var errWindowOpsUnavailable = fmt.Errorf("window show/quit unavailable until the native window is ready")

// On Windows and macOS, show/quit hooks are installed when the native window starts.
func platformInstallWindowOps(*application) {}
