package main

import (
	"flag"
	"log"

	"github.com/r1cardohj/vuedraw"
)

func main() {
	configuredPath := flag.String("app", "", "path to an external application bundle")
	watch := flag.Bool("reload", false, "reload the application when the bundle changes")
	flag.Parse()
	options := vuedraw.Options{}
	if *configuredPath != "" {
		options.Bundle = vuedraw.BundleFile(*configuredPath)
		options.Watch = *watch
	}
	app, err := vuedraw.NewApp(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
