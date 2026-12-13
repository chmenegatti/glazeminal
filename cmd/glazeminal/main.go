package main

import (
	"flag"
	"log"

	"github.com/chmenegatti/glazeminal/internal/app"
)

func main() {
	debug := flag.Bool("debug", false, "habilita o inspetor do WebView")
	flag.Parse()
	if err := app.Run(app.Options{Debug: *debug}); err != nil {
		log.Fatal(err)
	}
}
