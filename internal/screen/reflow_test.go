package screen

import (
	"fmt"
	"strings"
	"testing"
)

func TestReflowNarrowWiden(t *testing.T) {
	s := New(80, 5, Options{})
	text := strings.Repeat("0123456789", 10)
	s.Write([]byte(text))
	s.Resize(50, 5)
	want := text[:50] + "\n" + text[50:] + "\ncursor=0,2"
	if got := s.Dump(); got != want {
		t.Fatalf("50 colunas:\n%s\nwant\n%s", got, want)
	}
	s.Resize(120, 5)
	if got := s.Dump(); got != text+"\ncursor=100,0" {
		t.Fatalf("120 colunas:\n%s", got)
	}
}

func TestReflowCursor(t *testing.T) {
	s := New(20, 5, Options{})
	s.Write([]byte("hello world\x1b[1;7H"))
	s.Resize(5, 5)
	if got := s.Dump(); got != "hello\n worl\nd\ncursor=1,1" {
		t.Fatalf("got\n%s", got)
	}
}

func TestReflowWideBoundary(t *testing.T) {
	s := New(6, 3, Options{})
	s.Write([]byte("abcd日\r\n"))
	s.Resize(5, 3)
	if got := s.Dump(); got != "abcd\n日\ncursor=0,2" {
		t.Fatalf("got\n%s", got)
	}
}

func TestReflowPullsFromScrollback(t *testing.T) {
	s := New(10, 3, Options{})
	s.Write([]byte("a\r\nb\r\nc\r\nd\r\ne"))
	if s.ScrollbackLen() != 2 {
		t.Fatalf("scrollback = %d", s.ScrollbackLen())
	}
	s.Resize(10, 5)
	if got := s.Dump(); got != "a\nb\nc\nd\ne\ncursor=1,4" {
		t.Fatalf("got\n%s", got)
	}
}

func TestResizeExtremes(t *testing.T) {
	s := New(80, 24, Options{})
	s.Write([]byte(strings.Repeat("日本語 text ", 300)))
	check := func(step string) {
		t.Helper()
		x, y := s.Cursor()
		c, r := s.Size()
		if x < 0 || y < 0 || x >= c || y >= r {
			t.Fatalf("%s: cursor (%d,%d) fora de %dx%d", step, x, y, c, r)
		}
		s.Write([]byte("ok日"))
		s.Dump()
	}
	steps := []struct {
		c, r int
		in   string
	}{
		{1, 1, ""}, {500, 200, ""}, {3, 2, "\x1b[?1049h"}, {80, 24, ""},
		{2, 1, "\x1b[?1049l"}, {80, 24, "\x1b[24;80H"}, {10, 2, ""},
	}
	for _, st := range steps {
		s.Write([]byte(st.in))
		s.Resize(st.c, st.r)
		check(st.in)
	}
}

func TestResizeCursorOnWideTailKeepsContent(t *testing.T) {
	s := New(10, 3, Options{Scrollback: 1000})
	for i := 0; i < 50; i++ {
		fmt.Fprintf(s, "line%02d\r\n", i)
	}
	s.Write([]byte("ab中cd\x1b[4G")) // cursor na metade direita do 中
	before := s.ScrollbackLen()
	s.Resize(8, 3)
	if got := s.ScrollbackLen(); got < before-1 {
		t.Fatalf("histórico perdido: %d → %d", before, got)
	}
	d := s.Dump()
	if !strings.Contains(d, "ab中cd") || !strings.Contains(d, "cursor=2,") {
		t.Fatalf("tela após resize:\n%s", d)
	}
}

func TestResizeRowsOnlyKeepsLines(t *testing.T) {
	s := New(20, 10, Options{})
	for i := range 100 {
		fmt.Fprintf(s, "l%03d", i)
		if i < 99 {
			s.Write([]byte("\r\n"))
		}
	}
	oldest := s.sb.at(0)
	s.Resize(20, 15)
	if s.sb.at(0) != oldest || s.sb.n != 85 {
		t.Fatalf("crescer: histórico realocado ou errado (n=%d)", s.sb.n)
	}
	s.Resize(20, 8)
	if s.sb.at(0) != oldest || s.sb.n != 92 {
		t.Fatalf("encolher: histórico realocado ou errado (n=%d)", s.sb.n)
	}
	var want []string
	for i := 92; i < 100; i++ {
		want = append(want, fmt.Sprintf("l%03d", i))
	}
	if got := s.Dump(); got != strings.Join(want, "\n")+"\ncursor=4,7" {
		t.Fatalf("tela:\n%s", got)
	}
}

func TestResizeRowsOnlyCursorAtTop(t *testing.T) {
	s := New(20, 10, Options{})
	s.Write([]byte("a\r\nb\x1b[H"))
	s.Resize(20, 1)
	if got := s.Dump(); got != "a\ncursor=0,0" {
		t.Fatalf("cursor no topo deveria ficar visível: %q", got)
	}
	s.Resize(20, 10)
	if got := s.Dump(); got != "a\ncursor=0,0" {
		t.Fatalf("crescer de volta: %q", got)
	}
}

func fillHistory(s *Screen, n int) {
	for i := range n {
		fmt.Fprintf(s, "linha %05d com algum texto para encher a largura\r\n", i)
	}
}

func BenchmarkResizeRowsOnly(b *testing.B) {
	s := New(80, 24, Options{})
	fillHistory(s, 10_000)
	b.ResetTimer()
	for i := range b.N {
		s.Resize(80, 24+i%2)
	}
}

func BenchmarkTakeFrameWordSelection(b *testing.B) {
	s := New(200, 60, Options{})
	fillHistory(s, 100)
	s.SelectStart(Point{Col: 3, Row: 0}, SelWord)
	s.SelectExtend(Point{Col: 10, Row: 59})
	b.ResetTimer()
	for range b.N {
		s.Invalidate()
		s.TakeFrame()
	}
}
