// Package input codifica teclado, mouse, paste e foco em bytes para o
// PTY, conforme os modos atuais da tela (legado xterm ou protocolo kitty).
package input

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/chmenegatti/glazeminal/internal/screen"
)

// Mods segue os bits do protocolo do kitty.
type Mods uint8

const (
	Shift    Mods = 1
	Alt      Mods = 2
	Ctrl     Mods = 4
	Super    Mods = 8
	CapsLock Mods = 64
	NumLock  Mods = 128
)

// Tipos de evento. Sem tipo: valem para Key.Kind e para MouseAction.
const (
	Press   = 1
	Repeat  = 2
	Release = 3
)

// Key é um evento de teclado vindo do front (KeyboardEvent).
type Key struct {
	Code string `json:"code"` // KeyboardEvent.code
	Key  string `json:"key"`  // KeyboardEvent.key
	Text string `json:"text"` // texto produzido
	Mods Mods   `json:"mods"`
	Kind uint8  `json:"kind"`
}

// teclas funcionais: final do CSI e número (0 = forma com letra)
type fkey struct {
	num   int
	final byte
	ss3   bool // sem modificador usa SS3 (F1–F4) ou SS3 em AppCursor (setas)
}

var functional = map[string]fkey{
	"ArrowUp": {1, 'A', true}, "ArrowDown": {1, 'B', true},
	"ArrowRight": {1, 'C', true}, "ArrowLeft": {1, 'D', true},
	"Home": {1, 'H', true}, "End": {1, 'F', true},
	"F1": {1, 'P', true}, "F2": {1, 'Q', true}, "F3": {1, 'R', true}, "F4": {1, 'S', true},
	"F5": {15, '~', false}, "F6": {17, '~', false}, "F7": {18, '~', false}, "F8": {19, '~', false},
	"F9": {20, '~', false}, "F10": {21, '~', false}, "F11": {23, '~', false}, "F12": {24, '~', false},
	"Insert": {2, '~', false}, "Delete": {3, '~', false},
	"PageUp": {5, '~', false}, "PageDown": {6, '~', false},
}

// códigos CSI u do kitty para teclas sem texto
var kittyCodes = map[string]int{
	"Escape": 27, "Enter": 13, "NumpadEnter": 57414, "Tab": 9, "Backspace": 127,
	"ShiftLeft": 57441, "ControlLeft": 57442, "AltLeft": 57443, "MetaLeft": 57444,
	"ShiftRight": 57447, "ControlRight": 57448, "AltRight": 57449, "MetaRight": 57450,
	"CapsLock": 57358, "NumLock": 57360,
	"Numpad0": 57399, "Numpad1": 57400, "Numpad2": 57401, "Numpad3": 57402, "Numpad4": 57403,
	"Numpad5": 57404, "Numpad6": 57405, "Numpad7": 57406, "Numpad8": 57407, "Numpad9": 57408,
	"NumpadDecimal": 57409, "NumpadDivide": 57410, "NumpadMultiply": 57411,
	"NumpadSubtract": 57412, "NumpadAdd": 57413, "NumpadEqual": 57415,
}

var usBase = map[string]rune{
	"Minus": '-', "Equal": '=', "BracketLeft": '[', "BracketRight": ']', "Backslash": '\\',
	"Semicolon": ';', "Quote": '\'', "Backquote": '`', "Comma": ',', "Period": '.',
	"Slash": '/', "IntlBackslash": '\\', "Space": ' ',
}

func isModifierKey(code string) bool {
	switch code {
	case "ShiftLeft", "ShiftRight", "ControlLeft", "ControlRight", "AltLeft", "AltRight",
		"MetaLeft", "MetaRight", "CapsLock", "NumLock", "OSLeft", "OSRight":
		return true
	}
	return false
}

// baseRune devolve a tecla sem Shift (o "unicode-key-code" do kitty).
func baseRune(k Key) rune {
	if c, ok := strings.CutPrefix(k.Code, "Key"); ok && len(c) == 1 {
		return unicode.ToLower(rune(c[0]))
	}
	if c, ok := strings.CutPrefix(k.Code, "Digit"); ok && len(c) == 1 && k.Mods&Shift != 0 {
		return rune(c[0])
	}
	if r, ok := usBase[k.Code]; ok && k.Mods&Shift != 0 {
		return r
	}
	if utf8.RuneCountInString(k.Key) == 1 {
		r, _ := utf8.DecodeRuneInString(k.Key)
		return unicode.ToLower(r)
	}
	if r, ok := usBase[k.Code]; ok {
		return r
	}
	return 0
}

func modParam(m Mods) int { return 1 + int(m&(Shift|Alt|Ctrl|Super)) }

// EncodeKey devolve os bytes da tecla, ou nil se nada deve ser enviado.
func EncodeKey(k Key, m screen.Modes) []byte {
	if k.Kind == 0 {
		k.Kind = Press
	}
	if m.KittyFlags != 0 {
		return encodeKitty(k, m.KittyFlags)
	}
	if k.Kind == Release || isModifierKey(k.Code) {
		return nil
	}
	return encodeLegacy(k, m)
}

func csiFunctional(f fkey, mods int, event string) []byte {
	var b []byte
	b = append(b, "\x1b["...)
	if mods > 1 || event != "" || f.num != 1 {
		b = strconv.AppendInt(b, int64(f.num), 10)
	}
	if mods > 1 || event != "" {
		b = append(b, ';')
		b = strconv.AppendInt(b, int64(mods), 10)
		b = append(b, event...)
	}
	return append(b, f.final)
}

func encodeLegacy(k Key, m screen.Modes) []byte {
	mods := modParam(k.Mods)
	if f, ok := functional[k.Code]; ok {
		if mods == 1 && f.ss3 && (f.final >= 'P' || m.AppCursor) {
			return []byte{0x1b, 'O', f.final}
		}
		return csiFunctional(f, mods, "")
	}
	alt := k.Mods&Alt != 0
	var out []byte
	switch k.Code {
	case "Enter", "NumpadEnter":
		out = []byte{'\r'}
	case "Tab":
		if k.Mods&Shift != 0 {
			return []byte("\x1b[Z")
		}
		out = []byte{'\t'}
	case "Backspace":
		if k.Mods&Ctrl != 0 {
			out = []byte{0x08}
		} else {
			out = []byte{0x7f}
		}
	case "Escape":
		out = []byte{0x1b}
	default:
		if k.Mods&Ctrl != 0 {
			if c, ok := ctrlByte(baseRune(k)); ok {
				out = []byte{c}
				break
			}
		}
		if k.Text == "" {
			return nil
		}
		out = []byte(k.Text)
	}
	if alt {
		return append([]byte{0x1b}, out...)
	}
	return out
}

func ctrlByte(r rune) (byte, bool) {
	switch {
	case r >= 'a' && r <= 'z':
		return byte(r) & 0x1f, true
	case r == ' ' || r == '2' || r == '@':
		return 0, true
	case r == '[' || r == '3':
		return 0x1b, true
	case r == '\\' || r == '4':
		return 0x1c, true
	case r == ']' || r == '5':
		return 0x1d, true
	case r == '^' || r == '6':
		return 0x1e, true
	case r == '_' || r == '-' || r == '7' || r == '/':
		return 0x1f, true
	case r == '8' || r == '?':
		return 0x7f, true
	}
	return 0, false
}

func encodeKitty(k Key, flags uint8) []byte {
	report := flags&2 != 0
	all := flags&8 != 0
	if !report && k.Kind == Release {
		return nil
	}
	if !report && k.Kind == Repeat {
		k.Kind = Press
	}
	if isModifierKey(k.Code) && !all {
		return nil
	}
	mods := modParam(k.Mods)
	event := ""
	if report && k.Kind != Press {
		event = ":" + strconv.Itoa(int(k.Kind))
	}

	// teclas funcionais mantêm a forma com letra/til
	if f, ok := functional[k.Code]; ok {
		if k.Code == "F3" {
			f = fkey{13, '~', false}
		}
		return csiFunctional(f, mods, event)
	}

	textMods := k.Mods&^(Shift|CapsLock|NumLock) == 0
	special := k.Code == "Enter" || k.Code == "Tab" || k.Code == "Backspace"
	if !all && k.Kind != Release {
		switch {
		case special && mods == 1:
			return encodeLegacy(k, screen.Modes{})
		case k.Code != "Escape" && !special && k.Text != "" && textMods:
			return []byte(k.Text)
		}
	}
	if special && k.Kind == Release && !all {
		return nil
	}

	code, ok := kittyCodes[k.Code]
	if !ok {
		code = int(baseRune(k))
		if code == 0 {
			return nil
		}
	}
	b := append([]byte(nil), "\x1b["...)
	b = strconv.AppendInt(b, int64(code), 10)
	if flags&4 != 0 && k.Mods&Shift != 0 && utf8.RuneCountInString(k.Text) == 1 {
		if r, _ := utf8.DecodeRuneInString(k.Text); int(r) != code {
			b = append(b, ':')
			b = strconv.AppendInt(b, int64(r), 10)
		}
	}
	text := ""
	if flags&16 != 0 && k.Kind != Release && k.Text != "" && !special {
		var cps []string
		for _, r := range k.Text {
			if r >= 0x20 {
				cps = append(cps, strconv.Itoa(int(r)))
			}
		}
		text = strings.Join(cps, ":")
	}
	if mods > 1 || event != "" || text != "" {
		b = append(b, ';')
		b = strconv.AppendInt(b, int64(mods), 10)
		b = append(b, event...)
	}
	if text != "" {
		b = append(b, ';')
		b = append(b, text...)
	}
	return append(b, 'u')
}
