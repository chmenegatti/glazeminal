package screen

import (
	"strings"
	"testing"
)

// sixel16x32 é uma imagem 16×32 (raster) toda branca.
var sixel16x32 = "\x1bP0;1;q\"1;1;16;32#1;2;100;100;100" + strings.Repeat("!16~-", 6) + "\x1b\\"

func TestSixelPlaces(t *testing.T) {
	s, st := gfxScreen(20, 6)
	s.Write([]byte("ab"))
	s.Write([]byte(sixel16x32))
	d := onlyDef(t, s)
	if d.Cols != 2 || d.Rows != 2 || st.mime[d.Key] != "image/png" {
		t.Fatalf("%+v %q", d, st.mime[d.Key])
	}
	if x, y := s.Cursor(); x != 2 || y != 2 {
		t.Fatalf("cursor %d,%d", x, y)
	}
}

func TestSixelDECSDM(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte("\x1b[3;5H\x1b[?80h"))
	s.Write([]byte(sixel16x32))
	g := gfxRows(s)
	if len(g[0]) != 1 || g[0][0].X != 0 || len(g[1]) != 1 {
		t.Fatalf("%v", g)
	}
	if x, y := s.Cursor(); x != 4 || y != 2 {
		t.Fatalf("cursor %d,%d", x, y)
	}
}

func TestXTSMGRAPHICS(t *testing.T) {
	var out []string
	s := New(20, 6, Options{Reply: func(b []byte) { out = append(out, string(b)) }})
	s.Write([]byte("\x1b[?1;1S\x1b[?2;1S\x1b[?3;1S"))
	want := "[\x1b[?1;0;256S \x1b[?2;0;4096;4096S \x1b[?3;3;0S]"
	if got := strings.Join([]string{"[" + strings.Join(out, " ") + "]"}, ""); got != want {
		t.Fatalf("%q", got)
	}
}

func TestSixelEmpty(t *testing.T) {
	s, st := gfxScreen(20, 6)
	s.Write([]byte("\x1bPq\x1b\\"))
	if len(st.data) != 0 || len(gfxRows(s)) != 0 {
		t.Fatal("colocou algo")
	}
}
