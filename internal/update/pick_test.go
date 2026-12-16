package update

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPick(t *testing.T) {
	rels := []Release{
		{Tag: "v0.3.0", Draft: true, HTMLURL: "d"},
		{Tag: "v0.2.0-rc.1", Prerelease: true, HTMLURL: "p", Body: "pre"},
		{Tag: "v0.1.1", HTMLURL: "s", Body: "estável"},
		{Tag: "lixo", HTMLURL: "x"},
	}
	if r := Pick("0.1.0-rc.1", rels); r.State != StateAvailable || r.Version != "0.2.0-rc.1" || r.URL != "p" || r.Notes != "pre" {
		t.Fatalf("%+v", r)
	}
	if r := Pick("0.1.0", rels); r.State != StateAvailable || r.Version != "0.1.1" {
		t.Fatalf("%+v", r)
	}
	if r := Pick("0.1.1", rels); r.State != StateLatest {
		t.Fatalf("%+v", r)
	}
	if r := Pick("0.9.0", rels); r.State != StateLatest {
		t.Fatalf("mais nova que todas: %+v", r)
	}
	if r := Pick("dev", rels); r.State != StateDev {
		t.Fatalf("%+v", r)
	}
	if r := Pick("0.1.0", nil); r.State != StateLatest {
		t.Fatalf("sem releases: %+v", r)
	}
}

func TestNotesCut(t *testing.T) {
	body := strings.Repeat("ã", 700)
	n := notesText(body)
	if utf8.RuneCountInString(n) != 601 || !strings.HasSuffix(n, "…") || !utf8.ValidString(n) {
		t.Fatalf("len %d", utf8.RuneCountInString(n))
	}
	if notesText("  curto\r\n") != "curto" {
		t.Fatal("trim e CRLF")
	}
	if notesText("a\r\nb") != "a\nb" {
		t.Fatal("CRLF")
	}
}
