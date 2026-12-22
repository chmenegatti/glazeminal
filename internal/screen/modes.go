package screen

import (
	"fmt"
	"time"

	"github.com/chmenegatti/glazeminal/internal/vt"
)

// Version aparece no XTVERSION. Sobrescrita no build de release.
var Version = "0.0.0-dev"

const syncTimeout = 150 * time.Millisecond

type MouseTracking uint16

const (
	MouseOff    MouseTracking = 0
	MouseX10    MouseTracking = 9
	MouseNormal MouseTracking = 1000
	MouseButton MouseTracking = 1002
	MouseAny    MouseTracking = 1003
)

type MouseEncoding uint16

const (
	EncDefault   MouseEncoding = 0
	EncSGR       MouseEncoding = 1006
	EncSGRPixels MouseEncoding = 1016
)

type CursorStyle uint8

const (
	CursorBlock CursorStyle = iota
	CursorUnderline
	CursorBar
)

// Modes é um retrato dos modos que afetam entrada e desenho.
type Modes struct {
	AppCursor, AppKeypad, AutoWrap, Origin, Insert, ReverseVideo bool
	LineFeedNewLine                                              bool
	CursorVisible, CursorBlink                                   bool
	CursorStyle                                                  CursorStyle
	AltScreen, BracketedPaste, FocusEvents, SyncOutput           bool
	AltScroll                                                    bool
	SixelDisplay                                                 bool // ?80 DECSDM: sixel no canto, sem rolar
	Allow132, Col132                                             bool // ?40 e ?3 (DECCOLM)
	Mouse                                                        MouseTracking
	MouseEnc                                                     MouseEncoding
	KittyFlags                                                   uint8
}

func defaultModes() Modes {
	return Modes{AutoWrap: true, CursorVisible: true, CursorBlink: true, AltScroll: true}
}

// Modes devolve uma cópia dos modos atuais.
func (s *Screen) Modes() Modes {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.modes
	m.Origin = s.cur.origin
	m.KittyFlags = s.kittyFlags()
	m.SyncOutput = s.syncActive()
	return m
}

func (s *Screen) syncActive() bool {
	if s.modes.SyncOutput && s.o.Now().Sub(s.syncStart) > syncTimeout {
		s.modes.SyncOutput = false
		s.markAll()
	}
	return s.modes.SyncOutput
}

// SyncDeadline diz quando o sync output (2026) ligado expira; false se
// estiver desligado. Quem manda frames agenda um redesenho para esse
// instante, senão um app que liga o 2026 e fica quieto congela a tela.
func (s *Screen) SyncDeadline() (time.Time, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.syncActive() {
		return time.Time{}, false
	}
	return s.syncStart.Add(syncTimeout), true
}

// --- tela alternativa ---

func (s *Screen) altIdx() int {
	if s.modes.AltScreen {
		return 1
	}
	return 0
}

func (s *Screen) enterAlt(clear bool) {
	if s.modes.AltScreen {
		return
	}
	// cursor da principal: âncora do reflow num resize dentro da alternativa
	// (o 1049 também o restaura ao sair)
	s.unfoldAll()
	s.altCursor = s.cur
	s.mainLines = s.lines
	if len(s.altLines) != s.rows || (len(s.altLines) > 0 && len(s.altLines[0].Cells) != s.cols) {
		s.altLines = make([]*Line, s.rows)
		for i := range s.altLines {
			s.altLines[i] = newLine(s.cols, 0)
		}
	}
	s.lines = s.altLines
	s.modes.AltScreen = true
	s.sel.active = false
	s.dropMatches()
	if clear {
		for _, l := range s.lines {
			l.clear(0, s.cols, s.cur.pen.BG)
			l.Wrapped = false
			l.WidePad = false
			l.resetMarks()
		}
	}
	s.lastOK = false
	s.markAll()
}

func (s *Screen) leaveAlt() {
	if !s.modes.AltScreen {
		return
	}
	s.altLines = s.lines
	s.lines = s.mainLines
	s.mainLines = nil
	s.modes.AltScreen = false
	s.sel.active = false
	s.dropMatches()
	s.lastOK = false
	s.markAll()
}

// --- modos DEC privados ---

func (s *Screen) setDECMode(mode int, on bool) {
	switch mode {
	case 3:
		// DECCOLM com ?40 ligado: como o xterm, limpa a tela, zera as margens
		// e leva o cursor ao início. A largura não muda (é a da janela).
		if s.modes.Allow132 {
			s.modes.Col132 = on
			s.top, s.bot = 0, s.rows-1
			s.cur.origin = false
			s.eraseRect(0, 0, s.cols, s.rows)
			s.moveTo(0, 0)
		}
	case 40:
		s.modes.Allow132 = on
	case 1:
		s.modes.AppCursor = on
	case 5:
		s.modes.ReverseVideo = on
		s.markAll()
	case 6:
		s.cur.origin = on
		s.moveTo(0, 0)
	case 7:
		s.modes.AutoWrap = on
	case 12:
		s.modes.CursorBlink = on
	case 25:
		s.modes.CursorVisible = on
		s.mark(s.cur.y)
	case 47:
		if on {
			s.enterAlt(false)
		} else {
			s.leaveAlt()
		}
	case 1047:
		if on {
			s.enterAlt(false)
		} else {
			if s.modes.AltScreen {
				s.eraseRect(0, 0, s.cols, s.rows)
			}
			s.leaveAlt()
		}
	case 1048:
		if on {
			s.saveCursor()
		} else {
			s.restoreCursor()
		}
	case 1049:
		if on {
			s.enterAlt(true)
		} else if s.modes.AltScreen {
			s.leaveAlt()
			s.cur = s.altCursor
			s.clampCursor()
		}
	case 9, 1000, 1002, 1003:
		if on {
			s.modes.Mouse = MouseTracking(mode)
			if !s.modes.AltScreen {
				s.unfoldScreen() // o clique do app tem que bater com a linha dele
			}
		} else if s.modes.Mouse == MouseTracking(mode) {
			s.modes.Mouse = MouseOff
		}
	case 1004:
		s.modes.FocusEvents = on
	case 1006, 1016:
		if on {
			s.modes.MouseEnc = MouseEncoding(mode)
		} else if s.modes.MouseEnc == MouseEncoding(mode) {
			s.modes.MouseEnc = EncDefault
		}
	case 1007:
		s.modes.AltScroll = on
	case 80:
		s.modes.SixelDisplay = on
	case 2004:
		s.modes.BracketedPaste = on
	case 2026:
		s.modes.SyncOutput = on
		if on {
			s.syncStart = s.o.Now()
		} else {
			s.markAll()
		}
	}
}

// decModeState devolve o estado para o DECRQM: 1 ligado, 2 desligado, 0 desconhecido.
func (s *Screen) decModeState(mode int) int {
	b := func(v bool) int {
		if v {
			return 1
		}
		return 2
	}
	m := s.modes
	switch mode {
	case 3:
		return b(m.Col132)
	case 40:
		return b(m.Allow132)
	case 1:
		return b(m.AppCursor)
	case 5:
		return b(m.ReverseVideo)
	case 6:
		return b(s.cur.origin)
	case 7:
		return b(m.AutoWrap)
	case 12:
		return b(m.CursorBlink)
	case 25:
		return b(m.CursorVisible)
	case 47, 1047, 1049:
		return b(m.AltScreen)
	case 9, 1000, 1002, 1003:
		return b(m.Mouse == MouseTracking(mode))
	case 1004:
		return b(m.FocusEvents)
	case 1006, 1016:
		return b(m.MouseEnc == MouseEncoding(mode))
	case 1007:
		return b(m.AltScroll)
	case 80:
		return b(m.SixelDisplay)
	case 2004:
		return b(m.BracketedPaste)
	case 2026:
		return b(s.syncActive())
	}
	return 0
}

func (s *Screen) csiPrivate(p *vt.Params, priv byte, final byte) {
	switch {
	case priv == '?' && (final == 'h' || final == 'l'):
		for i := 0; i < p.Len(); i++ {
			v, _ := p.Raw(i)
			s.setDECMode(v, final == 'h')
		}
	case priv == '?' && final == 'n' && p.Get(0, 0) != 6:
		s.decdsr(p)
	case priv == '?' && final == 'n' && p.Get(0, 0) == 6:
		y := s.cur.y
		if s.cur.origin {
			y -= s.top
		}
		s.reply(fmt.Appendf(nil, "\x1b[?%d;%dR", y+1, s.cur.x+1))
	case priv == '?' && final == 'S': // XTSMGRAPHICS (só leitura)
		switch pi := p.Get(0, 0); {
		case pi == 1 && p.Get(1, 0) == 1:
			s.reply([]byte("\x1b[?1;0;256S"))
		case pi == 2 && p.Get(1, 0) == 1:
			s.reply(fmt.Appendf(nil, "\x1b[?2;0;%d;%dS", maxSixelSide, maxSixelSide))
		default:
			s.reply(fmt.Appendf(nil, "\x1b[?%d;3;0S", pi))
		}
	case priv == '?' && final == 'u':
		s.reply(fmt.Appendf(nil, "\x1b[?%du", s.kittyFlags()))
	case priv == '>' && final == 'c':
		if p.Get(0, 0) == 0 {
			s.reply([]byte("\x1b[>1;10;0c"))
		}
	case priv == '=' && final == 'c':
		if p.Get(0, 0) == 0 {
			s.reply([]byte("\x1bP!|00000000\x1b\\"))
		}
	case priv == '>' && final == 'q':
		s.reply([]byte("\x1bP>|glazeminal " + Version + "\x1b\\"))
	case priv == '>' && final == 'u':
		st := &s.kitty[s.altIdx()]
		if len(*st) >= 16 {
			*st = (*st)[1:]
		}
		*st = append(*st, uint8(p.Get(0, 0)&31))
	case priv == '<' && final == 'u':
		st := &s.kitty[s.altIdx()]
		n := min(p.Get(0, 1), len(*st))
		*st = (*st)[:len(*st)-n]
	case priv == '=' && final == 'u':
		f := uint8(p.Get(0, 0) & 31)
		cur := s.kittyFlags()
		switch p.Get(1, 1) {
		case 1:
			cur = f
		case 2:
			cur |= f
		case 3:
			cur &^= f
		}
		st := &s.kitty[s.altIdx()]
		if len(*st) == 0 {
			*st = append(*st, cur)
		} else {
			(*st)[len(*st)-1] = cur
		}
	}
}

func (s *Screen) kittyFlags() uint8 {
	st := s.kitty[s.altIdx()]
	if len(st) == 0 {
		return 0
	}
	return st[len(st)-1]
}

func (s *Screen) csiInter(p *vt.Params, priv byte, inter []byte, final byte) {
	if len(inter) != 1 {
		return
	}
	switch {
	case inter[0] == '*' && final == 'y' && priv == 0: // DECRQCRA
		s.checksumRect(p)
	case inter[0] == ' ' && final == 'q' && priv == 0: // DECSCUSR
		n := p.Get(0, 0)
		if n > 6 {
			return
		}
		if n == 0 { // padrão = o da config
			s.modes.CursorStyle, s.modes.CursorBlink = s.baseCursor, s.baseBlink
			s.appCursor = false
			s.mark(s.cur.y)
			return
		}
		s.appCursor = true
		s.modes.CursorBlink = n%2 == 1
		switch n {
		case 1, 2:
			s.modes.CursorStyle = CursorBlock
		case 3, 4:
			s.modes.CursorStyle = CursorUnderline
		case 5, 6:
			s.modes.CursorStyle = CursorBar
		}
		s.mark(s.cur.y)
	case inter[0] == '$' && final == 'p': // DECRQM
		mode, _ := p.Raw(0)
		if priv == '?' {
			s.reply(fmt.Appendf(nil, "\x1b[?%d;%d$y", mode, s.decModeState(mode)))
		} else if priv == 0 {
			s.reply(fmt.Appendf(nil, "\x1b[%d;%d$y", mode, s.ansiModeState(mode)))
		}
	case inter[0] == '!' && final == 'p' && priv == 0: // DECSTR
		s.softReset()
	case inter[0] == '"' && final == 'q' && priv == 0: // DECSCA (só guardado)
		s.sca = p.Get(0, 0)
	case inter[0] == '*' && final == 'x' && priv == 0: // DECSACE (só guardado)
		s.sace = p.Get(0, 0)
	case inter[0] == '#' && final == '|' && priv == 0: // XTREPORTSGR
		s.xtreportsgr(p)
	}
}

func (s *Screen) ansiModeState(mode int) int {
	switch mode {
	case 4:
		if s.modes.Insert {
			return 1
		}
		return 2
	case 20:
		if s.modes.LineFeedNewLine {
			return 1
		}
		return 2
	}
	return 0
}

func (s *Screen) softReset() {
	s.modes.Insert = false
	s.cur.origin = false
	s.modes.AutoWrap = true
	s.modes.AppCursor = false
	s.modes.AppKeypad = false
	s.modes.CursorVisible = true
	s.top, s.bot = 0, s.rows-1
	s.cur.pen = Cell{}
	s.saved = cursor{}
}

func (s *Screen) csiModesAndReports(p *vt.Params, final byte) {
	switch final {
	case 'h', 'l':
		for i := 0; i < p.Len(); i++ {
			switch v, _ := p.Raw(i); v {
			case 4:
				s.modes.Insert = final == 'h'
			case 20:
				s.modes.LineFeedNewLine = final == 'h'
			}
		}
	case 'c':
		if p.Get(0, 0) == 0 {
			s.reply([]byte(da1))
		}
	case 'n':
		switch p.Get(0, 0) {
		case 5:
			s.reply([]byte("\x1b[0n"))
		case 6:
			y := s.cur.y
			if s.cur.origin {
				y -= s.top
			}
			s.reply(fmt.Appendf(nil, "\x1b[%d;%dR", y+1, s.cur.x+1))
		}
	}
}

// checksumRect responde ao DECRQCRA: Pid;Pp;Pt;Pl;Pb;Pr, soma de 16 bits
// dos codepoints do retângulo (célula vazia = espaço), como o xterm sem
// atributos. Coordenadas relativas à região com DECOM ligado.
// da1 é a resposta ao Primary DA e ao DECID (ESC Z).
const da1 = "\x1b[?62;4;22;52c"

func (s *Screen) checksumRect(p *vt.Params) {
	id := p.Get(0, 0)
	off := 0
	if s.cur.origin {
		off = s.top
	}
	top := min(max(p.Get(2, 1), 1)-1+off, s.rows-1)
	left := min(max(p.Get(3, 1), 1)-1, s.cols-1)
	bot := min(p.Get(4, s.rows)-1+off, s.rows-1)
	right := min(p.Get(5, s.cols)-1, s.cols-1)
	var sum uint16
	for y := top; y <= bot; y++ {
		l := s.visibleLine(y)
		for x := left; x <= right; x++ {
			c := &l.Cells[x]
			if c.Attr&WideTail != 0 {
				continue
			}
			ch := c.Ch
			if ch == 0 {
				ch = ' '
			}
			sum += uint16(ch)
		}
	}
	s.reply(fmt.Appendf(nil, "\x1bP%d!~%04X\x1b\\", id, sum))
}
