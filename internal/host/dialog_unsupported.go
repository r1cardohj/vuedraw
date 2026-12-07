//go:build !windows && !darwin

package host

import "fmt"

func nativeOpenFileDialog(_ *application, _ dialogOptions) (dialogResult, error) {
	return dialogResult{}, fmt.Errorf("file dialogs unavailable on this platform")
}

func nativeSaveFileDialog(_ *application, _ dialogOptions) (dialogResult, error) {
	return dialogResult{}, fmt.Errorf("file dialogs unavailable on this platform")
}

func nativeOpenDirectoryDialog(_ *application, _ dialogOptions) (dialogResult, error) {
	return dialogResult{}, fmt.Errorf("file dialogs unavailable on this platform")
}
