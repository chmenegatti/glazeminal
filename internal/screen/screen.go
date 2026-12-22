// Package screen interpreta a saída do PTY: grade, cursor, modos,
// scrollback e seleção. É o vt.Handler do Glazeminal.
package screen

import (
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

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
	// MarkToken, se não vazio, é o glz=… que a shell integration manda em
	// OSC 133;C/D: sem ele, a sequência (um cat de arquivo) não marca bloco.
	MarkToken string
	// GlzToken é a senha do comando glz (GLAZEMINAL_GLZ) que o OSC 7777 tem
	// de trazer; vazio = OSC 7777 ignorado.
	GlzToken string
	// Gfx guarda as imagens da saída (iTerm2, Sixel, Kitty); nil = ignoradas
	Gfx GfxStore
	// Inline registra os arquivos de vídeo, áudio e HTML que o glz põe na
	// saída (nil = verbos inline com arquivo ignorados).
	Inline InlineStore
}

const maxClusters = 100_000

// Larguras do BMP, calculadas uma vez no primeiro caractere não latino.
var (
	bmpWidth     [0x10000]uint8
	bmpWidthOnce sync.Once
)

func widthOf(r rune) int { return min(max(uniseg.StringWidth(string(r)), 1), 2) }

// runeWidth devolve 1 ou 2 (largura 0 vira 1: o caractere ocupa uma célula).
func runeWidth(r rune) int {
	if r < 0x300 {
		return 1
	}
	if r >= 0x10000 {
		return widthOf(r)
	}
	bmpWidthOnce.Do(func() {
		for i := range bmpWidth {
			if i >= 0xD800 && i < 0xE000 {
				bmpWidth[i] = 1
				continue
			}
			bmpWidth[i] = uint8(widthOf(rune(i)))
		}
	})
	return int(bmpWidth[r])
}

type cursor struct {
	x, y     int
	pen      Cell // só atributos e cores
	wrapNext bool
	origin   bool
	charset  [4]byte // G0..G3: 0 = ASCII, '0' = DEC Special Graphics
	gl       uint8   // conjunto em GL (SI = 0, SO = 1)
}

type Screen struct {
	mu sync.Mutex
	p  *vt.Parser
	o  Options

	cols, rows int
	lines      []*Line
	dirty      []bool
	anyDirty   bool
	marks      bool        // alguma marca OSC 133 já chegou
	blockFloor int64       // ED 2 (clear): busca de prompt não sobe além daqui
	folds      []foldRange // saídas recolhidas (folds.go), ordenadas
	allDirty   bool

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
	sca, sace int    // DECSCA e DECSACE: só guardados para o DECRQSS
	// cores especiais do OSC 5 (padrão = cor do texto quando não definidas)
	special    [5]uint32
	specialSet [5]bool

	kitty     [2][]uint8 // pilhas do protocolo de teclado (principal, alternativa)
	syncStart time.Time

	sb       ring
	viewport int
	joinBuf  []byte

	palette        Palette
	paletteChanged bool
	base           Palette     // paleta do tema (destino dos resets OSC 104/110–112 e RIS)
	appSet         [259]bool   // cor definida pelo app: 0–255, 256 FG, 257 BG, 258 cursor
	baseCursor     CursorStyle // cursor da config (DECSCUSR 0)
	baseBlink      bool
	appCursor      bool // o app escolheu o cursor (DECSCUSR 1–6)
	title          string
	titleStack     []string // XTWINOPS 22/23
	titleChanged   bool
	cwd            EvCwd
	links          []string
	linkID         map[string]uint16

	sel    selection
	srch   search
	gen    uint64 // muda quando o conteúdo deixa de bater com as posições (dropMatches)
	pushed int64  // total de linhas já mandadas ao histórico (base das linhas absolutas)
	sent   sentState

	cellW, cellH int               // px da célula (SetCellPx); 0 = padrão
	gfxNext      uint32            // último id de posição
	gfxDefs      map[uint32]GfxDef // posições conhecidas
	gfxSent      map[uint32]bool   // definições já postas no frame em montagem
	gfxPruneAt   int               // tamanho de gfxDefs que dispara a próxima poda
	gfxPrunes    int               // podas feitas (testes)
	iterm        itermState        // OSC 1337 MultipartFile em andamento
	kgfx         kittyState        // imagens do protocolo do kitty (kittygfx.go)
}

// sentState é o que o último frame mostrou do cursor.
type sentState struct {
	x, y    int
	visible bool
	style   CursorStyle
	blink   bool
	any     bool
}

func New(cols, rows int, o Options) *Screen {
	if o.Scrollback == 0 {
		o.Scrollback = 10_000
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	s := &Screen{o: o, clusterID: map[string]uint32{}, linkID: map[string]uint16{}}
	s.palette = DefaultPalette()
	s.base = s.palette
	s.baseBlink = true
	s.sb.cap = o.Scrollback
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

// Limites de tamanho: no mínimo 2 colunas (cabe um caractere largo) e no
// máximo 1000×500 (cabe em u16 no frame e no PTY e evita alocação gigante).
const (
	MinCols, MaxCols = 2, 1000
	MinRows, MaxRows = 1, 500
)

func clampSize(cols, rows int) (int, int) { return ClampSize(cols, rows) }

// ClampSize limita um tamanho pedido pelo front ao que o terminal aceita.
func ClampSize(cols, rows int) (int, int) {
	return min(max(cols, MinCols), MaxCols), min(max(rows, MinRows), MaxRows)
}

// Write alimenta o parser com a saída do PTY. Saída nova volta o
// viewport para o fim do histórico.
func (s *Screen) Write(b []byte) (int, error) {
	s.mu.Lock()
	if s.viewport != 0 {
		s.viewport = 0
		s.markAll()
	}
	s.p.Write(b)
	s.mu.Unlock()
	return len(b), nil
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
	if len(s.folds) > 0 {
		s.unfoldRange(s.pushed+int64(y), s.pushed+int64(y))
	}
	s.dirtyScreenRow(y)
	s.anyDirty = true
	if s.sel.active && s.rowTouchesSel(s.pushed+int64(y)) {
		s.clearSel() // saída sobre a seleção a invalida
	}
}

// markAll marca a tela inteira; o frame confere allDirty antes de dirty[y].
func (s *Screen) markAll() {
	s.allDirty = true
	s.anyDirty = true
}

// dirtyScreenRow suja a linha y da tela; dirty é indexado por linha
// visível, que só difere da linha da tela com bloco recolhido na tela.
func (s *Screen) dirtyScreenRow(y int) {
	if s.foldsOnScreen() {
		if v := s.visibleOfAbs(s.pushed + int64(y)); v >= 0 {
			s.dirty[v] = true
		}
		return
	}
	s.dirty[y] = true
}

func (s *Screen) markRange(top, bot int) {
	if top == 0 && bot == s.rows-1 {
		s.markAll()
		return
	}
	for y := top; y <= bot; y++ {
		s.dirtyScreenRow(y)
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
			l.WidePad = true
		} else {
			w = 1 // sem espaço: degrada para largura 1
		}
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
	if len(l.Gfx) > 0 {
		s.cutGfx(l, s.cur.x, s.cur.x+w)
	}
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
	s.lines[s.cur.y].WidePad = false
	s.cur.x = 0
	s.cur.wrapNext = false
	s.index()
}

func (s *Screen) printASCII(b []byte) {
	if set := s.glSet(); set != 0 {
		for _, c := range b {
			s.printCell(mapCharset(set, c), 0, 1)
		}
		return
	}
	for len(b) > 0 {
		if s.cur.wrapNext || s.modes.Insert {
			s.printCell(rune(b[0]), 0, 1)
			b = b[1:]
			continue
		}
		// caminho rápido: preenche o que cabe na linha de uma vez
		l := s.lines[s.cur.y]
		x := s.cur.x
		n := min(len(b), s.cols-x)
		s.fixWide(l, x)
		s.fixWide(l, x+n-1)
		c := s.cur.pen
		c.Cluster = 0
		c.Attr &^= WideHead | WideTail
		cells := l.Cells[x : x+n]
		for i, ch := range b[:n] {
			c.Ch = rune(ch)
			cells[i] = c
		}
		if len(l.Gfx) > 0 {
			s.cutGfx(l, x, x+n)
		}
		s.mark(s.cur.y)
		s.lastX, s.lastY, s.lastOK = x+n-1, s.cur.y, true
		s.lastCell, s.hasLast = c, true
		s.cur.x = x + n
		if s.cur.x >= s.cols {
			s.cur.x = s.cols - 1
			if s.modes.AutoWrap {
				s.cur.wrapNext = true
			}
		}
		b = b[n:]
	}
}

// mayJoin diz se r pode estender o grapheme anterior sem chamar o uniseg.
// Se o anterior é latino simples, só marcas, ZWJ/ZWNJ, modificadores de
// emoji, tags e as marcas de som do katakana de meia largura juntam.
func mayJoin(prev *Cell, r rune) bool {
	if prev.Cluster != 0 || prev.Ch >= 0x300 {
		return true
	}
	if r < 0x300 {
		return false
	}
	return unicode.Is(unicode.M, r) || r == 0x200D || r == 0x200C ||
		(r >= 0x1F3FB && r <= 0x1F3FF) || (r >= 0xE0020 && r <= 0xE007F) ||
		r == 0xFF9E || r == 0xFF9F
}

// MaxClusterBytes limita um grapheme (a maior sequência ZWJ de emoji tem
// ~35 bytes). Marcas além disso são descartadas, como em outros terminais:
// sem o limite, cada marca refaz e guarda o cluster inteiro (custo quadrático).
const MaxClusterBytes = 128

func (s *Screen) printRune(r rune) {
	// tenta juntar ao grapheme da última célula impressa
	if s.lastOK && s.lastY < s.rows && s.lastX < s.cols && mayJoin(&s.lines[s.lastY].Cells[s.lastX], r) {
		l := s.lines[s.lastY]
		prev := &l.Cells[s.lastX]
		b := s.joinBuf[:0]
		if prev.Cluster != 0 {
			b = append(b, s.cluster(prev.Cluster)...)
		} else {
			b = utf8.AppendRune(b, prev.Ch)
		}
		b = utf8.AppendRune(b, r)
		s.joinBuf = b
		if len(b) > MaxClusterBytes {
			if _, rest, _, _ := uniseg.FirstGraphemeCluster(b, -1); len(rest) == 0 {
				return // juntaria a um cluster já no limite: descarta
			}
		}
		if _, rest, _, _ := uniseg.FirstGraphemeCluster(b, -1); len(rest) == 0 {
			joined := string(b)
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
	s.printCell(r, 0, runeWidth(r))
}

func (s *Screen) insertBlank(n int) {
	l := s.lines[s.cur.y]
	x := s.cur.x
	n = min(n, s.cols-x)
	// só parte um largo se o cursor está na metade direita; na esquerda
	// o caractere anda inteiro
	if l.Cells[x].Attr&WideTail != 0 {
		s.fixWide(l, x)
		l.Cells[x] = s.blankKeep(l.Cells[x])
	}
	copy(l.Cells[x+n:], l.Cells[x:s.cols-n])
	for i := x; i < x+n; i++ {
		l.Cells[i] = s.blank()
	}
	s.cutGfx(l, x, s.cols) // o texto andou: a imagem não acompanha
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
		if top == 0 && bot == s.rows-1 && !s.modes.AltScreen {
			first = s.toScrollback(first)
		} else {
			s.unfoldRange(s.pushed+int64(top), s.pushed+int64(bot))
			first.clear(0, s.cols, s.cur.pen.BG)
			first.Wrapped, first.WidePad = false, false
			first.resetMarks()
		}
		copy(s.lines[top:bot], s.lines[top+1:bot+1])
		s.lines[bot] = first
	}
	s.markRange(top, bot)
}

func (s *Screen) scrollDown(top, bot, n int) {
	n = min(n, bot-top+1)
	if len(s.folds) > 0 {
		s.unfoldRange(s.pushed+int64(top), s.pushed+int64(bot))
	}
	for ; n > 0; n-- {
		last := s.lines[bot]
		last.clear(0, s.cols, s.cur.pen.BG)
		last.Wrapped, last.WidePad = false, false
		last.resetMarks()
		copy(s.lines[top+1:bot+1], s.lines[top:bot])
		s.lines[top] = last
	}
	s.markRange(top, bot)
}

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
		s.cutGfx(l, a, b)
		if b == s.cols {
			l.Wrapped = false
			l.WidePad = false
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
func (h *handler) APCDispatch(d []byte) { h.s().kittyGfx(d) }
