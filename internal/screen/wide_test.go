package screen

import (
	"strings"
	"testing"
	"time"
)

// checkWide falha se sobrar meia célula de caractere largo.
func checkWide(t *testing.T, s *Screen, in string) {
	t.Helper()
	for y, l := range s.lines {
		for x := range l.Cells {
			c := l.Cells[x]
			if c.Attr&WideHead != 0 && (x+1 >= s.cols || l.Cells[x+1].Attr&WideTail == 0) {
				t.Fatalf("%q: metade esquerda órfã em %d,%d\n%s", in, x, y, s.Dump())
			}
			if c.Attr&WideTail != 0 && (x == 0 || l.Cells[x-1].Attr&WideHead == 0) {
				t.Fatalf("%q: metade direita órfã em %d,%d\n%s", in, x, y, s.Dump())
			}
		}
	}
}

func TestInsertOverWideKeepsPairs(t *testing.T) {
	for _, in := range []string{
		"中\x1b[2D\x1b[@",      // ICH com o cursor na metade esquerda
		"中\x1b[1D\x1b[@",      // ICH com o cursor na metade direita
		"\x1b[4h中\x1b[1G中",    // modo de inserção imprimindo largo antes de largo
		"abcd中\x1b[1G\x1b[2@", // ICH empurra o largo para fora da linha
		"abc中\x1b[1G\x1b[@",   // ICH deixa o largo na última coluna
	} {
		s := New(6, 2, Options{})
		s.Write([]byte(in))
		checkWide(t, s, in)
	}
}

func TestInsertShiftsWideIntact(t *testing.T) {
	s := New(10, 2, Options{})
	s.Write([]byte("中\x1b[1G\x1b[@"))
	if got := s.Dump(); got != " 中\ncursor=0,0" {
		t.Fatalf("got %q", got)
	}
}

func TestCombiningFloodIsBounded(t *testing.T) {
	s := New(10, 2, Options{})
	in := "a" + strings.Repeat("́", 20000) + "b"
	start := time.Now()
	s.Write([]byte(in))
	// folga para o CI com -race; o custo quadrático passaria de minutos
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("20 mil marcas levaram %v", d)
	}
	c := s.lines[0].Cells[0]
	if got := len(s.Cluster(c.Cluster)); got > MaxClusterBytes {
		t.Fatalf("cluster com %d bytes (máx %d)", got, MaxClusterBytes)
	}
	if s.lines[0].Cells[1].Ch != 'b' {
		t.Fatal("o texto depois das marcas some")
	}
}
