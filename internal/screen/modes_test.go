package screen

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

type replies struct{ b strings.Builder }

func (r *replies) take() string { s := r.b.String(); r.b.Reset(); return s }

func newWithReplies(cols, rows int) (*Screen, *replies) {
	r := &replies{}
	return New(cols, rows, Options{Reply: func(b []byte) { r.b.Write(b) }}), r
}

func TestAltScreen1049(t *testing.T) {
	s := New(10, 3, Options{})
	s.Write([]byte("main\x1b[?1049h"))
	if got := s.Dump(); got != "\ncursor=4,0" {
		t.Fatalf("tela alternativa deveria vir limpa: %q", got)
	}
	if !s.Modes().AltScreen {
		t.Fatal("AltScreen deveria estar ligado")
	}
	s.Write([]byte("\x1b[2;1HALT\x1b[?1049l"))
	if got := s.Dump(); got != "main\ncursor=4,0" {
		t.Fatalf("principal não restaurada: %q", got)
	}
}

func TestAltScreen47KeepsContent(t *testing.T) {
	s := New(10, 3, Options{})
	s.Write([]byte("\x1b[?47hX\x1b[?47l\x1b[?47h"))
	if got := s.Dump(); !strings.HasPrefix(got, "X") {
		t.Fatalf("modo 47 não deveria limpar: %q", got)
	}
}

func TestDECRQM(t *testing.T) {
	s, r := newWithReplies(10, 3)
	s.Write([]byte("\x1b[?2004$p"))
	if got := r.take(); got != "\x1b[?2004;2$y" {
		t.Fatalf("antes: %q", got)
	}
	s.Write([]byte("\x1b[?2004h\x1b[?2004$p"))
	if got := r.take(); got != "\x1b[?2004;1$y" {
		t.Fatalf("depois: %q", got)
	}
	s.Write([]byte("\x1b[?31337$p"))
	if got := r.take(); got != "\x1b[?31337;0$y" {
		t.Fatalf("desconhecido: %q", got)
	}
	s.Write([]byte("\x1b[4h\x1b[4$p"))
	if got := r.take(); got != "\x1b[4;1$y" {
		t.Fatalf("ANSI IRM: %q", got)
	}
}

func TestDSRWithOrigin(t *testing.T) {
	s, r := newWithReplies(10, 10)
	s.Write([]byte("\x1b[3;6r\x1b[?6h\x1b[2;3H\x1b[6n"))
	if got := r.take(); got != "\x1b[2;3R" {
		t.Fatalf("CPR com origin: %q", got)
	}
	s.Write([]byte("\x1b[5n"))
	if got := r.take(); got != "\x1b[0n" {
		t.Fatalf("DSR 5: %q", got)
	}
}

func TestDeviceAttributes(t *testing.T) {
	s, r := newWithReplies(10, 3)
	s.Write([]byte("\x1b[c"))
	if got := r.take(); got != "\x1b[?62;4;22;52c" {
		t.Fatalf("DA1: %q", got)
	}
	s.Write([]byte("\x1b[>c"))
	if got := r.take(); got != "\x1b[>1;10;0c" {
		t.Fatalf("DA2: %q", got)
	}
	s.Write([]byte("\x1b[=c"))
	if got := r.take(); got != "\x1bP!|00000000\x1b\\" {
		t.Fatalf("DA3: %q", got)
	}
}

func TestKittyStack(t *testing.T) {
	s, r := newWithReplies(10, 3)
	s.Write([]byte("\x1b[>1u\x1b[>3u\x1b[?u"))
	if got := r.take(); got != "\x1b[?3u" {
		t.Fatalf("topo: %q", got)
	}
	s.Write([]byte("\x1b[<u\x1b[?u"))
	if got := r.take(); got != "\x1b[?1u" {
		t.Fatalf("após pop: %q", got)
	}
	s.Write([]byte("\x1b[=8;2u"))
	if got := s.Modes().KittyFlags; got != 9 {
		t.Fatalf("modo 2 (or): %d", got)
	}
	s.Write([]byte("\x1b[?1049h\x1b[?u"))
	if got := r.take(); got != "\x1b[?0u" {
		t.Fatalf("tela alternativa tem pilha própria: %q", got)
	}
}

func TestXTVERSION(t *testing.T) {
	s, r := newWithReplies(10, 3)
	s.Write([]byte("\x1b[>q"))
	if got := r.take(); got != "\x1bP>|glazeminal "+Version+"\x1b\\" {
		t.Fatalf("XTVERSION: %q", got)
	}
}

func TestDECSCUSR(t *testing.T) {
	s := New(10, 3, Options{})
	s.Write([]byte("\x1b[6 q"))
	m := s.Modes()
	if m.CursorStyle != CursorBar || m.CursorBlink {
		t.Fatalf("6 = barra fixa: %+v", m)
	}
	s.Write([]byte("\x1b[3 q"))
	m = s.Modes()
	if m.CursorStyle != CursorUnderline || !m.CursorBlink {
		t.Fatalf("3 = sublinhado piscando: %+v", m)
	}
}

func TestMouseAndPasteModes(t *testing.T) {
	s := New(10, 3, Options{})
	s.Write([]byte("\x1b[?1003h\x1b[?1006h\x1b[?2004h\x1b[?1004h\x1b[?1h"))
	m := s.Modes()
	if m.Mouse != MouseAny || m.MouseEnc != EncSGR || !m.BracketedPaste || !m.FocusEvents || !m.AppCursor {
		t.Fatalf("modos: %+v", m)
	}
	s.Write([]byte("\x1b[?1003l\x1b[?1006l"))
	if m = s.Modes(); m.Mouse != MouseOff || m.MouseEnc != EncDefault {
		t.Fatalf("reset: %+v", m)
	}
}

func TestSyncTimeout(t *testing.T) {
	now := time.Unix(0, 0)
	s := New(10, 3, Options{Now: func() time.Time { return now }})
	s.Write([]byte("\x1b[?2026h"))
	if !s.Modes().SyncOutput {
		t.Fatal("sync deveria estar ativo")
	}
	now = now.Add(200 * time.Millisecond)
	if s.Modes().SyncOutput {
		t.Fatal("sync deveria expirar após 150 ms")
	}
}

func TestXTWINOPSSizeReports(t *testing.T) {
	s, r := newWithReplies(80, 25)
	s.Write([]byte("\x1b[18t"))
	if got := r.take(); got != "\x1b[8;25;80t" {
		t.Fatalf("18t: %q", got)
	}
	s.Write([]byte("\x1b[19t"))
	if got := r.take(); got != "\x1b[9;25;80t" {
		t.Fatalf("19t: %q", got)
	}
}

func TestXTWINOPSTitleStack(t *testing.T) {
	s := New(10, 2, Options{})
	s.Write([]byte("\x1b]2;um\x07\x1b[22;0t\x1b]2;dois\x07\x1b[23;0t"))
	if f := s.TakeFrame(); f.Title == nil || *f.Title != "um" {
		t.Fatalf("título depois do pop: %v", f.Title)
	}
}

func TestDECREQTPARM(t *testing.T) {
	s, r := newWithReplies(80, 24)
	s.Write([]byte("\x1b[x"))
	if got := r.take(); got != "\x1b[2;1;1;112;112;1;0x" {
		t.Fatalf("0x: %q", got)
	}
	s.Write([]byte("\x1b[1x"))
	if got := r.take(); got != "\x1b[3;1;1;112;112;1;0x" {
		t.Fatalf("1x: %q", got)
	}
}

func TestDECRQCRA(t *testing.T) {
	s, r := newWithReplies(10, 3)
	s.Write([]byte("AB\r\nC"))
	s.Write([]byte("\x1b[7;1;1;1;1;1*y")) // só a célula A
	if got := r.take(); got != "\x1bP7!~0041\x1b\\" {
		t.Fatalf("célula: %q", got)
	}
	s.Write([]byte("\x1b[8;1;1;1;2;2*y")) // A B C e um vazio (espaço)
	if got, want := r.take(), fmt.Sprintf("\x1bP8!~%04X\x1b\\", 'A'+'B'+'C'+' '); got != want {
		t.Fatalf("retângulo: %q, quero %q", got, want)
	}
	s.Write([]byte("\x1b[9*y")) // padrão: a tela inteira
	if got, want := r.take(), fmt.Sprintf("\x1bP9!~%04X\x1b\\", 'A'+'B'+'C'+27*' '); got != want {
		t.Fatalf("tela: %q, quero %q", got, want)
	}
}

func TestDECID(t *testing.T) {
	s, r := newWithReplies(10, 3)
	s.Write([]byte("\x1bZ"))
	if got := r.take(); got != "\x1b[?62;4;22;52c" {
		t.Fatalf("DECID: %q", got)
	}
}

func TestResizeInAlt47KeepsMainCursor(t *testing.T) {
	s := New(20, 10, Options{})
	for i := 1; i <= 30; i++ {
		fmt.Fprintf(s, "linha%02d", i)
		if i < 30 {
			s.Write([]byte("\r\n"))
		}
	}
	// 1049 deixa um altCursor velho em (0,0); o cursor volta ao fim
	s.Write([]byte("\x1b[H\x1b[?1049h\x1b[?1049l\x1b[10;8H\x1b[?47h"))
	s.Resize(20, 5)
	s.Write([]byte("\x1b[?47l"))
	if got := s.Dump(); !strings.Contains(got, "linha30") {
		t.Fatalf("última linha sumiu da principal: %q", got)
	}
}

func TestAltScreenClearsSelection(t *testing.T) {
	for _, seq := range []string{"\x1b[?1049h", "\x1b[?47h", "\x1b[?1047h"} {
		s := New(20, 5, Options{})
		s.Write([]byte("palavra"))
		s.SelectStart(Point{Col: 1, Row: 0}, SelWord)
		if s.SelectionText() == "" {
			t.Fatal("seleção não começou")
		}
		s.Write([]byte(seq))
		if got := s.SelectionText(); got != "" {
			t.Fatalf("%q: seleção sobreviveu à troca de tela: %q", seq, got)
		}
		s.SelectStart(Point{Col: 1, Row: 0}, SelChar)
		s.SelectExtend(Point{Col: 3, Row: 0})
		s.Write([]byte("\x1b[?1049l\x1b[?47l\x1b[?1047l"))
		if got := s.SelectionText(); got != "" {
			t.Fatalf("%q: seleção sobreviveu à volta: %q", seq, got)
		}
	}
}

func TestSyncDeadline(t *testing.T) {
	now := time.Unix(1000, 0)
	s := New(10, 3, Options{Now: func() time.Time { return now }})
	if _, ok := s.SyncDeadline(); ok {
		t.Fatal("sem 2026 não deveria haver prazo")
	}
	s.Write([]byte("\x1b[?2026h"))
	d, ok := s.SyncDeadline()
	if !ok || !d.Equal(now.Add(150*time.Millisecond)) {
		t.Fatalf("prazo = %v, %v", d, ok)
	}
	s.Write([]byte("\x1b[?2026l"))
	if _, ok := s.SyncDeadline(); ok {
		t.Fatal("2026 desligado ainda tem prazo")
	}
}
