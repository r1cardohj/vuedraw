//go:build js

package main

import (
	"log"
	"syscall/js"

	"github.com/r1cardohj/vuedraw/internal/host"
)

func main() {
	js.Global().Set("vuedrawBoot", js.FuncOf(func(_ js.Value, args []js.Value) any {
		go func() {
			if err := host.RunBrowserApp("app.js", args[0].String()); err != nil {
				log.Printf("boot: %v", err)
			}
		}()
		return nil
	}))
	select {}
}
