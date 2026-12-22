package session

import (
	"encoding/base64"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/media"
)

type shows struct {
	mu   sync.Mutex
	list []string
	err  error
}

func (s *shows) show(p string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.list = append(s.list, p)
	return s.err
}

func (s *shows) all() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.list...)
}

func TestGlzEnv(t *testing.T) {
	if !slices.Contains(childEnv(nil, "abc"), "GLAZEMINAL_GLZ=abc") {
		t.Fatal("sem GLAZEMINAL_GLZ")
	}
	base := []string{"GLAZEMINAL_GLZ=velha", "HOME=/h"}
	env := childEnv(base, "nova")
	if slices.Contains(env, "GLAZEMINAL_GLZ=velha") || !slices.Contains(env, "GLAZEMINAL_GLZ=nova") {
		t.Fatalf("herdou a senha de fora: %v", env)
	}
	if slices.ContainsFunc(childEnv(base, ""), func(e string) bool { return strings.HasPrefix(e, "GLAZEMINAL_GLZ=") }) {
		t.Fatal("senha vazia não deve ir ao ambiente")
	}
}

// Aberto de dentro de um terminal VTE (GNOME Terminal, Console), o
// VTE_VERSION herdado ligava o vte.sh do Ubuntu: título user@host e marcas
// próprias num terminal que não é o VTE.
func TestChildEnvDropsVTE(t *testing.T) {
	env := childEnv([]string{"VTE_VERSION=7600", "HOME=/h"}, "")
	if slices.ContainsFunc(env, func(e string) bool { return strings.HasPrefix(e, "VTE_VERSION=") }) {
		t.Fatalf("%v", env)
	}
}

func TestOpenImageGoesToShowImage(t *testing.T) {
	k, o, sh := newSink(), &opens{}, &shows{}
	dir := t.TempDir()
	img := filepath.Join(dir, "a b.png")
	os.WriteFile(img, nil, 0o644)
	os.WriteFile(filepath.Join(dir, "x.txt"), nil, 0o644)
	s, err := Start(Options{Cmd: []string{"sleep", "30"}, Dir: dir, Cols: 40, Rows: 5, Out: k.out, Open: o.open, ShowImage: sh.show})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.Handle(bridge.ClientMsg{T: "open", Text: "a b.png", Kind: "path"})
	s.Handle(bridge.ClientMsg{T: "open", Text: (&url.URL{Scheme: "file", Path: img}).String(), Kind: "url"})
	s.Handle(bridge.ClientMsg{T: "open", Text: "x.txt", Kind: "path"})
	s.Handle(bridge.ClientMsg{T: "open", Text: "https://x/a.png", Kind: "url"})
	if got := sh.all(); !reflect.DeepEqual(got, []string{img, img}) {
		t.Fatalf("visualização: %v", got)
	}
	if got := o.all(); !reflect.DeepEqual(got, []string{filepath.Join(dir, "x.txt"), "https://x/a.png"}) {
		t.Fatalf("xdg-open: %v", got)
	}
	sh.err = errors.New("sumiu")
	s.Handle(bridge.ClientMsg{T: "open", Text: "a b.png", Kind: "path"})
	waitFor(t, "toast", func() bool { return k.hasControl(`"t":"toast"`, "Não foi possível abrir: sumiu") })
}

func TestGlzSequenceReachesShowImage(t *testing.T) {
	k, sh := newSink(), &shows{}
	p := "/tmp/z ç;%#😀.png"
	seq := `\033]7777;glz=k;show;` + base64.StdEncoding.EncodeToString([]byte(p)) + `\007`
	s, err := Start(Options{Cmd: []string{"sh", "-c", "printf '" + seq + "'; sleep 30"}, Cols: 40, Rows: 5,
		Out: k.out, GlzToken: "k", ShowImage: sh.show})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "visualização", func() bool { return len(sh.all()) == 1 && sh.all()[0] == p })
}

// Ctrl+clique num nome solto de imagem (saída do ls) abre a visualização
func TestOpenAtBareImageName(t *testing.T) {
	k, sh := newSink(), &shows{}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "azul.png"), nil, 0o644)
	s, err := Start(Options{Cmd: []string{"sh", "-c", "printf 'azul.png'; sleep 30"}, Dir: dir, Cols: 40, Rows: 5, Out: k.out, ShowImage: sh.show})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "saída", func() bool { return strings.Contains(s.Dump(), "azul.png") })
	s.Handle(bridge.ClientMsg{T: "open-at", Sel: &bridge.SelMsg{Op: "open", Col: 2, Row: 0}})
	waitFor(t, "visualização", func() bool { return len(sh.all()) == 1 && sh.all()[0] == filepath.Join(dir, "azul.png") })
}

func TestGlzPlayAndRadioReachSession(t *testing.T) {
	k := newSink()
	var mu sync.Mutex
	var plays, radios []string
	p := "/m/z ç.mp3"
	enc := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
	seq := `\033]7777;glz=k;play;` + enc(p) + `\007\033]7777;glz=k;radio;` + enc("jazz") + `\007`
	s, err := Start(Options{Cmd: []string{"sh", "-c", "printf '" + seq + "'; sleep 30"}, Cols: 40, Rows: 5,
		Out: k.out, GlzToken: "k",
		PlayMusic:   func(x string) error { mu.Lock(); plays = append(plays, x); mu.Unlock(); return nil },
		RadioSearch: func(q string) { mu.Lock(); radios = append(radios, q); mu.Unlock() }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "player", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(plays) == 1 && plays[0] == p && len(radios) == 1 && radios[0] == "jazz"
	})
}

func TestOpenVideoGoesToPlayer(t *testing.T) {
	k, o, vids := newSink(), &opens{}, &shows{}
	dir := t.TempDir()
	mp4 := filepath.Join(dir, "filme.mp4")
	os.WriteFile(mp4, nil, 0o644)
	s, err := Start(Options{Cmd: []string{"sleep", "30"}, Dir: dir, Cols: 40, Rows: 5, Out: k.out, Open: o.open, PlayVideo: vids.show})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.Handle(bridge.ClientMsg{T: "open", Text: "filme.mp4", Kind: "path"})
	s.Handle(bridge.ClientMsg{T: "open", Text: "https://youtu.be/aqz-KE-bpKQ", Kind: "url"})
	waitFor(t, "player", func() bool { return len(vids.all()) == 1 })
	if got := vids.all(); got[0] != mp4 {
		t.Fatal(got)
	}
	if got := o.all(); !reflect.DeepEqual(got, []string{"https://youtu.be/aqz-KE-bpKQ"}) {
		t.Fatalf("abridor: %v", got)
	}
	vids.err = errors.New("sem codec")
	s.Handle(bridge.ClientMsg{T: "open", Text: "filme.mp4", Kind: "path"})
	waitFor(t, "toast", func() bool { return k.hasControl(`"t":"toast"`, "Não foi possível abrir: sem codec") })
}

func TestGlzVideoSequence(t *testing.T) {
	k, vids := newSink(), &shows{}
	s, err := Start(Options{Cmd: []string{"sh", "-c", "printf '\\033]7777;glz=k;video;" + base64.StdEncoding.EncodeToString([]byte("https://youtu.be/aqz-KE-bpKQ")) + "\\033\\\\'; sleep 30"},
		Cols: 40, Rows: 5, Out: k.out, GlzToken: "k", PlayVideo: vids.show})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "glz video", func() bool { return len(vids.all()) == 1 && vids.all()[0] == "https://youtu.be/aqz-KE-bpKQ" })
}

type failInline struct{}

func (failInline) Add(kind, path string) (string, error) {
	return "", errors.New("arquivo grande demais")
}

func TestGlzMpvAndInlineError(t *testing.T) {
	k, mpvs := newSink(), &shows{}
	enc := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
	seq := `\033]7777;glz=k;mpv;` + enc("/v/x.mkv") + `\007\033]7777;glz=k;html;` + enc(`{"target":"/p.html"}`) + `\007`
	s, err := Start(Options{Cmd: []string{"sh", "-c", "printf '" + seq + "'; sleep 30"}, Cols: 40, Rows: 5,
		Out: k.out, GlzToken: "k", Gfx: &media.Store{}, Inline: failInline{}, OpenMpv: mpvs.show})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "mpv", func() bool { return len(mpvs.all()) == 1 && mpvs.all()[0] == "/v/x.mkv" })
	waitFor(t, "toast", func() bool { return k.hasControl(`"t":"toast"`, "Não foi possível mostrar: arquivo grande demais") })
}
