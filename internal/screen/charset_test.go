package screen

import (
	"strings"
	"testing"
)

func TestBritishCharset(t *testing.T) {
	s := New(10, 2, Options{})
	s.Write([]byte("\x1b(A#a\x1b(B#"))
	if got := s.Dump(); !strings.HasPrefix(got, "£a#") {
		t.Fatalf("British: %q", got)
	}
}

func TestLatin1ViaSO(t *testing.T) {
	s := New(10, 2, Options{})
	s.Write([]byte("\x1b-A\x0eA~\x0fA"))
	if got := s.Dump(); !strings.HasPrefix(got, "Áþ"+"A") {
		t.Fatalf("Latin-1 via SO: %q", got)
	}
}

func TestGraphicsStillWorks(t *testing.T) {
	s := New(10, 2, Options{})
	s.Write([]byte("\x1b(0qx\x1b(B"))
	if got := s.Dump(); !strings.HasPrefix(got, "─│") {
		t.Fatalf("DEC Special Graphics: %q", got)
	}
}
