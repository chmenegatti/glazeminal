// Package glz é a linha de comando auxiliar do Glazeminal (o mesmo binário
// chamado como glz). glz show, play e radio mandam ao painel, por uma
// sequência OSC 7777 com a senha GLAZEMINAL_GLZ do painel, o pedido de
// visualização rápida ou do player.
package glz

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/chmenegatti/glazeminal/internal/media"
)

const usage = "uso: glz show <arquivo|pasta> | glz play <pasta|arquivo> | glz radio [termo]\n"

// Run executa glz com args (sem o nome do programa) e devolve o código de
// saída. A sequência vai para o terminal (tty), nunca para stdout, para não
// sujar pipes.
func Run(args []string, getenv func(string) string, tty func() (io.WriteCloser, error), stdout, stderr io.Writer, version string) int {
	if len(args) == 1 && (args[0] == "--version" || args[0] == "-version") {
		fmt.Fprintln(stdout, version)
		return 0
	}
	ok := len(args) == 2 && (args[0] == "show" || args[0] == "play") || len(args) >= 1 && args[0] == "radio"
	if !ok {
		io.WriteString(stderr, usage)
		return 2
	}
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "glz: "+format+"\n", a...)
		return 1
	}
	tok := getenv("GLAZEMINAL_GLZ")
	if tok == "" {
		return fail("só funciona dentro do Glazeminal")
	}
	verb := args[0]
	if verb == "radio" {
		return send(tty, tok, verb, strings.Join(args[1:], " "), fail)
	}
	kind := kinds[verb]
	arg := args[1]
	abs, err := filepath.Abs(arg)
	if err != nil {
		return fail("arquivo não encontrado: %s", arg)
	}
	fi, err := os.Stat(abs)
	switch {
	case err != nil:
		return fail("arquivo não encontrado: %s", arg)
	case fi.IsDir():
		p, ok := kind.first(abs)
		if !ok {
			return fail("nenhuma %s em %s", kind.noun, arg)
		}
		abs = p
	case !fi.Mode().IsRegular() || !kind.is(abs):
		return fail("não é uma %s: %s", kind.noun, arg)
	}
	return send(tty, tok, verb, abs, fail)
}

type kind struct {
	noun  string
	is    func(string) bool
	first func(string) (string, bool)
}

var kinds = map[string]kind{
	"show": {"imagem", media.IsImage, media.FirstImage},
	"play": {"música", media.IsAudio, media.FirstAudio},
}

// send escreve a sequência no terminal.
func send(tty func() (io.WriteCloser, error), tok, verb, arg string, fail func(string, ...any) int) int {
	w, err := tty()
	if err != nil {
		return fail("sem terminal: %v", err)
	}
	defer w.Close()
	seq := "\x1b]7777;glz=" + tok + ";" + verb + ";" + base64.StdEncoding.EncodeToString([]byte(arg)) + "\x1b\\"
	if _, err := io.WriteString(w, seq); err != nil {
		return fail("sem terminal: %v", err)
	}
	return 0
}
