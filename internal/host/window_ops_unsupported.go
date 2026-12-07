//go:build !windows && !darwin

package host

import "fmt"

var errWindowOpsUnavailable = fmt.Errorf("window show/quit unavailable on this platform")

func platformInstallWindowOps(*application) {}
