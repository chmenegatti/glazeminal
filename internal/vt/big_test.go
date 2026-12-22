package vt

import (
	"bytes"
	"strings"
	"testing"
)

// sizes grava só o tamanho do que foi despachado.
type sizes struct {
	recorder
	osc, dcs, apc []int
	dcsFinal      []byte
}

func (s *sizes) OSCDispatch(d []byte) { s.osc = append(s.osc, len(d)) }
func (s *sizes) DCSDispatch(p *Params, priv byte, inter []byte, final byte, d []byte) {
	s.dcs = append(s.dcs, len(d))
	s.dcsFinal = append(s.dcsFinal, final)
}
func (s *sizes) APCDispatch(d []byte) { s.apc = append(s.apc, len(d)) }

const twoMiB = 2 << 20

func feed(t *testing.T, parts ...string) *sizes {
	t.Helper()
	s := &sizes{}
	p := NewParser(s)
	for _, x := range parts {
		p.Write([]byte(x))
	}
	return s
}

func TestBigOSC1337Passes(t *testing.T) {
	pre := "1337;File=inline=1:"
	s := feed(t, "\x1b]"+pre, strings.Repeat("A", twoMiB), "\x1b\\")
	if len(s.osc) != 1 || s.osc[0] != len(pre)+twoMiB {
		t.Fatalf("osc = %v", s.osc)
	}
}

func TestBigOSCOtherDropped(t *testing.T) {
	s := feed(t, "\x1b]2;", strings.Repeat("A", twoMiB), "\x1b\\")
	if len(s.osc) != 0 {
		t.Fatalf("osc = %v", s.osc)
	}
}

func TestBigSixelPasses(t *testing.T) {
	s := feed(t, "\x1bP0;1;q", strings.Repeat("?", twoMiB), "\x1b\\")
	if len(s.dcs) != 1 || s.dcs[0] != twoMiB || s.dcsFinal[0] != 'q' {
		t.Fatalf("dcs = %v", s.dcs)
	}
}

func TestBigDCSOtherDropped(t *testing.T) {
	s := feed(t, "\x1bP$q", strings.Repeat("?", twoMiB), "\x1b\\")
	if len(s.dcs) != 0 {
		t.Fatalf("dcs = %v", s.dcs)
	}
}

func TestBigAPCGraphicsPasses(t *testing.T) {
	s := feed(t, "\x1b_G", strings.Repeat("A", twoMiB), "\x1b\\")
	if len(s.apc) != 1 || s.apc[0] != 1+twoMiB {
		t.Fatalf("apc = %v", s.apc)
	}
}

func TestBigAPCOtherDropped(t *testing.T) {
	s := feed(t, "\x1b_X", strings.Repeat("A", twoMiB), "\x1b\\")
	if len(s.apc) != 0 {
		t.Fatalf("apc = %v", s.apc)
	}
}

func TestOver32MiBDropped(t *testing.T) {
	s := &sizes{}
	p := NewParser(s)
	p.Write([]byte("\x1b_G"))
	chunk := bytes.Repeat([]byte("A"), 1<<20)
	for range 33 {
		p.Write(chunk)
	}
	p.Write([]byte("\x1b\\ok"))
	s.flush()
	if len(s.apc) != 0 {
		t.Fatalf("apc = %v", s.apc)
	}
	if got := strings.Join(s.calls, " "); got != "P(ok)" {
		t.Fatalf("depois do ST: %q", got)
	}
}
