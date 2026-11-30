package main

import (
	"log"
	"runtime"
)

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	app, err := newApplication()
	if err != nil {
		log.Fatal(err)
	}
	if err := runNativeWindow(app); err != nil {
		log.Fatal(err)
	}
}
