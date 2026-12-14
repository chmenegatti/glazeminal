package screen

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/chmenegatti/glazeminal/internal/vt"
)

// sgrParams devolve os parâmetros SGR que reproduzem a aparência de c,
// começando por "0" (o formato do xterm em DECRQSS e XTREPORTSGR).
func sgrParams(c Cell) []string {
	ps := []string{"0"}
	a := c.Attr
	add := func(on bool, p string) {
		if on {
			ps = append(ps, p)
		}
	}
	add(a&Bold != 0, "1")
	add(a&Dim != 0, "2")
	add(a&Italic != 0, "3")
	switch u := a.Underline(); u {
	case ULNone:
	case ULSingle:
		ps = append(ps, "4")
	case ULDouble:
		ps = append(ps, "21")
	default:
		ps = append(ps, "4:"+strconv.Itoa(int(u>>ulShift)))
	}
	add(a&Blink != 0, "5")
	add(a&Inverse != 0, "7")
	add(a&Invisible != 0, "8")
	add(a&Strike != 0, "9")
	add(a&Overline != 0, "53")
	if p := colorParam(c.FG, 30, 90, "38"); p != "" {
		ps = append(ps, p)
	}
	if p := colorParam(c.BG, 40, 100, "48"); p != "" {
		ps = append(ps, p)
	}
	if p := colorParam(c.UL, -1, -1, "58"); p != "" {
		ps = append(ps, p)
	}
	return ps
}

// colorParam: 0..7 → base+i, 8..15 → bright+i-8, 256 cores → ext:5:i,
// truecolor → ext:2::r:g:b. base < 0 força a forma estendida.
func colorParam(c Color, base, bright int, ext string) string {
	switch c.Kind() {
	case ColorIndexed:
		i := int(c.Index())
		switch {
		case base >= 0 && i < 8:
			return strconv.Itoa(base + i)
		case base >= 0 && i < 16:
			return strconv.Itoa(bright + i - 8)
		}
		return fmt.Sprintf("%s:5:%d", ext, i)
	case ColorRGB:
		r, g, b := c.RGB()
		return fmt.Sprintf("%s:2::%d:%d:%d", ext, r, g, b)
	}
	return ""
}

// decrqss responde DCS $ q Pt ST com DECRPSS: válido DCS 1 $ r … ST,
// desconhecido DCS 0 $ r ST.
func (s *Screen) decrqss(pt string) {
	var v string
	switch pt {
	case "m":
		v = strings.Join(sgrParams(s.cur.pen), ";")
	case "r":
		v = fmt.Sprintf("%d;%d", s.top+1, s.bot+1)
	case " q":
		v = strconv.Itoa(s.cursorStyleParam())
	case "\"q":
		v = strconv.Itoa(s.sca)
	case "\"p":
		v = "65;1" // VT500, controles de 7 bits
	case "$}", "$~": // linha de status: não há
		v = "0"
	case "*x":
		v = strconv.Itoa(s.sace)
	default:
		s.reply([]byte("\x1bP0$r\x1b\\"))
		return
	}
	s.reply([]byte("\x1bP1$r" + v + pt + "\x1b\\"))
}

// cursorStyleParam devolve o Ps do DECSCUSR equivalente ao cursor atual.
func (s *Screen) cursorStyleParam() int {
	n := 1 + 2*int(s.modes.CursorStyle)
	if !s.modes.CursorBlink {
		n++
	}
	return n
}

// xtreportsgr responde CSI Pt;Pl;Pb;Pr # | com o SGR comum a todas as
// células do retângulo (coordenadas da tela, a partir de 1).
func (s *Screen) xtreportsgr(p *vt.Params) {
	top, left := p.Get(0, 1), p.Get(1, 1)
	bot, right := p.Get(2, s.rows), p.Get(3, s.cols)
	top, left = max(top, 1), max(left, 1)
	bot, right = min(bot, s.rows), min(right, s.cols)
	var common []string
	first := true
	for y := top - 1; y < bot; y++ {
		for x := left - 1; x < right; x++ {
			ps := sgrParams(s.lines[y].Cells[x])
			if first {
				common, first = ps, false
				continue
			}
			kept := common[:0]
			for _, c := range common {
				for _, q := range ps {
					if c == q {
						kept = append(kept, c)
						break
					}
				}
			}
			common = kept
		}
	}
	if first {
		common = []string{"0"}
	}
	s.reply([]byte("\x1b[" + strings.Join(common, ";") + "m"))
}
