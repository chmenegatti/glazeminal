package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	cases := []struct {
		r    Request
		want string
	}{
		{Request{Filter: ".a", Input: `{"a":1}`}, "1\n"},
		{Request{Filter: ".", Input: `{"a":[1,2]}`}, "{\n  \"a\": [\n    1,\n    2\n  ]\n}\n"},
		{Request{Filter: ".", Input: `{"a":[1,2]}`, Compact: true}, "{\"a\":[1,2]}\n"},
		{Request{Filter: ".s", Input: `{"s":"x\ny"}`, Raw: true}, "x\ny\n"},
		{Request{Filter: ".s", Input: `{"s":"x\ny"}`}, "\"x\\ny\"\n"},
		{Request{Filter: ".a", Input: "{\"a\":1}\n{\"a\":2}"}, "1\n2\n"},
		{Request{Filter: "length", Input: "{\"a\":1}\n{\"a\":2}", Slurp: true}, "2\n"},
		{Request{Filter: ".id", Input: `{"id":12345678901234567890}`}, "12345678901234567890\n"},
		{Request{Filter: ".", Input: `"<a&b>"`}, "\"<a&b>\"\n"},
		{Request{Filter: ".", Input: ""}, ""},
		{Request{Filter: "", Input: `[]`}, "[]\n"}, // filtro vazio = .
	}
	for _, c := range cases {
		got := Run(context.Background(), c.r)
		if !got.OK || got.Out != c.want {
			t.Errorf("%+v: %+v, quer %q", c.r, got, c.want)
		}
	}
}

func TestRunErrors(t *testing.T) {
	cases := []struct {
		r      Request
		prefix string
	}{
		{Request{Filter: ".[", Input: `{}`}, "filtro: "},
		{Request{Filter: ".", Input: `{`}, "entrada: "},
		{Request{Filter: ".a.b", Input: `{"a":1}`}, "erro: "},
	}
	for _, c := range cases {
		got := Run(context.Background(), c.r)
		if got.OK || !strings.HasPrefix(got.Error, c.prefix) {
			t.Errorf("%+v: %+v, quer prefixo %q", c.r, got, c.prefix)
		}
	}
}

func TestRunLimits(t *testing.T) {
	got := Run(context.Background(), Request{Filter: "range(1e9)", Input: "null"})
	if !got.OK || !got.Truncated || len(got.Out) > MaxOut {
		t.Fatalf("range: ok=%v truncated=%v len=%d", got.OK, got.Truncated, len(got.Out))
	}
	for _, f := range []string{"[range(1e8)]", "repeat(1)", "def f: f; f"} {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		start := time.Now()
		got := Run(ctx, Request{Filter: f, Input: "null"})
		cancel()
		if d := time.Since(start); d > 2*time.Second {
			t.Errorf("%s: levou %v", f, d)
		}
		if !(got.Truncated || (!got.OK && strings.Contains(got.Error, "tempo"))) {
			t.Errorf("%s: %+v", f, got)
		}
	}
}

// o prazo pelo relógio vale sem o timer do runtime (como no WASM)
func TestClockCtx(t *testing.T) {
	ctx := withClock(context.Background(), 150*time.Millisecond)
	start := time.Now()
	got := Run(ctx, Request{Filter: "[range(1e9)]", Input: "null"})
	if d := time.Since(start); d > 2*time.Second || got.OK || !strings.Contains(got.Error, "tempo") {
		t.Fatalf("%v %+v", d, got)
	}
	if withClock(context.Background(), time.Hour).Err() != nil {
		t.Fatal("venceu antes da hora")
	}
}

// saída que cabe não é cortada pela estimativa de tamanho
func TestRunNoFalseTruncate(t *testing.T) {
	in := "[" + strings.Repeat("1,", 40000) + "1]" // ~200 KB impresso
	got := Run(context.Background(), Request{Filter: ".", Input: in})
	if !got.OK || got.Truncated || strings.Count(got.Out, "1") != 40001 {
		t.Fatalf("ok=%v truncated=%v len=%d", got.OK, got.Truncated, len(got.Out))
	}
	got = Run(context.Background(), Request{Filter: `"a" * 10000000`, Input: "null"})
	if !got.OK || !got.Truncated || got.Out != "" {
		t.Fatalf("enorme: ok=%v truncated=%v len=%d", got.OK, got.Truncated, len(got.Out))
	}
}
