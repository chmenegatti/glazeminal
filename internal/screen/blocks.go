package screen

import "strings"

// Blocos por comando: a linha do prompt (OSC 133;A) guarda o estado do
// comando (Cmd, Exit) e a linha onde a saída começou (133;C) leva Output.

// firstAbs é a linha absoluta mais antiga ainda guardada.
func (s *Screen) firstAbs() int64 { return s.pushed - int64(s.sb.n) }

// lastAbs é a última linha absoluta da tela.
func (s *Screen) lastAbs() int64 { return s.pushed + int64(s.rows) - 1 }

// promptAbove acha o prompt mais próximo em abs ou acima (histórico incluso),
// sem passar de um clear (blockFloor).
func (s *Screen) promptAbove(abs int64) (int64, *Line) {
	for a := min(abs, s.lastAbs()); a >= max(s.firstAbs(), s.blockFloor); a-- {
		if l := s.lineAt(a); l != nil && l.Prompt {
			return a, l
		}
	}
	return 0, nil
}

// runningAbove acha o prompt cujo comando roda em abs ou acima, pulando
// prompts sem comando (133;A sem token, de um ssh com integração própria);
// para num comando já terminado ou num clear.
func (s *Screen) runningAbove(abs int64) (int64, *Line) {
	for a := min(abs, s.lastAbs()); a >= max(s.firstAbs(), s.blockFloor); a-- {
		l := s.lineAt(a)
		if l == nil || !l.Prompt {
			continue
		}
		switch l.Cmd {
		case CmdRunning:
			return a, l
		case CmdDone:
			return 0, nil
		}
	}
	return 0, nil
}

// markAbs suja a linha absoluta se ela está visível (sem mexer na seleção:
// mudou só a marca, não o texto).
func (s *Screen) markAbs(abs int64) {
	y := int(abs - s.absOfVisible(0))
	if y >= 0 && y < s.rows {
		s.dirty[y] = true
		s.anyDirty = true
	}
}

// exitByte cabe o código de saída num byte (fora de 0–255 vira 255).
func exitByte(n int) uint8 {
	if n < 0 || n > 255 {
		return 255
	}
	return uint8(n)
}

// OutputText devolve a saída do comando cujo bloco contém a linha visível
// row (prompt, comando ou saída); row < 0 = último comando terminado.
// ok=false quando não há comando ali. Linhas com wrap são juntadas; espaços
// e linhas vazias no fim, cortados.
func (s *Screen) OutputText(row int) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.modes.AltScreen {
		return "", false
	}
	var pa int64
	var p *Line
	if row < 0 {
		for a := s.lastAbs(); a >= s.firstAbs(); a-- {
			if l := s.lineAt(a); l != nil && l.Prompt && l.Cmd == CmdDone {
				pa, p = a, l
				break
			}
		}
	} else {
		pa, p = s.promptAbove(s.absOfVisible(min(row, s.rows-1)))
	}
	if p == nil || (p.Cmd != CmdRunning && p.Cmd != CmdDone) {
		return "", false
	}
	// fim do bloco: antes do próximo prompt, ou a linha do cursor
	end := s.pushed + int64(s.cur.y)
	for a := pa + 1; a <= s.lastAbs(); a++ {
		if l := s.lineAt(a); l != nil && l.Prompt {
			end = a - 1
			break
		}
	}
	start := int64(-1)
	for a := pa; a <= end; a++ {
		if l := s.lineAt(a); l != nil && l.Output {
			start = a
			break
		}
	}
	if start < 0 {
		return "", true // comando que não chegou a mandar 133;C na saída
	}
	var out strings.Builder
	for a := start; a <= end; a++ {
		l := s.lineAt(a)
		if l == nil {
			continue
		}
		seg := s.segment(l, 0, s.cols-1)
		if l.Wrapped && a != end {
			out.WriteString(seg)
			continue
		}
		out.WriteString(strings.TrimRight(seg, " "))
		if a != end {
			out.WriteByte('\n')
		}
	}
	return strings.TrimRight(out.String(), "\n"), true
}
