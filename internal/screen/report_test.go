package screen

import "testing"

const st = "\x1b\\"

func TestDECRQSS(t *testing.T) {
	cases := []struct{ setup, query, want string }{
		{"\x1b[1;31m", "m", "\x1bP1$r0;1;31m" + st},
		{"\x1b[0m", "m", "\x1bP1$r0m" + st},
		{"\x1b[38:5:200;48:2::1:2:3m", "m", "\x1bP1$r0;38:5:200;48:2::1:2:3m" + st},
		{"\x1b[4:3;58:5:9m", "m", "\x1bP1$r0;4:3;58:5:9m" + st},
		{"\x1b[2;10r", "r", "\x1bP1$r2;10r" + st},
		{"\x1b[5 q", " q", "\x1bP1$r5 q" + st},
		{"\x1b[4 q", " q", "\x1bP1$r4 q" + st},
		{"\x1b[1\"q", "\"q", "\x1bP1$r1\"q" + st},
		{"", "\"p", "\x1bP1$r65;1\"p" + st},
		{"", "$}", "\x1bP1$r0$}" + st},
		{"", "$~", "\x1bP1$r0$~" + st},
		{"\x1b[2*x", "*x", "\x1bP1$r2*x" + st},
		{"", "xyz", "\x1bP0$r" + st},
	}
	for _, c := range cases {
		s, r := newWithReplies(20, 24)
		s.Write([]byte(c.setup))
		r.take()
		s.Write([]byte("\x1bP$q" + c.query + st))
		if got := r.take(); got != c.want {
			t.Errorf("%q depois de %q: %q, queria %q", c.query, c.setup, got, c.want)
		}
	}
}

func TestXTREPORTSGR(t *testing.T) {
	s, r := newWithReplies(20, 5)
	s.Write([]byte("\x1b[1;31mab\x1b[0;1mc"))
	r.take()
	s.Write([]byte("\x1b[1;1;1;2#|")) // células a e b: negrito + vermelho
	if got, want := r.take(), "\x1b[0;1;31m"; got != want {
		t.Fatalf("a..b: %q, queria %q", got, want)
	}
	s.Write([]byte("\x1b[1;1;1;3#|")) // a..c: só o negrito é comum
	if got, want := r.take(), "\x1b[0;1m"; got != want {
		t.Fatalf("a..c: %q, queria %q", got, want)
	}
	s.Write([]byte("\x1b[1;1;1;1#|"))
	s.Write([]byte("\x1b[0m\x1b[2;1Hx\x1b[2;1;2;1#|"))
	r.take()
	s.Write([]byte("\x1b[2;1;2;1#|"))
	if got, want := r.take(), "\x1b[0m"; got != want {
		t.Fatalf("célula sem atributos: %q, queria %q", got, want)
	}
}
