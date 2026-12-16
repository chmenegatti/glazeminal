package screen

// ring é o histórico de linhas que saíram pelo topo da tela principal.
type ring struct {
	buf   []*Line
	start int
	n     int
	cap   int
}

// push guarda l e devolve a linha descartada (para reaproveitar), se houver.
func (r *ring) push(l *Line) *Line {
	if r.cap <= 0 {
		return l
	}
	if r.n < r.cap {
		// append só quando o buffer está justo; depois de um pop sobra
		// espaço dentro dele (len > n) e a posição é (start+n) % len
		if r.n == len(r.buf) {
			r.buf = append(r.buf, l)
		} else {
			r.buf[(r.start+r.n)%len(r.buf)] = l
		}
		r.n++
		return nil
	}
	old := r.buf[r.start]
	r.buf[r.start] = l
	r.start = (r.start + 1) % r.cap
	return old
}

// at devolve a linha i, com 0 = a mais antiga.
func (r *ring) at(i int) *Line { return r.buf[(r.start+i)%len(r.buf)] }

// pop tira e devolve a linha mais nova (nil se vazio).
func (r *ring) pop() *Line {
	if r.n == 0 {
		return nil
	}
	i := (r.start + r.n - 1) % len(r.buf)
	l := r.buf[i]
	r.buf[i] = nil
	r.n--
	return l
}

func (r *ring) reset() { r.buf, r.start, r.n = nil, 0, 0 }

// ScrollbackLen devolve quantas linhas há no histórico.
func (s *Screen) ScrollbackLen() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sb.n
}

// Viewport devolve quantas linhas acima do fim o usuário rolou.
func (s *Screen) Viewport() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.viewport
}

// ScrollViewport rola a visão do histórico (positivo = para cima).
func (s *Screen) ScrollViewport(delta int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.modes.AltScreen {
		return
	}
	v := min(max(s.viewport+delta, 0), s.maxViewport())
	if v != s.viewport {
		s.viewport = v
		s.markAll()
	}
}

// Cursor devolve a posição do cursor na tela.
func (s *Screen) Cursor() (x, y int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cur.x, s.cur.y
}

// toScrollback guarda a linha que saiu pelo topo e devolve uma linha
// limpa para entrar embaixo (reaproveitada quando o histórico está cheio).
func (s *Screen) toScrollback(l *Line) *Line {
	old := s.sb.push(l)
	s.pushed++
	if len(s.folds) > 0 {
		s.pruneFolds()
	}
	if old == nil || len(old.Cells) != s.cols {
		return newLine(s.cols, s.cur.pen.BG)
	}
	old.clear(0, s.cols, s.cur.pen.BG)
	old.Wrapped, old.WidePad = false, false
	old.resetMarks()
	return old
}

func (s *Screen) clearScrollback() {
	s.sb.reset()
	if s.viewport != 0 {
		s.viewport = 0
		s.markAll()
	}
}

// visibleLine devolve a linha y como o usuário a vê, considerando o viewport.
func (s *Screen) visibleLine(y int) *Line {
	if len(s.folds) > 0 {
		if l := s.lineAt(s.absOfVisible(y)); l != nil {
			return l
		}
		return newLine(s.cols, 0)
	}
	if s.viewport == 0 {
		return s.lines[y]
	}
	idx := s.sb.n - s.viewport + y
	if idx < s.sb.n {
		return s.sb.at(idx)
	}
	return s.lines[idx-s.sb.n]
}

// JumpPrompt rola a visão até o prompt anterior (dir < 0) ou o próximo
// (dir > 0), com a linha do prompt no topo. Devolve false se não há
// prompt nessa direção (ou a visão não mudaria).
func (s *Screen) JumpPrompt(dir int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.modes.AltScreen {
		return false
	}
	top := s.absOfVisible(0)
	first := s.pushed - int64(s.sb.n)
	step := int64(1)
	if dir < 0 {
		step = -1
	}
	for abs := top + step; abs >= first && abs < s.pushed+int64(s.rows); abs += step {
		l := s.lineAt(abs)
		if l == nil || !l.Prompt || s.hidden(abs) {
			continue
		}
		v := s.viewportAt(abs, 0)
		if v == s.viewport {
			return false
		}
		s.viewport = v
		s.markAll()
		return true
	}
	return false
}

// PromptCount conta as linhas marcadas como prompt (histórico + tela).
func (s *Screen) PromptCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for i := 0; i < s.sb.n; i++ {
		if s.sb.at(i).Prompt {
			n++
		}
	}
	for _, l := range s.lines {
		if l.Prompt {
			n++
		}
	}
	return n
}

// VisibleRunes devolve a visão atual com uma runa por coluna; a metade
// direita de um caractere largo é 0 (para os hints).
func (s *Screen) VisibleRunes() [][]rune {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([][]rune, s.rows)
	for y := range s.rows {
		l := s.visibleLine(y)
		r := make([]rune, len(l.Cells))
		for x, c := range l.Cells {
			switch {
			case c.Attr&WideTail != 0:
				r[x] = 0
			case c.Ch == 0:
				r[x] = ' '
			default:
				r[x] = c.Ch
			}
		}
		out[y] = r
	}
	return out
}
