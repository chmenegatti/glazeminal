package main

// Parser VT mínimo para o spike: só o suficiente para shell, cat, vim/htop
// razoáveis e para medir custo. Não é o parser da Fase 1.

import (
	"strconv"
	"sync"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
)

// Cor: 0 = padrão; 0x01000000|idx = paleta; 0x02000000|RGB = truecolor.
const (
	colPal = 0x01000000
	colRGB = 0x02000000
)

const (
	fBold    = 1
	fItalic  = 2
	fUnder   = 4
	fInverse = 8
	fWide    = 16 // célula de continuação de caractere largo
)

type Cell struct {
	R      rune
	FG, BG uint32
	Fl     uint8
}

const (
	stGround = iota
	stEsc
	stEscInter
	stCSI
	stOSC
	stOSCEsc
	stDCS
	stDCSEsc
)

type Screen struct {
	mu sync.Mutex

	cols, rows int
	lines      [][]Cell
	dirty      []bool
	anyDirty   bool

	cx, cy     int
	wrapNext   bool
	pen        Cell
	top, bot   int
	cursorShow bool

	saveX, saveY int
	savePen      Cell

	alt     bool
	mainBuf [][]Cell
	mainX   int
	mainY   int

	// parser
	st        int
	params    []int
	cur       int
	hasCur    bool
	priv      byte
	ubuf      [4]byte
	un, uneed int

	reply func([]byte) // respostas a DSR/DA

	sentX, sentY int
	sentShow     bool
}

func NewScreen(cols, rows int) *Screen {
	s := &Screen{cursorShow: true}
	s.resizeLocked(cols, rows)
	return s
}

func blankRow(n int) []Cell {
	r := make([]Cell, n)
	for i := range r {
		r[i].R = ' '
	}
	return r
}

func (s *Screen) Resize(cols, rows int) {
	s.mu.Lock()
	s.resizeLocked(cols, rows)
	s.mu.Unlock()
}

func (s *Screen) resizeLocked(cols, rows int) {
	if cols < 2 {
		cols = 2
	}
	if rows < 2 {
		rows = 2
	}
	nl := make([][]Cell, rows)
	// mantém as linhas de baixo (sem reflow no spike)
	off := 0
	if len(s.lines) > rows {
		off = len(s.lines) - rows
		if s.cy-off < 0 {
			off = s.cy
		}
	}
	for y := 0; y < rows; y++ {
		row := blankRow(cols)
		if y+off < len(s.lines) {
			copy(row, s.lines[y+off])
		}
		nl[y] = row
	}
	s.cy -= off
	s.lines = nl
	s.cols, s.rows = cols, rows
	s.dirty = make([]bool, rows)
	s.top, s.bot = 0, rows-1
	s.mainBuf = nil
	s.clampCursor()
	s.markAll()
}

func (s *Screen) markAll() {
	for i := range s.dirty {
		s.dirty[i] = true
	}
	s.anyDirty = true
}

func (s *Screen) mark(y int) {
	s.dirty[y] = true
	s.anyDirty = true
}

func (s *Screen) clampCursor() {
	if s.cx >= s.cols {
		s.cx = s.cols - 1
	}
	if s.cy >= s.rows {
		s.cy = s.rows - 1
	}
	if s.cx < 0 {
		s.cx = 0
	}
	if s.cy < 0 {
		s.cy = 0
	}
	s.wrapNext = false
}

// Write alimenta o parser. Seguro para chamar de uma goroutine leitora.
func (s *Screen) Write(p []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := 0; i < len(p); i++ {
		b := p[i]
		switch s.st {
		case stGround:
			if b >= 0x20 && b < 0x7f && s.uneed == 0 {
				// caminho rápido ASCII
				j := i
				for j < len(p) && p[j] >= 0x20 && p[j] < 0x7f {
					s.print(rune(p[j]), 1)
					j++
				}
				i = j - 1
				continue
			}
			s.ground(b)
		case stEsc:
			s.esc(b)
		case stEscInter:
			s.st = stGround // designação de charset: ignora o byte final
		case stCSI:
			s.csi(b)
		case stOSC:
			if b == 0x07 {
				s.st = stGround
			} else if b == 0x1b {
				s.st = stOSCEsc
			}
		case stOSCEsc:
			s.st = stGround // ESC \ (ST)
		case stDCS:
			if b == 0x1b {
				s.st = stDCSEsc
			}
		case stDCSEsc:
			if b == '\\' {
				s.st = stGround
			} else {
				s.st = stDCS
			}
		}
	}
}

func (s *Screen) ground(b byte) {
	if s.uneed > 0 {
		if b&0xC0 == 0x80 {
			s.ubuf[s.un] = b
			s.un++
			if s.un == s.uneed {
				r, _ := utf8.DecodeRune(s.ubuf[:s.un])
				s.uneed, s.un = 0, 0
				w := runewidth.RuneWidth(r)
				if w > 0 {
					s.print(r, w)
				}
			}
			return
		}
		s.uneed, s.un = 0, 0
		s.print(utf8.RuneError, 1)
	}
	switch {
	case b == 0x1b:
		s.st = stEsc
	case b == '\r':
		s.cx = 0
		s.wrapNext = false
	case b == '\n' || b == 0x0b || b == 0x0c:
		s.lineFeed()
	case b == 0x08:
		if s.cx > 0 {
			s.cx--
		}
		s.wrapNext = false
	case b == '\t':
		s.cx = (s.cx/8 + 1) * 8
		if s.cx >= s.cols {
			s.cx = s.cols - 1
		}
	case b < 0x20 || b == 0x7f:
		// BEL e afins: ignora
	case b >= 0xC0 && b < 0xE0:
		s.ubuf[0], s.un, s.uneed = b, 1, 2
	case b >= 0xE0 && b < 0xF0:
		s.ubuf[0], s.un, s.uneed = b, 1, 3
	case b >= 0xF0 && b < 0xF8:
		s.ubuf[0], s.un, s.uneed = b, 1, 4
	default:
		s.print(utf8.RuneError, 1)
	}
}

func (s *Screen) print(r rune, w int) {
	if s.wrapNext {
		s.cx = 0
		s.lineFeed()
		s.wrapNext = false
	}
	if w == 2 && s.cx == s.cols-1 {
		s.lines[s.cy][s.cx] = Cell{R: ' ', BG: s.pen.BG}
		s.cx = 0
		s.lineFeed()
	}
	row := s.lines[s.cy]
	c := s.pen
	c.R = r
	row[s.cx] = c
	if w == 2 {
		c.R = 0
		c.Fl |= fWide
		row[s.cx+1] = c
	}
	s.mark(s.cy)
	s.cx += w
	if s.cx >= s.cols {
		s.cx = s.cols - 1
		s.wrapNext = true
	}
}

func (s *Screen) lineFeed() {
	if s.cy == s.bot {
		s.scrollUp(s.top, s.bot, 1)
	} else if s.cy < s.rows-1 {
		s.cy++
	}
}

// scrollUp gira ponteiros de linha: O(rows), não O(cells).
func (s *Screen) scrollUp(top, bot, n int) {
	for ; n > 0; n-- {
		first := s.lines[top]
		copy(s.lines[top:bot], s.lines[top+1:bot+1])
		for i := range first {
			first[i] = Cell{R: ' ', BG: s.pen.BG}
		}
		s.lines[bot] = first
	}
	for y := top; y <= bot; y++ {
		s.dirty[y] = true
	}
	s.anyDirty = true
}

func (s *Screen) scrollDown(top, bot, n int) {
	for ; n > 0; n-- {
		last := s.lines[bot]
		copy(s.lines[top+1:bot+1], s.lines[top:bot])
		for i := range last {
			last[i] = Cell{R: ' ', BG: s.pen.BG}
		}
		s.lines[top] = last
	}
	for y := top; y <= bot; y++ {
		s.dirty[y] = true
	}
	s.anyDirty = true
}

func (s *Screen) esc(b byte) {
	s.st = stGround
	switch b {
	case '[':
		s.st = stCSI
		s.params = s.params[:0]
		s.cur, s.hasCur, s.priv = 0, false, 0
	case ']':
		s.st = stOSC
	case 'P', '_', '^', 'X':
		s.st = stDCS
	case '(', ')', '*', '+', '#', '%':
		s.st = stEscInter
	case '7':
		s.saveX, s.saveY, s.savePen = s.cx, s.cy, s.pen
	case '8':
		s.cx, s.cy, s.pen = s.saveX, s.saveY, s.savePen
		s.clampCursor()
	case 'D':
		s.lineFeed()
	case 'E':
		s.cx = 0
		s.lineFeed()
	case 'M':
		if s.cy == s.top {
			s.scrollDown(s.top, s.bot, 1)
		} else if s.cy > 0 {
			s.cy--
		}
	case 'c':
		s.pen = Cell{}
		s.top, s.bot = 0, s.rows-1
		s.cx, s.cy = 0, 0
		s.eraseRect(0, 0, s.cols, s.rows)
	}
}

func (s *Screen) param(i, def int) int {
	if i < len(s.params) && s.params[i] > 0 {
		return s.params[i]
	}
	return def
}

func (s *Screen) csi(b byte) {
	switch {
	case b >= '0' && b <= '9':
		s.cur = s.cur*10 + int(b-'0')
		s.hasCur = true
		return
	case b == ';' || b == ':':
		s.params = append(s.params, s.cur)
		s.cur, s.hasCur = 0, false
		return
	case b == '?' || b == '>' || b == '=' || b == '<':
		s.priv = b
		return
	case b >= 0x20 && b < 0x30:
		return // intermediários: ignora
	case b < 0x20:
		s.ground(b) // C0 dentro de CSI
		return
	}
	if s.hasCur || len(s.params) > 0 {
		s.params = append(s.params, s.cur)
	}
	s.st = stGround
	s.dispatchCSI(b)
}

func (s *Screen) eraseRect(x0, y0, x1, y1 int) {
	for y := y0; y < y1; y++ {
		row := s.lines[y]
		for x := x0; x < x1 && x < s.cols; x++ {
			row[x] = Cell{R: ' ', BG: s.pen.BG}
		}
		s.mark(y)
	}
}

func (s *Screen) dispatchCSI(b byte) {
	p0 := s.param(0, 1)
	switch b {
	case 'A':
		s.cy -= p0
		if s.cy < s.top && s.cy+p0 >= s.top {
			s.cy = s.top
		}
		s.clampCursor()
	case 'B', 'e':
		s.cy += p0
		if s.cy > s.bot && s.cy-p0 <= s.bot {
			s.cy = s.bot
		}
		s.clampCursor()
	case 'C', 'a':
		s.cx += p0
		s.clampCursor()
	case 'D':
		s.cx -= p0
		s.clampCursor()
	case 'E':
		s.cy += p0
		s.cx = 0
		s.clampCursor()
	case 'F':
		s.cy -= p0
		s.cx = 0
		s.clampCursor()
	case 'G', '`':
		s.cx = p0 - 1
		s.clampCursor()
	case 'd':
		s.cy = p0 - 1
		s.clampCursor()
	case 'H', 'f':
		s.cy = s.param(0, 1) - 1
		s.cx = s.param(1, 1) - 1
		s.clampCursor()
	case 'J':
		switch s.param(0, 0) {
		case 0:
			s.eraseRect(s.cx, s.cy, s.cols, s.cy+1)
			s.eraseRect(0, s.cy+1, s.cols, s.rows)
		case 1:
			s.eraseRect(0, 0, s.cols, s.cy)
			s.eraseRect(0, s.cy, s.cx+1, s.cy+1)
		case 2, 3:
			s.eraseRect(0, 0, s.cols, s.rows)
		}
	case 'K':
		switch s.param(0, 0) {
		case 0:
			s.eraseRect(s.cx, s.cy, s.cols, s.cy+1)
		case 1:
			s.eraseRect(0, s.cy, s.cx+1, s.cy+1)
		case 2:
			s.eraseRect(0, s.cy, s.cols, s.cy+1)
		}
	case 'X':
		s.eraseRect(s.cx, s.cy, s.cx+p0, s.cy+1)
	case 'L':
		if s.cy >= s.top && s.cy <= s.bot {
			s.scrollDown(s.cy, s.bot, min(p0, s.bot-s.cy+1))
		}
	case 'M':
		if s.cy >= s.top && s.cy <= s.bot {
			s.scrollUp(s.cy, s.bot, min(p0, s.bot-s.cy+1))
		}
	case 'S':
		s.scrollUp(s.top, s.bot, min(p0, s.bot-s.top+1))
	case 'T':
		if s.priv == 0 {
			s.scrollDown(s.top, s.bot, min(p0, s.bot-s.top+1))
		}
	case 'P':
		row := s.lines[s.cy]
		n := min(p0, s.cols-s.cx)
		copy(row[s.cx:], row[s.cx+n:])
		for x := s.cols - n; x < s.cols; x++ {
			row[x] = Cell{R: ' ', BG: s.pen.BG}
		}
		s.mark(s.cy)
	case '@':
		row := s.lines[s.cy]
		n := min(p0, s.cols-s.cx)
		copy(row[s.cx+n:], row[s.cx:])
		for x := s.cx; x < s.cx+n; x++ {
			row[x] = Cell{R: ' ', BG: s.pen.BG}
		}
		s.mark(s.cy)
	case 'm':
		if s.priv == 0 {
			s.sgr()
		}
	case 'r':
		if s.priv == 0 {
			t, bt := s.param(0, 1)-1, s.param(1, s.rows)-1
			if t < bt && bt < s.rows {
				s.top, s.bot = t, bt
				s.cx, s.cy = 0, 0
			}
		}
	case 's':
		s.saveX, s.saveY, s.savePen = s.cx, s.cy, s.pen
	case 'u':
		s.cx, s.cy, s.pen = s.saveX, s.saveY, s.savePen
		s.clampCursor()
	case 'h', 'l':
		if s.priv == '?' {
			on := b == 'h'
			for _, m := range s.params {
				switch m {
				case 25:
					s.cursorShow = on
					s.mark(s.cy)
				case 1049, 1047, 47:
					s.setAlt(on)
				}
			}
		}
	case 'n':
		if s.priv == 0 && s.param(0, 0) == 6 && s.reply != nil {
			s.reply([]byte("\x1b[" + strconv.Itoa(s.cy+1) + ";" + strconv.Itoa(s.cx+1) + "R"))
		}
	case 'c':
		if s.reply != nil && s.param(0, 0) == 0 {
			if s.priv == 0 {
				s.reply([]byte("\x1b[?62;22c"))
			} else if s.priv == '>' {
				s.reply([]byte("\x1b[>1;10;0c"))
			}
		}
	}
}

func (s *Screen) setAlt(on bool) {
	if on == s.alt {
		return
	}
	if on {
		s.mainBuf = s.lines
		s.mainX, s.mainY = s.cx, s.cy
		s.lines = make([][]Cell, s.rows)
		for i := range s.lines {
			s.lines[i] = blankRow(s.cols)
		}
	} else if s.mainBuf != nil && len(s.mainBuf) == s.rows {
		s.lines = s.mainBuf
		s.cx, s.cy = s.mainX, s.mainY
		s.mainBuf = nil
	}
	s.alt = on
	s.clampCursor()
	s.markAll()
}

func (s *Screen) sgr() {
	ps := s.params
	if len(ps) == 0 {
		s.pen.FG, s.pen.BG, s.pen.Fl = 0, 0, 0
		return
	}
	for i := 0; i < len(ps); i++ {
		p := ps[i]
		switch {
		case p == 0:
			s.pen.FG, s.pen.BG, s.pen.Fl = 0, 0, 0
		case p == 1:
			s.pen.Fl |= fBold
		case p == 3:
			s.pen.Fl |= fItalic
		case p == 4:
			s.pen.Fl |= fUnder
		case p == 7:
			s.pen.Fl |= fInverse
		case p == 22:
			s.pen.Fl &^= fBold
		case p == 23:
			s.pen.Fl &^= fItalic
		case p == 24:
			s.pen.Fl &^= fUnder
		case p == 27:
			s.pen.Fl &^= fInverse
		case p >= 30 && p <= 37:
			s.pen.FG = colPal | uint32(p-30)
		case p >= 90 && p <= 97:
			s.pen.FG = colPal | uint32(p-90+8)
		case p == 39:
			s.pen.FG = 0
		case p >= 40 && p <= 47:
			s.pen.BG = colPal | uint32(p-40)
		case p >= 100 && p <= 107:
			s.pen.BG = colPal | uint32(p-100+8)
		case p == 49:
			s.pen.BG = 0
		case p == 38 || p == 48:
			var c uint32
			if i+2 < len(ps) && ps[i+1] == 5 {
				c = colPal | uint32(ps[i+2]&0xff)
				i += 2
			} else if i+4 < len(ps) && ps[i+1] == 2 {
				c = colRGB | uint32(ps[i+2]&0xff)<<16 | uint32(ps[i+3]&0xff)<<8 | uint32(ps[i+4]&0xff)
				i += 4
			} else {
				continue
			}
			if p == 38 {
				s.pen.FG = c
			} else {
				s.pen.BG = c
			}
		}
	}
}
