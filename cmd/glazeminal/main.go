package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/chmenegatti/glazeminal/internal/app"
	"github.com/chmenegatti/glazeminal/internal/glz"
)

// version vem do arquivo VERSION pelo Makefile (-ldflags "-X main.version=…").
var version = "dev"

func versionLine() string { return "glazeminal " + version }

// openTTY abre o terminal do processo (a sequência do glz não vai ao stdout)
func openTTY() (io.WriteCloser, error) { return os.OpenFile("/dev/tty", os.O_WRONLY, 0) }

func main() {
	// o mesmo binário chamado como glz (link) é a linha de comando auxiliar
	if filepath.Base(os.Args[0]) == "glz" {
		os.Exit(glz.Run(os.Args[1:], os.Getenv, openTTY, os.Stdout, os.Stderr, versionLine()))
	}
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
