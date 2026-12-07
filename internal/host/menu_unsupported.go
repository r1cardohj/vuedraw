//go:build !windows && !darwin

package host

import "fmt"

// applyNativeMenuUnsupported is available for hosts that gain a window stub later.
func applyNativeMenuUnsupported([]menuItem) error {
	return fmt.Errorf("system menus unavailable on this platform")
}
