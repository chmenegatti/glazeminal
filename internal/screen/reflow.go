package screen

func isBlankCell(c *Cell) bool {
	return (c.Ch == ' ' || c.Ch == 0) && c.Cluster == 0 && c.BG == 0 && c.Link == 0 &&
		c.Attr&(Inverse|UnderlineMask|Strike|Overline) == 0
}

// Resize muda o tamanho. Na tela principal as linhas lógicas (com wrap)
// são reagrupadas e o cursor fica sobre o mesmo caractere; a tela
// alternativa só é cortada ou preenchida.
func (s *Screen) Resize(cols, rows int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cols, rows = clampSize(cols, rows)
	if cols == s.cols && rows == s.rows {
		return
	}
	s.dropMatches()
	rf := s.reflow
	if cols == s.cols { // só a altura: nada a refluir
		rf = func(l []*Line, c cursor, _, rows int) ([]*Line, cursor) { return s.resizeRows(l, c, rows) }
	}
	if s.modes.AltScreen {
		mc := s.altCursor
		s.mainLines, mc = rf(s.mainLines, mc, cols, rows)
		s.altCursor = mc
		s.lines = cropLines(s.lines, s.cols, cols, rows)
		s.altLines = nil
	} else {
		s.lines, s.cur = rf(s.lines, s.cur, cols, rows)
		s.altLines = nil
	}
	oldTabs := s.tabs
	s.cols, s.rows = cols, rows
	s.resetTabs()
	copy(s.tabs, oldTabs)
	s.top, s.bot = 0, rows-1
	s.dirty = make([]bool, rows)
	s.folds = nil
	s.viewport = 0
	s.clampCursor()
	s.saved.x, s.saved.y = min(s.saved.x, cols-1), min(s.saved.y, rows-1)
	s.lastOK = false
	s.markAll()
}

func cropLines(lines []*Line, oldCols, cols, rows int) []*Line {
	out := make([]*Line, rows)
	for y := range out {
		if y < len(lines) {
			l := lines[y]
			cells := make([]Cell, cols)
			copy(cells, l.Cells)
			for x := min(oldCols, len(l.Cells)); x < cols; x++ {
				cells[x] = Cell{Ch: ' '}
			}
			if t := &cells[cols-1]; t.Attr&WideHead != 0 {
				*t = Cell{Ch: ' ', BG: t.BG}
			}
			out[y] = &Line{Cells: cells, Gfx: l.Gfx}
		} else {
			out[y] = newLine(cols, 0)
		}
	}
	return out
}

// resizeRows muda só a altura: o mesmo resultado do reflow com a mesma
// largura, mas movendo linhas entre o histórico e a tela, sem copiar o
// histórico inteiro.
func (s *Screen) resizeRows(lines []*Line, cur cursor, rows int) ([]*Line, cursor) {
	// linhas vazias abaixo do cursor não são conteúdo (como no reflow)
	last := len(lines) - 1
	for last > cur.y && lineBlank(lines[last]) && !lines[last-1].Wrapped {
		last--
	}
	content := lines[:last+1]
	total, curRow := s.sb.n+len(content), s.sb.n+cur.y
	start := max(0, total-rows)
	if curRow < start { // cursor tem de ficar visível
		start = curRow
	}
	if k := start - s.sb.n; k > 0 {
		for _, l := range content[:k] {
			s.sb.push(l)
			s.pushed++
		}
		content = content[k:]
	} else if k < 0 {
		pulled := make([]*Line, -k)
		for i := len(pulled) - 1; i >= 0; i-- {
			pulled[i] = s.sb.pop()
			s.pushed--
		}
		content = append(pulled, content...)
	}
	s.sel.active = false
	screen := make([]*Line, rows)
	n := copy(screen, content)
	for i := n; i < rows; i++ {
		screen[i] = newLine(s.cols, 0)
	}
	cur.y = curRow - start
	return screen, cur
}

// reflow reagrupa histórico + tela em linhas lógicas e as quebra de novo.
func (s *Screen) reflow(lines []*Line, cur cursor, cols, rows int) ([]*Line, cursor) {
	// 1. todas as linhas físicas: histórico + tela
	phys := make([]*Line, 0, s.sb.n+len(lines))
	for i := 0; i < s.sb.n; i++ {
		phys = append(phys, s.sb.at(i))
	}
	curRow := len(phys) + cur.y
	phys = append(phys, lines...)
	// linhas vazias abaixo do cursor não são conteúdo
	last := len(phys) - 1
	for last > curRow && lineBlank(phys[last]) && !phys[last-1].Wrapped {
		last--
	}
	phys = phys[:last+1]

	// 2. linhas lógicas; guarda em qual e em que offset está o cursor
	type logical struct {
		cells  []Cell
		gfx    []GfxRef
		prompt bool
		cmd    uint8
		exit   uint8
		output bool
	}
	var logs []logical
	curLog, curOff := 0, 0
	var acc []Cell
	prompt, output := false, false
	var cmd, exit uint8
	var gfx []GfxRef
	flush := func() {
		n := len(acc)
		for n > 0 && isBlankCell(&acc[n-1]) {
			n--
		}
		logs = append(logs, logical{cells: acc[:n], gfx: gfx, prompt: prompt, cmd: cmd, exit: exit, output: output})
		acc, prompt, output, cmd, exit, gfx = nil, false, false, CmdNone, 0, nil
	}
	for i, l := range phys {
		// linha com imagem não se junta às vizinhas: cada linha da imagem
		// fica na sua linha física (senão empilhariam numa só)
		if len(l.Gfx) > 0 && len(acc) > 0 {
			flush()
		}
		prompt = prompt || l.Prompt
		output = output || l.Output
		gfx = append(gfx, l.Gfx...)
		if l.Cmd != CmdNone && cmd == CmdNone {
			cmd, exit = l.Cmd, l.Exit
		}
		if i == curRow {
			curLog, curOff = len(logs), len(acc)+cur.x
			if cur.wrapNext {
				curOff++
			}
		}
		cells := l.Cells
		if l.Wrapped && l.WidePad && len(cells) > 0 && i != curRow {
			cells = cells[:len(cells)-1]
		}
		acc = append(acc, cells...)
		if !l.Wrapped || i == len(phys)-1 || len(l.Gfx) > 0 {
			flush()
		}
	}
	if len(logs) > curLog {
		c := logs[curLog].cells
		for len(c) <= curOff {
			c = append(c, Cell{Ch: ' '})
		}
		// cursor na metade direita de um largo: vale a posição da metade esquerda
		if curOff > 0 && c[curOff].Attr&WideTail != 0 {
			curOff--
		}
		logs[curLog].cells = c
	}

	// 3. quebra com a nova largura
	var out []*Line
	newCurRow, newCurX, found := 0, 0, false
	for li, lg := range logs {
		l := newLine(cols, 0)
		l.Prompt, l.Cmd, l.Exit, l.Output = lg.prompt, lg.cmd, lg.exit, lg.output
		l.Gfx = lg.gfx
		x := 0
		for ci := 0; ci < len(lg.cells); ci++ {
			c := lg.cells[ci]
			if c.Attr&WideTail != 0 {
				continue
			}
			w := 1
			if c.Attr&WideHead != 0 {
				w = 2 // cols >= MinCols = 2: sempre cabe
			}
			if x+w > cols {
				l.Wrapped = true
				l.WidePad = x < cols
				out = append(out, l)
				l = newLine(cols, 0)
				x = 0
			}
			if li == curLog && ci == curOff {
				newCurRow, newCurX, found = len(out), x, true
			}
			l.Cells[x] = c
			if w == 2 {
				t := c
				t.Ch, t.Cluster = 0, 0
				t.Attr = t.Attr&^WideHead | WideTail
				l.Cells[x+1] = t
			}
			x += w
		}
		out = append(out, l)
	}

	// 4. as últimas `rows` linhas vão para a tela; o resto vira histórico
	if !found { // não deveria acontecer; não deixa o cursor apagar o histórico
		newCurRow, newCurX = len(out)-1, 0
	}
	start := max(0, len(out)-rows)
	if newCurRow < start { // cursor tem de ficar visível
		start = newCurRow
	}
	s.sb.reset()
	for _, l := range out[:start] {
		s.sb.push(l)
	}
	s.pushed = int64(s.sb.n)
	s.blockFloor = 0 // numeração nova: o piso do clear não vale mais
	s.sel.active = false
	screen := out[start:]
	if len(screen) > rows {
		screen = screen[:rows]
	}
	for len(screen) < rows {
		screen = append(screen, newLine(cols, 0))
	}
	cur.x, cur.y = newCurX, newCurRow-start
	cur.wrapNext = false
	return screen, cur
}

func lineBlank(l *Line) bool {
	if len(l.Gfx) > 0 {
		return false
	}
	for i := range l.Cells {
		if !isBlankCell(&l.Cells[i]) {
			return false
		}
	}
	return true
}

// clipGfx devolve uma cópia das fatias cortadas na largura cols (as que
// começam fora somem). Só para o frame: as linhas guardam a largura inteira.
func clipGfx(refs []GfxRef, cols int) []GfxRef {
	var out []GfxRef
	for _, r := range refs {
		if int(r.X) >= cols {
			continue
		}
		r.N = uint16(min(int(r.N), cols-int(r.X)))
		out = append(out, r)
	}
	return out
}
