package opener

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTargetURLs(t *testing.T) {
	for _, u := range []string{"https://a.b/c", "http://x", "mailto:a@b.c", "file:///etc/hosts"} {
		if got, err := Target(u, "url", "/"); err != nil || got != u {
			t.Fatalf("%s → %q %v", u, got, err)
		}
	}
}

func TestTargetRejectsSchemes(t *testing.T) {
	for _, u := range []string{"javascript:alert(1)", "ssh://h", "data:text/html,x", "ftp://x/y", "JAVASCRIPT:x"} {
		if _, err := Target(u, "url", "/"); err == nil {
			t.Fatalf("%s aceito", u)
		}
	}
}

func TestTargetRelativePathUsesCwd(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0o644)
	got, err := Target("a.txt", "path", dir)
	if err != nil || got != filepath.Join(dir, "a.txt") {
		t.Fatalf("%q %v", got, err)
	}
}

func TestTargetHomePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	os.Mkdir(filepath.Join(home, "x"), 0o755)
	if got, err := Target("~/x", "path", "/"); err != nil || got != filepath.Join(home, "x") {
		t.Fatalf("%q %v", got, err)
	}
}

func TestTargetMissingPath(t *testing.T) {
	if _, err := Target("nao/existe.go", "path", t.TempDir()); err == nil {
		t.Fatal("esperava erro")
	}
}

func TestTargetHashAndIP(t *testing.T) {
	for _, k := range []string{"hash", "ip"} {
		if _, err := Target("a1b2c3d", k, "/"); err == nil {
			t.Fatal(k)
		}
	}
}

// # e % no nome: o alvo é o caminho como está (file:// cortaria no #).
func TestTargetPathWithSpecialChars(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "h#x pct%41.txt")
	os.WriteFile(name, nil, 0o644)
	if got, err := Target(name, "path", "/"); err != nil || got != name {
		t.Fatalf("%q %v", got, err)
	}
}
