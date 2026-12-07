//go:build darwin

package host

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
)

func nativeOpenFileDialog(app *application, opts dialogOptions) (dialogResult, error) {
	_ = app
	if err := loadCocoaFramework(); err != nil {
		return dialogResult{}, err
	}
	pool := newAutoreleasePool()
	defer pool.Send(selector("drain"))

	panel := objc.ID(objc.GetClass("NSOpenPanel")).Send(selector("openPanel"))
	if panel == 0 {
		return dialogResult{}, fmt.Errorf("create NSOpenPanel")
	}
	configureCocoaOpenPanel(panel, opts, false)
	return runCocoaPanel(panel, opts.Multiple)
}

func nativeSaveFileDialog(app *application, opts dialogOptions) (dialogResult, error) {
	_ = app
	if err := loadCocoaFramework(); err != nil {
		return dialogResult{}, err
	}
	pool := newAutoreleasePool()
	defer pool.Send(selector("drain"))

	panel := objc.ID(objc.GetClass("NSSavePanel")).Send(selector("savePanel"))
	if panel == 0 {
		return dialogResult{}, fmt.Errorf("create NSSavePanel")
	}
	configureCocoaSavePanel(panel, opts)
	return runCocoaPanel(panel, false)
}

func nativeOpenDirectoryDialog(app *application, opts dialogOptions) (dialogResult, error) {
	_ = app
	if err := loadCocoaFramework(); err != nil {
		return dialogResult{}, err
	}
	pool := newAutoreleasePool()
	defer pool.Send(selector("drain"))

	panel := objc.ID(objc.GetClass("NSOpenPanel")).Send(selector("openPanel"))
	if panel == 0 {
		return dialogResult{}, fmt.Errorf("create NSOpenPanel")
	}
	configureCocoaOpenPanel(panel, opts, true)
	return runCocoaPanel(panel, false)
}

func configureCocoaOpenPanel(panel objc.ID, opts dialogOptions, directory bool) {
	configureCocoaPanelCommon(panel, opts)
	if directory {
		panel.Send(selector("setCanChooseFiles:"), false)
		panel.Send(selector("setCanChooseDirectories:"), true)
		panel.Send(selector("setAllowsMultipleSelection:"), false)
		panel.Send(selector("setCanCreateDirectories:"), true)
		return
	}
	panel.Send(selector("setCanChooseFiles:"), true)
	panel.Send(selector("setCanChooseDirectories:"), false)
	panel.Send(selector("setAllowsMultipleSelection:"), opts.Multiple)
	applyCocoaFileTypes(panel, opts.Filters)
}

func configureCocoaSavePanel(panel objc.ID, opts dialogOptions) {
	configureCocoaPanelCommon(panel, opts)
	if name := dialogDefaultFileName(opts.DefaultPath); name != "" {
		panel.Send(selector("setNameFieldStringValue:"), nsString(name))
	}
	applyCocoaFileTypes(panel, opts.Filters)
}

func configureCocoaPanelCommon(panel objc.ID, opts dialogOptions) {
	if opts.Title != "" {
		panel.Send(selector("setTitle:"), nsString(opts.Title))
	}
	if dir := dialogDefaultDirectory(opts.DefaultPath); dir != "" {
		url := objc.ID(objc.GetClass("NSURL")).Send(selector("fileURLWithPath:"), nsString(dir))
		if url != 0 {
			panel.Send(selector("setDirectoryURL:"), url)
		}
	}
}

func applyCocoaFileTypes(panel objc.ID, filters []dialogFilter) {
	var extensions []string
	for _, filter := range filters {
		extensions = append(extensions, normalizeDialogExtensions(filter.Extensions)...)
	}
	if len(extensions) == 0 {
		return
	}
	objects := make([]objc.ID, len(extensions))
	for i, ext := range extensions {
		objects[i] = nsString(ext)
	}
	array := nsArray(objects...)
	if objc.Send[bool](panel, selector("respondsToSelector:"), selector("setAllowedFileTypes:")) {
		panel.Send(selector("setAllowedFileTypes:"), array)
	}
}

func runCocoaPanel(panel objc.ID, multiple bool) (dialogResult, error) {
	// NSModalResponseOK == 1
	response := objc.Send[int](panel, selector("runModal"))
	if response != 1 {
		return dialogResult{Canceled: true}, nil
	}
	if multiple {
		urls := panel.Send(selector("URLs"))
		paths := cocoaURLArrayPaths(urls)
		if len(paths) == 0 {
			return dialogResult{Canceled: true}, nil
		}
		return dialogResult{Paths: paths}, nil
	}
	url := panel.Send(selector("URL"))
	path := cocoaFileURLPath(url)
	if path == "" {
		return dialogResult{Canceled: true}, nil
	}
	return dialogResult{Paths: []string{path}}, nil
}

func cocoaFileURLPath(url objc.ID) string {
	if url == 0 {
		return ""
	}
	return goString(url.Send(selector("path")))
}

func cocoaURLArrayPaths(urls objc.ID) []string {
	if urls == 0 {
		return nil
	}
	count := int(objc.Send[uint](urls, selector("count")))
	paths := make([]string, 0, count)
	for i := 0; i < count; i++ {
		url := urls.Send(selector("objectAtIndex:"), i)
		if path := cocoaFileURLPath(url); path != "" {
			paths = append(paths, path)
		}
	}
	return paths
}

func nsArray(objects ...objc.ID) objc.ID {
	if len(objects) == 0 {
		return objc.ID(objc.GetClass("NSArray")).Send(selector("array"))
	}
	array := objc.ID(objc.GetClass("NSMutableArray")).Send(selector("arrayWithCapacity:"), len(objects))
	for _, object := range objects {
		array.Send(selector("addObject:"), object)
	}
	return array
}
