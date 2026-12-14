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

func TestDECDSR(t *testing.T) {
	cases := []struct{ q, want string }{
		{"\x1b[?15n", "\x1b[?13n"},
		{"\x1b[?25n", "\x1b[?20n"},
		{"\x1b[?26n", "\x1b[?27;1n"},
		{"\x1b[?55n", "\x1b[?50n"},
		{"\x1b[?56n", "\x1b[?57;0n"},
		{"\x1b[?62n", "\x1b[0*{"},
		{"\x1b[?63;123n", "\x1bP123!~0000" + st},
		{"\x1b[?75n", "\x1b[?70n"},
		{"\x1b[?85n", "\x1b[?83n"},
		{"\x1b[6;5H\x1b[?6n", "\x1b[?6;5R"},
	}
	for _, c := range cases {
		s, r := newWithReplies(20, 10)
		s.Write([]byte(c.q))
		if got := r.take(); got != c.want {
			t.Errorf("%q: %q, queria %q", c.q, got, c.want)
		}
	}
}

func TestXTGETTCAPColors(t *testing.T) {
	s, r := newWithReplies(20, 5)
	s.Write([]byte("\x1bP+q436F" + st))
	if got, want := r.take(), "\x1bP1+r436F=323536"+st; got != want {
		t.Fatalf("Co: %q, queria %q", got, want)
	}
	s.Write([]byte("\x1bP+q7878" + st))
	if got, want := r.take(), "\x1bP0+r"+st; got != want {
		t.Fatalf("desconhecido: %q, queria %q", got, want)
	}
}

func TestOSC5SpecialColors(t *testing.T) {
	s, r := newWithReplies(20, 5)
	s.Write([]byte("\x1b]5;0;?" + st))
	orig := r.take()
	s.Write([]byte("\x1b]5;0;#ff0000;1;rgb:80/00/00" + st + "\x1b]5;0;?;1;?" + st))
	if got, want := r.take(), "\x1b]5;0;rgb:ffff/0000/0000"+st+"\x1b]5;1;rgb:8080/0000/0000"+st; got != want {
		t.Fatalf("OSC 5: %q, queria %q", got, want)
	}
	// OSC 4 com índice 256+n é a mesma cor especial
	s.Write([]byte("\x1b]4;256;?" + st))
	if got, want := r.take(), "\x1b]4;256;rgb:ffff/0000/0000"+st; got != want {
		t.Fatalf("OSC 4;256: %q, queria %q", got, want)
	}
	s.Write([]byte("\x1b]105;0" + st + "\x1b]5;0;?" + st))
	if got := r.take(); got != orig {
		t.Fatalf("OSC 105;0 não voltou ao padrão: %q, queria %q", got, orig)
	}
	s.Write([]byte("\x1b]4;257;#00ff00" + st + "\x1b]104;257" + st + "\x1b]5;1;?" + st))
	if got := r.take(); got == "\x1b]5;1;rgb:0000/ffff/0000"+st {
		t.Fatal("OSC 104;257 não resetou a especial 1")
	}
	s.Write([]byte("\x1b]5;1;#123456" + st + "\x1b]105" + st + "\x1b]5;1;?" + st))
	if got := r.take(); got == "\x1b]5;1;rgb:1212/3434/5656"+st {
		t.Fatal("OSC 105 sem argumento não resetou tudo")
	}
}
