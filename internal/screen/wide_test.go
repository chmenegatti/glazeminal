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

func TestResizeClampsUpper(t *testing.T) {
	s := New(10, 5, Options{})
	s.Resize(5000, 5000)
	if s.cols != 1000 || s.rows != 500 {
		t.Fatalf("tamanho = %dx%d, queria 1000x500", s.cols, s.rows)
	}
	s.Resize(0, 0)
	if s.cols != 2 || s.rows != 1 {
		t.Fatalf("tamanho mínimo = %dx%d, queria 2x1", s.cols, s.rows)
	}
}

func TestWideSurvivesResizeTo1Col(t *testing.T) {
	s := New(10, 5, Options{})
	s.Write([]byte("a界b"))
	s.Resize(1, 5)
	s.Resize(10, 5)
	l := s.lines[s.cur.y]
	if !strings.HasPrefix(s.Dump(), "a界b") {
		t.Fatalf("texto mudou: %q", s.Dump())
	}
	if l.Cells[1].Attr&WideHead == 0 || l.Cells[2].Attr&WideTail == 0 {
		t.Fatalf("界 perdeu a largura: %+v %+v", l.Cells[1], l.Cells[2])
	}
}

func TestWidePadClearedOnLineReuse(t *testing.T) {
	// linha com enchimento rola para o histórico e volta reciclada: um
	// wrap normal nela não pode perder o último caractere no reflow
	s := New(3, 2, Options{Scrollback: 1})
	s.Write([]byte("ab界\r\n\r\n\r\nxyzw"))
	s.Resize(6, 2)
	if got := s.Dump(); !strings.Contains(got, "xyzw") {
		t.Fatalf("reflow perdeu caractere: %q", got)
	}
}
