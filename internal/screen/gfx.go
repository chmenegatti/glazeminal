package screen

import (
	"fmt"
	"html"
)

// GfxStore guarda os bytes das imagens da saída (media.Store na janela).
type GfxStore interface {
	Put(data []byte, mime string) string
	Has(key string) bool
	Get(key string) []byte // nil se não houver
	Drop(key string)
}

// GfxRef é uma fatia de imagem numa linha: a linha Row da posição ID,
// começando na coluna X da tela e mostrando as colunas C0..C0+N-1 da imagem.
// As fatias moram nas linhas, então andam com elas (rolagem, margens,
// histórico, reflow) sem código especial.
type GfxRef struct {
	ID  uint32
	Row uint16
	X   uint16
	C0  uint16
	N   uint16
}

// GfxDef descreve uma posição: a imagem (chave no GfxStore) desenhada em
// Cols×Rows células, deslocada OffX/OffY px dentro da primeira célula.
type GfxDef struct {
	ID         uint32
	Key        string
	Cols, Rows uint16
	OffX, OffY uint8
	Stretch    bool  // estica para a caixa; senão cabe nela sem distorcer
	Kind       uint8 // GfxImage, GfxVideo, GfxAudio, GfxHTML
	Z          int32
}

// gfxCursor diz onde o cursor fica depois de colocar uma imagem.
type gfxCursor uint8

const (
	gfxCursorNone  gfxCursor = iota // não se move (Kitty C=1, DECSDM)
	gfxCursorBelow                  // linha seguinte à imagem, coluna inicial (Sixel)
	gfxCursorRight                  // última linha da imagem, logo à direita (Kitty, iTerm2)
)

// maxGfxDefs: acima disso, posições que não estão em linha nenhuma saem.
const maxGfxDefs = 4096

// maxGfxPerLine limita as fatias de uma linha (o Kitty empilha posições na
// mesma célula); a mais antiga sai. Mantém o frame dentro dos contadores u16.
const maxGfxPerLine = 64

const defaultCellW, defaultCellH = 8, 16

// SetCellPx informa o tamanho da célula em px (vem do front).
func (s *Screen) SetCellPx(w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	s.mu.Lock()
	s.cellW, s.cellH = w, h
	s.mu.Unlock()
}

// CellPx devolve o tamanho da célula em px (8×16 até o front informar).
func (s *Screen) CellPx() (w, h int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cellPx()
}

func (s *Screen) cellPx() (int, int) {
	if s.cellW <= 0 || s.cellH <= 0 {
		return defaultCellW, defaultCellH
	}
	return s.cellW, s.cellH
}

// placeGfx põe a imagem key em cols×rows células a partir do cursor e
// devolve o id da posição.
func (s *Screen) placeGfx(key string, cols, rows int, z int32, offX, offY uint8, mode gfxCursor) uint32 {
	cols, rows = max(cols, 1), max(rows, 1)
	s.gfxNext++
	id := s.gfxNext
	if s.gfxDefs == nil {
		s.gfxDefs = map[uint32]GfxDef{}
	}
	if len(s.gfxDefs) >= max(maxGfxDefs, s.gfxPruneAt) {
		s.pruneGfxDefs()
		// próxima poda quando dobrar o que sobrou: custo amortizado
		s.gfxPruneAt = 2 * len(s.gfxDefs)
	}
	s.gfxDefs[id] = GfxDef{ID: id, Key: key, Cols: uint16(min(cols, 0xffff)), Rows: uint16(min(rows, 0xffff)), OffX: offX, OffY: offY, Z: z}
	x0, y := s.cur.x, s.cur.y
	n := cols // largura inteira: o frame corta na tela (reflow pode alargar de novo)
	for k := 0; k < rows; k++ {
		l := s.lines[y]
		if len(l.Gfx) >= maxGfxPerLine {
			l.Gfx = append(l.Gfx[:0], l.Gfx[1:]...)
		}
		l.Gfx = append(l.Gfx, GfxRef{ID: id, Row: uint16(k), X: uint16(x0), N: uint16(n)})
		s.mark(y)
		if k == rows-1 {
			break
		}
		if mode == gfxCursorNone {
			if y++; y >= s.rows {
				break
			}
			continue
		}
		if y != s.bot && y == s.rows-1 {
			break // abaixo da região de rolagem, na última linha: o resto fica fora da tela
		}
		s.index()
		y = s.cur.y
	}
	switch mode {
	case gfxCursorBelow:
		s.index()
		s.cur.x = x0
	case gfxCursorRight:
		s.cur.x = min(x0+cols, s.cols-1)
	}
	// imagem até a última coluna: o próximo caractere vai para a linha de
	// baixo, como depois de texto, em vez de cobrir a imagem
	s.cur.wrapNext = mode == gfxCursorRight && x0+cols >= s.cols && s.modes.AutoWrap
	s.lastOK = false
	return id
}

// placeholderGfx põe no cursor um quadro cinza com o texto (imagem que não
// pôde ser mostrada).
func (s *Screen) placeholderGfx(text string) {
	if s.o.Gfx == nil {
		return
	}
	cw, ch := s.cellPx()
	w, h := 20*cw, 3*ch
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d"><rect width="100%%" height="100%%" fill="#444"/>`+
		`<text x="50%%" y="50%%" fill="#ddd" font-family="sans-serif" font-size="%d" text-anchor="middle" dominant-baseline="middle">%s</text></svg>`,
		w, h, ch*3/4, html.EscapeString(text))
	key := s.o.Gfx.Put([]byte(svg), "image/svg+xml")
	s.placeGfx(key, 20, 3, 0, 0, 0, gfxCursorBelow)
}

// eachLine chama fn para cada linha guardada: histórico, tela e a outra tela.
func (s *Screen) eachLine(fn func(*Line)) {
	for i := 0; i < s.sb.n; i++ {
		fn(s.sb.at(i))
	}
	for _, l := range s.lines {
		fn(l)
	}
	other := s.altLines
	if s.modes.AltScreen {
		other = s.mainLines
	}
	for _, l := range other {
		fn(l)
	}
}

// dropGfx tira as fatias que casam com match (tela, histórico e a outra tela).
func (s *Screen) dropGfx(match func(GfxRef) bool) {
	s.eachLine(func(l *Line) {
		if len(l.Gfx) == 0 {
			return
		}
		keep := l.Gfx[:0]
		for _, r := range l.Gfx {
			if !match(r) {
				keep = append(keep, r)
			}
		}
		if len(keep) == 0 {
			keep = nil
		}
		l.Gfx = keep
	})
	s.markAll()
}

// pruneGfxDefs esquece as posições que não estão em linha nenhuma.
func (s *Screen) pruneGfxDefs() {
	s.gfxPrunes++
	used := map[uint32]bool{}
	s.eachLine(func(l *Line) {
		for _, r := range l.Gfx {
			used[r.ID] = true
		}
	})
	for _, id := range s.kgfx.virtual { // posições virtuais não moram em linhas
		used[id] = true
	}
	for id := range s.gfxDefs {
		if !used[id] {
			delete(s.gfxDefs, id)
			delete(s.gfxSent, id)
			delete(s.kgfx.defImg, id)
		}
	}
	for pk, id := range s.kgfx.place {
		if !used[id] {
			delete(s.kgfx.place, pk)
		}
	}
}

// gfxForFrame copia as fatias da linha e junta as definições ainda não
// enviadas ao front.
func (s *Screen) gfxForFrame(l *Line, f *Frame) []GfxRef {
	if len(l.Gfx) == 0 {
		return nil
	}
	out := clipGfx(l.Gfx, s.cols)
	for _, r := range out {
		s.noteDef(r.ID, f)
	}
	return out
}

// noteDef põe no frame a definição id, se o front ainda não a tem.
// noteDef põe a definição no frame (uma vez por frame). Vai com toda linha
// enviada que a usa: o front só guarda as definições em uso.
func (s *Screen) noteDef(id uint32, f *Frame) {
	if s.gfxSent[id] {
		return
	}
	if d, ok := s.gfxDefs[id]; ok {
		if s.gfxSent == nil {
			s.gfxSent = map[uint32]bool{}
		}
		s.gfxSent[id] = true
		f.GfxDefs = append(f.GfxDefs, d)
	}
}

// cutGfx tira as colunas [a, b) das fatias de Sixel e iTerm2 da linha (texto
// ou apagamento por cima, como nos outros terminais; yazi e chafa limpam a
// prévia assim). Fatias do Kitty ficam: no protocolo, o texto não apaga.
func (s *Screen) cutGfx(l *Line, a, b int) {
	if len(l.Gfx) == 0 || a >= b {
		return
	}
	var out []GfxRef
	changed := false
	for _, r := range l.Gfx {
		x0, x1 := int(r.X), int(r.X)+int(r.N)
		if _, kitty := s.kgfx.defImg[r.ID]; kitty || s.gfxDefs[r.ID].Kind != GfxImage || b <= x0 || a >= x1 {
			out = append(out, r)
			continue
		}
		changed = true
		if a > x0 { // sobra à esquerda
			left := r
			left.N = uint16(a - x0)
			out = append(out, left)
		}
		if b < x1 { // sobra à direita
			right := r
			right.X = uint16(b)
			right.C0 = r.C0 + uint16(b-x0)
			right.N = uint16(x1 - b)
			out = append(out, right)
		}
	}
	if changed {
		l.Gfx = out
	}
}

// stretchGfx marca a posição para esticar até a caixa (sem manter a proporção).
func (s *Screen) stretchGfx(id uint32) {
	if d, ok := s.gfxDefs[id]; ok {
		d.Stretch = true
		s.gfxDefs[id] = d
	}
}
