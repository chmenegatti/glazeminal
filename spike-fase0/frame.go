package main

import "encoding/binary"

// Formato do frame (little endian):
//
//	'F' u8 | seq u32 | cols u16 | rows u16 | cx u16 | cy u16 | cursorShow u8 | n u16
//	n × ( y u16 | cols × ( rune u32 | fg u32 | bg u32 | flags u8 ) )
const (
	frameHeader = 16
	cellBytes   = 13
)

// EncodeDirty devolve as linhas sujas como frame e limpa as marcas.
// Devolve nil se nada mudou.
func (s *Screen) EncodeDirty(seq uint32) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.anyDirty && s.cx == s.sentX && s.cy == s.sentY && s.cursorShow == s.sentShow {
		return nil
	}
	s.sentX, s.sentY, s.sentShow = s.cx, s.cy, s.cursorShow
	n := 0
	for _, d := range s.dirty {
		if d {
			n++
		}
	}
	buf := make([]byte, frameHeader+n*(2+s.cols*cellBytes))
	le := binary.LittleEndian
	buf[0] = 'F'
	le.PutUint32(buf[1:], seq)
	le.PutUint16(buf[5:], uint16(s.cols))
	le.PutUint16(buf[7:], uint16(s.rows))
	le.PutUint16(buf[9:], uint16(s.cx))
	le.PutUint16(buf[11:], uint16(s.cy))
	if s.cursorShow {
		buf[13] = 1
	}
	le.PutUint16(buf[14:], uint16(n))
	o := frameHeader
	for y, d := range s.dirty {
		if !d {
			continue
		}
		s.dirty[y] = false
		le.PutUint16(buf[o:], uint16(y))
		o += 2
		for _, c := range s.lines[y] {
			le.PutUint32(buf[o:], uint32(c.R))
			le.PutUint32(buf[o+4:], c.FG)
			le.PutUint32(buf[o+8:], c.BG)
			buf[o+12] = c.Fl
			o += cellBytes
		}
	}
	s.anyDirty = false
	return buf
}
