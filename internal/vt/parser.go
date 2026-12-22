// Package vt é a máquina de estados que separa a saída do PTY em texto,
// controles e sequências, seguindo o parser DEC/ANSI de Paul Williams
// (vt100.net/emu/dec_ansi_parser). Não interpreta nada: chama o Handler.
package vt

import "unicode/utf8"

// MaxStringLen limita OSC, DCS e APC. Uma string maior é descartada inteira.
const MaxStringLen = 1 << 20

// MaxBigStringLen limita as sequências de imagem: DCS sixel (final q sem
// intermediário nem privado), APC do kitty (começa com G) e OSC 1337.
const MaxBigStringLen = 32 << 20

const maxInter = 2

// Handler recebe o que o parser reconhece. Slices só valem durante a chamada.
type Handler interface {
	Print(r rune)
	PrintASCII(b []byte)
	Execute(b byte)
	ESCDispatch(inter []byte, final byte)
	CSIDispatch(p *Params, priv byte, inter []byte, final byte)
	OSCDispatch(data []byte)
	DCSDispatch(p *Params, priv byte, inter []byte, final byte, data []byte)
	APCDispatch(data []byte)
}

type state uint8

const (
	sGround state = iota
	sEscape
	sEscInter
	sCSIEntry
	sCSIParam
	sCSIInter
	sCSIIgnore
	sOSC
	sDCSEntry
	sDCSParam
	sDCSInter
	sDCSPass
	sDCSIgnore
	sAPC
	sSOSPM
)

type Parser struct {
	h  Handler
	st state

	params Params
	priv   byte
	inter  [maxInter]byte
	ninter int
	interX bool // intermediários demais: sequência é ignorada

	str      []byte
	strOver  bool
	strBig   bool // a string atual é de imagem: limite MaxBigStringLen
	afterStr bool // o próximo '\\' após ESC fecha a string (ST)

	dcsFinal byte

	u8   [4]byte
	u8n  int
	u8sz int
}

func NewParser(h Handler) *Parser {
	return &Parser{h: h, str: make([]byte, 0, 256)}
}

func (p *Parser) clear() {
	p.params.reset()
	p.priv = 0
	p.ninter = 0
	p.interX = false
}

func (p *Parser) collect(b byte) {
	if p.ninter < maxInter {
		p.inter[p.ninter] = b
		p.ninter++
	} else {
		p.interX = true
	}
}

func (p *Parser) interSlice() []byte { return p.inter[:p.ninter] }

func (p *Parser) strStart() {
	if cap(p.str) > MaxStringLen { // não segura memória de uma imagem
		p.str = make([]byte, 0, 256)
	}
	p.str = p.str[:0]
	p.strOver = false
	p.strBig = false
}

func (p *Parser) strPut(b byte) {
	if p.strOver {
		return
	}
	limit := MaxStringLen
	if p.strBig {
		limit = MaxBigStringLen
	} else if len(p.str) >= MaxStringLen {
		limit = p.bigLimit()
	}
	if len(p.str) >= limit {
		p.strOver = true
		return
	}
	p.str = append(p.str, b)
}

// Write processa um pedaço da saída. Cortes em qualquer byte são seguros.
func (p *Parser) Write(b []byte) {
	for i := 0; i < len(b); i++ {
		c := b[i]
		if p.st == sGround && p.u8sz == 0 && c >= 0x20 && c < 0x7f {
			j := i + 1
			for j < len(b) && b[j] >= 0x20 && b[j] < 0x7f {
				j++
			}
			p.h.PrintASCII(b[i:j])
			i = j - 1
			continue
		}
		p.step(c)
	}
}

// anywhere trata bytes que valem em quase todo estado. Devolve true se consumiu.
func (p *Parser) anywhere(c byte) bool {
	switch c {
	case 0x18, 0x1a: // CAN, SUB: aborta
		p.st = sGround
		return true
	case 0x1b:
		p.st = sEscape
		p.clear()
		return true
	}
	return false
}

func (p *Parser) step(c byte) {
	// UTF-8 pendente no ground
	if p.st == sGround && p.u8sz > 0 {
		if c&0xC0 == 0x80 {
			p.u8[p.u8n] = c
			p.u8n++
			if p.u8n == p.u8sz {
				r, _ := utf8.DecodeRune(p.u8[:p.u8n])
				p.u8sz, p.u8n = 0, 0
				p.h.Print(r)
			}
			return
		}
		p.u8sz, p.u8n = 0, 0
		p.h.Print(utf8.RuneError)
		// reprocessa c normalmente
	}

	switch p.st {
	case sOSC, sDCSPass, sDCSIgnore, sAPC, sSOSPM:
		p.stringByte(c)
		return
	}

	if p.anywhere(c) {
		return
	}

	if c < 0x20 {
		p.h.Execute(c)
		return
	}
	if c == 0x7f {
		return
	}

	switch p.st {
	case sGround:
		p.ground(c)
	case sEscape:
		p.escape(c)
	case sEscInter:
		switch {
		case c < 0x30:
			p.collect(c)
		default:
			p.escDispatch(c)
		}
	case sCSIEntry, sCSIParam:
		p.csiParam(c)
	case sCSIInter:
		switch {
		case c < 0x30:
			p.collect(c)
		case c < 0x40:
			p.st = sCSIIgnore
		default:
			p.csiDispatch(c)
		}
	case sCSIIgnore:
		if c >= 0x40 {
			p.st = sGround
		}
	case sDCSEntry, sDCSParam:
		p.dcsParam(c)
	case sDCSInter:
		switch {
		case c < 0x30:
			p.collect(c)
		case c < 0x40:
			p.st = sDCSIgnore
		default:
			p.dcsHook(c)
		}
	}
}

func (p *Parser) ground(c byte) {
	switch {
	case c < 0x80:
		p.h.Print(rune(c))
	case c >= 0xC2 && c < 0xE0:
		p.u8[0], p.u8n, p.u8sz = c, 1, 2
	case c >= 0xE0 && c < 0xF0:
		p.u8[0], p.u8n, p.u8sz = c, 1, 3
	case c >= 0xF0 && c < 0xF5:
		p.u8[0], p.u8n, p.u8sz = c, 1, 4
	default: // continuação solta ou byte inválido
		p.h.Print(utf8.RuneError)
	}
}

func (p *Parser) escape(c byte) {
	switch {
	case c < 0x30:
		p.collect(c)
		p.st = sEscInter
	case c == '[':
		p.st = sCSIEntry
	case c == ']':
		p.st = sOSC
		p.strStart()
	case c == 'P':
		p.st = sDCSEntry
	case c == '_':
		p.st = sAPC
		p.strStart()
	case c == 'X' || c == '^':
		p.st = sSOSPM
	case c == '\\' && p.afterStr: // ST que fecha uma string já despachada
		p.st = sGround
	default:
		p.escDispatch(c)
	}
	p.afterStr = false
}

func (p *Parser) escDispatch(c byte) {
	p.st = sGround
	if !p.interX {
		p.h.ESCDispatch(p.interSlice(), c)
	}
}

func (p *Parser) csiParam(c byte) {
	switch {
	case c >= '0' && c <= '9':
		p.params.digit(c)
		p.st = sCSIParam
	case c == ';' || c == ':':
		p.params.sep(c == ':')
		p.st = sCSIParam
	case c >= 0x3c && c <= 0x3f:
		if p.st == sCSIEntry {
			p.priv = c
			p.st = sCSIParam
		} else {
			p.st = sCSIIgnore
		}
	case c < 0x30:
		p.collect(c)
		p.st = sCSIInter
	default:
		p.csiDispatch(c)
	}
}

func (p *Parser) csiDispatch(c byte) {
	p.st = sGround
	if p.interX {
		return
	}
	p.params.finish()
	p.h.CSIDispatch(&p.params, p.priv, p.interSlice(), c)
}

func (p *Parser) dcsParam(c byte) {
	switch {
	case c >= '0' && c <= '9':
		p.params.digit(c)
		p.st = sDCSParam
	case c == ';' || c == ':':
		p.params.sep(c == ':')
		p.st = sDCSParam
	case c >= 0x3c && c <= 0x3f:
		if p.st == sDCSEntry {
			p.priv = c
			p.st = sDCSParam
		} else {
			p.st = sDCSIgnore
		}
	case c < 0x30:
		p.collect(c)
		p.st = sDCSInter
	default:
		p.dcsHook(c)
	}
}

func (p *Parser) dcsHook(c byte) {
	if p.interX {
		p.st = sDCSIgnore
		return
	}
	p.params.finish()
	p.dcsFinal = c
	p.st = sDCSPass
	p.strStart()
	p.strBig = c == 'q' && p.ninter == 0 && p.priv == 0
}

// bigLimit decide, quando a string chega a MaxStringLen, se ela é de imagem.
func (p *Parser) bigLimit() int {
	switch {
	case p.st == sAPC && len(p.str) > 0 && p.str[0] == 'G',
		p.st == sOSC && len(p.str) >= 5 && string(p.str[:5]) == "1337;":
		p.strBig = true
		return MaxBigStringLen
	}
	return MaxStringLen
}

// stringByte trata bytes dentro de OSC, DCS, APC e SOS/PM.
func (p *Parser) stringByte(c byte) {
	switch c {
	case 0x18, 0x1a:
		p.st = sGround
		return
	case 0x1b:
		p.endString()
		p.st = sEscape
		p.clear()
		p.afterStr = true
		return
	case 0x07:
		if p.st == sOSC {
			p.endString()
			p.st = sGround
			return
		}
	}
	switch p.st {
	case sOSC, sAPC, sDCSPass:
		p.strPut(c)
	}
}

func (p *Parser) endString() {
	if p.strOver {
		return
	}
	switch p.st {
	case sOSC:
		p.h.OSCDispatch(p.str)
	case sAPC:
		p.h.APCDispatch(p.str)
	case sDCSPass:
		p.h.DCSDispatch(&p.params, p.priv, p.interSlice(), p.dcsFinal, p.str)
	}
}
