package screen

import (
	"fmt"
	"regexp"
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

// foldOnScreen: bloco recolhido na tela (linhas 1–3 escondidas), sem histórico.
func foldOnScreen(t *testing.T) *Screen {
	t.Helper()
	s := New(20, 6, Options{Scrollback: 100})
	s.Write([]byte(foldSample))
	if !s.Fold(0) {
		t.Fatal("não recolheu")
	}
	return s
}

func TestFoldOpensOnWrite(t *testing.T) {
	s := foldOnScreen(t)
	s.Write([]byte("\x1b7\x1b[3;1HX\x1b8")) // escreve na linha 2 (escondida)
	if len(s.folds) != 0 {
		t.Fatalf("continua recolhido: %v", s.folds)
	}
	if got := dumpRows(s); got[2] != "X" {
		t.Fatalf("tela: %q", got)
	}
}

func TestFoldOpensOnErase(t *testing.T) {
	s := foldOnScreen(t)
	s.Write([]byte("\x1b7\x1b[3;1H\x1b[2K\x1b8"))
	if len(s.folds) != 0 {
		t.Fatal("EL não abriu")
	}
	s = foldOnScreen(t)
	s.Write([]byte("\x1b7\x1b[2;6r\x1b[2;1H\x1b[M\x1b[r\x1b8")) // DL numa região com escondidas
	if len(s.folds) != 0 {
		t.Fatal("DL não abriu")
	}
}

func TestFoldKeepsOnScroll(t *testing.T) {
	s := foldOnScreen(t)
	for range 10 {
		s.Write([]byte("y\r\n"))
	}
	if len(s.folds) != 1 {
		t.Fatal("rolar a tela abriu o bloco")
	}
}

func TestFoldOpensOnSearch(t *testing.T) {
	s := foldOnScreen(t)
	if n := s.Search(regexp.MustCompile(`^b$`)); n != 1 {
		t.Fatalf("achou %d", n)
	}
	if len(s.folds) != 0 {
		t.Fatal("busca não abriu")
	}
	if got := dumpRows(s); got[2] != "b" {
		t.Fatalf("tela: %q", got)
	}
}

func TestFoldDroppedOnClearResizeRIS(t *testing.T) {
	for name, act := range map[string]func(*Screen){
		"ED 2":   func(s *Screen) { s.Write([]byte("\x1b[2J")) },
		"ED 3":   func(s *Screen) { s.Write([]byte("\x1b[3J")) },
		"resize": func(s *Screen) { s.Resize(30, 8) },
		"RIS":    func(s *Screen) { s.Write([]byte("\x1bc")) },
	} {
		s := New(20, 6, Options{Scrollback: 100})
		for range 10 {
			s.Write([]byte("h\r\n"))
		}
		s.Write([]byte(foldSample))
		if !s.Fold(1) {
			t.Fatalf("%s: não recolheu", name)
		}
		s.Write([]byte("\r\n"))
		for range 8 {
			s.Write([]byte("y\r\n")) // bloco vai para o histórico
		}
		act(s)
		if len(s.folds) != 0 {
			t.Fatalf("%s: continua recolhido", name)
		}
	}
}

func TestFoldAltScreen(t *testing.T) {
	s := foldOnScreen(t)
	s.Write([]byte("\x1b[?1049h"))
	if len(s.folds) != 0 {
		t.Fatal("tela alternativa com bloco recolhido")
	}
	if s.Fold(0) {
		t.Fatal("recolheu na tela alternativa")
	}
}

func TestFoldPrunedWhenHistoryDrops(t *testing.T) {
	s := New(20, 6, Options{Scrollback: 5})
	s.Write([]byte(foldSample))
	s.Fold(0)
	for range 50 {
		s.Write([]byte("z\r\n"))
	}
	if len(s.folds) != 0 {
		t.Fatalf("intervalo velho ficou: %v", s.folds)
	}
	s.ScrollViewport(100)
	_ = s.Dump()
	s.TakeFrame()
}

func TestFoldMouseMode(t *testing.T) {
	s := New(20, 6, Options{Scrollback: 100})
	s.Write([]byte(foldSample))
	s.Write([]byte("\r\n"))
	for range 8 {
		s.Write([]byte("y\r\n"))
	}
	s.Write([]byte(foldSample)) // segundo bloco, na tela
	s.ScrollViewport(100)
	if !s.Fold(0) { // primeiro bloco, no histórico
		t.Fatal("não recolheu o do histórico")
	}
	s.ScrollViewport(-100)
	if !s.Fold(1) { // segundo, na tela (linha 1)
		t.Fatal("não recolheu o da tela")
	}
	s.Write([]byte("\x1b[?1000h"))
	if len(s.folds) != 1 || s.folds[0].end >= s.pushed {
		t.Fatalf("modo de mouse: %v", s.folds)
	}
	if s.Fold(1) {
		t.Fatal("recolheu na tela com o mouse do app ligado")
	}
}

func TestFoldPartialFrame(t *testing.T) {
	s := New(40, 6, Options{})
	s.Write([]byte(foldSample))
	s.Fold(0)
	s.TakeFrame()
	s.Write([]byte("x"))
	f := s.TakeFrame()
	if len(f.Lines) > 2 {
		t.Fatalf("frame com %d linhas para uma tecla", len(f.Lines))
	}
	for _, l := range f.Lines {
		if l.Y == f.CursorY && l.Cells[2].Ch == 'x' {
			return
		}
	}
	t.Fatalf("a tecla não veio na linha do cursor (%d): %+v", f.CursorY, f.Lines)
}

func TestFoldCursorOnHiddenLine(t *testing.T) {
	s := New(20, 6, Options{})
	s.Write([]byte(foldSample))
	s.Fold(0)
	s.Write([]byte("\x1b[2;1H")) // cursor na linha "a", sem escrever
	f := s.TakeFrame()
	if len(s.folds) != 0 || f.CursorY != 1 || dumpRows(s)[1] != "a" {
		t.Fatalf("cursor %d, folds %v, tela %q", f.CursorY, s.folds, dumpRows(s))
	}
}
