// Package screen interpreta a saída do PTY: grade, cursor, modos,
// scrollback e seleção. É o vt.Handler do Glazeminal.
package screen

import (
	"sync"
	"time"

	"github.com/chmenegatti/glazeminal/internal/vt"
	"github.com/rivo/uniseg"
)

// Event é algo que a aplicação precisa saber (sino, título, clipboard…).
type Event interface{ isEvent() }

type EvBell struct{}

func (EvBell) isEvent() {}

type Options struct {
	Scrollback int              // linhas de histórico (padrão 10 000)
	Reply      func([]byte)     // respostas para o PTY (DA, DSR…)
	Event      func(Event)      // eventos para a aplicação
	Now        func() time.Time // relógio (testes)
}

const maxClusters = 100_000

type cursor struct {
	x, y     int
	pen      Cell // só atributos e cores
	wrapNext bool
	origin   bool
}

type Screen struct {
	mu sync.Mutex
	p  *vt.Parser
	o  Options

	cols, rows int
	lines      []*Line
	dirty      []bool
	anyDirty   bool

	cur   cursor
	saved cursor
	top   int
	bot   int
	tabs  []bool
	modes Modes

	clusters  []string // id-1 → string
	clusterID map[string]uint32

	lastX, lastY int // última célula impressa (para combinantes)
	lastOK       bool
	lastCell     Cell // para REP
	hasLast      bool

	mainLines []*Line // tela principal guardada enquanto a alternativa está ativa
	altLines  []*Line
	altCursor cursor // cursor salvo pelo 1049

	kitty     [2][]uint8 // pilhas do protocolo de teclado (principal, alternativa)
	syncStart time.Time
}

func New(cols, rows int, o Options) *Screen {
	if o.Scrollback == 0 {
		o.Scrollback = 10_000
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	s := &Screen{o: o, clusterID: map[string]uint32{}}
	s.modes = defaultModes()
	s.p = vt.NewParser((*handler)(s))
	s.cols, s.rows = clampSize(cols, rows)
	s.lines = make([]*Line, s.rows)
	for i := range s.lines {
		s.lines[i] = newLine(s.cols, 0)
	}
	s.resetTabs()
	s.top, s.bot = 0, s.rows-1
	s.dirty = make([]bool, s.rows)
	s.markAll()
	return s
}

func clampSize(cols, rows int) (int, int) {
	return max(cols, 1), max(rows, 1)
}

// Write alimenta o parser com a saída do PTY.
func (s *Screen) Write(b []byte) {
	s.mu.Lock()
	s.p.Write(b)
	s.mu.Unlock()
}

func (s *Screen) Size() (cols, rows int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cols, s.rows
}

func (s *Screen) emit(e Event) {
	if s.o.Event != nil {
		s.o.Event(e)
	}
}

func (s *Screen) reply(b []byte) {
	if s.o.Reply != nil {
		s.o.Reply(b)
	}
}

func (s *Screen) mark(y int) {
	s.dirty[y] = true
	s.anyDirty = true
}

func (s *Screen) markAll() {
	for i := range s.dirty {
		s.dirty[i] = true
	}
	s.anyDirty = true
}

func (s *Screen) resetTabs() {
	s.tabs = make([]bool, s.cols)
	for x := 8; x < s.cols; x += 8 {
		s.tabs[x] = true
	}
}

func (s *Screen) blank() Cell { return Cell{Ch: ' ', BG: s.cur.pen.BG} }

// Cluster devolve a string completa de um grapheme guardado na tabela.
func (s *Screen) Cluster(id uint32) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cluster(id)
}

func (s *Screen) cluster(id uint32) string {
	if id == 0 || int(id) > len(s.clusters) {
		return ""
	}
	return s.clusters[id-1]
}

func (s *Screen) intern(str string) uint32 {
	if id, ok := s.clusterID[str]; ok {
		return id
	}
	if len(s.clusters) >= maxClusters {
		return 0
	}
	s.clusters = append(s.clusters, str)
	id := uint32(len(s.clusters))
	s.clusterID[str] = id
	return id
}

func (s *Screen) cellText(c *Cell) string {
	if c.Cluster != 0 {
		return s.cluster(c.Cluster)
	}
	if c.Ch == 0 {
		return " "
	}
	return string(c.Ch)
}

// --- impressão ---

// fixWide apaga a outra metade de um caractere largo que vai ser
// sobrescrito na coluna x.
func (s *Screen) fixWide(l *Line, x int) {
	if x < 0 || x >= s.cols {
		return
	}
	c := &l.Cells[x]
	if c.Attr&WideTail != 0 && x > 0 {
		l.Cells[x-1] = s.blankKeep(l.Cells[x-1])
	}
	if c.Attr&WideHead != 0 && x+1 < s.cols {
		l.Cells[x+1] = s.blankKeep(l.Cells[x+1])
	}
}

func (s *Screen) blankKeep(c Cell) Cell { return Cell{Ch: ' ', BG: c.BG} }

func (s *Screen) printCell(ch rune, cluster uint32, w int) {
	if s.cur.wrapNext {
		s.wrapLine()
	}
	if w == 2 && s.cur.x == s.cols-1 {
		if s.modes.AutoWrap && s.cols > 1 {
			l := s.lines[s.cur.y]
			s.fixWide(l, s.cur.x)
			l.Cells[s.cur.x] = s.blank()
			s.mark(s.cur.y)
			s.wrapLine()
		} else {
			w = 1 // sem espaço: degrada para largura 1
		}
	}
	if w == 2 && s.cols < 2 {
		w = 1
	}
	l := s.lines[s.cur.y]
	if s.modes.Insert {
		s.insertBlank(w)
	}
	s.fixWide(l, s.cur.x)
	if w == 2 {
		s.fixWide(l, s.cur.x+1)
	}
	c := s.cur.pen
	c.Ch, c.Cluster, c.Attr = ch, cluster, s.cur.pen.Attr&^(WideHead|WideTail)
	if w == 2 {
		c.Attr |= WideHead
	}
	l.Cells[s.cur.x] = c
	if w == 2 {
		t := c
		t.Ch, t.Cluster = 0, 0
		t.Attr = t.Attr&^WideHead | WideTail
		l.Cells[s.cur.x+1] = t
	}
	s.mark(s.cur.y)
	s.lastX, s.lastY, s.lastOK = s.cur.x, s.cur.y, true
	s.lastCell, s.hasLast = c, true
	s.cur.x += w
	if s.cur.x >= s.cols {
		s.cur.x = s.cols - 1
		if s.modes.AutoWrap {
			s.cur.wrapNext = true
		}
	}
}

func (s *Screen) wrapLine() {
	s.lines[s.cur.y].Wrapped = true
	s.cur.x = 0
	s.cur.wrapNext = false
	s.index()
}

func (s *Screen) printASCII(b []byte) {
	for _, c := range b {
		s.printCell(rune(c), 0, 1)
	}
}

func (s *Screen) printRune(r rune) {
	// tenta juntar ao grapheme da última célula impressa
	if s.lastOK && s.lastY < s.rows && s.lastX < s.cols {
		l := s.lines[s.lastY]
		prev := &l.Cells[s.lastX]
		ps := s.cellText(prev)
		joined := ps + string(r)
		if uniseg.GraphemeClusterCount(joined) == 1 {
			id := s.intern(joined)
			if id != 0 {
				prev.Cluster = id
				nw := uniseg.StringWidth(joined)
				if nw == 2 && prev.Attr&WideHead == 0 && s.lastX+1 < s.cols &&
					s.cur.x == s.lastX+1 && !s.cur.wrapNext {
					// virou largo (ex.: VS16): ocupa a próxima célula
					s.fixWide(l, s.lastX+1)
					prev.Attr |= WideHead
					t := *prev
					t.Ch, t.Cluster = 0, 0
					t.Attr = t.Attr&^WideHead | WideTail
					l.Cells[s.lastX+1] = t
					s.cur.x = s.lastX + 2
					if s.cur.x >= s.cols {
						s.cur.x = s.cols - 1
						s.cur.wrapNext = s.modes.AutoWrap
					}
				}
				s.lastCell = *prev
				s.mark(s.lastY)
			}
			return
		}
	}
	w := uniseg.StringWidth(string(r))
	if w == 0 {
		w = 1
	}
	s.printCell(r, 0, min(w, 2))
}

func (s *Screen) insertBlank(n int) {
	l := s.lines[s.cur.y]
	x := s.cur.x
	n = min(n, s.cols-x)
	s.fixWide(l, x)
	copy(l.Cells[x+n:], l.Cells[x:s.cols-n])
	for i := x; i < x+n; i++ {
		l.Cells[i] = s.blank()
	}
	if t := &l.Cells[s.cols-1]; t.Attr&WideHead != 0 {
		*t = s.blankKeep(*t)
	}
	s.mark(s.cur.y)
}

// --- movimento e scroll ---

// index é o LF/IND: desce ou rola a região.
func (s *Screen) index() {
	if s.cur.y == s.bot {
		s.scrollUp(s.top, s.bot, 1)
	} else if s.cur.y < s.rows-1 {
		s.cur.y++
	}
	s.lastOK = false
}

func (s *Screen) reverseIndex() {
	if s.cur.y == s.top {
		s.scrollDown(s.top, s.bot, 1)
	} else if s.cur.y > 0 {
		s.cur.y--
	}
	s.lastOK = false
}

func (s *Screen) scrollUp(top, bot, n int) {
	n = min(n, bot-top+1)
	for ; n > 0; n-- {
		first := s.lines[top]
		if top == 0 {
			s.toScrollback(first)
			first = newLine(s.cols, s.cur.pen.BG)
		} else {
			first.clear(0, s.cols, s.cur.pen.BG)
			first.Wrapped = false
		}
		copy(s.lines[top:bot], s.lines[top+1:bot+1])
		s.lines[bot] = first
	}
	for y := top; y <= bot; y++ {
		s.dirty[y] = true
	}
	s.anyDirty = true
}

func (s *Screen) scrollDown(top, bot, n int) {
	n = min(n, bot-top+1)
	for ; n > 0; n-- {
		last := s.lines[bot]
		last.clear(0, s.cols, s.cur.pen.BG)
		last.Wrapped = false
		copy(s.lines[top+1:bot+1], s.lines[top:bot])
		s.lines[top] = last
	}
	for y := top; y <= bot; y++ {
		s.dirty[y] = true
	}
	s.anyDirty = true
}

// toScrollback recebe a linha que saiu pelo topo da tela (Task 6).
func (s *Screen) toScrollback(l *Line) {}

func (s *Screen) clampCursor() {
	s.cur.x = min(max(s.cur.x, 0), s.cols-1)
	s.cur.y = min(max(s.cur.y, 0), s.rows-1)
	s.cur.wrapNext = false
	s.lastOK = false
}

// moveTo posiciona respeitando o origin mode (y relativo à região).
func (s *Screen) moveTo(x, y int) {
	if s.cur.origin {
		y += s.top
		y = min(max(y, s.top), s.bot)
	}
	s.cur.x, s.cur.y = x, y
	s.clampCursor()
}

func (s *Screen) eraseRect(x0, y0, x1, y1 int) {
	for y := max(y0, 0); y < min(y1, s.rows); y++ {
		l := s.lines[y]
		a, b := max(x0, 0), min(x1, s.cols)
		if a >= b {
			continue
		}
		s.fixWide(l, a)
		s.fixWide(l, b-1)
		l.clear(a, b, s.cur.pen.BG)
		if b == s.cols {
			l.Wrapped = false
		}
		s.mark(y)
	}
}

// handler expõe a Screen como vt.Handler sem poluir a API pública.
type handler Screen

func (h *handler) s() *Screen                   { return (*Screen)(h) }
func (h *handler) Print(r rune)                 { h.s().printRune(r) }
func (h *handler) PrintASCII(b []byte)          { h.s().printASCII(b) }
func (h *handler) Execute(b byte)               { h.s().execute(b) }
func (h *handler) ESCDispatch(i []byte, f byte) { h.s().esc(i, f) }
func (h *handler) CSIDispatch(p *vt.Params, priv byte, i []byte, f byte) {
	h.s().csi(p, priv, i, f)
}
func (h *handler) OSCDispatch(d []byte) { h.s().osc(d) }
func (h *handler) DCSDispatch(p *vt.Params, priv byte, i []byte, f byte, d []byte) {
	h.s().dcs(p, priv, i, f, d)
}
func (h *handler) APCDispatch(d []byte) {}
