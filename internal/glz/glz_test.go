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
		if code := Run(args, env("k"), ttyTo(&tty), &out, &errb, "v"); code != 2 || errb.String() != usage {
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
		errb.String() != usage {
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

func vseq(tok, verb, payload string) string {
	return "\x1b]7777;glz=" + tok + ";" + verb + ";" + base64.StdEncoding.EncodeToString([]byte(payload)) + "\x1b\\"
}

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var tty, out, errb bytes.Buffer
	code := Run(args, env("k"), ttyTo(&tty), &out, &errb, "v")
	return code, tty.String(), errb.String()
}

func TestVideoInline(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "b.mp4"), nil, 0o644)
	os.WriteFile(filepath.Join(d, "a.webm"), nil, 0o644)
	t.Chdir(d)
	if c, tty, e := run(t, "video", "-i", "--rows", "8", "b.mp4"); c != 0 || tty != vseq("k", "inline-video", `{"target":"`+filepath.Join(d, "b.mp4")+`","rows":8}`) {
		t.Fatalf("%d %q %q", c, tty, e)
	}
	if c, tty, _ := run(t, "video", "-i", "."); c != 0 || tty != vseq("k", "inline-video", `{"target":"`+filepath.Join(d, "a.webm")+`","rows":0}`) {
		t.Fatalf("pasta: %d %q", c, tty)
	}
}

func TestVideoInlineLink(t *testing.T) {
	if c, tty, _ := run(t, "video", "-i", "https://youtu.be/dQw4w9WgXcQ"); c != 0 || tty != vseq("k", "inline-video", `{"target":"https://youtu.be/dQw4w9WgXcQ","rows":0}`) {
		t.Fatalf("%d %q", c, tty)
	}
	if c, _, e := run(t, "video", "-i", "https://ex.com/pagina"); c != 1 || !strings.HasPrefix(e, "glz: link não suportado: ") {
		t.Fatalf("%d %q", c, e)
	}
}

func TestVideoMpv(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "v.mkv")
	os.WriteFile(p, nil, 0o644)
	if c, tty, e := run(t, "video", "--mpv", p); c != 0 || tty != vseq("k", "mpv", p) {
		t.Fatalf("%d %q %q", c, tty, e)
	}
	if c, tty, _ := run(t, "video", "--mpv", "https://youtu.be/dQw4w9WgXcQ"); c != 0 || tty != vseq("k", "mpv", "https://youtu.be/dQw4w9WgXcQ") {
		t.Fatalf("link: %d %q", c, tty)
	}
}

func TestAudioInline(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "a.mp3"), nil, 0o644)
	os.WriteFile(filepath.Join(d, "x.txt"), nil, 0o644)
	t.Chdir(d)
	if c, tty, _ := run(t, "audio", "-i", "a.mp3"); c != 0 || tty != vseq("k", "inline-audio", `{"target":"`+filepath.Join(d, "a.mp3")+`","rows":0}`) {
		t.Fatalf("%d %q", c, tty)
	}
	if c, tty, _ := run(t, "audio", "-i", "https://ex.com/r.mp3"); c != 0 || tty != vseq("k", "inline-audio", `{"target":"https://ex.com/r.mp3","rows":0}`) {
		t.Fatalf("link: %d %q", c, tty)
	}
	if c, _, e := run(t, "audio", "-i", "x.txt"); c != 1 || e != "glz: não é uma música: x.txt\n" {
		t.Fatalf("%d %q", c, e)
	}
	if c, _, e := run(t, "audio", "a.mp3"); c != 2 || !strings.HasPrefix(e, "uso: ") {
		t.Fatalf("sem -i: %d %q", c, e)
	}
}

func TestHTML(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "p.html"), nil, 0o644)
	os.WriteFile(filepath.Join(d, "x.txt"), nil, 0o644)
	big := filepath.Join(d, "g.htm")
	f, _ := os.Create(big)
	f.Truncate(16<<20 + 1)
	f.Close()
	t.Chdir(d)
	if c, tty, _ := run(t, "html", "p.html"); c != 0 || tty != vseq("k", "html", `{"target":"`+filepath.Join(d, "p.html")+`","rows":0}`) {
		t.Fatalf("%d %q", c, tty)
	}
	if c, tty, _ := run(t, "html", "--rows", "30", "p.html"); c != 0 || !strings.Contains(tty, base64.StdEncoding.EncodeToString([]byte(`{"target":"`+filepath.Join(d, "p.html")+`","rows":30}`))) {
		t.Fatalf("rows: %d %q", c, tty)
	}
	if c, _, e := run(t, "html", "x.txt"); c != 1 || e != "glz: não é uma página HTML: x.txt\n" {
		t.Fatalf("%d %q", c, e)
	}
	if c, _, e := run(t, "html", "g.htm"); c != 1 || e != "glz: arquivo grande demais (máx. 16 MiB): g.htm\n" {
		t.Fatalf("%d %q", c, e)
	}
}

func TestRowsInvalid(t *testing.T) {
	for _, r := range []string{"0", "201", "x"} {
		if c, _, e := run(t, "html", "--rows", r, "p.html"); c != 2 || e != "glz: --rows vai de 1 a 200\n" {
			t.Fatalf("%s: %d %q", r, c, e)
		}
	}
}
