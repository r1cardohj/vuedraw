//go:build windows

package host

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	ofnExplorer          = 0x00080000
	ofnFileMustExist     = 0x00001000
	ofnPathMustExist     = 0x00000800
	ofnAllowMultiSelect  = 0x00000200
	ofnOverwritePrompt   = 0x00000002
	ofnHideReadOnly      = 0x00000004
	bifReturnOnlyFSDirs  = 0x00000001
	bifNewDialogStyle    = 0x00000040
	coInitApartmentThreaded = 0x2
	dialogFileBufferChars   = 32768
)

type openFileNameW struct {
	StructSize      uint32
	Owner           uintptr
	Instance        uintptr
	Filter          *uint16
	CustomFilter    *uint16
	MaxCustomFilter uint32
	FilterIndex     uint32
	File            *uint16
	MaxFile         uint32
	FileTitle       *uint16
	MaxFileTitle    uint32
	InitialDir      *uint16
	Title           *uint16
	Flags           uint32
	FileOffset      uint16
	FileExtension   uint16
	DefExt          *uint16
	CustData        uintptr
	Hook            uintptr
	TemplateName    *uint16
	PvReserved      uintptr
	DwReserved      uint32
	FlagsEx         uint32
}

type browseInfoW struct {
	Owner       uintptr
	PIDLRoot    uintptr
	DisplayName *uint16
	Title       *uint16
	Flags       uint32
	Callback    uintptr
	Param       uintptr
	Image       int32
}

var (
	dialogLibsOnce       sync.Once
	dialogLibsErr        error
	getOpenFileNameW     func(*openFileNameW) int32
	getSaveFileNameW     func(*openFileNameW) int32
	commDlgExtendedError func() uint32
	shBrowseForFolderW   func(*browseInfoW) uintptr
	shGetPathFromIDListW func(uintptr, *uint16) int32
	coTaskMemFree        func(uintptr)
	coInitializeEx       func(uintptr, uint32) uintptr
	coUninitialize       func()
)

func ensureDialogLibs() error {
	dialogLibsOnce.Do(func() {
		comdlg32, err := syscall.LoadLibrary("comdlg32.dll")
		if err != nil {
			dialogLibsErr = err
			return
		}
		shell32, err := syscall.LoadLibrary("shell32.dll")
		if err != nil {
			dialogLibsErr = err
			return
		}
		ole32, err := syscall.LoadLibrary("ole32.dll")
		if err != nil {
			dialogLibsErr = err
			return
		}
		purego.RegisterLibFunc(&getOpenFileNameW, uintptr(comdlg32), "GetOpenFileNameW")
		purego.RegisterLibFunc(&getSaveFileNameW, uintptr(comdlg32), "GetSaveFileNameW")
		purego.RegisterLibFunc(&commDlgExtendedError, uintptr(comdlg32), "CommDlgExtendedError")
		purego.RegisterLibFunc(&shBrowseForFolderW, uintptr(shell32), "SHBrowseForFolderW")
		purego.RegisterLibFunc(&shGetPathFromIDListW, uintptr(shell32), "SHGetPathFromIDListW")
		purego.RegisterLibFunc(&coTaskMemFree, uintptr(ole32), "CoTaskMemFree")
		purego.RegisterLibFunc(&coInitializeEx, uintptr(ole32), "CoInitializeEx")
		purego.RegisterLibFunc(&coUninitialize, uintptr(ole32), "CoUninitialize")
	})
	return dialogLibsErr
}

func nativeOpenFileDialog(app *application, opts dialogOptions) (dialogResult, error) {
	if err := ensureDialogLibs(); err != nil {
		return dialogResult{}, err
	}
	flags := uint32(ofnExplorer | ofnFileMustExist | ofnPathMustExist | ofnHideReadOnly)
	if opts.Multiple {
		flags |= ofnAllowMultiSelect
	}
	return runWindowsFileDialog(app, opts, flags, false)
}

func nativeSaveFileDialog(app *application, opts dialogOptions) (dialogResult, error) {
	if err := ensureDialogLibs(); err != nil {
		return dialogResult{}, err
	}
	flags := uint32(ofnExplorer | ofnPathMustExist | ofnOverwritePrompt | ofnHideReadOnly)
	return runWindowsFileDialog(app, opts, flags, true)
}

func nativeOpenDirectoryDialog(app *application, opts dialogOptions) (dialogResult, error) {
	if err := ensureDialogLibs(); err != nil {
		return dialogResult{}, err
	}
	if hr := coInitializeEx(0, coInitApartmentThreaded); hr == 0 {
		defer coUninitialize()
	}

	display := make([]uint16, 260)
	var titlePtr *uint16
	if opts.Title != "" {
		titlePtr, _ = syscall.UTF16PtrFromString(opts.Title)
	}
	info := browseInfoW{
		Owner:       app.dialogOwner,
		DisplayName: &display[0],
		Title:       titlePtr,
		Flags:       bifReturnOnlyFSDirs | bifNewDialogStyle,
	}
	pidl := shBrowseForFolderW(&info)
	if pidl == 0 {
		return dialogResult{Canceled: true}, nil
	}
	defer coTaskMemFree(pidl)

	pathBuf := make([]uint16, 260)
	if shGetPathFromIDListW(pidl, &pathBuf[0]) == 0 {
		return dialogResult{}, fmt.Errorf("SHGetPathFromIDListW failed")
	}
	path := syscall.UTF16ToString(pathBuf)
	if path == "" {
		return dialogResult{Canceled: true}, nil
	}
	return dialogResult{Paths: []string{path}}, nil
}

func runWindowsFileDialog(app *application, opts dialogOptions, flags uint32, save bool) (dialogResult, error) {
	if hr := coInitializeEx(0, coInitApartmentThreaded); hr == 0 {
		defer coUninitialize()
	}

	fileBuf := make([]uint16, dialogFileBufferChars)
	if name := dialogDefaultFileName(opts.DefaultPath); name != "" {
		copy(fileBuf, utf16FromString(name))
	}

	filter := windowsDialogFilter(opts.Filters)
	var filterPtr *uint16
	if len(filter) > 0 {
		filterPtr = &filter[0]
	}

	var initialDir *uint16
	if dir := dialogDefaultDirectory(opts.DefaultPath); dir != "" {
		initialDir, _ = syscall.UTF16PtrFromString(dir)
	}
	var titlePtr *uint16
	if opts.Title != "" {
		titlePtr, _ = syscall.UTF16PtrFromString(opts.Title)
	}
	var defExt *uint16
	if save {
		if ext := firstDialogExtension(opts.Filters); ext != "" {
			defExt, _ = syscall.UTF16PtrFromString(ext)
		}
	}

	ofn := openFileNameW{
		StructSize:  uint32(unsafe.Sizeof(openFileNameW{})),
		Owner:       app.dialogOwner,
		Filter:      filterPtr,
		FilterIndex: 1,
		File:        &fileBuf[0],
		MaxFile:     uint32(len(fileBuf)),
		InitialDir:  initialDir,
		Title:       titlePtr,
		Flags:       flags,
		DefExt:      defExt,
	}

	var ok int32
	if save {
		ok = getSaveFileNameW(&ofn)
	} else {
		ok = getOpenFileNameW(&ofn)
	}
	if ok == 0 {
		if code := commDlgExtendedError(); code != 0 {
			return dialogResult{}, fmt.Errorf("common dialog error 0x%x", code)
		}
		return dialogResult{Canceled: true}, nil
	}
	paths := parseWindowsFileBuffer(fileBuf, opts.Multiple && !save)
	if len(paths) == 0 {
		return dialogResult{Canceled: true}, nil
	}
	return dialogResult{Paths: paths}, nil
}

func windowsDialogFilter(filters []dialogFilter) []uint16 {
	var parts []string
	if len(filters) == 0 {
		parts = []string{"All Files", "*.*"}
	} else {
		for _, filter := range filters {
			name := filter.Name
			if name == "" {
				name = "Files"
			}
			exts := normalizeDialogExtensions(filter.Extensions)
			pattern := "*.*"
			if len(exts) > 0 {
				joined := make([]string, len(exts))
				for i, ext := range exts {
					joined[i] = "*." + ext
				}
				pattern = strings.Join(joined, ";")
			}
			parts = append(parts, name, pattern)
		}
	}
	return encodeWindowsDoubleNull(parts...)
}

// encodeWindowsDoubleNull builds a NUL-separated UTF-16 buffer terminated by an
// extra NUL (required by GetOpenFileNameW lpstrFilter).
func encodeWindowsDoubleNull(parts ...string) []uint16 {
	var out []uint16
	for _, part := range parts {
		out = append(out, utf16FromString(part)...)
		// utf16FromString already appends a trailing NUL; keep it as the separator.
	}
	out = append(out, 0)
	return out
}

func firstDialogExtension(filters []dialogFilter) string {
	for _, filter := range filters {
		exts := normalizeDialogExtensions(filter.Extensions)
		if len(exts) > 0 {
			return exts[0]
		}
	}
	return ""
}

func utf16FromString(value string) []uint16 {
	encoded, err := syscall.UTF16FromString(value)
	if err != nil {
		return []uint16{0}
	}
	return encoded
}

// parseWindowsFileBuffer handles both single-path and Explorer multi-select
// (directory\0file1\0file2\0\0) results from GetOpenFileNameW.
func parseWindowsFileBuffer(buf []uint16, multi bool) []string {
	parts := splitUTF16Z(buf)
	if len(parts) == 0 {
		return nil
	}
	if !multi || len(parts) == 1 {
		return []string{parts[0]}
	}
	dir := parts[0]
	paths := make([]string, 0, len(parts)-1)
	for _, name := range parts[1:] {
		paths = append(paths, filepath.Join(dir, name))
	}
	return paths
}

func splitUTF16Z(buf []uint16) []string {
	var parts []string
	start := 0
	for i := 0; i < len(buf); i++ {
		if buf[i] != 0 {
			continue
		}
		if i == start {
			break
		}
		parts = append(parts, syscall.UTF16ToString(buf[start:i+1]))
		start = i + 1
	}
	return parts
}
