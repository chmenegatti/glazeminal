package main

import (
	"flag"
	"fmt"
	"log"
	"net/url"
	"strings"

	"github.com/chmenegatti/glazeminal/internal/app"
)

// version vem do arquivo VERSION pelo Makefile (-ldflags "-X main.version=…").
var version = "dev"

func versionLine() string { return "glazeminal " + version }

func main() {
	showVersion := flag.Bool("version", false, "mostra a versão e sai")
	debug := flag.Bool("debug", false, "habilita o inspetor do WebView")
	perf := flag.Bool("perf", false, "registra no stderr o maior tempo de desenho e o maior intervalo entre frames, por segundo")
	desync := flag.Bool("desync", false, "canvas desynchronized e desenho sem rAF (medição de latência)")
	flag.Usage = func() {
		flag.CommandLine.Output().Write([]byte("uso: glazeminal [-version] [-debug] [-perf] [-desync] [-- comando [args...]]\n"))
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println(versionLine())
		return
	}
	q := []string{"v=" + url.QueryEscape(version)}
	if *perf {
		q = append(q, "perf=1")
	}
	if *desync {
		q = append(q, "desync=1")
	}
	if err := app.Run(app.Options{Debug: *debug, Cmd: flag.Args(), Query: strings.Join(q, "&"), Version: version}); err != nil {
		log.Fatal(err)
	}
}
