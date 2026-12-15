package screen

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func filterCmd(ev []Event) []Event {
	var out []Event
	for _, e := range ev {
		switch e.(type) {
		case EvCommandStart, EvCommandEnd:
			out = append(out, e)
		}
	}
	return out
}

func (s *Screen) lineAtTop() *Line { return s.lineAt(s.absOfVisible(0)) }

func TestOSC133MarksPromptLine(t *testing.T) {
	s := New(20, 5, Options{})
	s.Write([]byte("saida\r\n\x1b]133;A\x07$ "))
	if s.lines[0].Prompt || !s.lines[1].Prompt {
		t.Fatal("marca na linha errada")
	}
}

func TestOSC133Events(t *testing.T) {
	var ev []Event
	s := New(20, 5, Options{Event: func(e Event) { ev = append(ev, e) }})
	s.Write([]byte("\x1b]133;B\x07\x1b]133;C\x07x\x1b]133;D;3\x07\x1b]133;C\x07\x1b]133;D\x07"))
	want := []Event{EvCommandStart{}, EvCommandEnd{Exit: 3}, EvCommandStart{}, EvCommandEnd{Exit: 0}}
	if got := filterCmd(ev); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestJumpPrompt(t *testing.T) {
	s := New(20, 5, Options{Scrollback: 1000})
	for i := range 3 {
		s.Write([]byte("\x1b]133;A\x07$ cmd\r\n"))
		for j := range 30 {
			fmt.Fprintf(s, "%d-%d\r\n", i, j)
		}
	}
	if !s.JumpPrompt(-1) || !s.lineAtTop().Prompt {
		t.Fatal("anterior")
	}
	top := s.Viewport()
	if !s.JumpPrompt(-1) || s.Viewport() <= top || !s.lineAtTop().Prompt {
		t.Fatal("anterior de novo")
	}
	if !s.JumpPrompt(+1) || s.Viewport() != top {
		t.Fatalf("próximo: %d, queria %d", s.Viewport(), top)
	}
	for s.JumpPrompt(-1) {
	}
	if s.lineAtTop() != s.lineAt(s.pushed-int64(s.sb.n)) {
		t.Fatal("deveria parar no primeiro prompt")
	}
}

func TestPromptMarkSurvivesReflow(t *testing.T) {
	s := New(20, 5, Options{})
	s.Write([]byte("\x1b]133;A\x07$ " + strings.Repeat("x", 30)))
	s.Resize(10, 5)
	s.Resize(40, 5)
	n := 0
	for _, l := range s.lines {
		if l.Prompt {
			n++
		}
	}
	for i := 0; i < s.sb.n; i++ {
		if s.sb.at(i).Prompt {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d marcas", n)
	}
}

func TestRecycledLineLosesPrompt(t *testing.T) {
	s := New(20, 3, Options{Scrollback: 2})
	s.Write([]byte("\x1b]133;A\x07$\r\n"))
	for range 20 {
		s.Write([]byte("x\r\n"))
	}
	for _, l := range s.lines {
		if l.Prompt {
			t.Fatal("linha reaproveitada manteve a marca")
		}
	}
}

func TestOSC133Token(t *testing.T) {
	var ev []Event
	s := New(20, 3, Options{Event: func(e Event) { ev = append(ev, e) }})
	s.Write([]byte("\x1b]133;C;glz=ab\x07\x1b]133;D;3;glz=ab\x07\x1b]133;C\x07\x1b]133;D;1\x07"))
	want := []Event{EvCommandStart{Token: "ab"}, EvCommandEnd{Exit: 3, Token: "ab"}, EvCommandStart{}, EvCommandEnd{Exit: 1}}
	var got []Event
	for _, e := range ev {
		switch e.(type) {
		case EvCommandStart, EvCommandEnd:
			got = append(got, e)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
}

const blockSample = "\x1b]133;A\x07$ ls\r\n\x1b]133;C\x07a\r\nb\r\n\x1b]133;D;2\x07\x1b]133;A\x07$ "

func TestBlockStates(t *testing.T) {
	s := New(20, 6, Options{})
	s.Write([]byte(blockSample))
	if l := s.lines[0]; l.Cmd != CmdDone || l.Exit != 2 {
		t.Fatalf("prompt: cmd %d exit %d", l.Cmd, l.Exit)
	}
	if !s.lines[1].Output {
		t.Fatal("início da saída sem marca")
	}
	if s.lines[3].Cmd != CmdIdle {
		t.Fatalf("prompt novo: %d", s.lines[3].Cmd)
	}
}

func TestBlockEmptyEnterNoState(t *testing.T) {
	s := New(20, 5, Options{})
	s.Write([]byte("\x1b]133;A\x07$ \r\n\x1b]133;D;0\x07\x1b]133;A\x07$ "))
	if s.lines[0].Cmd != CmdIdle {
		t.Fatalf("Enter vazio virou %d", s.lines[0].Cmd)
	}
}

func TestBlockEndAfterScrollback(t *testing.T) {
	s := New(20, 3, Options{Scrollback: 100})
	s.Write([]byte("\x1b]133;A\x07$ seq\r\n\x1b]133;C\x07"))
	for i := range 10 {
		fmt.Fprintf(s, "%d\r\n", i)
	}
	s.Write([]byte("\x1b]133;D;1\x07"))
	if l := s.lineAt(0); !l.Prompt || l.Cmd != CmdDone || l.Exit != 1 {
		t.Fatalf("prompt no histórico: %+v", l.Cmd)
	}
}

func TestBlockMarksSurviveReflow(t *testing.T) {
	s := New(20, 6, Options{})
	s.Write([]byte("\x1b]133;A\x07$ " + strings.Repeat("x", 30) + "\r\n\x1b]133;C\x07out\r\n\x1b]133;D;0\x07"))
	s.Resize(50, 6)
	s.Resize(20, 6)
	var done, out int
	for _, l := range s.lines {
		if l.Cmd == CmdDone && l.Exit == 0 && l.Prompt {
			done++
		}
		if l.Output {
			out++
		}
	}
	if done != 1 || out != 1 {
		t.Fatalf("done %d out %d", done, out)
	}
}

func TestBlockMarksResetOnRecycle(t *testing.T) {
	s := New(20, 3, Options{Scrollback: 2})
	for range 4 {
		s.Write([]byte("\x1b]133;A\x07$ x\r\n\x1b]133;C\x07o\r\n\x1b]133;D;0\x07"))
	}
	for range 6 {
		s.Write([]byte("plain\r\n"))
	}
	for i, l := range s.lines {
		if l.Cmd != CmdNone || l.Output || l.Prompt {
			t.Fatalf("linha %d herdou marca", i)
		}
	}
	s.Write([]byte(blockSample))
	s.Write([]byte("\x1bc"))
	for i, l := range s.lines {
		if l.Cmd != CmdNone || l.Output || l.Prompt {
			t.Fatalf("RIS: linha %d com marca", i)
		}
	}
}

func TestOutputText(t *testing.T) {
	s := New(20, 6, Options{})
	s.Write([]byte(blockSample))
	for _, row := range []int{1, 0, 2, -1} {
		if got, ok := s.OutputText(row); !ok || got != "a\nb" {
			t.Fatalf("row %d: %q %v", row, got, ok)
		}
	}
	e := New(20, 6, Options{})
	e.Write([]byte("\x1b]133;A\x07$ true\r\n\x1b]133;C\x07\x1b]133;D;0\x07\x1b]133;A\x07$ "))
	if got, ok := e.OutputText(0); !ok || got != "" {
		t.Fatalf("sem saída: %q %v", got, ok)
	}
	n := New(20, 6, Options{})
	n.Write([]byte("oi\r\n"))
	if got, ok := n.OutputText(0); ok || got != "" {
		t.Fatalf("sem marcas: %q %v", got, ok)
	}
}

func TestFrameCarriesMarks(t *testing.T) {
	s := New(20, 6, Options{})
	s.Write([]byte(blockSample))
	f := s.TakeFrame()
	if !f.Marks || f.Lines[0].Mark != 3 || f.Lines[0].Exit != 2 || f.Lines[1].Mark&4 == 0 {
		t.Fatalf("frame: marks %v l0 %d/%d l1 %d", f.Marks, f.Lines[0].Mark, f.Lines[0].Exit, f.Lines[1].Mark)
	}
	n := New(20, 6, Options{})
	n.Write([]byte("oi"))
	if n.TakeFrame().Marks {
		t.Fatal("sem 133 não tem marcas")
	}
}

func TestBlockMarksNeedToken(t *testing.T) {
	s := New(20, 6, Options{MarkToken: "k1"})
	// sem o token (um cat de arquivo): o prompt fica sem comando
	s.Write([]byte("\x1b]133;A\x07$ cat x\r\n\x1b]133;C\x07a\r\n\x1b]133;D;1\x07"))
	if s.lines[0].Cmd != CmdIdle || s.lines[1].Output {
		t.Fatalf("sem token: cmd %d output %v", s.lines[0].Cmd, s.lines[1].Output)
	}
	s.Write([]byte("\x1b]133;A\x07$ ls\r\n\x1b]133;C;glz=k1\x07b\r\n\x1b]133;D;0;glz=k1\x07"))
	if s.lines[2].Cmd != CmdDone || !s.lines[3].Output {
		t.Fatalf("com token: cmd %d output %v", s.lines[2].Cmd, s.lines[3].Output)
	}
}

// Ctrl+L (ESC[H ESC[2J) redesenha o prompt sem 133;A: o próximo comando não
// pode pegar um prompt antigo do histórico.
func TestBlockClearDoesNotAdoptOldPrompt(t *testing.T) {
	s := New(20, 3, Options{Scrollback: 100})
	s.Write([]byte("\x1b]133;A\x07$ \r\n"))
	for range 5 {
		s.Write([]byte("x\r\n"))
	}
	s.Write([]byte("\x1b[H\x1b[2J$ false\r\n\x1b]133;C\x07\x1b]133;D;1\x07"))
	if l := s.lineAt(0); !l.Prompt || l.Cmd != CmdIdle {
		t.Fatalf("prompt antigo virou %d", l.Cmd)
	}
}

// 133;A sem token no meio do comando (ssh para um host com integração
// própria): o D do nosso comando ainda acha o prompt que roda.
func TestBlockEndSkipsForeignPrompt(t *testing.T) {
	s := New(30, 8, Options{MarkToken: "k"})
	s.Write([]byte("\x1b]133;A\x07$ ssh h\r\n\x1b]133;C;glz=k\x07\x1b]133;A\x07remoto$ exit\r\n\x1b]133;D;0;glz=k\x07"))
	if l := s.lines[0]; l.Cmd != CmdDone || l.Exit != 0 {
		t.Fatalf("ssh ficou %d", l.Cmd)
	}
}
