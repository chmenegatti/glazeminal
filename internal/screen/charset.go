package screen

// decGraphics é o DEC Special Graphics (ESC ( 0), de 0x5f a 0x7e: linhas
// e símbolos usados por ncurses (ACS), mc, dialog e vttest.
var decGraphics = [32]rune{
	' ', '◆', '▒', '␉', '␌', '␍', '␊', '°', '±', '␤', '␋', '┘', '┐', '┌', '└', '┼',
	'⎺', '⎻', '─', '⎼', '⎽', '├', '┤', '┴', '┬', '│', '≤', '≥', 'π', '≠', '£', '·',
}

// graphicsActive diz se o conjunto em GL é o DEC Special Graphics.
func (s *Screen) graphicsActive() bool { return s.cur.charset[s.cur.gl&3] == '0' }

func mapGraphics(r rune) rune {
	if r >= 0x5f && r <= 0x7e {
		return decGraphics[r-0x5f]
	}
	return r
}

// designate trata ESC ( ) * + <final>: G0..G3 recebem um conjunto.
// Só o DEC Special Graphics ('0') muda algo; o resto vale como ASCII.
func (s *Screen) designate(inter, final byte) bool {
	g := map[byte]int{'(': 0, ')': 1, '*': 2, '+': 3}
	i, ok := g[inter]
	if !ok {
		return false
	}
	if final == '0' {
		s.cur.charset[i] = '0'
	} else {
		s.cur.charset[i] = 0
	}
	return true
}
