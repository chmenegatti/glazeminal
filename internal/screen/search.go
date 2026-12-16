package screen

import (
	"context"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Bits de Attr usados só no frame (nunca gravados na célula) para a busca.
const (
	Match        Attr = 1 << 13
	MatchCurrent Attr = 1 << 14
)

// MaxMatches limita as ocorrências guardadas de uma busca (as mais novas).
const MaxMatches = 10_000

// searchChunk é quantas linhas a busca lê de cada vez com a trava presa;
// entre um bloco e outro a saída do programa segue.
const searchChunk = 4096

// match vai de start (inclusivo) a end (exclusivo), em posições absolutas;
// pode atravessar linhas quebradas (Wrapped).
type match struct{ start, end selPos }

type search struct {
	re      *regexp.Regexp
	matches []match
	cur     int   // índice da atual em matches
	pushed  int64 // s.pushed quando a busca rodou
	stale   bool  // a tela mudou (clear, tela alternativa, resize): refazer
}

func posLess(a, b selPos) bool { return a.abs < b.abs || a.abs == b.abs && a.col < b.col }

// dropMatches tira os destaques quando o conteúdo deixa de bater com as
// posições guardadas (clear, tela alternativa, reflow, reset). Com s.mu.
func (s *Screen) dropMatches() {
	s.gen++
	if s.srch.re != nil {
		s.srch.matches, s.srch.stale = nil, true
	}
}

// Search procura re no histórico e na tela (na tela alternativa, só nela),
// juntando as linhas quebradas. A atual é a mais recente, e a visão rola
// até ela. Devolve quantas ocorrências achou (as MaxMatches mais novas).
func (s *Screen) Search(re *regexp.Regexp) int {
	n, _ := s.SearchCtx(context.Background(), re)
	return n
}

// SearchCtx é Search com cancelamento. Lê o histórico em blocos, soltando
// a trava entre eles; se a tela mudou no meio (ver dropMatches), refaz.
func (s *Screen) SearchCtx(ctx context.Context, re *regexp.Regexp) (int, error) {
	for range 3 {
		ms, gen, pushed, err := s.scan(ctx, re)
		if err != nil {
			return 0, err
		}
		s.mu.Lock()
		if gen != s.gen {
			s.mu.Unlock()
			continue
		}
		s.srch = search{re: re, matches: ms, cur: len(ms) - 1, pushed: pushed}
		s.pruneGone()
		s.srch.cur = len(s.srch.matches) - 1
		s.showCurrent()
		s.markAll()
		n := len(s.srch.matches)
		s.mu.Unlock()
		return n, nil
	}
	return 0, context.Canceled
}

// scan devolve as ocorrências (em ordem) das linhas mais novas para as mais
// antigas, até MaxMatches. Pega e solta s.mu por bloco.
func (s *Screen) scan(ctx context.Context, re *regexp.Regexp) (ms []match, gen uint64, pushed int64, err error) {
	s.mu.Lock()
	gen, pushed = s.gen, s.pushed
	end := s.pushed + int64(s.rows) - 1
	var rev []match // da mais nova para a mais antiga
	for {
		first := s.pushed - int64(s.sb.n)
		if s.modes.AltScreen {
			first = s.pushed
		}
		budget := searchChunk
		for end >= first && budget > 0 && len(rev) < MaxMatches {
			start := end
			for start > first {
				l := s.lineAt(start - 1)
				if l == nil || !l.Wrapped {
					break
				}
				start--
			}
			found := s.matchLogical(re, start, end)
			for i := len(found) - 1; i >= 0 && len(rev) < MaxMatches; i-- {
				rev = append(rev, found[i])
			}
			budget -= int(end - start + 1)
			end = start - 1
		}
		done := end < first || len(rev) >= MaxMatches || s.gen != gen
		s.mu.Unlock()
		if done {
			break
		}
		if err := ctx.Err(); err != nil {
			return nil, 0, 0, err
		}
		s.mu.Lock()
	}
	slices.Reverse(rev)
	return rev, gen, pushed, nil
}

// matchLogical acha re na linha lógica que vai das linhas start a end.
func (s *Screen) matchLogical(re *regexp.Regexp, start, end int64) []match {
	var text strings.Builder
	var offs []int     // byte inicial de cada célula em text
	var cells []selPos // célula de cada entrada de offs
	var widths []int
	for abs := start; abs <= end; abs++ {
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
	}
	// as células vazias do fim da linha não são texto ($ casa antes delas)
	str := strings.TrimRight(text.String(), " ")
	var out []match
	for _, m := range re.FindAllStringIndex(str, -1) {
		if m[0] == m[1] {
			continue
		}
		a := sort.SearchInts(offs, m[0]+1) - 1
		b := sort.SearchInts(offs, m[1]) - 1
		e := cells[b]
		e.col += widths[b]
		out = append(out, match{start: cells[a], end: e})
	}
	return out
}

// pruneGone tira as ocorrências que já saíram do histórico. Com s.mu.
func (s *Screen) pruneGone() {
	first := s.pushed - int64(s.sb.n)
	i := sort.Search(len(s.srch.matches), func(i int) bool { return s.srch.matches[i].start.abs >= first })
	if i > 0 {
		s.srch.matches = s.srch.matches[i:]
		s.srch.cur -= i
	}
}

// SearchStale diz se a busca ativa precisa ser refeita (histórico andou ou
// a tela mudou) antes de navegar.
func (s *Screen) SearchStale() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.srch.re != nil && (s.srch.stale || s.srch.pushed != s.pushed)
}

// SearchRefresh refaz a busca ativa mantendo a atual perto de onde estava.
func (s *Screen) SearchRefresh(ctx context.Context) error {
	s.mu.Lock()
	re := s.srch.re
	var old selPos
	hadOld := s.srch.cur >= 0 && s.srch.cur < len(s.srch.matches)
	if hadOld {
		old = s.srch.matches[s.srch.cur].start
	}
	s.mu.Unlock()
	if re == nil {
		return nil
	}
	if _, err := s.SearchCtx(ctx, re); err != nil {
		return err
	}
	if hadOld {
		s.mu.Lock()
		ms := s.srch.matches
		if i := sort.Search(len(ms), func(i int) bool { return !posLess(ms[i].start, old) }); i < len(ms) {
			s.srch.cur = i
		}
		s.mu.Unlock()
	}
	return nil
}

// SearchStep vai para a próxima ocorrência mais antiga (dir > 0) ou mais
// nova (dir < 0), dando a volta, e rola a visão até ela. Não refaz a busca
// (ver SearchRefresh). Devolve o índice (1 = a mais antiga) e o total.
func (s *Screen) SearchStep(dir int) (index, count int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srch.re == nil {
		return 0, 0
	}
	s.pruneGone()
	n := len(s.srch.matches)
	s.markAll()
	if n == 0 {
		return 0, 0
	}
	s.srch.cur = min(max(s.srch.cur, 0), n-1)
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
	if i := s.foldAt(abs); i >= 0 {
		f := s.folds[i]
		s.unfoldRange(f.start, f.end)
	}
	if s.visibleOfAbs(abs) >= 0 {
		return
	}
	s.viewport = s.viewportAt(abs, s.rows/2)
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
