package screen

import (
	"bytes"
	"image/png"

	"github.com/chmenegatti/glazeminal/internal/sixel"
)

// maxSixelSide limita largura e altura de uma imagem Sixel (XTSMGRAPHICS).
const maxSixelSide = 4096

// sixel decodifica uma DCS q e põe a imagem no cursor (ou no canto, com
// DECSDM). Dado inválido ou vazio: nada.
func (s *Screen) sixel(p2 int, data []byte) {
	if s.o.Gfx == nil {
		return
	}
	m, err := sixel.Decode(p2, data, maxSixelSide, maxSixelSide)
	if err != nil {
		return
	}
	var b bytes.Buffer
	if png.Encode(&b, m) != nil {
		return
	}
	cw, ch := s.cellPx()
	w, h := m.Bounds().Dx(), m.Bounds().Dy()
	key := s.o.Gfx.Put(b.Bytes(), "image/png")
	if s.modes.SixelDisplay {
		cur := s.cur
		s.cur.x, s.cur.y = 0, 0
		s.placeGfx(key, ceilDiv(w, cw), ceilDiv(h, ch), 0, 0, 0, gfxCursorNone)
		s.cur = cur
		return
	}
	s.placeGfx(key, ceilDiv(w, cw), ceilDiv(h, ch), 0, 0, 0, gfxCursorBelow)
}
