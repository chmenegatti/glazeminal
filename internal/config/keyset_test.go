package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func keysDir(t *testing.T, content string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir, p
}

func readKeysCfg(t *testing.T, p string) (Config, string) {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	c, _, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return c, string(data)
}

func TestSetKeysWritesSeveral(t *testing.T) {
	dir, p := keysDir(t, "")
	w, err := SetKeys(dir, map[string][]string{"search": {"ctrl+shift+g"}, "hints": {"ctrl+shift+f"}})
	if err != nil || w != "" {
		t.Fatalf("w %q err %v", w, err)
	}
	c, s := readKeysCfg(t, p)
	if !slices.Equal(c.Keys["search"], Keys{"ctrl+shift+g"}) || !slices.Equal(c.Keys["hints"], Keys{"ctrl+shift+f"}) {
		t.Fatalf("keys %v\n%s", c.Keys, s)
	}
}

func TestSetKeysCreatesFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := SetKeys(dir, map[string][]string{"zoom": {"f11"}}); err != nil {
		t.Fatal(err)
	}
	c, _ := readKeysCfg(t, filepath.Join(dir, "config.toml"))
	if !slices.Equal(c.Keys["zoom"], Keys{"f11"}) {
		t.Fatalf("zoom %v", c.Keys["zoom"])
	}
}

func TestSetKeysNilRestoresDefault(t *testing.T) {
	dir, p := keysDir(t, "[keys]\nzoom = [\"f11\"]\n")
	if w, err := SetKeys(dir, map[string][]string{"zoom": nil}); err != nil || w != "" {
		t.Fatalf("w %q err %v", w, err)
	}
	c, s := readKeysCfg(t, p)
	if strings.Contains(s, "zoom") || !slices.Equal(c.Keys["zoom"], Default().Keys["zoom"]) {
		t.Fatalf("zoom %v\n%s", c.Keys["zoom"], s)
	}
}

func TestSetKeysEmptyDisables(t *testing.T) {
	dir, p := keysDir(t, "")
	if _, err := SetKeys(dir, map[string][]string{"zoom": {}}); err != nil {
		t.Fatal(err)
	}
	c, _ := readKeysCfg(t, p)
	if len(c.Keys["zoom"]) != 0 {
		t.Fatalf("zoom %v", c.Keys["zoom"])
	}
}

func TestSetKeysNormalizes(t *testing.T) {
	dir, p := keysDir(t, "")
	if _, err := SetKeys(dir, map[string][]string{"zoom": {"Shift+Ctrl+X"}}); err != nil {
		t.Fatal(err)
	}
	if _, s := readKeysCfg(t, p); !strings.Contains(s, `zoom = ["ctrl+shift+x"]`) {
		t.Fatalf("arquivo:\n%s", s)
	}
}

func TestSetKeysRejectsUnknown(t *testing.T) {
	const orig = "# meu\n"
	dir, p := keysDir(t, orig)
	if _, err := SetKeys(dir, map[string][]string{"nope": {"f2"}}); err == nil {
		t.Fatal("ação desconhecida aceita")
	}
	if _, err := SetKeys(dir, map[string][]string{"zoom": {"ctrl+banana"}}); err == nil {
		t.Fatal("tecla inválida aceita")
	}
	if _, s := readKeysCfg(t, p); s != orig {
		t.Fatalf("arquivo mudou:\n%s", s)
	}
}

func TestSetKeysConflictRefused(t *testing.T) {
	const orig = "scrollback = 2000\n"
	dir, p := keysDir(t, orig)
	w, err := SetKeys(dir, map[string][]string{"zoom": {"ctrl+shift+f"}})
	if err != nil || w == "" {
		t.Fatalf("w %q err %v", w, err)
	}
	if _, s := readKeysCfg(t, p); s != orig {
		t.Fatalf("arquivo mudou:\n%s", s)
	}
}

func TestSetKeysRestoreConflictRefused(t *testing.T) {
	const orig = "[keys]\nhints = [\"ctrl+shift+f\"]\nsearch = [\"f3\"]\n"
	dir, p := keysDir(t, orig)
	w, err := SetKeys(dir, map[string][]string{"search": nil})
	if err != nil || w == "" {
		t.Fatalf("w %q err %v", w, err)
	}
	if _, s := readKeysCfg(t, p); s != orig {
		t.Fatalf("arquivo mudou:\n%s", s)
	}
}

func TestSetKeysIgnoresOldWarnings(t *testing.T) {
	dir, p := keysDir(t, "[keys]\nzoom = [\"ctrl+banana\"]\n")
	if w, err := SetKeys(dir, map[string][]string{"sync": {"f4"}}); err != nil || w != "" {
		t.Fatalf("w %q err %v", w, err)
	}
	if c, s := readKeysCfg(t, p); !slices.Equal(c.Keys["sync"], Keys{"f4"}) {
		t.Fatalf("sync %v\n%s", c.Keys["sync"], s)
	}
}

func TestSetKeysKeepsComments(t *testing.T) {
	dir, p := keysDir(t, "# topo\nscrollback = 3000 # meu\n\n[keys]\n# nota\nzoom = \"f11\"\n")
	if _, err := SetKeys(dir, map[string][]string{"sync": {"f4"}, "zoom": {"f12"}}); err != nil {
		t.Fatal(err)
	}
	c, s := readKeysCfg(t, p)
	for _, want := range []string{"# topo", "scrollback = 3000 # meu", "# nota", `zoom = ["f12"]`, `sync = ["f4"]`} {
		if !strings.Contains(s, want) {
			t.Fatalf("falta %q:\n%s", want, s)
		}
	}
	if c.Scrollback != 3000 {
		t.Fatalf("scrollback %d", c.Scrollback)
	}
}

func TestPrefsKeys(t *testing.T) {
	dir, _ := keysDir(t, "[keys]\nzoom = [\"f11\"]\nsync = [\"ctrl+banana\"]\n")
	st := Prefs(dir)
	if len(st.Keys) != len(Actions) {
		t.Fatalf("%d atalhos", len(st.Keys))
	}
	by := map[string]KeyState{}
	for i, k := range st.Keys {
		if k.Action != Actions[i] {
			t.Fatalf("ordem: %s na posição %d", k.Action, i)
		}
		by[k.Action] = k
	}
	z := by["zoom"]
	if !slices.Equal(z.Keys, []string{"f11"}) || !z.InFile || !slices.Equal(z.Default, []string{"ctrl+shift+x"}) {
		t.Fatalf("zoom %+v", z)
	}
	if s := by["sync"]; !s.InFile || s.Warning == "" {
		t.Fatalf("sync %+v", s)
	}
	if s := by["search"]; s.InFile || !slices.Equal(s.Keys, []string(Default().Keys["search"])) {
		t.Fatalf("search %+v", s)
	}
}

func TestPrefsKeysSyntaxError(t *testing.T) {
	dir, _ := keysDir(t, "[keys\n")
	if st := Prefs(dir); st.Error == "" || st.Keys == nil {
		t.Fatalf("error %q keys %v", st.Error, st.Keys)
	}
}
