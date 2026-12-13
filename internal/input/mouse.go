package input

import (
	"fmt"

	"github.com/chmenegatti/glazeminal/internal/screen"
)

type MouseAction uint8

// Ações de mouse: Press e Release são as mesmas constantes do teclado.
const (
	MousePress   MouseAction = Press
	MouseRelease MouseAction = Release
	Move         MouseAction = 4
	WheelUp      MouseAction = 5
	WheelDown    MouseAction = 6
)

// Mouse é um evento vindo do front. Col/Row em células (base 0); PX/PY em
// pixels; Button 0 esquerdo, 1 meio, 2 direito, -1 nenhum.
type Mouse struct {
	Col    int         `json:"col"`
	Row    int         `json:"row"`
	PX     int         `json:"px"`
	PY     int         `json:"py"`
	Button int         `json:"button"`
	Action MouseAction `json:"action"`
	Mods   Mods        `json:"mods"`
}

// EncodeMouse devolve o relato do evento, ou nil se o modo não o reporta.
func EncodeMouse(e Mouse, m screen.Modes) []byte {
	switch m.Mouse {
	case screen.MouseOff:
		return nil
	case screen.MouseX10:
		if e.Action != MousePress {
			return nil
		}
		e.Mods = 0
	case screen.MouseNormal:
		if e.Action == Move {
			return nil
		}
	case screen.MouseButton:
		if e.Action == Move && e.Button < 0 {
			return nil
		}
	}
	var cb int
	switch e.Action {
	case MousePress:
		cb = max(e.Button, 0)
	case MouseRelease:
		cb = max(e.Button, 0)
		if m.MouseEnc == screen.EncDefault {
			cb = 3
		}
	case Move:
		cb = 32
		if e.Button < 0 {
			cb += 3
		} else {
			cb += e.Button
		}
	case WheelUp:
		cb = 64
	case WheelDown:
		cb = 65
	default:
		return nil
	}
	if e.Mods&Shift != 0 {
		cb += 4
	}
	if e.Mods&Alt != 0 {
		cb += 8
	}
	if e.Mods&Ctrl != 0 {
		cb += 16
	}
	switch m.MouseEnc {
	case screen.EncSGR, screen.EncSGRPixels:
		x, y := e.Col+1, e.Row+1
		if m.MouseEnc == screen.EncSGRPixels {
			x, y = e.PX+1, e.PY+1
		}
		final := 'M'
		if e.Action == MouseRelease {
			final = 'm'
		}
		return fmt.Appendf(nil, "\x1b[<%d;%d;%d%c", cb, x, y, final)
	}
	x, y := e.Col+33, e.Row+33
	if x > 255 || y > 255 {
		return nil
	}
	return []byte{0x1b, '[', 'M', byte(cb + 32), byte(x), byte(y)}
}
