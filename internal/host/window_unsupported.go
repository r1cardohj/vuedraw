//go:build !windows && !darwin

package host

import "fmt"

func runNativeWindow(_ *application) error {
	return fmt.Errorf("the current native backend only supports Windows and macOS")
}

func platformReduceMotion() bool {
	return false
}
