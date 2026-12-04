package main

import (
	"flag"
	"log"

	"github.com/r1cardohj/vuedraw"
)

var applicationBundle vuedraw.Bundle

func main() {
	bundlePath := flag.String("app", "", "path to an external application bundle")
	watch := flag.Bool("reload", false, "reload the application when the bundle changes")
	flag.Parse()
	options := vuedraw.Options{Bundle: applicationBundle}
	if *bundlePath != "" {
		options.Bundle = vuedraw.BundleFile(*bundlePath)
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
