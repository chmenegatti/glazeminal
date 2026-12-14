package screen

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func matchCols(f *Frame, y int, bit Attr) string {
	for _, r := range f.Lines {
		if r.Y != y {
			continue
		}
		var b strings.Builder
		for _, c := range r.Cells {
			if c.Attr&bit != 0 {
				b.WriteByte('x')
			} else {
				b.WriteByte('.')
			}
		}
		return strings.TrimRight(b.String(), ".")
	}
	return "?"
}

func TestSearchFindsInScrollback(t *testing.T) {
	s := New(20, 5, Options{Scrollback: 1000})
	for i := range 200 {
		if i == 10 {
			s.Write([]byte("tem alvo aqui\r\n"))
		} else {
			fmt.Fprintf(s, "linha %d\r\n", i)
		}
	}
	if n := s.Search(regexp.MustCompile("alvo")); n != 1 {
		t.Fatalf("count %d", n)
	}
	abs := s.srch.matches[0].start.abs
	top := s.absOfVisible(0)
	if abs < top || abs >= top+int64(s.rows) {
		t.Fatalf("ocorrência %d fora da visão [%d,%d)", abs, top, top+int64(s.rows))
	}
}

func TestSearchMarksFrame(t *testing.T) {
	s := New(20, 3, Options{})
	s.Write([]byte("foo bar foo"))
	s.TakeFrame()
	s.Search(regexp.MustCompile("foo"))
	f := s.TakeFrame()
	if got := matchCols(f, 0, Match); got != "xxx.....xxx" {
		t.Fatalf("Match %q", got)
	}
	if got := matchCols(f, 0, MatchCurrent); got != "........xxx" {
		t.Fatalf("MatchCurrent %q", got)
	}
	if s.lines[0].Cells[0].Attr&Match != 0 {
		t.Fatal("bit gravado na célula")
	}
}

func TestSearchAcrossWrappedLine(t *testing.T) {
	s := New(10, 3, Options{})
	s.Write([]byte("abcdefghijKLM"))
	if n := s.Search(regexp.MustCompile("jK")); n != 1 {
		t.Fatalf("count %d", n)
	}
	f := s.TakeFrame()
	if matchCols(f, 0, Match) != ".........x" || matchCols(f, 1, Match) != "x" {
		t.Fatalf("%q %q", matchCols(f, 0, Match), matchCols(f, 1, Match))
	}
}

func TestSearchStepWraps(t *testing.T) {
	s := New(20, 5, Options{})
	s.Write([]byte("a\r\na\r\na"))
	s.Search(regexp.MustCompile("a"))
	var got []int
	for range 3 {
		i, n := s.SearchStep(+1)
		if n != 3 {
			t.Fatalf("count %d", n)
		}
		got = append(got, i)
	}
	if fmt.Sprint(got) != "[2 1 3]" {
		t.Fatalf("%v", got)
	}
	if i, _ := s.SearchStep(-1); i != 1 {
		t.Fatalf("-1 → %d", i)
	}
}

func TestSearchClear(t *testing.T) {
	s := New(20, 3, Options{})
	s.Write([]byte("foo"))
	s.Search(regexp.MustCompile("foo"))
	s.SearchClear()
	f := s.TakeFrame()
	if matchCols(f, 0, Match) != "" {
		t.Fatal("ainda marcado")
	}
}

func TestSearchSurvivesRingWrap(t *testing.T) {
	s := New(20, 5, Options{Scrollback: 100})
	for range 50 {
		s.Write([]byte("alvo\r\n"))
	}
	s.Search(regexp.MustCompile("alvo"))
	for i := range 20000 {
		fmt.Fprintf(s, "%d\r\n", i)
	}
	i, n := s.SearchStep(+1)
	if n != 0 || i != 0 {
		t.Fatalf("i=%d n=%d (ocorrências já saíram do histórico)", i, n)
	}
	s.TakeFrame()
}

func TestSearchCapped(t *testing.T) {
	s := New(80, 5, Options{Scrollback: 1000})
	for range 300 {
		s.Write([]byte(strings.Repeat("a", 79) + "\r\n"))
	}
	if n := s.Search(regexp.MustCompile("a")); n != MaxMatches {
		t.Fatalf("count %d", n)
	}
}

// $ casa no fim do texto, não depois das células vazias da linha.
func TestSearchAnchorsIgnoreTrailingBlanks(t *testing.T) {
	s := New(20, 5, Options{})
	s.Write([]byte("21\r\n2x2\r\n29"))
	if n := s.Search(regexp.MustCompile("^2.$")); n != 2 {
		t.Fatalf("count %d", n)
	}
}

// O teto guarda as mais novas: a atual é a última da tela.
func TestSearchCapKeepsNewest(t *testing.T) {
	s := New(80, 5, Options{Scrollback: 1000})
	for range 300 {
		s.Write([]byte(strings.Repeat("a", 79) + "\r\n"))
	}
	s.Search(regexp.MustCompile("a"))
	last := s.srch.matches[len(s.srch.matches)-1]
	if last.start.abs < s.pushed-1 {
		t.Fatalf("atual em abs %d; a mais nova está em %d", last.start.abs, s.pushed)
	}
}

// Tela alternativa (vim, htop) e clear não herdam destaques de posição.
func TestSearchDroppedOnAltScreenAndClear(t *testing.T) {
	for _, seq := range []string{"\x1b[?1049hvim-text-here", "\x1b[2J\x1b[Hnovo-texto"} {
		s := New(20, 3, Options{})
		s.Write([]byte("foo bar foo"))
		s.Search(regexp.MustCompile("foo"))
		s.TakeFrame()
		s.Write([]byte(seq))
		f := s.TakeFrame()
		if got := matchCols(f, 0, Match); got != "" && got != "?" {
			t.Fatalf("%q: destaque sobrou: %q", seq, got)
		}
	}
}
