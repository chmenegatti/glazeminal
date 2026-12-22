package screen

import (
	"fmt"

	"github.com/chmenegatti/glazeminal/internal/vt"
)

func (s *Screen) execute(b byte) {
	switch b {
	case 0x07:
		s.emit(EvBell{})
	case 0x08: // BS
		if s.cur.x > 0 {
			s.cur.x--
		}
		s.cur.wrapNext = false
		s.lastOK = false
	case 0x09: // HT
		s.tabForward(1)
	case 0x0a, 0x0b, 0x0c: // LF, VT, FF
		s.index()
		if s.modes.LineFeedNewLine {
			s.cur.x = 0
		}
		s.cur.wrapNext = false
	case 0x0e: // SO: G1 em GL
		s.cur.gl = 1
	case 0x0f: // SI: G0 em GL
		s.cur.gl = 0
	case 0x0d: // CR
		s.cur.x = 0
		s.cur.wrapNext = false
		s.lastOK = false
	}
}

func (s *Screen) tabForward(n int) {
	for ; n > 0 && s.cur.x < s.cols-1; n-- {
		s.cur.x++
		for s.cur.x < s.cols-1 && !s.tabs[s.cur.x] {
			s.cur.x++
		}
	}
	s.cur.wrapNext = false
	s.lastOK = false
}

func (s *Screen) tabBackward(n int) {
	for ; n > 0 && s.cur.x > 0; n-- {
		s.cur.x--
		for s.cur.x > 0 && !s.tabs[s.cur.x] {
			s.cur.x--
		}
	}
	s.cur.wrapNext = false
	s.lastOK = false
}

func (s *Screen) saveCursor() { s.saved = s.cur }

func (s *Screen) restoreCursor() {
	s.cur = s.saved
	s.clampCursor()
}

func (s *Screen) esc(inter []byte, final byte) {
	if len(inter) == 1 && inter[0] == '#' && final == '8' { // DECALN
		s.top, s.bot = 0, s.rows-1
		s.cur.origin = false
		for y := 0; y < s.rows; y++ {
			l := s.lines[y]
			for x := range l.Cells {
				l.Cells[x] = Cell{Ch: 'E'}
			}
			l.Wrapped = false
			l.WidePad = false
			l.resetMarks()
		}
		s.markAll()
		s.cur.x, s.cur.y = 0, 0
		s.clampCursor()
		return
	}
	if len(inter) == 1 && s.designate(inter[0], final) {
		return
	}
	if len(inter) > 0 {
		return
	}
	switch final {
	case '7':
		s.saveCursor()
	case '8':
		s.restoreCursor()
	case 'D':
		s.index()
	case 'E':
		s.cur.x = 0
		s.index()
	case 'M':
		s.reverseIndex()
	case 'H':
		s.tabs[s.cur.x] = true
	case 'c':
		s.fullReset()
	case 'Z': // DECID
		s.reply([]byte(da1))
	case '=':
		s.modes.AppKeypad = true
	case '>':
		s.modes.AppKeypad = false
	}
}

func (s *Screen) fullReset() {
	s.unfoldAll()
	s.dropMatches()
	s.cur = cursor{}
	s.saved = cursor{}
	s.top, s.bot = 0, s.rows-1
	s.leaveAlt()
	s.eachLine(func(l *Line) { l.Gfx = nil }) // histórico e alternativa também
	s.modes = defaultModes()
	clear(s.specialSet[:])
	s.sca, s.sace = 0, 0
	s.modes.CursorStyle, s.modes.CursorBlink = s.baseCursor, s.baseBlink
	s.appCursor = false
	s.kitty = [2][]uint8{}
	s.kgfx = kittyState{} // RIS esquece as imagens do kitty
	s.iterm = itermState{}
	s.palette = s.base
	s.appSet = [259]bool{}
	s.paletteChanged = true
	for _, l := range s.lines {
		l.clear(0, s.cols, 0)
		l.Wrapped = false
		l.WidePad = false
		l.resetMarks()
	}
	s.resetTabs()
	s.markAll()
}

func (s *Screen) csi(p *vt.Params, priv byte, inter []byte, final byte) {
	if len(inter) > 0 {
		s.csiInter(p, priv, inter, final)
		return
	}
	if priv != 0 {
		s.csiPrivate(p, priv, final)
		return
	}
	n := p.Get(0, 1)
	switch final {
	case 'A': // CUU
		s.cur.y = s.limitUp(s.cur.y - n)
		s.clampCursor()
	case 'B', 'e': // CUD, VPR
		s.cur.y = s.limitDown(s.cur.y + n)
		s.clampCursor()
	case 'C', 'a': // CUF, HPR
		s.cur.x += n
		s.clampCursor()
	case 'D': // CUB
		s.cur.x -= n
		s.clampCursor()
	case 'E': // CNL
		s.cur.y = s.limitDown(s.cur.y + n)
		s.cur.x = 0
		s.clampCursor()
	case 'F': // CPL
		s.cur.y = s.limitUp(s.cur.y - n)
		s.cur.x = 0
		s.clampCursor()
	case 'G', '`': // CHA, HPA
		s.cur.x = n - 1
		s.clampCursor()
	case 'd': // VPA
		s.moveTo(s.cur.x, n-1)
	case 'H', 'f': // CUP, HVP
		s.moveTo(p.Get(1, 1)-1, p.Get(0, 1)-1)
	case 'I': // CHT
		s.tabForward(n)
	case 'Z': // CBT
		s.tabBackward(n)
	case 'J':
		s.eraseDisplay(p.Get(0, 0))
	case 'K':
		switch p.Get(0, 0) {
		case 0:
			s.eraseRect(s.cur.x, s.cur.y, s.cols, s.cur.y+1)
		case 1:
			s.eraseRect(0, s.cur.y, s.cur.x+1, s.cur.y+1)
		case 2:
			s.eraseRect(0, s.cur.y, s.cols, s.cur.y+1)
		}
		s.cur.wrapNext = false
	case 'X': // ECH
		s.eraseRect(s.cur.x, s.cur.y, s.cur.x+n, s.cur.y+1)
		s.cur.wrapNext = false
	case '@': // ICH
		s.insertBlank(n)
		s.cur.wrapNext = false
	case 'P': // DCH
		s.deleteChars(n)
	case 'L': // IL
		if s.cur.y >= s.top && s.cur.y <= s.bot {
			s.scrollDown(s.cur.y, s.bot, n)
			s.cur.x = 0
			s.cur.wrapNext = false
		}
	case 'M': // DL
		if s.cur.y >= s.top && s.cur.y <= s.bot {
			s.scrollUpNoHistory(s.cur.y, s.bot, n)
			s.cur.x = 0
			s.cur.wrapNext = false
		}
	case 'S': // SU
		s.scrollUpNoHistory(s.top, s.bot, n)
	case 'T': // SD
		s.scrollDown(s.top, s.bot, n)
	case 'b': // REP
		if s.hasLast {
			c := s.lastCell
			w := 1
			if c.Attr&WideHead != 0 {
				w = 2
			}
			for i := 0; i < min(n, 65535); i++ {
				s.printCell(c.Ch, c.Cluster, w)
			}
		}
	case 'g': // TBC
		switch p.Get(0, 0) {
		case 0:
			s.tabs[s.cur.x] = false
		case 3:
			for i := range s.tabs {
				s.tabs[i] = false
			}
		}
	case 'r': // DECSTBM
		t, b := p.Get(0, 1)-1, p.Get(1, s.rows)-1
		if b >= s.rows {
			b = s.rows - 1
		}
		if t < b {
			s.top, s.bot = t, b
			s.moveTo(0, 0)
		}
	case 'm':
		s.sgr(p)
	case 't':
		s.xtwinops(p)
	case 'x': // DECREQTPARM: valores fixos, como o xterm (sem paridade, 8 bits, 38400)
		if n := p.Get(0, 0); n <= 1 {
			s.reply(fmt.Appendf(nil, "\x1b[%d;1;1;112;112;1;0x", n+2))
		}
	case 's':
		s.saveCursor()
	case 'u':
		s.restoreCursor()
	default:
		s.csiModesAndReports(p, final)
	}
}

// limitUp/limitDown param o cursor nas margens se ele começou dentro delas.
func (s *Screen) limitUp(y int) int {
	if s.cur.y >= s.top && y < s.top {
		return s.top
	}
	return y
}

func (s *Screen) limitDown(y int) int {
	if s.cur.y <= s.bot && y > s.bot {
		return s.bot
	}
	return y
}

func (s *Screen) eraseDisplay(mode int) {
	switch mode {
	case 0:
		s.eraseRect(s.cur.x, s.cur.y, s.cols, s.cur.y+1)
		s.eraseRect(0, s.cur.y+1, s.cols, s.rows)
	case 1:
		s.eraseRect(0, 0, s.cols, s.cur.y)
		s.eraseRect(0, s.cur.y, s.cur.x+1, s.cur.y+1)
	case 2:
		s.unfoldAll()
		s.eraseRect(0, 0, s.cols, s.rows)
		for _, l := range s.lines {
			l.resetMarks() // clear: os blocos que estavam na tela somem com ela
		}
		// o shell redesenha o prompt sem 133;A (Ctrl+L): o próximo comando
		// não pode pegar um prompt antigo do histórico
		s.blockFloor = s.pushed
		s.dropMatches()
	case 3:
		s.unfoldAll()
		s.clearScrollback()
		s.dropMatches()
	}
	s.cur.wrapNext = false
}

func (s *Screen) deleteChars(n int) {
	l := s.lines[s.cur.y]
	x := s.cur.x
	n = min(n, s.cols-x)
	s.fixWide(l, x)
	s.fixWide(l, x+n-1)
	copy(l.Cells[x:], l.Cells[x+n:])
	for i := s.cols - n; i < s.cols; i++ {
		l.Cells[i] = s.blank()
	}
	s.cutGfx(l, x, s.cols)
	s.cur.wrapNext = false
	s.mark(s.cur.y)
}

// scrollUpNoHistory rola sem mandar linhas para o scrollback (DL, SU).
func (s *Screen) scrollUpNoHistory(top, bot, n int) {
	if len(s.folds) > 0 {
		s.unfoldRange(s.pushed+int64(top), s.pushed+int64(bot))
	}
	n = min(n, bot-top+1)
	for ; n > 0; n-- {
		first := s.lines[top]
		first.clear(0, s.cols, s.cur.pen.BG)
		first.Wrapped = false
		first.WidePad = false
		first.resetMarks()
		copy(s.lines[top:bot], s.lines[top+1:bot+1])
		s.lines[bot] = first
	}
	s.markRange(top, bot)
}

func (s *Screen) dcs(p *vt.Params, priv byte, inter []byte, final byte, data []byte) {
	if priv == 0 && len(inter) == 0 && final == 'q' {
		s.sixel(p.Get(1, 0), data)
		return
	}
	if priv == 0 && len(inter) == 1 && inter[0] == '$' && final == 'q' && p.Len() == 0 {
		s.decrqss(string(data))
	}
	if priv == 0 && len(inter) == 1 && inter[0] == '+' && final == 'q' && p.Len() == 0 {
		s.xtgettcap(string(data))
	}
}

// xtwinops responde ao que faz sentido sem mexer na janela: tamanho em
// células (18, 19) e pilha de títulos (22, 23). O resto é ignorado.
func (s *Screen) xtwinops(p *vt.Params) {
	switch p.Get(0, 0) {
	case 14: // área de texto em px
		cw, ch := s.cellPx()
		s.reply(fmt.Appendf(nil, "\x1b[4;%d;%dt", s.rows*ch, s.cols*cw))
	case 16: // célula em px
		cw, ch := s.cellPx()
		s.reply(fmt.Appendf(nil, "\x1b[6;%d;%dt", ch, cw))
	case 18, 19:
		s.reply(fmt.Appendf(nil, "\x1b[%d;%d;%dt", p.Get(0, 0)-10, s.rows, s.cols))
	case 22:
		if len(s.titleStack) < 10 {
			s.titleStack = append(s.titleStack, s.title)
		}
	case 23:
		if n := len(s.titleStack); n > 0 {
			s.title = s.titleStack[n-1]
			s.titleStack = s.titleStack[:n-1]
			s.titleChanged = true
			s.emit(EvTitle{Title: s.title})
		}
	}
}
