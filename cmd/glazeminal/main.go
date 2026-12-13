package main

import (
	"flag"
	"log"

	"github.com/chmenegatti/glazeminal/internal/app"
)

func main() {
	debug := flag.Bool("debug", false, "habilita o inspetor do WebView")
	flag.Usage = func() {
		flag.CommandLine.Output().Write([]byte("uso: glazeminal [-debug] [-- comando [args...]]\n"))
		flag.PrintDefaults()
	}
	flag.Parse()
	if err := app.Run(app.Options{Debug: *debug, Cmd: flag.Args()}); err != nil {
		log.Fatal(err)
	}
}
