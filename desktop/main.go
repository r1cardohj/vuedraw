package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

func resolveBundlePath(configuredPath, executablePath string) string {
	if configuredPath != "" {
		return configuredPath
	}
	return filepath.Join(filepath.Dir(executablePath), "app.js")
}

func loadApplication(configuredPath, executablePath string) (*application, error) {
	if configuredPath == "" {
		if embeddedBundle != "" {
			return newApplicationFromSource("app.js", embeddedBundle)
		}
		appended, err := readAppendedBundle(executablePath)
		if err != nil {
			return nil, err
		}
		if appended != "" {
			return newApplicationFromSource("app.js", appended)
		}
	}
	return newApplication(resolveBundlePath(configuredPath, executablePath))
}

var watchBundlePath string

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	configuredPath := flag.String("app", "", "path to an external application bundle")
	watch := flag.Bool("reload", false, "reload the application when the bundle changes")
	flag.Parse()
	executablePath, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	app, err := loadApplication(*configuredPath, executablePath)
	if err != nil {
		log.Fatal(err)
	}
	if *watch && *configuredPath != "" {
		watchBundlePath = *configuredPath
	}
	if err := runNativeWindow(app); err != nil {
		log.Fatal(err)
	}
}
