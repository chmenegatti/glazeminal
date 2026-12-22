// Package glz é a linha de comando auxiliar do Glazeminal (o mesmo binário
// chamado como glz). glz show, play, radio e video mandam ao painel, por uma
// sequência OSC 7777 com a senha GLAZEMINAL_GLZ do painel, o pedido de
// visualização rápida ou do player.
package glz

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/chmenegatti/glazeminal/internal/media"
	"github.com/chmenegatti/glazeminal/internal/video"
)

const usage = "uso: glz show <arquivo|pasta> | glz play <pasta|arquivo> | glz radio [termo] | glz video [-i [--rows N] | --mpv] <arquivo|pasta|link> | glz audio -i <arquivo|link> | glz html [--rows N] <arquivo>\n"

// maxHTML é o tamanho máximo de uma página no glz html.
const maxHTML = 16 << 20

// Run executa glz com args (sem o nome do programa) e devolve o código de
// saída. A sequência vai para o terminal (tty), nunca para stdout, para não
// sujar pipes.
func Run(args []string, getenv func(string) string, tty func() (io.WriteCloser, error), stdout, stderr io.Writer, version string) int {
	if len(args) == 1 && (args[0] == "--version" || args[0] == "-version") {
		fmt.Fprintln(stdout, version)
		return 0
	}
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "glz: "+format+"\n", a...)
		return 1
	}
	if len(args) >= 1 && args[0] == "radio" {
		tok := getenv("GLAZEMINAL_GLZ")
		if tok == "" {
			return fail("só funciona dentro do Glazeminal")
		}
		return send(tty, tok, "radio", strings.Join(args[1:], " "), fail)
	}
	o, ok := parseArgs(args)
	if !ok {
		io.WriteString(stderr, usage)
		return 2
	}
	if o.badRows {
		io.WriteString(stderr, "glz: --rows vai de 1 a 200\n")
		return 2
	}
	tok := getenv("GLAZEMINAL_GLZ")
	if tok == "" {
		return fail("só funciona dentro do Glazeminal")
	}
	// verbo do OSC e o que conta como alvo
	verb, kindName := o.cmd, o.cmd
	switch {
	case o.cmd == "video" && o.mpv:
		verb = "mpv"
	case o.cmd == "video" && o.inline:
		verb = "inline-video"
	case o.cmd == "audio":
		verb, kindName = "inline-audio", "play"
	}
	payload := func(target string) string {
		if verb == "inline-video" || verb == "inline-audio" || verb == "html" {
			b, _ := json.Marshal(struct {
				Target string `json:"target"`
				Rows   int    `json:"rows"`
			}{target, o.rows})
			return string(b)
		}
		return target
	}
	arg := o.target
	if strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "https://") {
		switch {
		case o.cmd == "audio":
			return send(tty, tok, verb, payload(arg), fail)
		case o.cmd == "video":
			if _, ok := video.ParseLink(arg); !ok {
				return fail("link não suportado: %s (só YouTube e links diretos de vídeo)", arg)
			}
			return send(tty, tok, verb, payload(arg), fail)
		}
	}
	kind := kinds[kindName]
	abs, err := filepath.Abs(arg)
	if err != nil {
		return fail("arquivo não encontrado: %s", arg)
	}
	fi, err := os.Stat(abs)
	switch {
	case err != nil:
		return fail("arquivo não encontrado: %s", arg)
	case fi.IsDir() && kind.first != nil:
		p, ok := kind.first(abs)
		if !ok {
			return fail("%s em %s", kind.none, arg)
		}
		abs = p
	case !fi.Mode().IsRegular() || !kind.is(abs):
		return fail("não é %s: %s", kind.a, arg)
	case o.cmd == "html" && fi.Size() > maxHTML:
		return fail("arquivo grande demais (máx. 16 MiB): %s", arg)
	}
	return send(tty, tok, verb, payload(abs), fail)
}

type opts struct {
	cmd, target string
	inline, mpv bool
	rows        int
	badRows     bool
}

// parseArgs lê <comando> [opções] <alvo>; false = uso errado.
func parseArgs(args []string) (opts, bool) {
	if len(args) < 2 {
		return opts{}, false
	}
	o := opts{cmd: args[0]}
	rest := args[1:]
	hasRows := false
	for len(rest) > 1 {
		switch rest[0] {
		case "-i":
			o.inline = true
		case "--mpv":
			o.mpv = true
		case "--rows":
			if len(rest) < 3 {
				return o, false
			}
			hasRows = true
			n, err := strconv.Atoi(rest[1])
			if err != nil || n < 1 || n > 200 {
				o.badRows = true
			}
			o.rows = n
			rest = rest[1:]
		default:
			return o, false
		}
		rest = rest[1:]
	}
	if len(rest) != 1 {
		return o, false
	}
	o.target = rest[0]
	switch o.cmd {
	case "show", "play":
		return o, !o.inline && !o.mpv && !hasRows
	case "video":
		return o, !(o.inline && o.mpv) && (!hasRows || o.inline)
	case "audio":
		return o, o.inline && !o.mpv && !hasRows
	case "html":
		return o, !o.inline && !o.mpv
	}
	return o, false
}

type kind struct {
	none, a string // "nenhuma imagem", "uma imagem"
	is      func(string) bool
	first   func(string) (string, bool)
}

var kinds = map[string]kind{
	"show":  {"nenhuma imagem", "uma imagem", media.IsImage, media.FirstImage},
	"play":  {"nenhuma música", "uma música", media.IsAudio, media.FirstAudio},
	"video": {"nenhum vídeo", "um vídeo", media.IsVideo, media.FirstVideo},
	"html":  {"", "uma página HTML", isHTML, nil},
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

func isHTML(name string) bool {
	e := strings.ToLower(filepath.Ext(name))
	return e == ".html" || e == ".htm"
}
