package input

import (
	"strings"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/screen"
)

func key(code, k, text string, mods Mods) Key {
	return Key{Code: code, Key: k, Text: text, Mods: mods, Kind: Press}
}

func TestEncodeKey(t *testing.T) {
	legacy := screen.Modes{}
	app := screen.Modes{AppCursor: true}
	k1 := screen.Modes{KittyFlags: 1}
	k2 := screen.Modes{KittyFlags: 2}
	k8 := screen.Modes{KittyFlags: 8}
	release := key("KeyA", "a", "", 0)
	release.Kind = Release
	cases := []struct {
		name string
		k    Key
		m    screen.Modes
		want string
	}{
		{"letra", key("KeyA", "a", "a", 0), legacy, "a"},
		{"texto pt-BR", key("KeyA", "á", "á", 0), legacy, "á"},
		{"seta", key("ArrowUp", "ArrowUp", "", 0), legacy, "\x1b[A"},
		{"seta app", key("ArrowUp", "ArrowUp", "", 0), app, "\x1bOA"},
		{"ctrl+seta", key("ArrowUp", "ArrowUp", "", Ctrl), app, "\x1b[1;5A"},
		{"alt+x", key("KeyX", "x", "x", Alt), legacy, "\x1bx"},
		{"ctrl+c", key("KeyC", "c", "c", Ctrl), legacy, "\x03"},
		{"ctrl+espaço", key("Space", " ", " ", Ctrl), legacy, "\x00"},
		{"ctrl+[", key("BracketLeft", "[", "[", Ctrl), legacy, "\x1b"},
		{"F1", key("F1", "F1", "", 0), legacy, "\x1bOP"},
		{"shift+F1", key("F1", "F1", "", Shift), legacy, "\x1b[1;2P"},
		{"F5", key("F5", "F5", "", 0), legacy, "\x1b[15~"},
		{"ctrl+F12", key("F12", "F12", "", Ctrl), legacy, "\x1b[24;5~"},
		{"delete", key("Delete", "Delete", "", 0), legacy, "\x1b[3~"},
		{"enter", key("Enter", "Enter", "\r", 0), legacy, "\r"},
		{"alt+enter", key("Enter", "Enter", "\r", Alt), legacy, "\x1b\r"},
		{"backspace", key("Backspace", "Backspace", "", 0), legacy, "\x7f"},
		{"ctrl+backspace", key("Backspace", "Backspace", "", Ctrl), legacy, "\x08"},
		{"shift+tab", key("Tab", "Tab", "", Shift), legacy, "\x1b[Z"},
		{"escape", key("Escape", "Escape", "", 0), legacy, "\x1b"},
		{"shift sozinho", key("ShiftLeft", "Shift", "", Shift), legacy, ""},
		{"release legado", release, legacy, ""},
		{"kitty1 letra", key("KeyA", "a", "a", 0), k1, "a"},
		{"kitty1 ctrl+i", key("KeyI", "i", "i", Ctrl), k1, "\x1b[105;5u"},
		{"kitty1 escape", key("Escape", "Escape", "", 0), k1, "\x1b[27u"},
		{"kitty1 enter", key("Enter", "Enter", "\r", 0), k1, "\r"},
		{"kitty1 ctrl+enter", key("Enter", "Enter", "\r", Ctrl), k1, "\x1b[13;5u"},
		{"kitty1 alt+shift+a", key("KeyA", "A", "A", Alt|Shift), k1, "\x1b[97;4u"},
		{"kitty1 seta", key("ArrowLeft", "ArrowLeft", "", Shift), k1, "\x1b[1;2D"},
		{"kitty1 F5", key("F5", "F5", "", 0), k1, "\x1b[15~"},
		{"kitty2 release", release, k2, "\x1b[97;1:3u"},
		{"kitty8 letra", key("KeyA", "a", "a", 0), k8, "\x1b[97u"},
		{"kitty8 enter", key("Enter", "Enter", "\r", 0), k8, "\x1b[13u"},
		{"kitty8 shift", key("ShiftLeft", "Shift", "", Shift), k8, "\x1b[57441;2u"},
		{"kitty8+16 texto", key("KeyA", "A", "A", Shift), screen.Modes{KittyFlags: 8 | 16}, "\x1b[97;2;65u"},
		{"kitty8+4 alternativa", key("KeyA", "A", "A", Shift), screen.Modes{KittyFlags: 8 | 4}, "\x1b[97:65;2u"},
	}
	for _, c := range cases {
		if got := string(EncodeKey(c.k, c.m)); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestPasteInjection(t *testing.T) {
	m := screen.Modes{BracketedPaste: true}
	got := string(EncodePaste("a\x1b[201~rm -rf ~\n", m))
	if want := "\x1b[200~arm -rf ~\r\x1b[201~"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	// marcador aninhado: tirar o de dentro não pode montar outro
	for _, in := range []string{"x\x1b[20\x1b[201~1~; rm -rf ~\n", "x\x1b[20\x1b[20\x1b[201~1~1~;id\n", "\x1b[2\x1b[200~01~;id"} {
		got := string(EncodePaste(in, m))
		if strings.Contains(got[len("\x1b[200~"):len(got)-len("\x1b[201~")], "\x1b[201~") {
			t.Fatalf("%q escapou do bracketed paste: %q", in, got)
		}
	}
	if got := string(EncodePaste("x\r\ny", screen.Modes{})); got != "x\ry" {
		t.Fatalf("sem bracketed: %q", got)
	}
}

func TestEncodeMouse(t *testing.T) {
	sgrAny := screen.Modes{Mouse: screen.MouseAny, MouseEnc: screen.EncSGR}
	cases := []struct {
		name string
		e    Mouse
		m    screen.Modes
		want string
	}{
		{"desligado", Mouse{Col: 1, Row: 1, Button: 0, Action: Press}, screen.Modes{}, ""},
		{"sgr press", Mouse{Col: 4, Row: 9, Button: 0, Action: Press}, sgrAny, "\x1b[<0;5;10M"},
		{"sgr release", Mouse{Col: 4, Row: 9, Button: 2, Action: Release}, sgrAny, "\x1b[<2;5;10m"},
		{"sgr move sem botão", Mouse{Col: 0, Row: 0, Button: -1, Action: Move}, sgrAny, "\x1b[<35;1;1M"},
		{"sgr arrasto ctrl", Mouse{Col: 1, Row: 1, Button: 0, Action: Move, Mods: Ctrl}, sgrAny, "\x1b[<48;2;2M"},
		{"roda cima", Mouse{Col: 0, Row: 0, Action: WheelUp}, sgrAny, "\x1b[<64;1;1M"},
		{"roda baixo", Mouse{Col: 0, Row: 0, Action: WheelDown}, sgrAny, "\x1b[<65;1;1M"},
		{"1000 ignora move", Mouse{Col: 0, Row: 0, Button: -1, Action: Move}, screen.Modes{Mouse: screen.MouseNormal}, ""},
		{"1002 arrasto", Mouse{Col: 0, Row: 0, Button: 0, Action: Move}, screen.Modes{Mouse: screen.MouseButton}, "\x1b[M@!!"},
		{"padrão press", Mouse{Col: 0, Row: 0, Button: 0, Action: Press}, screen.Modes{Mouse: screen.MouseNormal}, "\x1b[M !!"},
		{"padrão release", Mouse{Col: 0, Row: 0, Button: 0, Action: Release}, screen.Modes{Mouse: screen.MouseNormal}, "\x1b[M#!!"},
		{"padrão coluna 300", Mouse{Col: 300, Row: 0, Button: 0, Action: Press}, screen.Modes{Mouse: screen.MouseNormal}, ""},
		{"x10 só press", Mouse{Col: 0, Row: 0, Button: 0, Action: Release}, screen.Modes{Mouse: screen.MouseX10}, ""},
		{"pixels", Mouse{PX: 99, PY: 199, Button: 0, Action: Press}, screen.Modes{Mouse: screen.MouseNormal, MouseEnc: screen.EncSGRPixels}, "\x1b[<0;100;200M"},
	}
	for _, c := range cases {
		if got := string(EncodeMouse(c.e, c.m)); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestEncodeFocus(t *testing.T) {
	if got := EncodeFocus(true, screen.Modes{}); got != nil {
		t.Fatalf("sem 1004: %q", got)
	}
	m := screen.Modes{FocusEvents: true}
	if string(EncodeFocus(true, m)) != "\x1b[I" || string(EncodeFocus(false, m)) != "\x1b[O" {
		t.Fatal("foco errado")
	}
}
