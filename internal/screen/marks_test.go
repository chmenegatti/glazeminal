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
