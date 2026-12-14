package screen

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestSelectionAcrossWrap(t *testing.T) {
	s := New(10, 3, Options{})
	s.Write([]byte("0123456789abc\r\nnext"))
	s.SelectStart(Point{0, 0}, SelChar)
	s.SelectExtend(Point{1, 2})
	if got := s.SelectionText(); got != "0123456789abc\nne" {
		t.Fatalf("got %q", got)
	}
}

func TestSelectionWord(t *testing.T) {
	s := New(20, 2, Options{})
	s.Write([]byte("foo bar(baz)"))
	s.SelectStart(Point{5, 0}, SelWord)
	if got := s.SelectionText(); got != "bar" {
		t.Fatalf("got %q", got)
	}
	s.SelectExtend(Point{9, 0})
	if got := s.SelectionText(); got != "bar(baz" {
		t.Fatalf("estendido: %q", got)
	}
}

func TestSelectionLine(t *testing.T) {
	s := New(10, 3, Options{})
	s.Write([]byte("um\r\ndois"))
	s.SelectStart(Point{1, 1}, SelLine)
	if got := s.SelectionText(); got != "dois" {
		t.Fatalf("got %q", got)
	}
}

func TestSelectionBlock(t *testing.T) {
	s := New(10, 3, Options{})
	s.Write([]byte("abcd\r\nefgh\r\nijkl"))
	s.SelectStart(Point{2, 2}, SelBlock)
	s.SelectExtend(Point{1, 0})
	if got := s.SelectionText(); got != "bc\nfg\njk" {
		t.Fatalf("got %q", got)
	}
}

func TestSelectionScrolls(t *testing.T) {
	s := New(10, 3, Options{})
	s.Write([]byte("foo\r\nx\r\ny"))
	s.SelectStart(Point{0, 0}, SelChar)
	s.SelectExtend(Point{2, 0})
	s.Write([]byte("\r\n1\r\n2\r\n3"))
	if got := s.SelectionText(); got != "foo" {
		t.Fatalf("seleção deveria acompanhar o scroll: %q", got)
	}
}

func TestSelectionClearedOnOverwrite(t *testing.T) {
	s := New(10, 3, Options{})
	s.Write([]byte("foo"))
	s.SelectStart(Point{0, 0}, SelChar)
	s.SelectExtend(Point{2, 0})
	s.Write([]byte("\x1b[1;1HX"))
	if got := s.SelectionText(); got != "" {
		t.Fatalf("saída sobre a seleção deveria limpá-la: %q", got)
	}
}

func rowsOf(f *Frame) []int {
	var ys []int
	for _, l := range f.Lines {
		ys = append(ys, l.Y)
	}
	return ys
}

func TestTakeFrameDamage(t *testing.T) {
	s := New(10, 10, Options{})
	if f := s.TakeFrame(); f == nil || len(f.Lines) != 10 || f.Palette == nil {
		t.Fatalf("primeiro frame deveria ser cheio e trazer a paleta")
	}
	s.Write([]byte("\x1b[6;1Hhi"))
	f := s.TakeFrame()
	if f == nil || !reflect.DeepEqual(rowsOf(f), []int{0, 5}) {
		t.Fatalf("linhas = %v (linha 5 + linha antiga do cursor)", rowsOf(f))
	}
	if got := string(f.Lines[1].Cells[0].Ch) + string(f.Lines[1].Cells[1].Ch); got != "hi" {
		t.Fatalf("conteúdo = %q", got)
	}
	if f.CursorX != 2 || f.CursorY != 5 {
		t.Fatalf("cursor = %d,%d", f.CursorX, f.CursorY)
	}
	if s.TakeFrame() != nil {
		t.Fatal("segunda chamada sem mudança deveria devolver nil")
	}
}

func TestTakeFrameCursorMove(t *testing.T) {
	s := New(10, 10, Options{})
	s.TakeFrame()
	s.Write([]byte("\x1b[3;4H"))
	f := s.TakeFrame()
	if f == nil || !reflect.DeepEqual(rowsOf(f), []int{0, 2}) {
		t.Fatalf("linhas = %v", rowsOf(f))
	}
}

func TestTakeFrameViewport(t *testing.T) {
	s := New(10, 3, Options{})
	for i := 0; i < 10; i++ {
		fmt.Fprintf(s, "l%d\r\n", i)
	}
	s.TakeFrame()
	s.ScrollViewport(3)
	f := s.TakeFrame()
	if f == nil || len(f.Lines) != 3 || f.Viewport != 3 || f.ScrollbackLen != 8 {
		t.Fatalf("frame = %+v", f)
	}
	if got := strings.TrimSpace(string([]rune{f.Lines[0].Cells[0].Ch, f.Lines[0].Cells[1].Ch})); got != "l5" {
		t.Fatalf("primeira linha visível = %q", got)
	}
	if f.CursorVisible {
		t.Fatal("cursor fica oculto com o viewport rolado")
	}
}

func TestTakeFrameSelectionAndClusters(t *testing.T) {
	s := New(10, 2, Options{})
	s.Write([]byte("éab"))
	s.TakeFrame()
	s.SelectStart(Point{1, 0}, SelChar)
	s.SelectExtend(Point{2, 0})
	f := s.TakeFrame()
	l := f.Lines[0]
	if l.Clusters[0] != "é" {
		t.Fatalf("clusters = %v", l.Clusters)
	}
	if !reflect.DeepEqual(l.Selected[:4], []bool{false, true, true, false}) {
		t.Fatalf("selecionadas = %v", l.Selected[:4])
	}
}

func TestTakeFrameSyncOutput(t *testing.T) {
	s := New(10, 2, Options{})
	s.TakeFrame()
	s.Write([]byte("\x1b[?2026hx"))
	if s.TakeFrame() != nil {
		t.Fatal("durante sync output não sai frame")
	}
	s.Write([]byte("\x1b[?2026l"))
	if s.TakeFrame() == nil {
		t.Fatal("ao sair do sync, frame com tudo")
	}
}

func TestSelectAll(t *testing.T) {
	s := New(20, 10, Options{})
	for i := 1; i <= 30; i++ {
		fmt.Fprintf(s, "linha%02d", i)
		if i < 30 {
			s.Write([]byte("\r\n"))
		}
	}
	s.SelectAll()
	got := s.SelectionText()
	if !strings.HasPrefix(got, "linha01\n") || !strings.HasSuffix(got, "linha30") {
		t.Fatalf("selecionar tudo: %q", got)
	}
	if n := strings.Count(got, "\n"); n != 29 {
		t.Fatalf("%d quebras, queria 29", n)
	}
}

func TestSelectAllAltScreenOnlyScreen(t *testing.T) {
	s := New(20, 3, Options{})
	s.Write([]byte("a\r\nb\r\nc\r\nd\x1b[?1049h\x1b[HALT"))
	s.SelectAll()
	if got := s.SelectionText(); got != "ALT" {
		t.Fatalf("na tela alternativa: %q", got)
	}
}
