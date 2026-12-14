package screen

// decGraphics é o DEC Special Graphics (ESC ( 0), de 0x5f a 0x7e: linhas
// e símbolos usados por ncurses (ACS), mc, dialog e vttest.
var decGraphics = [32]rune{
	' ', '◆', '▒', '␉', '␌', '␍', '␊', '°', '±', '␤', '␋', '┘', '┐', '┌', '└', '┼',
	'⎺', '⎻', '─', '⎼', '⎽', '├', '┤', '┴', '┬', '│', '≤', '≥', 'π', '≠', '£', '·',
}

// Conjuntos em charset[G]: 0 = ASCII, '0' = DEC Special Graphics,
// 'A' = British (94), 'L' = Latin-1 suplementar (96, ESC - A etc.).

// glSet devolve o conjunto em GL.
func (s *Screen) glSet() byte { return s.cur.charset[s.cur.gl&3] }

func mapGraphics(r rune) rune {
	if r >= 0x5f && r <= 0x7e {
		return decGraphics[r-0x5f]
	}
	return r
}

// mapCharset traduz um byte ASCII imprimível pelo conjunto em GL.
func mapCharset(set byte, c byte) rune {
	switch set {
	case '0':
		return mapGraphics(rune(c))
	case 'A':
		if c == '#' {
			return '£'
		}
	case 'L':
		return rune(c) + 0x80 // 0x20..0x7f → 0xa0..0xff
	}
	return rune(c)
}

// designate trata ESC ( ) * + <final> (conjuntos de 94) e ESC - . / <final>
// (conjuntos de 96, G1..G3). Finais desconhecidos valem como ASCII.
func (s *Screen) designate(inter, final byte) bool {
	if i, ok := map[byte]int{'(': 0, ')': 1, '*': 2, '+': 3}[inter]; ok {
		switch final {
		case '0', 'A':
			s.cur.charset[i] = final
		default:
			s.cur.charset[i] = 0
		}
		return true
	}
	if i, ok := map[byte]int{'-': 1, '.': 2, '/': 3}[inter]; ok {
		s.cur.charset[i] = 0
		if final == 'A' {
			s.cur.charset[i] = 'L'
		}
		return true
	}
	return false
}
