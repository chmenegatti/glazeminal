package sixel

import (
	"image/color"
	"testing"
)

func px(t *testing.T, data string, p2 int) (w, h int, at func(x, y int) color.NRGBA) {
	t.Helper()
	m, err := Decode(p2, []byte(data), 4096, 4096)
	if err != nil {
		t.Fatal(err)
	}
	b := m.Bounds()
	return b.Dx(), b.Dy(), func(x, y int) color.NRGBA { return m.NRGBAAt(x, y) }
}

func TestDecodeSingleSixel(t *testing.T) {
	w, h, at := px(t, "#0;2;100;0;0~", 0)
	if w != 1 || h != 6 {
		t.Fatalf("%dx%d", w, h)
	}
	for y := 0; y < 6; y++ {
		if c := at(0, y); c != (color.NRGBA{255, 0, 0, 255}) {
			t.Fatalf("y=%d %v", y, c)
		}
	}
}

func TestDecodeRepeatAndBands(t *testing.T) {
	w, h, at := px(t, `"1;1;4;12#1;2;0;100;0!4~-!4~`, 0)
	if w != 4 || h != 12 {
		t.Fatalf("%dx%d", w, h)
	}
	for y := 0; y < 12; y++ {
		for x := 0; x < 4; x++ {
			if c := at(x, y); c != (color.NRGBA{0, 255, 0, 255}) {
				t.Fatalf("%d,%d %v", x, y, c)
			}
		}
	}
}

func TestDecodeCarriageReturn(t *testing.T) {
	// $ volta ao começo da banda: segunda cor por cima da primeira, só no bit 0
	_, _, at := px(t, "#1;2;100;0;0~~$#2;2;0;0;100@", 0)
	if at(0, 0) != (color.NRGBA{0, 0, 255, 255}) || at(0, 1) != (color.NRGBA{255, 0, 0, 255}) {
		t.Fatalf("%v %v", at(0, 0), at(0, 1))
	}
}

func TestDecodeHLS(t *testing.T) {
	// HLS da DEC: 0° azul, 120° vermelho, 240° verde
	_, _, at := px(t, "#1;1;240;50;100~", 0)
	if c := at(0, 0); c != (color.NRGBA{0, 255, 0, 255}) {
		t.Fatalf("%v", c)
	}
}

func TestDecodeTransparent(t *testing.T) {
	_, h, at := px(t, `"1;1;2;12#1;2;100;100;100~~`, 1)
	if h != 12 || at(0, 0).A != 255 || at(0, 7).A != 0 {
		t.Fatalf("h=%d %v %v", h, at(0, 0), at(0, 7))
	}
	_, _, at = px(t, `"1;1;2;12#1;2;100;100;100~~`, 0)
	if at(0, 7).A != 255 {
		t.Fatalf("fundo opaco: %v", at(0, 7))
	}
}

func TestDecodeTooBig(t *testing.T) {
	if _, err := Decode(0, []byte(`"1;1;5000;10#0~`), 4096, 4096); err == nil {
		t.Fatal("sem erro")
	}
	if _, err := Decode(0, []byte(`#0!5000~`), 4096, 4096); err == nil {
		t.Fatal("repetição sem erro")
	}
}

func TestDecodeEmpty(t *testing.T) {
	if _, err := Decode(0, nil, 4096, 4096); err == nil {
		t.Fatal("vazio sem erro")
	}
}
