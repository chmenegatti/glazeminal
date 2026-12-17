package glz

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }

func env(tok string) func(string) string {
	return func(k string) string {
		if k == "GLAZEMINAL_GLZ" {
			return tok
		}
		return ""
	}
}

func ttyTo(b *bytes.Buffer) func() (io.WriteCloser, error) {
	return func() (io.WriteCloser, error) { return nopCloser{b}, nil }
}

func seq(tok, p string) string {
	return "\x1b]7777;glz=" + tok + ";show;" + base64.StdEncoding.EncodeToString([]byte(p)) + "\x1b\\"
}

func TestShowWritesSequenceToTTY(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "z ç;%#😀.png")
	os.WriteFile(p, nil, 0o644)
	var tty, out, errb bytes.Buffer
	code := Run([]string{"show", p}, env("k"), ttyTo(&tty), &out, &errb, "glazeminal 1")
	if code != 0 || tty.String() != seq("k", p) || out.Len() != 0 || errb.Len() != 0 {
		t.Fatalf("%d %q %q", code, tty.String(), errb.String())
	}
}

func TestShowRelativeAndDir(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "b.png"), nil, 0o644)
	os.WriteFile(filepath.Join(d, "a.png"), nil, 0o644)
	t.Chdir(d)
	cases := map[string]string{"b.png": "b.png", ".": "a.png", d: "a.png"}
	for arg, want := range cases {
		var tty, out, errb bytes.Buffer
		if code := Run([]string{"show", arg}, env("k"), ttyTo(&tty), &out, &errb, "v"); code != 0 || tty.String() != seq("k", filepath.Join(d, want)) {
			t.Fatalf("%s: %d %q %q", arg, code, tty.String(), errb.String())
		}
	}
}

func TestShowErrors(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "x.txt"), nil, 0o644)
	os.WriteFile(filepath.Join(d, "ok.png"), nil, 0o644)
	vazia := filepath.Join(d, "vazia")
	os.Mkdir(vazia, 0o755)
	t.Chdir(d)
	cases := []struct {
		args []string
		tok  string
		msg  string
	}{
		{[]string{"show", "ok.png"}, "", "glz: só funciona dentro do Glazeminal\n"},
		{[]string{"show", "x.png"}, "k", "glz: arquivo não encontrado: x.png\n"},
		{[]string{"show", "x.txt"}, "k", "glz: não é uma imagem: x.txt\n"},
		{[]string{"show", vazia}, "k", "glz: nenhuma imagem em " + vazia + "\n"},
	}
	for _, c := range cases {
		var tty, out, errb bytes.Buffer
		if code := Run(c.args, env(c.tok), ttyTo(&tty), &out, &errb, "v"); code != 1 || errb.String() != c.msg || tty.Len() != 0 {
			t.Fatalf("%v: %d %q", c.args, code, errb.String())
		}
	}
	var out, errb bytes.Buffer
	fail := func() (io.WriteCloser, error) { return nil, errors.New("sem terminal") }
	if code := Run([]string{"show", "ok.png"}, env("k"), fail, &out, &errb, "v"); code != 1 || !bytes.HasPrefix(errb.Bytes(), []byte("glz: ")) {
		t.Fatalf("tty: %d %q", code, errb.String())
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"tocar"}, {"show"}, {"play"}, {"play", "a", "b"}} {
		var tty, out, errb bytes.Buffer
		if code := Run(args, env("k"), ttyTo(&tty), &out, &errb, "v"); code != 2 || errb.String() != "uso: glz show <arquivo|pasta> | glz play <pasta|arquivo> | glz radio [termo] | glz video <arquivo|pasta|link>\n" {
			t.Fatalf("%v: %d %q", args, code, errb.String())
		}
	}
	var tty, out, errb bytes.Buffer
	if code := Run([]string{"--version"}, env(""), ttyTo(&tty), &out, &errb, "glazeminal 1"); code != 0 || out.String() != "glazeminal 1\n" {
		t.Fatalf("%d %q", code, out.String())
	}
}

func seqVerb(tok, verb, arg string) string {
	return "\x1b]7777;glz=" + tok + ";" + verb + ";" + base64.StdEncoding.EncodeToString([]byte(arg)) + "\x1b\\"
}

func TestPlayFolderAndFile(t *testing.T) {
	d := t.TempDir()
	for _, n := range []string{"b.mp3", "a.ogg", "capa.jpg"} {
		os.WriteFile(filepath.Join(d, n), nil, 0o644)
	}
	t.Chdir(d)
	for arg, want := range map[string]string{".": "a.ogg", d: "a.ogg", "b.mp3": "b.mp3"} {
		var tty, out, errb bytes.Buffer
		if code := Run([]string{"play", arg}, env("k"), ttyTo(&tty), &out, &errb, "v"); code != 0 || tty.String() != seqVerb("k", "play", filepath.Join(d, want)) {
			t.Fatalf("%s: %d %q %q", arg, code, tty.String(), errb.String())
		}
	}
}

func TestPlayErrors(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "x.txt"), nil, 0o644)
	os.Mkdir(filepath.Join(d, "vazio"), 0o755)
	t.Chdir(d)
	for arg, want := range map[string]string{
		"vazio":    "glz: nenhuma música em vazio\n",
		"x.txt":    "glz: não é uma música: x.txt\n",
		"nada.mp3": "glz: arquivo não encontrado: nada.mp3\n",
	} {
		var tty, out, errb bytes.Buffer
		if code := Run([]string{"play", arg}, env("k"), ttyTo(&tty), &out, &errb, "v"); code != 1 || errb.String() != want || tty.Len() != 0 {
			t.Fatalf("%s: %d %q", arg, code, errb.String())
		}
	}
	var errb bytes.Buffer
	if code := Run([]string{"play", "x"}, env(""), ttyTo(&bytes.Buffer{}), &bytes.Buffer{}, &errb, "v"); code != 1 || errb.String() != "glz: só funciona dentro do Glazeminal\n" {
		t.Fatal(code, errb.String())
	}
}

func TestRadio(t *testing.T) {
	for args, want := range map[string]string{"": "", "rock anos 80": "rock anos 80", "jazz": "jazz"} {
		var tty, out, errb bytes.Buffer
		a := []string{"radio"}
		if args != "" {
			a = append(a, strings.Fields(args)...)
		}
		if code := Run(a, env("k"), ttyTo(&tty), &out, &errb, "v"); code != 0 || tty.String() != seqVerb("k", "radio", want) {
			t.Fatalf("%q: %d %q %q", args, code, tty.String(), errb.String())
		}
	}
}

func TestUsageNew(t *testing.T) {
	var errb bytes.Buffer
	if code := Run([]string{"tocar"}, env("k"), ttyTo(&bytes.Buffer{}), &bytes.Buffer{}, &errb, "v"); code != 2 ||
		errb.String() != "uso: glz show <arquivo|pasta> | glz play <pasta|arquivo> | glz radio [termo] | glz video <arquivo|pasta|link>\n" {
		t.Fatal(code, errb.String())
	}
}

func TestVideo(t *testing.T) {
	d := t.TempDir()
	for _, n := range []string{"b.mp4", "a.mkv", "x.mp3"} {
		os.WriteFile(filepath.Join(d, n), nil, 0o644)
	}
	os.Mkdir(filepath.Join(d, "sem"), 0o755)
	t.Chdir(d)
	for arg, want := range map[string]string{".": filepath.Join(d, "a.mkv"), "b.mp4": filepath.Join(d, "b.mp4"),
		"https://youtu.be/aqz-KE-bpKQ?t=90": "https://youtu.be/aqz-KE-bpKQ?t=90", "https://x/v.m3u8": "https://x/v.m3u8"} {
		var tty, out, errb bytes.Buffer
		if code := Run([]string{"video", arg}, env("k"), ttyTo(&tty), &out, &errb, "v"); code != 0 || tty.String() != seqVerb("k", "video", want) {
			t.Fatalf("%s: %d %q %q", arg, code, tty.String(), errb.String())
		}
	}
	for arg, want := range map[string]string{
		"sem":                 "glz: nenhum vídeo em sem\n",
		"x.mp3":               "glz: não é um vídeo: x.mp3\n",
		"https://x/p.html":    "glz: link não suportado: https://x/p.html (só YouTube e links diretos de vídeo)\n",
		"https://vimeo.com/1": "glz: link não suportado: https://vimeo.com/1 (só YouTube e links diretos de vídeo)\n",
	} {
		var tty, out, errb bytes.Buffer
		if code := Run([]string{"video", arg}, env("k"), ttyTo(&tty), &out, &errb, "v"); code != 1 || errb.String() != want || tty.Len() != 0 {
			t.Fatalf("%s: %d %q", arg, code, errb.String())
		}
	}
	var errb bytes.Buffer
	if code := Run([]string{"show", "sem"}, env("k"), ttyTo(&bytes.Buffer{}), &bytes.Buffer{}, &errb, "v"); code != 1 || errb.String() != "glz: nenhuma imagem em sem\n" {
		t.Fatal(code, errb.String())
	}
}
