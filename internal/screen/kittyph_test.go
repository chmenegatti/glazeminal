package screen

import (
	"fmt"
	"testing"
)

const ph = "\U0010EEEE"

func diac(n int) string { return string(rowColDiacritics[n]) }

func TestDiacriticTable(t *testing.T) {
	if len(rowColDiacritics) != 297 || rowColDiacritics[0] != 0x0305 || rowColDiacritics[296] != 0x1D244 {
		t.Fatalf("tabela: %d", len(rowColDiacritics))
	}
	seen := map[rune]bool{}
	for _, r := range rowColDiacritics {
		if seen[r] {
			t.Fatalf("repetido %U", r)
		}
		seen[r] = true
	}
	if diacriticIndex(0x0305) != 0 || diacriticIndex(0x030D) != 1 || diacriticIndex('a') != -1 {
		t.Fatal("diacriticIndex")
	}
}

// virtualImage transmite uma imagem com posição virtual (U=1) c×r.
func virtualImage(s *Screen, id, c, r int) {
	s.Write([]byte(kseq(fmt.Sprintf("a=T,U=1,f=100,i=%d,c=%d,r=%d,q=2", id, c, r), pngBytes(8, 16))))
}

func TestPlaceholderRun(t *testing.T) {
	s, _, _ := kittyScreen(t)
	virtualImage(s, 42, 3, 2)
	if countGfx(s) != 0 {
		t.Fatal("posição virtual apareceu sem placeholder")
	}
	s.Write([]byte("\x1b[38;5;42m" + ph + diac(0) + diac(0) + ph + ph + "\r\n" + ph + diac(1) + diac(0) + ph + ph + "\x1b[m"))
	s.Invalidate()
	f := s.TakeFrame()
	if len(f.GfxDefs) != 1 || f.GfxDefs[0].Cols != 3 || f.GfxDefs[0].Rows != 2 {
		t.Fatalf("defs %+v", f.GfxDefs)
	}
	id := f.GfxDefs[0].ID
	want := map[int][]GfxRef{
		0: {{ID: id, Row: 0, X: 0, C0: 0, N: 3}},
		1: {{ID: id, Row: 1, X: 0, C0: 0, N: 3}},
	}
	for _, r := range f.Lines {
		if w, ok := want[r.Y]; ok && fmt.Sprint(r.Gfx) != fmt.Sprint(w) {
			t.Fatalf("linha %d: %v", r.Y, r.Gfx)
		} else if !ok && len(r.Gfx) != 0 {
			t.Fatalf("linha %d inesperada: %v", r.Y, r.Gfx)
		}
	}
}

func TestPlaceholderPartialColumns(t *testing.T) {
	s, _, _ := kittyScreen(t)
	virtualImage(s, 42, 4, 1)
	s.Write([]byte("ab\x1b[38;5;42m" + ph + diac(0) + diac(2) + ph + "\x1b[m"))
	g := gfxRows(s)
	if len(g[0]) != 1 || g[0][0].X != 2 || g[0][0].C0 != 2 || g[0][0].N != 2 {
		t.Fatalf("%v", g)
	}
}

func TestPlaceholderRGBId(t *testing.T) {
	s, _, _ := kittyScreen(t)
	virtualImage(s, 0x000102, 1, 1)
	s.Write([]byte("\x1b[38;2;0;1;2m" + ph + diac(0) + diac(0) + "\x1b[m"))
	if g := gfxRows(s); len(g[0]) != 1 {
		t.Fatalf("%v", g)
	}
}

func TestPlaceholderHighByte(t *testing.T) {
	s, _, _ := kittyScreen(t)
	virtualImage(s, 3<<24|7, 1, 1)
	s.Write([]byte("\x1b[38;5;7m" + ph + diac(0) + diac(0) + diac(3) + "\x1b[m"))
	if g := gfxRows(s); len(g[0]) != 1 {
		t.Fatalf("%v", g)
	}
}

func TestPlaceholderUnknownImage(t *testing.T) {
	s, _, _ := kittyScreen(t)
	s.Write([]byte("\x1b[38;5;9m" + ph + diac(0) + diac(0) + "\x1b[m"))
	if g := gfxRows(s); len(g) != 0 {
		t.Fatalf("%v", g)
	}
}

func TestPlaceholderScrollsWithText(t *testing.T) {
	s, _, _ := kittyScreen(t)
	virtualImage(s, 42, 1, 1)
	s.Write([]byte("\x1b[2;5r\x1b[3;1H\x1b[38;5;42m" + ph + diac(0) + diac(0) + "\x1b[m\x1b[S"))
	if g := gfxRows(s); len(g[1]) != 1 || len(g) != 1 {
		t.Fatalf("%v", g)
	}
}

func TestPlaceholderSurvivesPrune(t *testing.T) {
	s, _, _ := kittyScreen(t)
	virtualImage(s, 42, 1, 1)
	s.mu.Lock()
	s.pruneGfxDefs()
	s.mu.Unlock()
	s.Write([]byte("\x1b[38;5;42m" + ph + diac(0) + diac(0) + "\x1b[m"))
	if f := (func() *Frame { s.Invalidate(); return s.TakeFrame() })(); len(f.GfxDefs) != 1 {
		t.Fatalf("definição virtual sumiu: %+v", f.GfxDefs)
	}
}
