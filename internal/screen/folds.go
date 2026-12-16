package screen

// Saída recolhida: intervalos de linhas absolutas escondidos da visão. A
// tradução linha visível ↔ linha absoluta pula esses intervalos; seleção,
// busca e marcas continuam em linha absoluta. viewport conta linhas
// exibidas acima do fim.
//
// Com pelo menos rows linhas exibidas, a visão é ancorada embaixo (a última
// linha da tela fica na última linha visível). Com menos (tela quase vazia
// com um bloco recolhido), ancora em cima e sobram linhas vazias embaixo.

// foldRange é um intervalo escondido (absoluto, inclusive).
type foldRange struct{ start, end int64 }

// hiddenIn conta as linhas escondidas em [a, b].
func (s *Screen) hiddenIn(a, b int64) int64 {
	var n int64
	for _, f := range s.folds {
		lo, hi := max(f.start, a), min(f.end, b)
		if lo <= hi {
			n += hi - lo + 1
		}
	}
	return n
}

// hidden diz se a linha absoluta está escondida.
func (s *Screen) hidden(abs int64) bool { return s.foldAt(abs) >= 0 }

// foldAt devolve o índice do intervalo que contém abs, ou -1.
func (s *Screen) foldAt(abs int64) int {
	for i, f := range s.folds {
		if abs >= f.start && abs <= f.end {
			return i
		}
	}
	return -1
}

// displayed conta as linhas exibidas (histórico + tela).
func (s *Screen) displayed() int64 {
	return s.lastAbs() - s.firstAbs() + 1 - s.hiddenIn(s.firstAbs(), s.lastAbs())
}

// displayedBelow conta as linhas exibidas em (abs, lastAbs].
func (s *Screen) displayedBelow(abs int64) int64 {
	return s.lastAbs() - abs - s.hiddenIn(abs+1, s.lastAbs())
}

// absFromBottom devolve a linha absoluta k linhas exibidas acima da última
// (k = 0 é a última); abaixo de firstAbs quando passa do começo.
func (s *Screen) absFromBottom(k int64) int64 {
	a := s.lastAbs()
	for i := len(s.folds) - 1; i >= 0; i-- {
		f := s.folds[i]
		if f.start > a {
			continue
		}
		if f.end < a {
			if n := a - f.end; k < n {
				return a - k
			} else {
				k -= n
			}
		}
		a = f.start - 1
	}
	return a - k
}

// maxViewport é o quanto dá para rolar para cima.
func (s *Screen) maxViewport() int {
	if len(s.folds) == 0 {
		return s.sb.n
	}
	return max(int(s.displayed())-s.rows, 0)
}

// absOfVisible devolve a linha absoluta mostrada na linha visível row.
// Abaixo do fim (tela curta com bloco recolhido) devolve linhas depois de
// lastAbs, que lineAt trata como inexistentes.
func (s *Screen) absOfVisible(row int) int64 {
	if len(s.folds) == 0 {
		return s.pushed - int64(s.viewport) + int64(row)
	}
	k := int64(s.viewport + s.rows - 1 - row)
	if d := s.displayed(); d < int64(s.rows) {
		k = d - 1 - int64(row)
	}
	if k < 0 {
		return s.lastAbs() - k
	}
	return s.absFromBottom(k)
}

// visibleOfAbs devolve a linha visível que mostra abs, ou -1.
func (s *Screen) visibleOfAbs(abs int64) int {
	if abs < s.firstAbs() || abs > s.lastAbs() || s.hidden(abs) {
		return -1
	}
	k := s.displayedBelow(abs)
	y := s.rows - 1 - int(k) + s.viewport
	if d := s.displayed(); d < int64(s.rows) {
		y = int(d - 1 - k)
	}
	if y < 0 || y >= s.rows {
		return -1
	}
	return y
}

// viewportAt devolve o viewport (limitado) que põe abs na linha visível row.
func (s *Screen) viewportAt(abs int64, row int) int {
	v := int(s.displayedBelow(abs)) - (s.rows - 1 - row)
	return min(max(v, 0), s.maxViewport())
}

// cursorRow é a linha visível do cursor (a da tela, se ele está fora da visão).
func (s *Screen) cursorRow() int {
	if len(s.folds) == 0 {
		return s.cur.y
	}
	if y := s.visibleOfAbs(s.pushed + int64(s.cur.y)); y >= 0 {
		return y
	}
	return s.cur.y
}

// foldsOnScreen diz se algum intervalo pega a tela: aí a linha da tela não
// é mais a linha visível e o frame vai inteiro.
func (s *Screen) foldsOnScreen() bool {
	return len(s.folds) > 0 && s.folds[len(s.folds)-1].end >= s.pushed
}

// blockRange devolve o intervalo da saída do comando cujo prompt está em
// pa: do início da saída (Output) até antes do próximo prompt (sem próximo
// prompt, até a linha do cursor). ok=false sem início de saída.
func (s *Screen) blockRange(pa int64) (start, end int64, ok bool) {
	end = s.pushed + int64(s.cur.y)
	for a := pa + 1; a <= s.lastAbs(); a++ {
		if l := s.lineAt(a); l != nil && l.Prompt {
			end = a - 1
			break
		}
	}
	for a := pa; a <= end; a++ {
		if l := s.lineAt(a); l != nil && l.Output {
			return a, end, true
		}
	}
	return 0, 0, false
}

// Fold alterna o bloco que contém a linha visível row: recolhe a saída de
// um comando terminado ou abre a que estava recolhida. Devolve se mudou.
// Com a visão rolada, a linha do prompt fica onde estava.
func (s *Screen) Fold(row int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.modes.AltScreen {
		return false
	}
	pa, p := s.promptAbove(s.absOfVisible(min(max(row, 0), s.rows-1)))
	if p == nil || p.Cmd == CmdNone || p.Cmd == CmdIdle {
		return false
	}
	start, end, ok := s.blockRange(pa)
	if !ok {
		return false
	}
	anchor := max(s.visibleOfAbs(pa), 0)
	scrolled := s.viewport > 0
	if i := s.foldAt(start); i >= 0 {
		s.folds = append(s.folds[:i], s.folds[i+1:]...)
	} else {
		if p.Cmd != CmdDone {
			return false
		}
		if s.modes.Mouse != MouseOff && end >= s.pushed {
			return false // na tela, o clique do app tem que bater com a linha dele
		}
		end = min(end, s.pushed+int64(s.cur.y)-1)
		if start <= pa || start > end {
			return false
		}
		i := 0
		for i < len(s.folds) && s.folds[i].start < start {
			i++
		}
		s.folds = append(s.folds[:i], append([]foldRange{{start, end}}, s.folds[i:]...)...)
	}
	if scrolled {
		s.viewport = s.viewportAt(pa, anchor)
	}
	s.viewport = min(s.viewport, s.maxViewport())
	s.markAll()
	return true
}

// foldedBelow devolve quantas linhas estão escondidas logo abaixo de abs.
func (s *Screen) foldedBelow(abs int64) uint32 {
	for _, f := range s.folds {
		if f.start == abs+1 {
			return uint32(f.end - f.start + 1)
		}
	}
	return 0
}

// unfoldRange abre os blocos que pegam [a, b] (texto mudou lá).
func (s *Screen) unfoldRange(a, b int64) {
	kept := s.folds[:0]
	for _, f := range s.folds {
		if f.end < a || f.start > b {
			kept = append(kept, f)
		}
	}
	if len(kept) != len(s.folds) {
		s.folds = kept
		s.viewport = min(s.viewport, s.maxViewport())
		s.markAll()
	}
}

// unfoldScreen abre os blocos que pegam a tela atual.
func (s *Screen) unfoldScreen() {
	if len(s.folds) > 0 {
		s.unfoldRange(s.pushed, s.lastAbs())
	}
}

// unfoldAll abre tudo (clear, reset, resize, tela alternativa).
func (s *Screen) unfoldAll() {
	if len(s.folds) > 0 {
		s.folds = nil
		s.viewport = min(s.viewport, s.maxViewport())
		s.markAll()
	}
}

// pruneFolds descarta os blocos cuja linha de cima saiu do histórico.
func (s *Screen) pruneFolds() {
	for len(s.folds) > 0 && s.folds[0].start <= s.firstAbs() {
		s.folds = s.folds[1:]
	}
}
