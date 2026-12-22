package screen

// FrameRow é uma linha visível alterada.
type FrameRow struct {
	Y        int
	Cells    []Cell
	Clusters map[int]string // coluna → grapheme de vários runes
	Selected []bool         // nil se não há seleção na linha
	Mark     uint8          // bits 0-1: Cmd do prompt; bit 2: início da saída
	Exit     uint8          // código de saída (vale com Cmd = CmdDone)
	Folded   uint32         // linhas recolhidas logo abaixo (bit 3 de Mark)
	Gfx      []GfxRef       // fatias de imagem da linha
}

// Frame é o que mudou desde o último TakeFrame.
type Frame struct {
	Cols, Rows       int
	CursorX, CursorY int
	Cursor           CursorStyle
	CursorVisible    bool
	CursorBlink      bool
	ReverseVideo     bool
	Viewport         int
	ScrollbackLen    int
	Lines            []FrameRow
	Palette          *Palette // != nil só quando mudou
	Title            *string  // != nil só quando mudou
	Marks            bool     // a shell integration já mandou marcas (OSC 133)
	GfxDefs          []GfxDef // posições de imagem que o front ainda não conhece
}

// TakeFrame devolve as linhas visíveis alteradas e limpa as marcas. Devolve
// nil se nada mudou ou se o app pediu sync output (modo 2026).
func (s *Screen) TakeFrame() *Frame {
	s.gfxSent = nil // definições enviadas neste frame
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.syncActive() {
		return nil
	}
	if len(s.folds) > 0 && !s.modes.AltScreen {
		// cursor movido para dentro de um bloco recolhido: abre
		a := s.pushed + int64(s.cur.y)
		s.unfoldRange(a, a)
	}
	visible := s.modes.CursorVisible && s.viewport == 0
	cy := s.cursorRow()
	cursorMoved := s.cur.x != s.sent.x || cy != s.sent.y || visible != s.sent.visible ||
		s.modes.CursorStyle != s.sent.style || s.modes.CursorBlink != s.sent.blink
	if !s.anyDirty && !cursorMoved && !s.paletteChanged && !s.titleChanged {
		return nil
	}
	f := &Frame{
		Cols: s.cols, Rows: s.rows,
		CursorX: s.cur.x, CursorY: cy,
		Cursor: s.modes.CursorStyle, CursorVisible: visible, CursorBlink: s.modes.CursorBlink,
		ReverseVideo: s.modes.ReverseVideo,
		Viewport:     s.viewport, ScrollbackLen: s.maxViewport(),
		Marks: s.marks,
	}
	if cursorMoved && s.sent.y < s.rows {
		s.dirty[s.sent.y] = true
	}
	s.dirty[cy] = true
	var inSel func(col int, abs int64) bool // seleção calculada uma vez por frame
	for y := 0; y < s.rows; y++ {
		if !s.allDirty && !s.dirty[y] {
			continue
		}
		s.dirty[y] = false
		l := s.visibleLine(y)
		row := FrameRow{Y: y, Cells: make([]Cell, s.cols), Mark: l.Cmd & 3, Exit: l.Exit}
		if l.Output {
			row.Mark |= 4
		}
		if len(s.folds) > 0 {
			if row.Folded = s.foldedBelow(s.absOfVisible(y)); row.Folded > 0 {
				row.Mark |= 8
			}
		}
		copy(row.Cells, l.Cells)
		row.Gfx = s.gfxForFrame(l, f)
		if ph := s.placeholderRefs(row.Cells, f); len(ph) > 0 {
			row.Gfx = append(row.Gfx, ph...)
		}
		s.markMatches(row.Cells, s.absOfVisible(y))
		for x := range row.Cells {
			if id := row.Cells[x].Cluster; id != 0 {
				if row.Clusters == nil {
					row.Clusters = map[int]string{}
				}
				row.Clusters[x] = s.cluster(id)
			}
		}
		if s.sel.active {
			abs := s.absOfVisible(y)
			if s.rowTouchesSel(abs) {
				if inSel == nil {
					inSel = s.selMatcher()
				}
				row.Selected = make([]bool, s.cols)
				for x := range row.Selected {
					row.Selected[x] = inSel(x, abs)
				}
			}
		}
		f.Lines = append(f.Lines, row)
	}
	if s.paletteChanged || !s.sent.any {
		p := s.palette
		f.Palette = &p
		s.paletteChanged = false
	}
	if s.titleChanged {
		t := s.title
		f.Title = &t
		s.titleChanged = false
	}
	s.allDirty, s.anyDirty = false, false
	s.sent = sentState{x: s.cur.x, y: cy, visible: visible, style: s.modes.CursorStyle,
		blink: s.modes.CursorBlink, any: true}
	return f
}

// Invalidate força o próximo frame a trazer a tela inteira e a paleta
// (front novo depois de recarregar).
func (s *Screen) Invalidate() {
	s.mu.Lock()
	s.sent = sentState{}
	s.gfxSent = nil
	s.markAll()
	s.mu.Unlock()
}
