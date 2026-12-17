package main

import (
	"encoding/base64"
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
