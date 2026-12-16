// Package glz é a linha de comando auxiliar do Glazeminal (o mesmo binário
// chamado como glz). glz show manda ao painel, por uma sequência OSC 7777
// com a senha GLAZEMINAL_GLZ do painel, o pedido de visualização rápida.
package glz

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/chmenegatti/glazeminal/internal/media"
)

const usage = "uso: glz show <arquivo|pasta>\n"

// Run executa glz com args (sem o nome do programa) e devolve o código de
// saída. A sequência vai para o terminal (tty), nunca para stdout, para não
// sujar pipes.
func Run(args []string, getenv func(string) string, tty func() (io.WriteCloser, error), stdout, stderr io.Writer, version string) int {
	if len(args) == 1 && (args[0] == "--version" || args[0] == "-version") {
		fmt.Fprintln(stdout, version)
		return 0
	}
	if len(args) != 2 || args[0] != "show" {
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
		p, ok := media.FirstImage(abs)
		if !ok {
			return fail("nenhuma imagem em %s", arg)
		}
		abs = p
	case !fi.Mode().IsRegular() || !media.IsImage(abs):
		return fail("não é uma imagem: %s", arg)
	}
	w, err := tty()
	if err != nil {
		return fail("sem terminal: %v", err)
	}
	defer w.Close()
	seq := "\x1b]7777;glz=" + tok + ";show;" + base64.StdEncoding.EncodeToString([]byte(abs)) + "\x1b\\"
	if _, err := io.WriteString(w, seq); err != nil {
		return fail("sem terminal: %v", err)
	}
	return 0
}
