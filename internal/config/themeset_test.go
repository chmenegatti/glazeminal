package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetThemeNoProfile(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "scrollback = 500\n")
	if prof, w, err := SetTheme(dir, "nord"); err != nil || w != "" || prof != "" {
		t.Fatalf("prof=%q w=%q err=%v", prof, w, err)
	}
	c, _, err := Parse([]byte(readConf(t, filepath.Join(dir, "config.toml"))))
	if err != nil || c.Theme.Name != "nord" {
		t.Fatalf("theme = %q %v", c.Theme.Name, err)
	}
}

func TestSetThemeProfileDefinesTheme(t *testing.T) {
	dir := t.TempDir()
	base := "profile = \"escuro\"\n"
	writeConf(t, dir, "config.toml", base)
	writeConf(t, dir, "profiles/escuro.toml", "[theme]\nname = \"dracula\"\n")
	if prof, _, err := SetTheme(dir, "nord"); err != nil || prof != "escuro" {
		t.Fatalf("prof=%q err=%v", prof, err)
	}
	if got := readConf(t, filepath.Join(dir, "config.toml")); got != base {
		t.Fatalf("config.toml mudou: %q", got)
	}
	p, _, err := ParseProfile([]byte(readConf(t, profFile(dir, "escuro"))))
	if err != nil || p.Theme.Name == nil || *p.Theme.Name != "nord" {
		t.Fatalf("perfil: %+v %v", p.Theme, err)
	}
}

func TestSetThemeProfileWithoutTheme(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "profile = \"grande\"\n")
	prof := "[font]\nsize = 18\n"
	writeConf(t, dir, "profiles/grande.toml", prof)
	if p, _, err := SetTheme(dir, "nord"); err != nil || p != "" {
		t.Fatalf("p=%q err=%v", p, err)
	}
	if got := readConf(t, profFile(dir, "grande")); got != prof {
		t.Fatalf("perfil mudou: %q", got)
	}
	if got := readConf(t, filepath.Join(dir, "config.toml")); !strings.Contains(got, `name = "nord"`) {
		t.Fatalf("config.toml: %q", got)
	}
}

func TestSetThemeMissingProfile(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "profile = \"sumido\"\n")
	if prof, _, err := SetTheme(dir, "nord"); err != nil || prof != "" {
		t.Fatalf("prof=%q err=%v", prof, err)
	}
	if got := readConf(t, filepath.Join(dir, "config.toml")); !strings.Contains(got, `name = "nord"`) {
		t.Fatalf("config.toml: %q", got)
	}
	if _, err := os.Stat(profFile(dir, "sumido")); err == nil {
		t.Fatal("criou o perfil sumido")
	}
}
