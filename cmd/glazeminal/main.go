package main

import (
	"flag"
	"log"
	"strings"

	"github.com/chmenegatti/glazeminal/internal/app"
)

func main() {
	debug := flag.Bool("debug", false, "habilita o inspetor do WebView")
	perf := flag.Bool("perf", false, "registra no stderr o maior tempo de desenho e o maior intervalo entre frames, por segundo")
	desync := flag.Bool("desync", false, "canvas desynchronized e desenho sem rAF (medição de latência)")
	flag.Usage = func() {
		flag.CommandLine.Output().Write([]byte("uso: glazeminal [-debug] [-perf] [-desync] [-- comando [args...]]\n"))
		flag.PrintDefaults()
	}
	flag.Parse()
	var q []string
	if *perf {
		q = append(q, "perf=1")
	}
	if *desync {
		q = append(q, "desync=1")
	}
	if err := app.Run(app.Options{Debug: *debug, Cmd: flag.Args(), Query: strings.Join(q, "&")}); err != nil {
		log.Fatal(err)
	}
}
