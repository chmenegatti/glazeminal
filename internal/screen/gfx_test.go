package screen

import (
	"fmt"
	"strings"
	"testing"
)

// fakeStore é um GfxStore em memória.
type fakeStore struct {
	n    int
	data map[string][]byte
	mime map[string]string
}

func newFakeStore() *fakeStore {
	return &fakeStore{data: map[string][]byte{}, mime: map[string]string{}}
}

func (f *fakeStore) Put(b []byte, m string) string {
	f.n++
	k := fmt.Sprintf("k%d", f.n)
	f.data[k], f.mime[k] = append([]byte(nil), b...), m
	return k
}
func (f *fakeStore) Has(k string) bool   { _, ok := f.data[k]; return ok }
func (f *fakeStore) Get(k string) []byte { return f.data[k] }
func (f *fakeStore) Drop(k string)       { delete(f.data, k); delete(f.mime, k) }

func gfxScreen(cols, rows int) (*Screen, *fakeStore) {
	st := newFakeStore()
	return New(cols, rows, Options{Gfx: st}), st
}

// gfxRows devolve, por linha visível, as fatias (visão completa).
func gfxRows(s *Screen) map[int][]GfxRef {
	s.Invalidate()
	f := s.TakeFrame()
	out := map[int][]GfxRef{}
	for _, r := range f.Lines {
		if len(r.Gfx) > 0 {
			out[r.Y] = r.Gfx
		}
	}
	return out
}

func place(s *Screen, cols, rows int, mode gfxCursor) uint32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.placeGfx("img", cols, rows, 0, 0, 0, mode)
}

func TestPlaceGfxRowsAndCursor(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte("\r\n  "))
	id := place(s, 4, 3, gfxCursorBelow)
	g := gfxRows(s)
	for k := 0; k < 3; k++ {
		want := []GfxRef{{ID: id, Row: uint16(k), X: 2, C0: 0, N: 4}}
		if fmt.Sprint(g[1+k]) != fmt.Sprint(want) {
			t.Fatalf("linha %d: %v", 1+k, g[1+k])
		}
	}
	if x, y := s.Cursor(); x != 2 || y != 4 {
		t.Fatalf("cursor %d,%d", x, y)
	}
}

func TestPlaceGfxCursorRight(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte("  "))
	place(s, 4, 3, gfxCursorRight)
	if x, y := s.Cursor(); x != 6 || y != 2 {
		t.Fatalf("cursor %d,%d", x, y)
	}
}

func TestPlaceGfxNoCursor(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte("\x1b[5;1H"))
	place(s, 4, 3, gfxCursorNone)
	g := gfxRows(s)
	if len(g[4]) != 1 || len(g[5]) != 1 || len(g) != 2 {
		t.Fatalf("fatias %v", g)
	}
	if x, y := s.Cursor(); x != 0 || y != 4 {
		t.Fatalf("cursor %d,%d", x, y)
	}
}

func TestPlaceGfxScrollsToHistory(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte("\x1b[6;1H"))
	place(s, 4, 3, gfxCursorBelow)
	g := gfxRows(s)
	if g[2][0].Row != 0 || g[3][0].Row != 1 || g[4][0].Row != 2 {
		t.Fatalf("depois de rolar: %v", g)
	}
	s.Write([]byte(strings.Repeat("\n", 10)))
	if g := gfxRows(s); len(g) != 0 {
		t.Fatalf("ainda na tela: %v", g)
	}
	s.ScrollViewport(10)
	n := 0
	for _, r := range gfxRows(s) {
		n += len(r)
	}
	if n != 3 {
		t.Fatalf("no histórico: %d fatias", n)
	}
}

func TestGfxClippedAtRightEdge(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte("\x1b[1;19H"))
	place(s, 5, 1, gfxCursorNone)
	if g := gfxRows(s); g[0][0].N != 2 || g[0][0].X != 18 {
		t.Fatalf("fatia %v", g[0])
	}
}

func TestGfxMovesWithMargins(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte("\x1b[2;5r\x1b[3;1H")) // região linhas 1..4 (0-based)
	place(s, 4, 2, gfxCursorNone)         // linhas 2 e 3
	s.Write([]byte("\x1b[S"))
	g := gfxRows(s)
	if len(g) != 2 || g[1][0].Row != 0 || g[2][0].Row != 1 {
		t.Fatalf("após SU: %v", g)
	}
	if s.ScrollbackLen() != 0 {
		t.Fatal("foi para o histórico")
	}
	s.Write([]byte("\x1b[2;1H\x1b[L")) // IL na linha 1
	g = gfxRows(s)
	if len(g) != 2 || g[2][0].Row != 0 || g[3][0].Row != 1 {
		t.Fatalf("após IL: %v", g)
	}
	s.Write([]byte("\x1b[3S"))
	if g := gfxRows(s); len(g) != 0 {
		t.Fatalf("após sair da região: %v", g)
	}
}

func TestGfxClearedByED2(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	place(s, 4, 2, gfxCursorBelow)
	s.Write([]byte("\x1b[2J"))
	if g := gfxRows(s); len(g) != 0 {
		t.Fatalf("%v", g)
	}
}

func TestGfxClearedByRIS(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	place(s, 4, 2, gfxCursorBelow)
	s.Write([]byte("\x1bc"))
	if g := gfxRows(s); len(g) != 0 {
		t.Fatalf("%v", g)
	}
}

func TestGfxAltScreenSeparate(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	place(s, 4, 1, gfxCursorBelow)
	s.Write([]byte("\x1b[?1049h"))
	if g := gfxRows(s); len(g) != 0 {
		t.Fatalf("principal vazou na alternativa: %v", g)
	}
	place(s, 3, 1, gfxCursorBelow)
	s.Write([]byte("\x1b[?1049l"))
	g := gfxRows(s)
	if len(g) != 1 || g[0][0].N != 4 {
		t.Fatalf("depois de sair: %v", g)
	}
}

func TestGfxScrollbackClearedByED3(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	place(s, 4, 2, gfxCursorBelow)
	s.Write([]byte(strings.Repeat("\n", 10) + "\x1b[3J"))
	s.ScrollViewport(10)
	if g := gfxRows(s); len(g) != 0 {
		t.Fatalf("%v", g)
	}
}

func TestGfxSurvivesReflow(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte("antes\r\n"))
	place(s, 4, 3, gfxCursorBelow)
	s.Write([]byte("\r" + strings.Repeat("linha\r\n", 8)))
	s.Resize(10, 6)
	s.Resize(20, 6)
	s.ScrollViewport(100)
	rows := map[uint16]int{}
	lastY := -1
	for y := 0; y < 6; y++ {
		for _, r := range gfxRows(s)[y] {
			rows[r.Row]++
			if lastY >= 0 && y != lastY+1 {
				t.Fatalf("linhas não consecutivas")
			}
			lastY = y
		}
	}
	if len(rows) != 3 || rows[0] != 1 || rows[1] != 1 || rows[2] != 1 {
		t.Fatalf("fatias depois do reflow: %v", rows)
	}
}

func TestGfxInFrame(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	id := place(s, 4, 2, gfxCursorBelow)
	f := s.TakeFrame()
	if len(f.GfxDefs) != 1 || f.GfxDefs[0].ID != id || f.GfxDefs[0].Key != "img" || f.GfxDefs[0].Cols != 4 || f.GfxDefs[0].Rows != 2 {
		t.Fatalf("defs %+v", f.GfxDefs)
	}
	s.mu.Lock()
	s.markAll()
	s.mu.Unlock()
	if f := s.TakeFrame(); len(f.GfxDefs) != 1 { // linhas reenviadas levam a definição (uma vez)
		t.Fatalf("defs com as linhas: %+v", f.GfxDefs)
	}
	s.Invalidate()
	if f := s.TakeFrame(); len(f.GfxDefs) != 1 {
		t.Fatalf("Invalidate não reenviou: %+v", f.GfxDefs)
	}
}

func TestGfxFolded(t *testing.T) {
	s, _ := gfxScreen(20, 8)
	s.Write([]byte("\x1b]133;A\x07$ cmd\r\n\x1b]133;C\x07"))
	place(s, 4, 2, gfxCursorBelow)
	s.Write([]byte("\r\x1b]133;D;0\x07\x1b]133;A\x07$ "))
	s.TakeFrame()
	if !s.Fold(0) {
		t.Fatal("não recolheu")
	}
	if g := gfxRows(s); len(g) != 0 {
		t.Fatalf("recolhido mostra: %v", g)
	}
	s.Fold(0)
	if g := gfxRows(s); len(g) != 2 {
		t.Fatalf("aberto: %v", g)
	}
}

func TestXTWINOPSPixels(t *testing.T) {
	var out []string
	s := New(20, 6, Options{Reply: func(b []byte) { out = append(out, string(b)) }})
	s.Write([]byte("\x1b[14t\x1b[16t"))
	s.SetCellPx(10, 20)
	s.Write([]byte("\x1b[14t\x1b[16t"))
	want := []string{"\x1b[4;96;160t", "\x1b[6;16;8t", "\x1b[4;120;200t", "\x1b[6;20;10t"}
	if fmt.Sprint(out) != fmt.Sprint(want) {
		t.Fatalf("%q", out)
	}
}

func TestDA1HasSixel(t *testing.T) {
	var out string
	s := New(20, 6, Options{Reply: func(b []byte) { out += string(b) }})
	s.Write([]byte("\x1b[c"))
	if !strings.Contains(out, ";4;") {
		t.Fatalf("%q", out)
	}
}

func TestGfxReflowNarrowThenWide(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	place(s, 15, 2, gfxCursorBelow)
	s.Resize(10, 6)
	if g := gfxRows(s); g[0][0].N != 10 {
		t.Fatalf("estreito: %v", g)
	}
	s.Resize(20, 6)
	for _, r := range gfxRows(s) {
		if r[0].N != 15 {
			t.Fatalf("largura não voltou: %v", r)
		}
	}
	s.Write([]byte("\x1b[?1049h"))
	place(s, 15, 1, gfxCursorBelow)
	s.Resize(10, 6)
	s.Resize(20, 6)
	g := gfxRows(s)
	if len(g) != 1 {
		t.Fatalf("alternativa: %v", g)
	}
	for _, r := range g {
		if r[0].N != 15 {
			t.Fatalf("alternativa: %v", g)
		}
	}
}

func TestPlaceGfxBelowScrollRegionClips(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	for _, m := range []gfxCursor{gfxCursorRight, gfxCursorBelow} {
		s.Write([]byte("\x1b[2J\x1b[1;3r\x1b[6;1H"))
		place(s, 4, 3, m)
		g := gfxRows(s)
		if len(g) != 1 || len(g[5]) != 1 || g[5][0].Row != 0 {
			t.Fatalf("modo %d empilhou: %v", m, g)
		}
	}
}

func TestPlaceGfxRightAtLastColumnWraps(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte("\x1b[1;17H"))
	place(s, 4, 1, gfxCursorRight)
	s.Write([]byte("x"))
	g := gfxRows(s)
	if len(g[0]) != 1 || g[0][0].N != 4 {
		t.Fatalf("texto cobriu a imagem: %v", g)
	}
	if s.lines[1].Cells[0].Ch != 'x' {
		t.Fatalf("x não foi para a linha de baixo")
	}
}

func TestGfxReflowWrappedLineKeepsRows(t *testing.T) {
	s, _ := gfxScreen(10, 6)
	s.Write([]byte("aaaaaaaaaabbbb\r\n"))
	s.Write([]byte("\x1b[H"))
	id := place(s, 3, 2, gfxCursorNone) // linhas 0 (quebrada) e 1 (continuação)
	s.Resize(20, 6)
	var rows []int
	for y, l := range s.lines {
		for _, r := range l.Gfx {
			if r.ID == id {
				rows = append(rows, y*10+int(r.Row))
			}
		}
	}
	if len(rows) != 2 || rows[1]/10 != rows[0]/10+1 || rows[0]%10 != 0 || rows[1]%10 != 1 {
		t.Fatalf("fatias (y*10+row): %v", rows)
	}
}

func TestGfxDefResentWithEveryRow(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	id := place(s, 4, 1, gfxCursorBelow)
	f := s.TakeFrame()
	if len(f.GfxDefs) != 1 {
		t.Fatalf("1º frame: %v", f.GfxDefs)
	}
	s.Write([]byte("\x1b[1;10Hx")) // a linha da imagem muda de novo
	f = s.TakeFrame()
	if len(f.GfxDefs) != 1 || f.GfxDefs[0].ID != id {
		t.Fatalf("2º frame sem a definição: %v", f.GfxDefs)
	}
}

func TestITermPreserveZeroStretches(t *testing.T) {
	s, _ := gfxScreen(40, 10)
	s.Write([]byte(itermSeq("inline=1;width=10;height=2;preserveAspectRatio=0", pngBytes(16, 16))))
	for _, d := range s.gfxDefs {
		if !d.Stretch {
			t.Fatal("preserveAspectRatio=0 sem Stretch")
		}
	}
}
