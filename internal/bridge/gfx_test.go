package bridge

import (
	"encoding/binary"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/screen"
)

func TestEncodeFrameGfx(t *testing.T) {
	f := &screen.Frame{Cols: 2, Rows: 2,
		Lines: []screen.FrameRow{
			{Y: 0, Cells: make([]screen.Cell, 2), Gfx: []screen.GfxRef{{ID: 7, Row: 0, X: 1, C0: 2, N: 1}}},
			{Y: 1, Cells: make([]screen.Cell, 2), Gfx: []screen.GfxRef{{ID: 7, Row: 1, X: 1, C0: 2, N: 1}}},
		},
		GfxDefs: []screen.GfxDef{{ID: 7, Key: "abc", Cols: 4, Rows: 2, OffX: 3, OffY: 5, Z: -1, Stretch: true}},
	}
	b := EncodeFrame(1, 1, f)
	if b[1] != 5 {
		t.Fatalf("versão %d", b[1])
	}
	if b[19]&16 == 0 {
		t.Fatal("sem o bit da seção gráfica")
	}
	le := binary.LittleEndian
	o := HeaderBytes + 2*(10+2*CellBytes)
	if le.Uint16(b[o:]) != 1 {
		t.Fatalf("ndefs %d", le.Uint16(b[o:]))
	}
	o += 2
	if le.Uint32(b[o:]) != 7 || le.Uint16(b[o+4:]) != 3 || string(b[o+6:o+9]) != "abc" {
		t.Fatal("def id/key")
	}
	o += 9
	if le.Uint16(b[o:]) != 4 || le.Uint16(b[o+2:]) != 2 || b[o+4] != 3 || b[o+5] != 5 || int32(le.Uint32(b[o+6:])) != -1 || b[o+10] != 1 {
		t.Fatal("def tamanho/off/z/flags")
	}
	o += 11
	if le.Uint16(b[o:]) != 2 {
		t.Fatalf("nrefs %d", le.Uint16(b[o:]))
	}
	o += 2
	// ref: y u16, id u32, row u16, x u16, c0 u16, n u16
	for k := 0; k < 2; k++ {
		if le.Uint16(b[o:]) != uint16(k) || le.Uint32(b[o+2:]) != 7 || le.Uint16(b[o+6:]) != uint16(k) ||
			le.Uint16(b[o+8:]) != 1 || le.Uint16(b[o+10:]) != 2 || le.Uint16(b[o+12:]) != 1 {
			t.Fatalf("ref %d", k)
		}
		o += 14
	}
	if o != len(b) {
		t.Fatalf("sobrou %d bytes", len(b)-o)
	}
	plain := EncodeFrame(1, 1, &screen.Frame{Cols: 2, Rows: 1, Lines: []screen.FrameRow{{Cells: make([]screen.Cell, 2)}}})
	if plain[19]&16 != 0 {
		t.Fatal("bit sem gfx")
	}
}

func TestEncodeFrameGfxCountsFit(t *testing.T) {
	refs := make([]screen.GfxRef, 70000)
	for i := range refs {
		refs[i] = screen.GfxRef{ID: 1, N: 1}
	}
	f := &screen.Frame{Cols: 1, Rows: 1, Lines: []screen.FrameRow{{Cells: make([]screen.Cell, 1), Gfx: refs}},
		GfxDefs: []screen.GfxDef{{ID: 1, Key: "k"}}}
	b := EncodeFrame(1, 1, f)
	o := HeaderBytes + 10 + CellBytes + 2 + 4 + 2 + 1 + 11
	n := int(binary.LittleEndian.Uint16(b[o:]))
	if n != 0xffff || len(b) != o+2+n*14 {
		t.Fatalf("nrefs %d, len %d", n, len(b))
	}
}

func TestEncodeFrameGfxKind(t *testing.T) {
	f := &screen.Frame{Cols: 1, Rows: 1, Lines: []screen.FrameRow{{Cells: make([]screen.Cell, 1)}},
		GfxDefs: []screen.GfxDef{{ID: 1, Key: "k", Kind: screen.GfxHTML, Stretch: true}}}
	b := EncodeFrame(1, 1, f)
	o := HeaderBytes + 10 + CellBytes + 2 + 4 + 2 + 1 + 10
	if b[o] != 0x31 {
		t.Fatalf("flags %#x", b[o])
	}
}
