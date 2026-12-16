package screen

import (
	"fmt"
	"strings"
	"testing"
)

// prompt, 3 linhas de saída, prompt novo com o cursor
const foldSample = "\x1b]133;A\x07$ cmd\r\n\x1b]133;C\x07a\r\nb\r\nc\r\n\x1b]133;D;0\x07\x1b]133;A\x07$ "

func dumpRows(s *Screen) []string {
	d := s.Dump()
	d = d[:strings.LastIndex(d, "\ncursor=")]
	return strings.Split(d, "\n")
}

func TestFoldHidesOutput(t *testing.T) {
	s := New(20, 6, Options{})
	s.Write([]byte(foldSample))
	s.TakeFrame()
	if !s.Fold(0) {
		t.Fatal("não recolheu")
	}
	if got := dumpRows(s); len(got) != 2 || got[0] != "$ cmd" || got[1] != "$" {
		t.Fatalf("tela: %q", got)
	}
	f := s.TakeFrame()
	if f.Lines[0].Mark&8 == 0 || f.Lines[0].Folded != 3 {
		t.Fatalf("linha 0: mark %d folded %d", f.Lines[0].Mark, f.Lines[0].Folded)
	}
	for _, r := range s.VisibleRunes() {
		if l := strings.TrimSpace(string(r)); l == "a" || l == "b" || l == "c" {
			t.Fatalf("hints veem o escondido: %q", string(r))
		}
	}
}

func TestFoldToggle(t *testing.T) {
	s := New(20, 6, Options{})
	s.Write([]byte(foldSample))
	before := s.Dump()
	s.Fold(0)
	if !s.Fold(0) || s.Dump() != before {
		t.Fatalf("não voltou:\n%s", s.Dump())
	}
}

func TestFoldRefuses(t *testing.T) {
	run := New(20, 6, Options{})
	run.Write([]byte("\x1b]133;A\x07$ sleep\r\n\x1b]133;C\x07x\r\n"))
	empty := New(20, 6, Options{})
	empty.Write([]byte("\x1b]133;A\x07$ true\r\n\x1b]133;C\x07\x1b]133;D;0\x07\x1b]133;A\x07$ "))
	plain := New(20, 6, Options{})
	plain.Write([]byte("oi\r\n"))
	for name, s := range map[string]*Screen{"rodando": run, "sem saída": empty, "fora": plain} {
		if s.Fold(0) {
			t.Fatalf("%s: recolheu", name)
		}
	}
}

func TestFoldCursorRow(t *testing.T) {
	s := New(20, 6, Options{})
	s.Write([]byte(foldSample))
	f0 := s.TakeFrame()
	s.Fold(0)
	f := s.TakeFrame()
	if f.CursorY != 1 || f.CursorX != f0.CursorX || !f.CursorVisible {
		t.Fatalf("cursor %d,%d visível %v", f.CursorX, f.CursorY, f.CursorVisible)
	}
}

func TestFoldPullsHistory(t *testing.T) {
	s := New(20, 6, Options{Scrollback: 100})
	for i := range 5 {
		fmt.Fprintf(s, "old%d\r\n", i)
	}
	s.Write([]byte(foldSample))
	s.Fold(1) // prompt do bloco: 4 linhas acima do cursor, na última linha
	if got := dumpRows(s); got[0] != "old1" || got[3] != "old4" || got[4] != "$ cmd" || got[5] != "$" {
		t.Fatalf("tela: %q", got)
	}
}

func TestFoldThenMoreOutput(t *testing.T) {
	s := New(20, 6, Options{Scrollback: 100})
	s.Write([]byte(foldSample))
	s.Fold(0)
	s.Write([]byte("ls\r\n\x1b]133;C\x07"))
	for i := range 10 {
		fmt.Fprintf(s, "n%d\r\n", i)
	}
	s.Write([]byte("\x1b]133;D;0\x07\x1b]133;A\x07$ "))
	got := dumpRows(s)
	want := []string{"n5", "n6", "n7", "n8", "n9", "$"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("tela: %q", got)
	}
	s.ScrollViewport(100)
	all := strings.Join(dumpRows(s), "|")
	if strings.Contains(all, "|a|") || !strings.HasPrefix(all, "$ cmd|$ ls|n0") {
		t.Fatalf("topo: %q", all)
	}
}

func TestFoldSelectionMapping(t *testing.T) {
	s := New(20, 6, Options{})
	s.Write([]byte(foldSample))
	s.Fold(0)
	s.SelectStart(Point{0, 1}, SelChar)
	s.SelectExtend(Point{1, 1})
	if got := s.SelectionText(); got != "$" && got != "$ " {
		t.Fatalf("seleção %q", got)
	}
}

func TestFoldViewportMax(t *testing.T) {
	s := New(20, 6, Options{Scrollback: 100})
	for i := range 20 {
		fmt.Fprintf(s, "h%d\r\n", i)
	}
	s.Write([]byte(foldSample))
	s.Fold(6 - 1 - 4)
	s.ScrollViewport(1_000_000)
	if s.Viewport() != s.maxViewport() {
		t.Fatalf("viewport %d max %d", s.Viewport(), s.maxViewport())
	}
	if got := dumpRows(s); got[0] != "h0" {
		t.Fatalf("topo: %q", got)
	}
	// poucas linhas: ancora em cima, o que sobra fica vazio embaixo
	p := New(20, 6, Options{})
	p.Write([]byte(foldSample))
	p.Fold(0)
	p.ScrollViewport(10)
	if got := dumpRows(p); got[0] != "$ cmd" {
		t.Fatalf("poucas linhas: %q", got)
	}
}

func TestFoldAnchorScrolled(t *testing.T) {
	s := New(20, 4, Options{Scrollback: 100})
	for i := range 5 {
		fmt.Fprintf(s, "old%d\r\n", i)
	}
	s.Write([]byte(foldSample))
	for i := range 10 {
		fmt.Fprintf(s, "x%d\r\n", i)
	}
	// rola até o "$ cmd" ficar na linha 2 da tela
	for s.ScrollViewport(1); dumpRows(s)[2] != "$ cmd"; s.ScrollViewport(1) {
		if s.Viewport() >= s.maxViewport() {
			t.Fatal("não achou o prompt")
		}
	}
	if !s.Fold(2) || dumpRows(s)[2] != "$ cmd" {
		t.Fatalf("recolher mexeu: %q", dumpRows(s))
	}
	if !s.Fold(2) || dumpRows(s)[2] != "$ cmd" {
		t.Fatalf("abrir mexeu: %q", dumpRows(s))
	}
}

func TestFoldKeepsCopyAndJump(t *testing.T) {
	s := New(20, 6, Options{Scrollback: 100})
	s.Write([]byte(foldSample))
	s.Fold(0)
	if got, ok := s.OutputText(0); !ok || got != "a\nb\nc" {
		t.Fatalf("copiar: %q %v", got, ok)
	}
	for range 10 {
		s.Write([]byte("y\r\n"))
	}
	if !s.JumpPrompt(-1) || dumpRows(s)[0] != "$ y" {
		t.Fatalf("pulo 1: %q", dumpRows(s))
	}
	if !s.JumpPrompt(-1) || dumpRows(s)[0] != "$ cmd" {
		t.Fatalf("pulo 2: %q", dumpRows(s))
	}
}
