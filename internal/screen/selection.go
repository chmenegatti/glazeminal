package screen

import "strings"

type SelMode uint8

const (
	SelChar SelMode = iota
	SelWord
	SelLine
	SelBlock
)

// Point é uma célula na tela como o usuário a vê (Row relativo ao viewport).
type Point struct{ Col, Row int }

// selPos usa linha absoluta: não muda quando a tela rola.
type selPos struct {
	col int
	abs int64
}

type selection struct {
	active       bool
	mode         SelMode
	anchor, head selPos
}

const wordDelims = " \t()[]{}<>\"'│`|,;"

func (s *Screen) absOfVisible(row int) int64 { return s.pushed - int64(s.viewport) + int64(row) }

// lineAt devolve a linha absoluta, ou nil se já saiu do histórico.
func (s *Screen) lineAt(abs int64) *Line {
	if abs >= s.pushed {
		r := int(abs - s.pushed)
		if r < s.rows {
			return s.lines[r]
		}
		return nil
	}
	idx := abs - (s.pushed - int64(s.sb.n))
	if idx < 0 {
		return nil
	}
	return s.sb.at(int(idx))
}

func (s *Screen) toSelPos(p Point) selPos {
	return selPos{col: min(max(p.Col, 0), s.cols-1), abs: s.absOfVisible(min(max(p.Row, 0), s.rows-1))}
}

// SelectAll seleciona do início do histórico (na tela alternativa, do topo
// da tela) até o último caractere não vazio da tela.
func (s *Screen) SelectAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	first := s.pushed - int64(s.sb.n)
	if s.modes.AltScreen {
		first = s.pushed
	}
	last, col := s.pushed, 0
	for y := s.rows - 1; y >= 0; y-- {
		if !lineBlank(s.lines[y]) {
			last = s.pushed + int64(y)
			for x := s.cols - 1; x >= 0; x-- {
				if !isBlankCell(&s.lines[y].Cells[x]) {
					col = x
					break
				}
			}
			break
		}
	}
	s.sel = selection{active: true, mode: SelChar, anchor: selPos{0, first}, head: selPos{col, last}}
	s.markAll()
}

func (s *Screen) SelectStart(p Point, mode SelMode) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pos := s.toSelPos(p)
	s.sel = selection{active: true, mode: mode, anchor: pos, head: pos}
	s.markAll()
}

func (s *Screen) SelectExtend(p Point) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.sel.active {
		return
	}
	s.sel.head = s.toSelPos(p)
	s.markAll()
}

func (s *Screen) SelectClear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clearSel()
}

func (s *Screen) clearSel() {
	if s.sel.active {
		s.sel.active = false
		s.markAll()
	}
}

func before(a, b selPos) bool { return a.abs < b.abs || (a.abs == b.abs && a.col < b.col) }

func (s *Screen) isWordCell(l *Line, x int) bool {
	c := &l.Cells[x]
	if c.Attr&WideTail != 0 {
		return true
	}
	t := s.cellText(c)
	return !strings.ContainsAny(t, wordDelims)
}

// selRange devolve início e fim normalizados (inclusive), já expandidos
// para palavra ou linha.
func (s *Screen) selRange() (selPos, selPos) {
	a, b := s.sel.anchor, s.sel.head
	if before(b, a) {
		a, b = b, a
	}
	switch s.sel.mode {
	case SelWord:
		if l := s.lineAt(a.abs); l != nil && s.isWordCell(l, a.col) {
			for a.col > 0 && s.isWordCell(l, a.col-1) {
				a.col--
			}
		}
		if l := s.lineAt(b.abs); l != nil && s.isWordCell(l, b.col) {
			for b.col < s.cols-1 && s.isWordCell(l, b.col+1) {
				b.col++
			}
		}
	case SelLine:
		a.col, b.col = 0, s.cols-1
	}
	return a, b
}

func (s *Screen) selected(col int, abs int64) bool { return s.selMatcher()(col, abs) }

// selMatcher calcula o intervalo da seleção uma vez (na seleção por
// palavra ou linha isso varre as linhas das pontas) e devolve o teste por
// célula; o TakeFrame usa um por frame.
func (s *Screen) selMatcher() func(col int, abs int64) bool {
	if !s.sel.active {
		return func(int, int64) bool { return false }
	}
	if s.sel.mode == SelBlock {
		a, b := s.sel.anchor, s.sel.head
		return func(col int, abs int64) bool {
			return abs >= min(a.abs, b.abs) && abs <= max(a.abs, b.abs) &&
				col >= min(a.col, b.col) && col <= max(a.col, b.col)
		}
	}
	a, b := s.selRange()
	return func(col int, abs int64) bool {
		p := selPos{col, abs}
		return !before(p, a) && !before(b, p)
	}
}

// rowTouchesSel diz se a linha absoluta está dentro da seleção.
func (s *Screen) rowTouchesSel(abs int64) bool {
	return abs >= min(s.sel.anchor.abs, s.sel.head.abs) && abs <= max(s.sel.anchor.abs, s.sel.head.abs)
}

func (s *Screen) segment(l *Line, x0, x1 int) string {
	var b strings.Builder
	for x := x0; x <= x1 && x < len(l.Cells); x++ {
		c := &l.Cells[x]
		if c.Attr&WideTail != 0 {
			continue
		}
		b.WriteString(s.cellText(c))
	}
	return b.String()
}

// SelectionText devolve o texto selecionado. Linhas com wrap são juntadas
// sem quebra; espaços à direita das demais são removidos.
func (s *Screen) SelectionText() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.sel.active {
		return ""
	}
	var out strings.Builder
	if s.sel.mode == SelBlock {
		a, b := s.sel.anchor, s.sel.head
		c0, c1 := min(a.col, b.col), max(a.col, b.col)
		for abs := min(a.abs, b.abs); abs <= max(a.abs, b.abs); abs++ {
			if abs != min(a.abs, b.abs) {
				out.WriteByte('\n')
			}
			if l := s.lineAt(abs); l != nil {
				out.WriteString(strings.TrimRight(s.segment(l, c0, c1), " "))
			}
		}
		return out.String()
	}
	a, b := s.selRange()
	for abs := a.abs; abs <= b.abs; abs++ {
		l := s.lineAt(abs)
		if l == nil {
			continue
		}
		x0, x1 := 0, s.cols-1
		if abs == a.abs {
			x0 = a.col
		}
		if abs == b.abs {
			x1 = b.col
		}
		seg := s.segment(l, x0, x1)
		if l.Wrapped && abs != b.abs {
			out.WriteString(seg)
			continue
		}
		out.WriteString(strings.TrimRight(seg, " "))
		if abs != b.abs {
			out.WriteByte('\n')
		}
	}
	return out.String()
}
