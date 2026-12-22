package plugins

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConsentMergesAcrossStores(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "plugins.json")
	a, b := ConsentStore{Path: path}, ConsentStore{Path: path}
	if err := a.Allow("a", Grant{SHA: "1", Perms: []string{"pane.read"}}); err != nil {
		t.Fatal(err)
	}
	if err := b.Allow("b", Grant{SHA: "2"}); err != nil {
		t.Fatal(err)
	}
	g := a.Load()
	if g["a"].SHA != "1" || g["b"].SHA != "2" || len(g["a"].Perms) != 1 {
		t.Fatalf("%v", g)
	}
	ents, _ := os.ReadDir(filepath.Dir(path))
	if len(ents) != 1 {
		t.Fatalf("sobrou arquivo: %v", ents)
	}
}

func TestConsentLoadMissingOrBroken(t *testing.T) {
	p := filepath.Join(t.TempDir(), "plugins.json")
	if g := (ConsentStore{Path: p}).Load(); len(g) != 0 {
		t.Fatal(g)
	}
	os.WriteFile(p, []byte("{"), 0o644)
	if g := (ConsentStore{Path: p}).Load(); len(g) != 0 {
		t.Fatal(g)
	}
}

func TestGranted(t *testing.T) {
	g := Grant{SHA: "x", Perms: []string{"pane.read"}}
	if !Granted(g, true, "x", nil) || !Granted(g, true, "x", []string{"pane.read"}) {
		t.Fatal("deveria valer")
	}
	if Granted(g, true, "y", nil) || Granted(g, false, "x", nil) || Granted(Grant{SHA: "x"}, true, "x", []string{"pane.read"}) {
		t.Fatal("não deveria valer")
	}
}

func TestConsentRemove(t *testing.T) {
	c := ConsentStore{Path: filepath.Join(t.TempDir(), "plugins.json")}
	c.Allow("a", Grant{SHA: "1"})
	c.Allow("b", Grant{SHA: "2"})
	if err := c.Remove("a"); err != nil {
		t.Fatal(err)
	}
	if g := c.Load(); len(g) != 1 || g["b"].SHA != "2" {
		t.Fatalf("%v", g)
	}
	if err := c.Remove("x"); err != nil {
		t.Fatal(err)
	}
}
