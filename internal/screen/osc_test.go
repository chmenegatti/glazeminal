package screen

import (
	"encoding/base64"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func newWithEvents(cols, rows int) (*Screen, *[]Event, *replies) {
	var evs []Event
	r := &replies{}
	s := New(cols, rows, Options{
		Event: func(e Event) { evs = append(evs, e) },
		Reply: func(b []byte) { r.b.Write(b) },
	})
	return s, &evs, r
}

func TestOSCTitle(t *testing.T) {
	s, evs, _ := newWithEvents(10, 2)
	s.Write([]byte("\x1b]0;um título\x07\x1b]2;outro\x1b\\\x1b]1;ícone\x07"))
	want := []Event{EvTitle{Title: "um título"}, EvTitle{Title: "outro"}}
	if !reflect.DeepEqual(*evs, want) {
		t.Fatalf("eventos = %#v", *evs)
	}
}

func TestOSC7Decode(t *testing.T) {
	s, evs, _ := newWithEvents(10, 2)
	s.Write([]byte("\x1b]7;file://host/home/c%C3%A9sar\x07"))
	want := []Event{EvCwd{Host: "host", Path: "/home/césar"}}
	if !reflect.DeepEqual(*evs, want) {
		t.Fatalf("eventos = %#v", *evs)
	}
}

func TestOSC8LinkCells(t *testing.T) {
	s := New(20, 2, Options{})
	s.Write([]byte("a\x1b]8;id=x;https://ex.com\x1b\\bc\x1b[0md\x1b]8;;\x1b\\e"))
	cells := s.lines[0].Cells
	if cells[0].Link != 0 || cells[4].Link != 0 {
		t.Fatalf("fora do link: %d %d", cells[0].Link, cells[4].Link)
	}
	id := cells[1].Link
	if id == 0 || cells[2].Link != id || cells[3].Link != id {
		t.Fatalf("células do link: %d %d %d (SGR 0 não fecha link)", cells[1].Link, cells[2].Link, cells[3].Link)
	}
	if uri, ok := s.Link(id); !ok || uri != "https://ex.com" {
		t.Fatalf("Link(%d) = %q %v", id, uri, ok)
	}
	s.Write([]byte("\x1b]8;id=x;https://ex.com\x1b\\f"))
	if s.lines[0].Cells[5].Link != id {
		t.Fatal("mesmo id + URI deveria reaproveitar o link")
	}
}

func TestOSC52WriteOnly(t *testing.T) {
	s, evs, r := newWithEvents(10, 2)
	s.Write([]byte("\x1b]52;c;b2zDoQ==\x07\x1b]52;c;?\x07\x1b]52;c;!!inválido\x07"))
	want := []Event{EvClipboard{Target: "c", Data: []byte("olá")}}
	if !reflect.DeepEqual(*evs, want) {
		t.Fatalf("eventos = %#v", *evs)
	}
	if got := r.take(); got != "" {
		t.Fatalf("consulta ao clipboard não pode responder: %q", got)
	}
}

func TestOSC4Query(t *testing.T) {
	s, _, r := newWithEvents(10, 2)
	s.Write([]byte("\x1b]4;1;?\x07"))
	if got := r.take(); got != "\x1b]4;1;rgb:cdcd/3131/3131\x1b\\" {
		t.Fatalf("resposta = %q", got)
	}
	s.Write([]byte("\x1b]4;1;#102030\x07\x1b]4;1;?\x07"))
	if got := r.take(); got != "\x1b]4;1;rgb:1010/2020/3030\x1b\\" {
		t.Fatalf("após definir = %q", got)
	}
	s.Write([]byte("\x1b]104\x07\x1b]4;1;?\x07"))
	if got := r.take(); got != "\x1b]4;1;rgb:cdcd/3131/3131\x1b\\" {
		t.Fatalf("após reset = %q", got)
	}
}

func TestOSC11Set(t *testing.T) {
	s, evs, r := newWithEvents(10, 2)
	s.Write([]byte("\x1b]11;rgb:ff/80/0\x07\x1b]11;?\x07"))
	if got := r.take(); got != "\x1b]11;rgb:ffff/8080/0000\x1b\\" {
		t.Fatalf("resposta = %q", got)
	}
	if s.Palette().BG != 0xff8000 {
		t.Fatalf("BG = %06x", s.Palette().BG)
	}
	if len(*evs) == 0 || !reflect.DeepEqual((*evs)[0], EvColorsChanged{}) {
		t.Fatalf("eventos = %#v", *evs)
	}
	s.Write([]byte("\x1b]10;red\x07"))
	if s.Palette().FG != 0xcd3131 {
		t.Fatalf("FG por nome = %06x", s.Palette().FG)
	}
}

func TestLongTitleIsCapped(t *testing.T) {
	s := New(10, 2, Options{})
	s.Write([]byte("\x1b]2;" + strings.Repeat("ã", 5000) + "\x07"))
	f := s.TakeFrame()
	if f.Title == nil || len(*f.Title) > MaxTitleBytes || !utf8.ValidString(*f.Title) {
		t.Fatalf("título com %d bytes", len(*f.Title))
	}
}

func TestLinkAt(t *testing.T) {
	s := New(20, 3, Options{})
	s.Write([]byte("x\x1b]8;;https://a.b\x07link\x1b]8;;\x07 y"))
	if u, ok := s.LinkAt(Point{Col: 1, Row: 0}); !ok || u != "https://a.b" {
		t.Fatalf("%q %v", u, ok)
	}
	if _, ok := s.LinkAt(Point{Col: 6, Row: 0}); ok {
		t.Fatal("fora do link")
	}
	if _, ok := s.LinkAt(Point{Col: 99, Row: 9}); ok {
		t.Fatal("fora da tela")
	}
}

// OSC 7 sem percent-encoding (outros programas): usa o caminho cru em vez
// de descartar.
func TestOSC7RawPathFallback(t *testing.T) {
	var got []EvCwd
	s := New(20, 3, Options{Event: func(e Event) {
		if c, ok := e.(EvCwd); ok {
			got = append(got, c)
		}
	}})
	s.Write([]byte("\x1b]7;file://h/tmp/50%\x07\x1b]7;file://h/tmp/a%20b\x07"))
	if len(got) != 2 || got[0].Path != "/tmp/50%" || got[1].Path != "/tmp/a b" {
		t.Fatalf("%+v", got)
	}
}

func TestOSC7777Show(t *testing.T) {
	path := "/tmp/z ç;%#😀.png"
	b64 := base64.StdEncoding.EncodeToString([]byte(path))
	var got []string
	s := New(80, 24, Options{GlzToken: "seg", Event: func(e Event) {
		if ev, ok := e.(EvShowImage); ok {
			got = append(got, ev.Path)
		}
	}})
	s.Write([]byte("\x1b]7777;glz=seg;show;" + b64 + "\x07"))
	s.Write([]byte("\x1b]7777;glz=errada;show;" + b64 + "\x1b\\")) // cat de arquivo
	s.Write([]byte("\x1b]7777;show;" + b64 + "\x07"))
	s.Write([]byte("\x1b]7777;glz=seg;show;%%%\x07"))                                                          // base64 ruim
	s.Write([]byte("\x1b]7777;glz=seg;show;" + base64.StdEncoding.EncodeToString([]byte("rel.png")) + "\x07")) // relativo
	s.Write([]byte("\x1b]7777;glz=seg;tocar;" + b64 + "\x07"))                                                 // verbo desconhecido
	if len(got) != 1 || got[0] != path {
		t.Fatalf("%q", got)
	}
	for _, r := range s.VisibleRunes() {
		if strings.TrimSpace(string(r)) != "" {
			t.Fatalf("sujou a tela: %q", string(r))
		}
	}
	s2 := New(80, 24, Options{Event: func(e Event) {
		if _, ok := e.(EvShowImage); ok {
			t.Fatal("sem senha configurada")
		}
	}})
	s2.Write([]byte("\x1b]7777;glz=;show;" + b64 + "\x07"))
}

func TestOSC7777PlayAndRadio(t *testing.T) {
	enc := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
	var plays, radios []string
	s := New(80, 24, Options{GlzToken: "seg", Event: func(e Event) {
		switch ev := e.(type) {
		case EvPlay:
			plays = append(plays, ev.Path)
		case EvRadio:
			radios = append(radios, ev.Query)
		}
	}})
	s.Write([]byte("\x1b]7777;glz=seg;play;" + enc("/m/a b.mp3") + "\x07"))
	s.Write([]byte("\x1b]7777;glz=seg;play;" + enc("rel.mp3") + "\x07"))
	s.Write([]byte("\x1b]7777;glz=errada;play;" + enc("/m/x.mp3") + "\x07"))
	s.Write([]byte("\x1b]7777;glz=seg;radio;" + enc("rock anos 80") + "\x1b\\"))
	s.Write([]byte("\x1b]7777;glz=seg;radio;\x07"))
	s.Write([]byte("\x1b]7777;glz=errada;radio;" + enc("x") + "\x07"))
	if len(plays) != 1 || plays[0] != "/m/a b.mp3" {
		t.Fatalf("%q", plays)
	}
	if len(radios) != 2 || radios[0] != "rock anos 80" || radios[1] != "" {
		t.Fatalf("%q", radios)
	}
}

func TestOSC7777Video(t *testing.T) {
	enc := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
	var got []string
	s := New(80, 24, Options{GlzToken: "seg", Event: func(e Event) {
		if ev, ok := e.(EvVideo); ok {
			got = append(got, ev.Target)
		}
	}})
	s.Write([]byte("\x1b]7777;glz=seg;video;" + enc("/v/a b.mp4") + "\x07"))
	s.Write([]byte("\x1b]7777;glz=seg;video;" + enc("https://youtu.be/aqz-KE-bpKQ") + "\x07"))
	s.Write([]byte("\x1b]7777;glz=seg;video;" + enc("rel.mp4") + "\x07"))
	s.Write([]byte("\x1b]7777;glz=errada;video;" + enc("/v/x.mp4") + "\x07"))
	if len(got) != 2 || got[0] != "/v/a b.mp4" || got[1] != "https://youtu.be/aqz-KE-bpKQ" {
		t.Fatalf("%q", got)
	}
}
