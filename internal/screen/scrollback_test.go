package screen

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestScrollbackCap(t *testing.T) {
	s := New(10, 5, Options{Scrollback: 100})
	for i := 0; i < 500; i++ {
		fmt.Fprintf(s, "line %d\r\n", i)
	}
	if n := s.ScrollbackLen(); n != 100 {
		t.Fatalf("ScrollbackLen = %d", n)
	}
	s.ScrollViewport(100)
	if got := strings.SplitN(s.Dump(), "\n", 2)[0]; got != "line 396" {
		t.Fatalf("linha mais antiga guardada = %q", got)
	}
	s.ScrollViewport(1000)
	if s.Viewport() != 100 {
		t.Fatalf("viewport deveria parar em 100, está em %d", s.Viewport())
	}
}

func TestAltScreenDoesNotFeedScrollback(t *testing.T) {
	s := New(10, 3, Options{})
	s.Write([]byte("\x1b[?1049h"))
	for i := 0; i < 20; i++ {
		fmt.Fprintf(s, "%d\r\n", i)
	}
	if n := s.ScrollbackLen(); n != 0 {
		t.Fatalf("tela alternativa alimentou o scrollback: %d", n)
	}
}

func TestPartialRegionDoesNotFeedScrollback(t *testing.T) {
	s := New(10, 5, Options{})
	s.Write([]byte("\x1b[1;3r"))
	for i := 0; i < 20; i++ {
		fmt.Fprintf(s, "%d\r\n", i)
	}
	if n := s.ScrollbackLen(); n != 0 {
		t.Fatalf("região parcial alimentou o scrollback: %d", n)
	}
}

func TestViewportResetOnOutput(t *testing.T) {
	s := New(10, 3, Options{})
	for i := 0; i < 20; i++ {
		fmt.Fprintf(s, "%d\r\n", i)
	}
	s.ScrollViewport(3)
	if s.Viewport() != 3 {
		t.Fatalf("Viewport = %d", s.Viewport())
	}
	s.Write([]byte("x"))
	if s.Viewport() != 0 {
		t.Fatalf("saída nova deveria voltar o viewport a 0, está em %d", s.Viewport())
	}
}

func TestClearScrollback(t *testing.T) {
	s := New(10, 3, Options{})
	for i := 0; i < 20; i++ {
		fmt.Fprintf(s, "%d\r\n", i)
	}
	s.Write([]byte("\x1b[3J"))
	if n := s.ScrollbackLen(); n != 0 {
		t.Fatalf("ED 3 não limpou: %d", n)
	}
}

func BenchmarkScrollFlood(b *testing.B) {
	var buf bytes.Buffer
	for i := 0; buf.Len() < 8<<20; i++ {
		fmt.Fprintf(&buf, "\x1b[3%dm%06d\x1b[0m lorem ipsum dolor sit amet, consectetur adipiscing elit — ção %d\r\n", i%8, i, i*7)
	}
	data := buf.Bytes()
	s := New(160, 50, Options{Scrollback: 10_000})
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for b.Loop() {
		s.Write(data)
	}
}

func TestRingPopThenPushNotFull(t *testing.T) {
	r := ring{cap: 10}
	lines := make([]*Line, 6)
	for i := range lines {
		lines[i] = newLine(2, 0)
		r.push(lines[i])
	}
	if r.pop() != lines[5] {
		t.Fatal("pop devolveu a linha errada")
	}
	extra := newLine(2, 0)
	r.push(extra)
	for i := range r.n {
		if r.at(i) == nil {
			t.Fatalf("at(%d) = nil depois de pop+push", i)
		}
	}
	if r.at(5) != extra {
		t.Fatal("a linha nova não ficou no fim")
	}
}

func TestResizeTallerThenOutputThenNarrow(t *testing.T) {
	s := New(20, 5, Options{})
	for i := range 10 {
		fmt.Fprintf(s, "a%02d\r\n", i)
	}
	s.Resize(20, 8)
	for i := range 10 {
		fmt.Fprintf(s, "b%02d\r\n", i)
	}
	s.Resize(15, 8) // antes: nil no histórico e panic no reflow
	if !strings.Contains(s.Dump(), "b09") {
		t.Fatalf("tela: %q", s.Dump())
	}
}
