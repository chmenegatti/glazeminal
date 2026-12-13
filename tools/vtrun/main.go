// vtrun roda um programa num PTY ligado ao núcleo do Glazeminal
// (internal/screen), sem janela, segue um roteiro de teclas e imprime a
// tela. Serve para conformidade (vttest, esctest2) e para checar apps.
//
//	vtrun [-cols 80] [-rows 24] [-script roteiro] -- comando [args...]
//
// Roteiro, uma instrução por linha:
//
//	wait 300ms        espera
//	waitexit 10m      espera o processo terminar (ou o prazo)
//	send "texto\r"    manda bytes (string Go entre aspas)
//	key ArrowUp       manda uma tecla pelo mesmo codificador do front
//	dump              imprime a tela (texto)
//	attrs             imprime a tela com atributos
//	# comentário
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/chmenegatti/glazeminal/internal/input"
	"github.com/chmenegatti/glazeminal/internal/screen"
	"github.com/creack/pty"
)

func main() {
	cols := flag.Int("cols", 80, "colunas")
	rows := flag.Int("rows", 24, "linhas")
	script := flag.String("script", "", "arquivo de roteiro (padrão: stdin)")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "uso: vtrun [-cols N] [-rows N] [-script arq] -- comando [args...]")
		os.Exit(2)
	}
	var ptmx *os.File
	var mu sync.Mutex
	scr := screen.New(*cols, *rows, screen.Options{Reply: func(b []byte) {
		if ptmx != nil {
			ptmx.Write(b)
		}
	}})
	cmd := exec.Command(flag.Arg(0), flag.Args()[1:]...)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor", "TERM_PROGRAM=glazeminal")
	var err error
	ptmx, err = pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(*cols), Rows: uint16(*rows)})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	done := make(chan struct{})
	go func() {
		buf := make([]byte, 64*1024)
		for {
			n, err := ptmx.Read(buf)
			if n > 0 {
				mu.Lock()
				scr.Write(buf[:n])
				mu.Unlock()
			}
			if err != nil {
				close(done)
				return
			}
		}
	}()

	var in io.Reader = os.Stdin
	if *script != "" {
		f, err := os.Open(*script)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		in = f
	}
	sc := bufio.NewScanner(in)
	for line := 1; sc.Scan(); line++ {
		op, arg, _ := strings.Cut(strings.TrimSpace(sc.Text()), " ")
		switch op {
		case "", "#":
		case "wait":
			d, err := time.ParseDuration(arg)
			if err != nil {
				fatal(line, err)
			}
			time.Sleep(d)
		case "waitexit":
			d, err := time.ParseDuration(arg)
			if err != nil {
				fatal(line, err)
			}
			select {
			case <-done:
			case <-time.After(d):
				fmt.Fprintln(os.Stderr, "vtrun: prazo esgotado")
			}
		case "send":
			s, err := strconv.Unquote(arg)
			if err != nil {
				fatal(line, err)
			}
			ptmx.Write([]byte(s))
		case "key":
			mu.Lock()
			b := input.EncodeKey(input.Key{Code: arg, Key: arg, Kind: input.Press}, scr.Modes())
			mu.Unlock()
			ptmx.Write(b)
		case "dump", "attrs":
			mu.Lock()
			fmt.Println("----")
			if op == "dump" {
				fmt.Println(scr.Dump())
			} else {
				fmt.Println(scr.DumpAttrs())
			}
			mu.Unlock()
		default:
			if strings.HasPrefix(op, "#") {
				continue
			}
			fatal(line, fmt.Errorf("instrução desconhecida %q", op))
		}
	}
	cmd.Process.Kill()
	select {
	case <-done:
	case <-time.After(time.Second):
	}
}

func fatal(line int, err error) {
	fmt.Fprintf(os.Stderr, "roteiro, linha %d: %v\n", line, err)
	os.Exit(1)
}
