package config

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func field(t *testing.T, st PrefsState, key string) PrefField {
	t.Helper()
	for _, f := range st.Fields {
		if f.Key == key {
			return f
		}
	}
	t.Fatalf("campo %q ausente", key)
	return PrefField{}
}

func TestPrefsInvalidValueShowsFile(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("scrollback = 50\n"), 0o600)
	f := field(t, Prefs(dir), "scrollback")
	if !f.InFile || f.File != int64(50) || f.Effective != 10000 || !strings.Contains(f.Warning, "fora de") {
		t.Fatalf("%+v", f)
	}
}

func TestPrefsMissingFileDefaults(t *testing.T) {
	st := Prefs(t.TempDir())
	if len(st.Fields) != 13 || st.Error != "" {
		t.Fatalf("%d campos, erro %q", len(st.Fields), st.Error)
	}
	for _, f := range st.Fields {
		if f.InFile || f.Effective != f.Default {
			t.Errorf("%+v", f)
		}
	}
	if f := field(t, st, "font.size"); f.Default != 14.0 {
		t.Fatalf("padrão de font.size: %#v", f.Default)
	}
}

func TestPrefsSyntaxError(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[font\n"), 0o600)
	st := Prefs(dir)
	if st.Error == "" || len(st.Fields) != 0 {
		t.Fatalf("%+v", st)
	}
}

func TestPrefsThemesListed(t *testing.T) {
	st := Prefs(t.TempDir())
	names := []string{}
	for _, th := range st.Themes {
		names = append(names, th.Name)
	}
	if !slices.Contains(names, "glazeminal") || !slices.IsSorted(names) {
		t.Fatalf("%v", names)
	}
	if st.Themes[0].BG == 0 && st.Themes[0].FG == 0 {
		t.Fatal("cores vazias")
	}
}

func TestPrefsUnknownThemeWarning(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[theme]\nname = \"xyz\"\n"), 0o600)
	f := field(t, Prefs(dir), "theme.name")
	if f.File != "xyz" || f.Effective != "glazeminal" || !strings.Contains(f.Warning, "não existe") {
		t.Fatalf("%+v", f)
	}
}

// A tela (ui/src/prefs.ts) lista as mesmas chaves, na mesma ordem.
func TestPrefKeysMatchUI(t *testing.T) {
	b, err := os.ReadFile("../../ui/src/prefs.ts")
	if err != nil {
		t.Fatal(err)
	}
	var ui []string
	for _, m := range regexp.MustCompile(`\{ key: '([^']+)'`).FindAllStringSubmatch(string(b), -1) {
		ui = append(ui, m[1])
	}
	var goKeys []string
	for _, k := range PrefKeys {
		goKeys = append(goKeys, k.Key)
	}
	if !slices.Equal(ui, goKeys) {
		t.Fatalf("prefs.ts %v ≠ PrefKeys %v", ui, goKeys)
	}
}
