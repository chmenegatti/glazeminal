package session

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/hints"
)

// plugin de links falso: TK-n, e também trechos que o terminal já trata
// (URL, nome de mídia, caminho existente), que devem ser descartados
var fakeRE = regexp.MustCompile(`TK-\d+|https://x\.dev|a\.png|sub/f`)

func fakeLinks(rows []string) []hints.Hint {
	var out []hints.Hint
	for y, r := range rows {
		for _, m := range fakeRE.FindAllStringIndex(r, -1) {
			out = append(out, hints.Hint{Row: y, Col: utf8.RuneCountInString(r[:m[0]]), Len: m[1] - m[0],
				Text: "https://t/" + r[m[0]:m[1]], Kind: "url"})
		}
	}
	return out
}

func TestPluginLinks(t *testing.T) {
	k, o := newSink(), &opens{}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.png"), nil, 0o644)
	os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "sub", "f"), nil, 0o644)
	sh := `printf 'ver TK-1 https://x.dev a.png sub/f\n'; sleep 1.5; printf '\033[2J\033[Hnada aqui\n'; sleep 30`
	s, err := Start(Options{Cmd: []string{"sh", "-c", sh}, Dir: dir, Cols: 60, Rows: 5, Out: k.out, Open: o.open, Links: fakeLinks})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ack := func() { s.Handle(bridge.ClientMsg{T: "ack", N: 100}) }
	waitFor(t, "plinks", func() bool { ack(); return k.hasControl(`"t":"plinks"`, `"links":[{"row":0,"col":4,"len":4}]`) })

	at := func(t string, col int) {
		s.Handle(bridge.ClientMsg{T: t, Sel: &bridge.SelMsg{Op: "open", Col: col, Row: 0}})
	}
	at("open-at", 5)
	waitFor(t, "abriu", func() bool { return len(o.all()) == 1 && o.all()[0] == "https://t/TK-1" })
	at("copy-link", 5)
	waitFor(t, "copiou", func() bool { return k.hasControl(`"t":"copy"`, `https://t/TK-1`) })
	s.Handle(bridge.ClientMsg{T: "hints"})
	waitFor(t, "hints", func() bool { return k.hasControl(`"t":"hints"`, `"text":"https://t/TK-1"`) })

	// tela limpa: o trecho velho não abre mais
	waitFor(t, "tela nova", func() bool { ack(); return strings.Contains(s.Dump(), "nada aqui") })
	time.Sleep(400 * time.Millisecond)
	at("open-at", 5)
	time.Sleep(200 * time.Millisecond)
	if got := o.all(); len(got) != 1 {
		t.Fatalf("abriu link velho: %v", got)
	}
}

// plugin carregado depois da saída: RefreshLinks consulta sem texto novo
func TestRefreshLinksWithoutOutput(t *testing.T) {
	k := newSink()
	var mu sync.Mutex
	on := false
	links := func(rows []string) []hints.Hint {
		mu.Lock()
		defer mu.Unlock()
		if !on {
			return nil
		}
		return fakeLinks(rows)
	}
	s, err := Start(Options{Cmd: []string{"sh", "-c", "printf 'ver TK-1\n'; sleep 30"}, Cols: 40, Rows: 5, Out: k.out, Links: links})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "primeiro plinks", func() bool { s.Handle(bridge.ClientMsg{T: "ack", N: 100}); return k.hasControl(`"t":"plinks"`) })
	mu.Lock()
	on = true
	mu.Unlock()
	s.RefreshLinks()
	waitFor(t, "plinks com o plugin", func() bool { return k.hasControl(`"t":"plinks"`, `"col":4,"len":4`) })
}

// consulta lenta que termina depois de a tela mudar não grava trechos velhos
func TestStaleLinksRunDropped(t *testing.T) {
	k, o := newSink(), &opens{}
	release := make(chan struct{})
	started := make(chan struct{}, 10)
	var mu sync.Mutex
	calls := 0
	links := func(rows []string) []hints.Hint {
		mu.Lock()
		calls++
		n := calls
		mu.Unlock()
		if n == 1 {
			started <- struct{}{}
			<-release
			return []hints.Hint{{Row: 0, Col: 4, Len: 4, Text: "https://t/velho", Kind: "url"}}
		}
		return nil
	}
	sh := `printf 'ver TK-1\n'; sleep 0.6; printf '\033[2J\033[Houtra coisa\n'; sleep 30`
	s, err := Start(Options{Cmd: []string{"sh", "-c", sh}, Cols: 40, Rows: 5, Out: k.out, Open: o.open, Links: links})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	go func() {
		for {
			select {
			case <-time.After(20 * time.Millisecond):
				s.Handle(bridge.ClientMsg{T: "ack", N: 100})
			case <-release:
				return
			}
		}
	}()
	<-started
	waitFor(t, "tela nova", func() bool { return strings.Contains(s.Dump(), "outra coisa") })
	time.Sleep(300 * time.Millisecond) // a consulta da tela nova já rodou
	close(release)
	time.Sleep(200 * time.Millisecond)
	s.Handle(bridge.ClientMsg{T: "open-at", Sel: &bridge.SelMsg{Op: "open", Col: 5, Row: 0}})
	time.Sleep(200 * time.Millisecond)
	if got := o.all(); len(got) != 0 {
		t.Fatalf("abriu link da tela velha: %v", got)
	}
}
