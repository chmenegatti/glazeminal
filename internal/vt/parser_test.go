package vt

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// recorder grava cada chamada do Handler como string, juntando corridas
// de Print/PrintASCII em "P(...)" para que entrada inteira e byte a byte
// produzam o mesmo registro.
type recorder struct {
	calls []string
	text  strings.Builder
}

func (r *recorder) flush() {
	if r.text.Len() > 0 {
		r.calls = append(r.calls, "P("+r.text.String()+")")
		r.text.Reset()
	}
}

func (r *recorder) add(s string) {
	r.flush()
	r.calls = append(r.calls, s)
}

func (r *recorder) Print(c rune)        { r.text.WriteRune(c) }
func (r *recorder) PrintASCII(b []byte) { r.text.Write(b) }
func (r *recorder) Execute(b byte)      { r.add(fmt.Sprintf("X(%02x)", b)) }
func (r *recorder) ESCDispatch(inter []byte, final byte) {
	r.add(fmt.Sprintf("ESC inter=%q final=%c", inter, final))
}
func (r *recorder) CSIDispatch(p *Params, priv byte, inter []byte, final byte) {
	r.add(fmt.Sprintf("CSI priv=%q inter=%q final=%c %s", priv, inter, final, paramString(p)))
}
func (r *recorder) OSCDispatch(data []byte) { r.add(fmt.Sprintf("OSC %q", data)) }
func (r *recorder) DCSDispatch(p *Params, priv byte, inter []byte, final byte, data []byte) {
	r.add(fmt.Sprintf("DCS priv=%q inter=%q final=%c %s data=%q", priv, inter, final, paramString(p), data))
}
func (r *recorder) APCDispatch(data []byte) { r.add(fmt.Sprintf("APC %q", data)) }

func paramString(p *Params) string {
	var parts []string
	for i := 0; i < p.Len(); i++ {
		v, ok := p.Raw(i)
		s := "_"
		if ok {
			s = fmt.Sprint(v)
		}
		if sub := p.Sub(i); len(sub) > 0 {
			s += fmt.Sprint(sub)
		}
		parts = append(parts, s)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func run(in string, byteByByte bool) []string {
	r := &recorder{}
	p := NewParser(r)
	if byteByByte {
		for i := 0; i < len(in); i++ {
			p.Write([]byte{in[i]})
		}
	} else {
		p.Write([]byte(in))
	}
	r.flush()
	return r.calls
}

func check(t *testing.T, in string, want ...string) {
	t.Helper()
	for _, bb := range []bool{false, true} {
		got := run(in, bb)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("entrada %q (byte a byte=%v):\n got  %q\n want %q", in, bb, got, want)
		}
	}
}

func TestCSIParams(t *testing.T) {
	check(t, "\x1b[1;38:2::10:20:30m",
		`CSI priv='\x00' inter="" final=m [1,38[2 0 10 20 30]]`)
	r := &recorder{}
	var got *Params
	h := &paramGrab{recorder: r, out: &got}
	NewParser(h).Write([]byte("\x1b[;5H"))
	if got.Get(0, 1) != 1 || got.Get(1, 1) != 5 {
		t.Fatalf("Get com padrão: %d %d", got.Get(0, 1), got.Get(1, 1))
	}
	if _, ok := got.Raw(0); ok {
		t.Fatalf("Raw(0) deveria ser ausente")
	}
}

type paramGrab struct {
	*recorder
	out **Params
}

func (g *paramGrab) CSIDispatch(p *Params, priv byte, inter []byte, final byte) {
	cp := *p
	*g.out = &cp
}

func TestPrivateAndIntermediate(t *testing.T) {
	check(t, "\x1b[?1049h", `CSI priv='?' inter="" final=h [1049]`)
	check(t, "\x1b[0 q", `CSI priv='\x00' inter=" " final=q [0]`)
	check(t, "\x1b(B", `ESC inter="(" final=B`)
	check(t, "\x1b7", `ESC inter="" final=7`)
}

func TestOSCTerminators(t *testing.T) {
	check(t, "\x1b]0;título\x07", `OSC "0;título"`)
	check(t, "\x1b]0;título\x1b\\", `OSC "0;título"`)
}

func TestDCSAndAPC(t *testing.T) {
	check(t, "\x1bP1$qm\x1b\\", `DCS priv='\x00' inter="$" final=q [1] data="m"`)
	check(t, "\x1b_Gf=24;AAAA\x1b\\", `APC "Gf=24;AAAA"`)
	check(t, "a\x1b^privado\x1b\\b", "P(ab)")
}

func TestUTF8AndInvalid(t *testing.T) {
	check(t, "ç\xff日", "P(ç�日)")
	check(t, "\xe6\x97a", "P(�a)") // sequência truncada
}

func TestC0AndC1(t *testing.T) {
	check(t, "a\r\nb", "P(a)", "X(0d)", "X(0a)", "P(b)")
	check(t, "\x1b[2\nA", "X(0a)", `CSI priv='\x00' inter="" final=A [2]`)
}

func TestCANAborts(t *testing.T) {
	check(t, "\x1b[12\x18A", "P(A)")
	check(t, "\x1b]0;x\x1aB", "P(B)")
}

func TestStringLimit(t *testing.T) {
	big := "\x1b]52;c;" + strings.Repeat("A", 2<<20) + "\x07"
	r := &limitRec{}
	NewParser(r).Write([]byte(big))
	if r.max > MaxStringLen {
		t.Fatalf("OSC com %d bytes passou do limite %d", r.max, MaxStringLen)
	}
}

type limitRec struct {
	recorder
	max int
}

func (l *limitRec) OSCDispatch(d []byte) {
	if len(d) > l.max {
		l.max = len(d)
	}
}

func TestTooManyParams(t *testing.T) {
	var got *Params
	h := &paramGrab{recorder: &recorder{}, out: &got}
	NewParser(h).Write([]byte("\x1b[" + strings.Repeat("1;", 100) + "1m"))
	if got == nil || got.Len() != MaxParams {
		t.Fatalf("Len = %v, want %d", got, MaxParams)
	}
}
