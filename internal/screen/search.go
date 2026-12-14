package screen

import (
	"regexp"
	"sort"
	"strings"
)

// Bits de Attr usados só no frame (nunca gravados na célula) para a busca.
const (
	Match        Attr = 1 << 13
	MatchCurrent Attr = 1 << 14
)

// MaxMatches limita as ocorrências guardadas de uma busca.
const MaxMatches = 10_000

// match vai de start (inclusivo) a end (exclusivo), em posições absolutas;
// pode atravessar linhas quebradas (Wrapped).
type match struct{ start, end selPos }

type search struct {
	re      *regexp.Regexp
	matches []match
	cur     int   // índice da atual em matches
	pushed  int64 // s.pushed quando a busca rodou
}

func posLess(a, b selPos) bool { return a.abs < b.abs || a.abs == b.abs && a.col < b.col }

// Search procura re no histórico e na tela (na tela alternativa, só nela),
// juntando as linhas quebradas. A atual é a mais recente, e a visão rola
// até ela. Devolve quantas ocorrências achou (no máximo MaxMatches).
func (s *Screen) Search(re *regexp.Regexp) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.srch = search{re: re}
	s.runSearch()
	s.srch.cur = len(s.srch.matches) - 1
	s.showCurrent()
	s.markAll()
	return len(s.srch.matches)
}

// runSearch refaz as ocorrências de s.srch.re (com s.mu preso).
func (s *Screen) runSearch() {
	s.srch.matches = s.srch.matches[:0]
	s.srch.pushed = s.pushed
	first := s.pushed - int64(s.sb.n)
	if s.modes.AltScreen {
		first = s.pushed
	}
	last := s.pushed + int64(s.rows) - 1
	var text strings.Builder
	var offs []int     // byte inicial de cada célula em text
	var cells []selPos // célula de cada entrada de offs
	var widths []int
	flush := func() {
		if text.Len() == 0 {
			return
		}
		// as células vazias do fim da linha não são texto ($ casa antes delas)
		str := strings.TrimRight(text.String(), " ")
		for _, m := range s.srch.re.FindAllStringIndex(str, -1) {
			if m[0] == m[1] || len(s.srch.matches) >= MaxMatches {
				continue
			}
			a := sort.SearchInts(offs, m[0]+1) - 1
			b := sort.SearchInts(offs, m[1]) - 1
			end := cells[b]
			end.col += widths[b]
			s.srch.matches = append(s.srch.matches, match{start: cells[a], end: end})
		}
		text.Reset()
		offs, cells, widths = offs[:0], cells[:0], widths[:0]
	}
	for abs := first; abs <= last; abs++ {
		l := s.lineAt(abs)
		if l == nil {
			continue
		}
		for x := range l.Cells {
			c := &l.Cells[x]
			if c.Attr&WideTail != 0 {
				continue
			}
			w := 1
			if c.Attr&WideHead != 0 {
				w = 2
			}
			offs = append(offs, text.Len())
			cells = append(cells, selPos{col: x, abs: abs})
			widths = append(widths, w)
			if t := s.cellText(c); t == "" {
				text.WriteByte(' ')
			} else {
				text.WriteString(t)
			}
		}
		if !l.Wrapped {
			flush()
		}
	}
	flush()
}

// SearchStep vai para a próxima ocorrência mais antiga (dir > 0) ou mais
// nova (dir < 0), dando a volta, e rola a visão até ela. Refaz a busca se o
// histórico andou. Devolve o índice (1 = a mais antiga) e o total.
func (s *Screen) SearchStep(dir int) (index, count int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srch.re == nil {
		return 0, 0
	}
	if s.srch.pushed != s.pushed {
		var old selPos
		if c := s.srch.cur; c >= 0 && c < len(s.srch.matches) {
			old = s.srch.matches[c].start
		}
		s.runSearch()
		s.srch.cur = sort.Search(len(s.srch.matches), func(i int) bool { return !posLess(s.srch.matches[i].start, old) })
		if s.srch.cur == len(s.srch.matches) {
			s.srch.cur--
		}
		if dir > 0 && s.srch.cur >= 0 && s.srch.cur < len(s.srch.matches) && posLess(s.srch.matches[s.srch.cur].start, old) {
			dir = 0 // a mais próxima já está antes da antiga
		}
	}
	n := len(s.srch.matches)
	s.markAll()
	if n == 0 {
		return 0, 0
	}
	switch {
	case dir > 0:
		s.srch.cur = (s.srch.cur - 1 + n) % n
	case dir < 0:
		s.srch.cur = (s.srch.cur + 1) % n
	}
	s.showCurrent()
	return s.srch.cur + 1, n
}

// SearchClear apaga a busca e os destaques.
func (s *Screen) SearchClear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.srch = search{}
	s.markAll()
}

// showCurrent rola a visão para a ocorrência atual ficar visível.
func (s *Screen) showCurrent() {
	if s.modes.AltScreen || s.srch.cur < 0 || s.srch.cur >= len(s.srch.matches) {
		return
	}
	abs := s.srch.matches[s.srch.cur].start.abs
	top := s.absOfVisible(0)
	if abs >= top && abs < top+int64(s.rows) {
		return
	}
	s.viewport = min(max(int(s.pushed-abs)+s.rows/2, 0), s.sb.n)
}

// markMatches acrescenta os bits de busca às células da linha abs.
func (s *Screen) markMatches(cells []Cell, abs int64) {
	ms := s.srch.matches
	if len(ms) == 0 {
		return
	}
	rowStart := selPos{abs: abs}
	i := sort.Search(len(ms), func(i int) bool { return posLess(rowStart, ms[i].end) })
	for ; i < len(ms) && ms[i].start.abs <= abs; i++ {
		m := ms[i]
		for x := range cells {
			p := selPos{col: x, abs: abs}
			if posLess(p, m.start) || !posLess(p, m.end) {
				continue
			}
			cells[x].Attr |= Match
			if i == s.srch.cur {
				cells[x].Attr |= MatchCurrent
			}
		}
	}
}
