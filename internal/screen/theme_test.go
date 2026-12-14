package screen

import "testing"

func themeLike() Palette {
	p := DefaultPalette()
	p.Colors[1], p.Colors[2] = 0xff5555, 0x50fa7b
	p.FG, p.BG, p.Cursor = 0xf8f8f2, 0x282a36, 0xf8f8f1
	return p
}

// Cores mudadas pelo app (OSC 4/10/11) ficam ao trocar o tema; ao resetar
// (OSC 104/110/111) voltam para o tema novo, não para as de fábrica.
func TestSetBaseKeepsAppColors(t *testing.T) {
	s := New(10, 2, Options{})
	s.Write([]byte("\x1b]4;1;rgb:80/00/00\x07\x1b]11;rgb:01/02/03\x07"))
	s.SetBase(themeLike(), CursorBlock, true)
	p := s.Palette()
	if p.Colors[1] != 0x800000 || p.BG != 0x010203 {
		t.Fatalf("cores do app perdidas: 1=%06x bg=%06x", p.Colors[1], p.BG)
	}
	if p.Colors[2] != 0x50fa7b || p.FG != 0xf8f8f2 || p.Cursor != 0xf8f8f1 {
		t.Fatalf("cores não mexidas pelo app deveriam ser do tema: 2=%06x fg=%06x", p.Colors[2], p.FG)
	}
	s.Write([]byte("\x1b]104;1\x07\x1b]111\x07"))
	p = s.Palette()
	if p.Colors[1] != 0xff5555 || p.BG != 0x282a36 {
		t.Fatalf("reset deveria voltar ao tema: 1=%06x bg=%06x", p.Colors[1], p.BG)
	}
	s.Write([]byte("\x1b]4;3;rgb:11/11/11\x07\x1bc")) // RIS
	if p := s.Palette(); p.Colors[3] != themeLike().Colors[3] || p.BG != 0x282a36 {
		t.Fatal("RIS deveria voltar ao tema")
	}
}

func TestSetBaseCursorDefault(t *testing.T) {
	s := New(10, 2, Options{})
	s.SetBase(DefaultPalette(), CursorBar, false)
	if m := s.Modes(); m.CursorStyle != CursorBar || m.CursorBlink {
		t.Fatalf("cursor inicial = %v blink %v", m.CursorStyle, m.CursorBlink)
	}
	s.Write([]byte("\x1b[2 q")) // app pede bloco fixo
	s.SetBase(DefaultPalette(), CursorUnderline, true)
	if m := s.Modes(); m.CursorStyle != CursorBlock || m.CursorBlink {
		t.Fatal("cursor pedido pelo app deveria ficar")
	}
	s.Write([]byte("\x1b[0 q"))
	if m := s.Modes(); m.CursorStyle != CursorUnderline || !m.CursorBlink {
		t.Fatalf("DECSCUSR 0 deveria voltar ao da config: %v %v", m.CursorStyle, m.CursorBlink)
	}
}

func TestSetBaseMarksFrame(t *testing.T) {
	s := New(10, 2, Options{})
	s.TakeFrame()
	s.SetBase(themeLike(), CursorBlock, true)
	f := s.TakeFrame()
	if f == nil || f.Palette == nil || f.Palette.BG != 0x282a36 {
		t.Fatal("frame depois do SetBase deveria trazer a paleta nova")
	}
}
