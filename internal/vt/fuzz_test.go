package vt

import (
	"bytes"
	"fmt"
	"testing"
)

type nopHandler struct{ maxStr int }

func (n *nopHandler) Print(rune)               {}
func (n *nopHandler) PrintASCII([]byte)        {}
func (n *nopHandler) Execute(byte)             {}
func (n *nopHandler) ESCDispatch([]byte, byte) {}
func (n *nopHandler) CSIDispatch(p *Params, _ byte, _ []byte, _ byte) {
	for i := 0; i < p.Len(); i++ {
		p.Get(i, 0)
		p.Sub(i)
	}
}
func (n *nopHandler) OSCDispatch(d []byte) { n.str(d) }
func (n *nopHandler) DCSDispatch(_ *Params, _ byte, _ []byte, _ byte, d []byte) {
	n.str(d)
}
func (n *nopHandler) APCDispatch(d []byte) { n.str(d) }
func (n *nopHandler) str(d []byte) {
	if len(d) > n.maxStr {
		n.maxStr = len(d)
	}
}

func FuzzParser(f *testing.F) {
	for _, s := range []string{
		"\x1b[1;38:2::10:20:30m", "\x1b[?1049h", "\x1b[0 q", "\x1b]0;título\x07",
		"\x1b]0;x\x1b\\", "ç\xff日", "\x1b[12\x18A", "\x1bP1$qm\x1b\\", "\x1b_Ga=T\x1b\\",
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		h := &nopHandler{}
		p := NewParser(h)
		p.Write(data)
		for i := range data { // byte a byte também
			p.Write(data[i : i+1])
		}
		if h.maxStr > MaxStringLen {
			t.Fatalf("string de %d bytes", h.maxStr)
		}
	})
}

func benchData() []byte {
	var b bytes.Buffer
	for i := 0; b.Len() < 8<<20; i++ {
		fmt.Fprintf(&b, "\x1b[3%d;1m%06d\x1b[0m lorem ipsum dolor sit amet, consectetur adipiscing elit %d\r\n", i%8, i, i*7)
	}
	return b.Bytes()
}

func BenchmarkParser(b *testing.B) {
	data := benchData()
	p := NewParser(&nopHandler{})
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for b.Loop() {
		p.Write(data)
	}
}
