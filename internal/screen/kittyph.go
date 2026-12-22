package screen

// Placeholders Unicode do kitty (U=1): o programa escreve células com
// U+10EEEE; a cor do texto diz a imagem, e os diacríticos dizem a linha, a
// coluna e o byte alto do id. Como vêm das células, andam com o texto
// (rolagem, margens, tmux) sem estado próprio.

const kittyPlaceholder = 0x10EEEE

var diacriticPos = func() map[rune]int {
	m := make(map[rune]int, len(rowColDiacritics))
	for i, r := range rowColDiacritics {
		m[r] = i
	}
	return m
}()

// diacriticIndex devolve o número do diacrítico, ou -1.
func diacriticIndex(r rune) int {
	if i, ok := diacriticPos[r]; ok {
		return i
	}
	return -1
}

// phCell é o que uma célula placeholder codifica (-1 = ausente).
type phCell struct {
	img            uint32
	row, col, high int
}

func (s *Screen) phDecode(c *Cell) (phCell, bool) {
	if c.Ch != kittyPlaceholder {
		return phCell{}, false
	}
	var id uint32
	switch c.FG.Kind() {
	case ColorIndexed:
		id = uint32(c.FG.Index())
	case ColorRGB:
		id = uint32(c.FG) & 0xffffff
	default:
		return phCell{}, false
	}
	p := phCell{img: id, row: -1, col: -1, high: -1}
	if c.Cluster != 0 {
		n := 0
		for _, r := range s.cluster(c.Cluster) {
			if r == kittyPlaceholder {
				continue
			}
			i := diacriticIndex(r)
			if i < 0 {
				break
			}
			switch n {
			case 0:
				p.row = i
			case 1:
				p.col = i
			case 2:
				p.high = i
			}
			n++
		}
	}
	return p, true
}

// placeholderRefs acha as corridas de células placeholder da linha e as
// devolve como fatias das posições virtuais conhecidas.
func (s *Screen) placeholderRefs(cells []Cell, f *Frame) []GfxRef {
	if len(s.kgfx.virtual) == 0 {
		return nil
	}
	var out []GfxRef
	var prev phCell
	havePrev := false
	var run *GfxRef
	var runImg uint32
	for x := range cells {
		p, ok := s.phDecode(&cells[x])
		if !ok {
			havePrev, run = false, nil
			continue
		}
		// herda da célula à esquerda o que faltar
		if havePrev && prev.img&0xffffff == p.img {
			if p.row < 0 {
				p.row = prev.row
			}
			if p.col < 0 && p.row == prev.row {
				p.col = prev.col + 1
			}
			if p.high < 0 {
				p.high = prev.high
			}
		}
		p.row, p.col, p.high = max(p.row, 0), max(p.col, 0), max(p.high, 0)
		img := p.img | uint32(p.high)<<24
		prev, havePrev = p, true
		prev.img = img
		def, known := s.kgfx.virtual[img]
		if !known {
			run = nil
			continue
		}
		if run != nil && runImg == img && int(run.Row) == p.row && int(run.C0)+int(run.N) == p.col && int(run.X)+int(run.N) == x {
			run.N++
			continue
		}
		if len(out) >= maxGfxPerLine {
			break
		}
		out = append(out, GfxRef{ID: def, Row: uint16(p.row), X: uint16(x), C0: uint16(p.col), N: 1})
		run, runImg = &out[len(out)-1], img
		s.noteDef(def, f)
	}
	return out
}
