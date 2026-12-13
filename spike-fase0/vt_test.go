package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func rowText(s *Screen, y int) string {
	var b strings.Builder
	for _, c := range s.lines[y] {
		if c.Fl&fWide != 0 {
			continue
		}
		b.WriteRune(c.R)
	}
	return strings.TrimRight(b.String(), " ")
}

func TestPrintWrapScroll(t *testing.T) {
	s := NewScreen(5, 3)
	s.Write([]byte("abcdefg\r\nxy\r\nz\r\nw"))
	got := []string{rowText(s, 0), rowText(s, 1), rowText(s, 2)}
	want := []string{"xy", "z", "w"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestCSIAndSGR(t *testing.T) {
	s := NewScreen(10, 3)
	s.Write([]byte("hello\x1b[2;3H\x1b[1;38;2;1;2;3mX\x1b[0m\x1b[1;1H\x1b[K"))
	if rowText(s, 0) != "" {
		t.Fatalf("EL falhou: %q", rowText(s, 0))
	}
	c := s.lines[1][2]
	if c.R != 'X' || c.Fl&fBold == 0 || c.FG != colRGB|0x010203 {
		t.Fatalf("célula errada: %+v", c)
	}
}

func TestUTF8Split(t *testing.T) {
	s := NewScreen(10, 2)
	b := []byte("ação 日")
	for i := range b {
		s.Write(b[i : i+1])
	}
	if got := rowText(s, 0); got != "ação 日" {
		t.Fatalf("got %q", got)
	}
}

func TestAltScreen(t *testing.T) {
	s := NewScreen(10, 2)
	s.Write([]byte("main\x1b[?1049hALT\x1b[?1049l"))
	if rowText(s, 0) != "main" {
		t.Fatalf("got %q", rowText(s, 0))
	}
}

func floodData() []byte {
	var b bytes.Buffer
	for i := 0; b.Len() < 8<<20; i++ {
		fmt.Fprintf(&b, "\x1b[3%dm%06d\x1b[0m lorem ipsum dolor sit amet, consectetur adipiscing elit — ção %d\r\n", i%8, i, i*7)
	}
	return b.Bytes()
}

func BenchmarkParse(b *testing.B) {
	data := floodData()
	s := NewScreen(160, 50)
	b.SetBytes(int64(len(data)))
	for b.Loop() {
		s.Write(data)
	}
}

func BenchmarkEncodeFullFrame(b *testing.B) {
	s := NewScreen(160, 50)
	s.Write(floodData()[:200000])
	for b.Loop() {
		s.markAll()
		s.EncodeDirty(1)
	}
}
