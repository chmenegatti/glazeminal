package screen

import (
	"fmt"
	"strings"
)

// Dump devolve a tela visível como texto: linhas sem espaços à direita,
// sem linhas vazias no fim, e a posição do cursor. Usado nos golden tests.
func (s *Screen) Dump() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows := make([]string, s.rows)
	for y := range s.rows {
		l := s.visibleLine(y)
		var b strings.Builder
		for x := range l.Cells {
			c := &l.Cells[x]
			if c.Attr&WideTail != 0 {
				continue
			}
			b.WriteString(s.cellText(c))
		}
		rows[y] = strings.TrimRight(b.String(), " ")
	}
	n := len(rows)
	for n > 0 && rows[n-1] == "" {
		n--
	}
	return strings.Join(rows[:n], "\n") + fmt.Sprintf("\ncursor=%d,%d", s.cur.x, s.cur.y)
}

// DumpPrompts é Dump com "> " na frente das linhas marcadas como prompt
// (OSC 133;A) e "  " nas outras, sem a linha do cursor.
func (s *Screen) DumpPrompts() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows := make([]string, s.rows)
	for y := range s.rows {
		l := s.visibleLine(y)
		var b strings.Builder
		for x := range l.Cells {
			c := &l.Cells[x]
			if c.Attr&WideTail != 0 {
				continue
			}
			b.WriteString(s.cellText(c))
		}
		mark := "  "
		if l.Prompt {
			mark = "> "
		}
		rows[y] = mark + strings.TrimRight(b.String(), " ")
	}
	return strings.Join(rows, "\n")
}

// DumpAttrs mostra cada célula com atributos não padrão como
// "texto[atributos]". Células padrão aparecem só como texto.
func (s *Screen) DumpAttrs() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows := make([]string, s.rows)
	for y, l := range s.lines {
		var b strings.Builder
		for x := range l.Cells {
			c := &l.Cells[x]
			if c.Attr&WideTail != 0 {
				continue
			}
			b.WriteString(s.cellText(c))
			if a := attrString(c); a != "" {
				b.WriteString("[" + a + "]")
			}
		}
		rows[y] = strings.TrimRight(b.String(), " ")
	}
	n := len(rows)
	for n > 0 && rows[n-1] == "" {
		n--
	}
	return strings.Join(rows[:n], "\n")
}

func colorString(c Color) string {
	switch c.Kind() {
	case ColorIndexed:
		return fmt.Sprintf("1:%d", c.Index())
	case ColorRGB:
		r, g, b := c.RGB()
		return fmt.Sprintf("2:%02x%02x%02x", r, g, b)
	}
	return ""
}

func attrString(c *Cell) string {
	var p []string
	flags := []struct {
		a Attr
		n string
	}{{Bold, "b"}, {Dim, "dim"}, {Italic, "i"}, {Blink, "blink"}, {Inverse, "inv"},
		{Invisible, "hide"}, {Strike, "s"}, {Overline, "o"}}
	for _, f := range flags {
		if c.Attr&f.a != 0 {
			p = append(p, f.n)
		}
	}
	if u := c.Attr.Underline(); u != 0 {
		p = append(p, fmt.Sprintf("ul=%d", u>>ulShift))
	}
	if !c.FG.IsDefault() {
		p = append(p, "fg="+colorString(c.FG))
	}
	if !c.BG.IsDefault() {
		p = append(p, "bg="+colorString(c.BG))
	}
	if !c.UL.IsDefault() {
		p = append(p, "ulc="+colorString(c.UL))
	}
	if c.Link != 0 {
		p = append(p, fmt.Sprintf("link=%d", c.Link))
	}
	return strings.Join(p, ",")
}
