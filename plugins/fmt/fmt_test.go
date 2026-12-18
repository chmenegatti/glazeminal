package main

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func run(t *testing.T, id, sel string) (string, string, error) {
	t.Helper()
	return Run(id, sel, time.Unix(0, 0), time.UTC)
}

func TestJSON(t *testing.T) {
	c, toast, err := run(t, "json", `{"a":1}`)
	if err != nil || c != "{\n  \"a\": 1\n}" || toast != "JSON formatado copiado" {
		t.Fatalf("%q %q %v", c, toast, err)
	}
	if _, _, err := run(t, "json", "{x"); err == nil || !strings.HasPrefix(err.Error(), "não é JSON: ") {
		t.Fatal(err)
	}
}

func TestJWT(t *testing.T) {
	enc := base64.RawURLEncoding.EncodeToString
	tok := enc([]byte(`{"alg":"HS256"}`)) + "." + enc([]byte(`{"sub":"x"}`)) + ".sig"
	c, _, err := run(t, "jwt", tok)
	if err != nil || !strings.Contains(c, `"sub": "x"`) || !strings.Contains(c, `"alg": "HS256"`) {
		t.Fatalf("%q %v", c, err)
	}
}

func TestTime(t *testing.T) {
	for _, in := range []string{"1700000000", "1700000000000"} {
		if c, _, err := run(t, "time", in); err != nil || c != "2023-11-14T22:13:20Z" {
			t.Fatalf("%s: %q %v", in, c, err)
		}
	}
	if c, _, err := run(t, "time", "2023-11-14T22:13:20Z"); err != nil || c != "1700000000" {
		t.Fatalf("%q %v", c, err)
	}
}

func TestBase64(t *testing.T) {
	for _, in := range []string{"aGk=", "aGk"} {
		if c, _, err := run(t, "base64", in); err != nil || c != "hi" {
			t.Fatalf("%s: %q %v", in, c, err)
		}
	}
}

func TestEmptySelection(t *testing.T) {
	if _, _, err := run(t, "json", "  "); err == nil || err.Error() != "selecione um texto antes" {
		t.Fatal(err)
	}
}

func TestView(t *testing.T) {
	out := func(id, sel string) string {
		t.Helper()
		v, err := View(id, sel)
		if err != nil {
			t.Fatalf("%s %q: %v", id, sel, err)
		}
		b, _ := json.Marshal(v)
		return string(b)
	}
	if got := out("json-view", ` {"a": [1, 2.50, 12345678901234567890]} `); got != `{"kind":"json","value":{"a":[1,2.50,12345678901234567890]}}` {
		t.Fatal(got)
	}
	// header {"alg":"HS256"} payload {"sub":"x","exp":1700000000,"iat":1690000000}
	jwt := "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ4IiwiZXhwIjoxNzAwMDAwMDAwLCJpYXQiOjE2OTAwMDAwMDB9.c2ln"
	want := `{"kind":"jwt","header":{"alg":"HS256"},"payload":{"sub":"x","exp":1700000000,"iat":1690000000},"dates":{"exp":1700000000,"iat":1690000000}}`
	if got := out("jwt-view", jwt); got != want {
		t.Fatal(got)
	}
	if got := out("jwt-view", strings.Join(strings.Split(jwt, ".")[:2], ".")); got != want {
		t.Fatal("2 partes:", got)
	}
	for _, c := range []struct{ id, sel, want string }{
		{"json-view", "{quebrado", "não é JSON"},
		{"json-view", "  ", "selecione um texto antes"},
		{"jwt-view", "abc", "não é um JWT"},
		{"jwt-view", "eyJhIjoxfQ.bm9wZQ", "não é um JWT"},
		{"nada", "x", "comando desconhecido"},
	} {
		if _, err := View(c.id, c.sel); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s %q: %v", c.id, c.sel, err)
		}
	}
}
