package screen

import "github.com/chmenegatti/glazeminal/internal/vt"

func (s *Screen) sgr(p *vt.Params) {
	pen := &s.cur.pen
	if p.Len() == 0 {
		*pen = Cell{Link: pen.Link} // SGR 0 não fecha hyperlink
		return
	}
	for i := 0; i < p.Len(); i++ {
		v, _ := p.Raw(i)
		switch {
		case v == 0:
			*pen = Cell{Link: pen.Link}
		case v == 1:
			pen.Attr |= Bold
		case v == 2:
			pen.Attr |= Dim
		case v == 3:
			pen.Attr |= Italic
		case v == 4:
			style := ULSingle
			if sub := p.Sub(i); len(sub) > 0 && sub[0] <= 5 {
				style = Attr(sub[0]) << ulShift
			}
			pen.Attr = pen.Attr&^UnderlineMask | style
		case v == 5 || v == 6:
			pen.Attr |= Blink
		case v == 7:
			pen.Attr |= Inverse
		case v == 8:
			pen.Attr |= Invisible
		case v == 9:
			pen.Attr |= Strike
		case v == 21:
			pen.Attr = pen.Attr&^UnderlineMask | ULDouble
		case v == 22:
			pen.Attr &^= Bold | Dim
		case v == 23:
			pen.Attr &^= Italic
		case v == 24:
			pen.Attr &^= UnderlineMask
		case v == 25:
			pen.Attr &^= Blink
		case v == 27:
			pen.Attr &^= Inverse
		case v == 28:
			pen.Attr &^= Invisible
		case v == 29:
			pen.Attr &^= Strike
		case v >= 30 && v <= 37:
			pen.FG = Indexed(uint8(v - 30))
		case v == 39:
			pen.FG = 0
		case v >= 40 && v <= 47:
			pen.BG = Indexed(uint8(v - 40))
		case v == 49:
			pen.BG = 0
		case v == 53:
			pen.Attr |= Overline
		case v == 55:
			pen.Attr &^= Overline
		case v == 59:
			pen.UL = 0
		case v >= 90 && v <= 97:
			pen.FG = Indexed(uint8(v - 90 + 8))
		case v >= 100 && v <= 107:
			pen.BG = Indexed(uint8(v - 100 + 8))
		case v == 38 || v == 48 || v == 58:
			c, next, ok := extColor(p, i)
			if !ok {
				return // cor incompleta: descarta o resto da sequência
			}
			i = next
			switch v {
			case 38:
				pen.FG = c
			case 48:
				pen.BG = c
			default:
				pen.UL = c
			}
		}
	}
}

// extColor lê 38/48/58 nas formas "5;n", "2;r;g;b", ":5:n", ":2:r:g:b"
// e ":2:cs:r:g:b". Devolve o índice do último parâmetro consumido.
func extColor(p *vt.Params, i int) (Color, int, bool) {
	if sub := p.Sub(i); len(sub) > 0 {
		switch {
		case sub[0] == 5 && len(sub) >= 2:
			return Indexed(uint8(sub[1])), i, true
		case sub[0] == 2 && len(sub) == 4:
			return RGB(uint8(sub[1]), uint8(sub[2]), uint8(sub[3])), i, true
		case sub[0] == 2 && len(sub) >= 5:
			return RGB(uint8(sub[2]), uint8(sub[3]), uint8(sub[4])), i, true
		}
		return 0, i, false
	}
	kind, _ := p.Raw(i + 1)
	switch {
	case kind == 5 && i+2 < p.Len():
		n, _ := p.Raw(i + 2)
		return Indexed(uint8(n)), i + 2, true
	case kind == 2 && i+4 < p.Len():
		r, _ := p.Raw(i + 2)
		g, _ := p.Raw(i + 3)
		b, _ := p.Raw(i + 4)
		return RGB(uint8(r), uint8(g), uint8(b)), i + 4, true
	}
	return 0, i, false
}
