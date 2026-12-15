package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestThemeKey(t *testing.T) {
	for in, want := range map[string]string{
		"Dracula (cópia)": "dracula-copia",
		"  Meu  Tema!! ":  "meu-tema",
		"Ação":            "acao",
		"--x--":           "x",
		"!!!":             "",
	} {
		if got := ThemeKey(in); got != want {
			t.Errorf("ThemeKey(%q) = %q, quer %q", in, got, want)
		}
	}
}

func builtinTheme(t *testing.T, key string) Theme {
	t.Helper()
	th, _ := Themes("")
	return th[key]
}

func TestSaveThemeWritesAndParses(t *testing.T) {
	dir := t.TempDir()
	th := builtinTheme(t, "dracula")
	th.ANSI[1] = 0x123456
	key, err := SaveTheme(dir, "Dracula (cópia)", "", th)
	if err != nil || key != "dracula-copia" {
		t.Fatalf("key=%q err=%v", key, err)
	}
	got, warn := Themes(filepath.Join(dir, "themes"))
	want := th
	want.Name = "Dracula (cópia)"
	if g := got["dracula-copia"]; g != want || len(warn) != 0 {
		t.Fatalf("tema %+v, quer %+v; avisos %v", g, want, warn)
	}
	data := readConf(t, filepath.Join(dir, "themes", "dracula-copia.toml"))
	if !strings.Contains(data, "cursor = ") || !strings.Contains(data, "selection = ") {
		t.Fatalf("sem cursor/seleção: %s", data)
	}
	ents, _ := os.ReadDir(filepath.Join(dir, "themes"))
	if len(ents) != 1 {
		t.Fatalf("arquivos em themes/: %v", ents)
	}
}

func TestSaveThemeRefusesBuiltin(t *testing.T) {
	dir := t.TempDir()
	_, err := SaveTheme(dir, "Nord", "", builtinTheme(t, "nord"))
	if err == nil || err.Error() != `"nord" é nome de tema de fábrica` {
		t.Fatalf("err=%v", err)
	}
	if _, e := os.Stat(filepath.Join(dir, "themes", "nord.toml")); e == nil {
		t.Fatal("gravou nord.toml")
	}
}

func TestSaveThemeRefusesOtherUser(t *testing.T) {
	dir := t.TempDir()
	th := builtinTheme(t, "dracula")
	if _, err := SaveTheme(dir, "meu", "", th); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveTheme(dir, "meu", "", th); err == nil || err.Error() != `tema "meu" já existe` {
		t.Fatalf("err=%v", err)
	}
	if _, err := SaveTheme(dir, "meu", "meu", th); err != nil {
		t.Fatalf("editando o próprio: %v", err)
	}
}

func TestSaveThemeUserOverridesBuiltin(t *testing.T) {
	dir := t.TempDir()
	th := builtinTheme(t, "dracula")
	writeConf(t, dir, "themes/dracula.toml", "name = \"Dracula\"\nforeground = \"#ffffff\"\nbackground = \"#000000\"\nansi = [\"#000000\",\"#000000\",\"#000000\",\"#000000\",\"#000000\",\"#000000\",\"#000000\",\"#000000\",\"#000000\",\"#000000\",\"#000000\",\"#000000\",\"#000000\",\"#000000\",\"#000000\",\"#000000\"]\n")
	if _, err := SaveTheme(dir, "Dracula", "dracula", th); err != nil {
		t.Fatalf("err=%v", err)
	}
}

func TestSaveThemeEmptyName(t *testing.T) {
	if _, err := SaveTheme(t.TempDir(), "   ", "", builtinTheme(t, "nord")); err == nil || err.Error() != "nome vazio" {
		t.Fatalf("err=%v", err)
	}
}

// "Editar" num tema próprio cujo arquivo não é o slug do nome: sobrescreve
func TestSaveThemeOwnTitleKeyMismatch(t *testing.T) {
	dir := t.TempDir()
	th := builtinTheme(t, "dracula")
	writeConf(t, dir, "themes/tokyo_night.toml", string(FormatTheme("Tokyo Night", th)))
	key, err := SaveTheme(dir, "Tokyo Night", "tokyo_night", th)
	if err != nil || key != "tokyo_night" {
		t.Fatalf("key=%q err=%v", key, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "themes", "tokyo-night.toml")); err == nil {
		t.Fatal("criou tokyo-night.toml")
	}
}

func TestSaveThemeRefusesConfig(t *testing.T) {
	dir := t.TempDir()
	if _, err := SaveTheme(dir, "Config", "", builtinTheme(t, "nord")); err == nil || err.Error() != `"config" é nome reservado` {
		t.Fatalf("err=%v", err)
	}
}

func TestSaveThemeNonLatinName(t *testing.T) {
	if _, err := SaveTheme(t.TempDir(), "Тема", "", builtinTheme(t, "nord")); err == nil || err.Error() != "use letras de a a z ou números no nome" {
		t.Fatalf("err=%v", err)
	}
}
