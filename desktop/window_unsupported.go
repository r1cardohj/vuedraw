//go:build !windows

package main

import "fmt"

func runNativeWindow(_ *application) error {
	return fmt.Errorf("the current native backend only supports Windows")
}
