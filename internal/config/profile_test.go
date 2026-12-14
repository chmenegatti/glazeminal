package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestValidProfileName(t *testing.T) {
	for _, ok := range []string{"noite", "Trabalho 2", "ação_x-1", "x (cópia)"} {
		if err := ValidProfileName(ok); err != nil {
			t.Errorf("%q recusado: %v", ok, err)
		}
	}
	for _, bad := range []string{"", " a", ".oculto", "a/b", "..", `a\b`, strings.Repeat("a", 41)} {
		if ValidProfileName(bad) == nil {
			t.Errorf("%q aceito", bad)
		}
	}
}

func hasWarn(ws []Warning, key, sub string) bool {
	for _, w := range ws {
		if w.Key == key && strings.Contains(w.Text, sub) {
			return true
		}
	}
	return false
}

func TestParseProfile(t *testing.T) {
	src := `shell = "fish"
cwd = "~/p"
env = ["A=1", "ruim"]

[theme]
name = "dracula"

[font]
size = 15.0

[cursor]
style = "bar"
`
	p, warns, err := ParseProfile([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	c := Default()
	cwd, env, aw := p.Apply(&c)
	warns = append(warns, aw...)
	if c.ShellLine != "fish" || c.Font.Size != 15 || c.Theme.Name != "dracula" || c.Cursor.Style != "block" {
		t.Fatalf("config: %+v", c)
	}
	home, _ := os.UserHomeDir()
	if cwd != filepath.Join(home, "p") {
		t.Errorf("cwd = %q", cwd)
	}
	if !slices.Equal(env, []string{"A=1"}) {
		t.Errorf("env = %q", env)
	}
	if !hasWarn(warns, "env", "") || !hasWarn(warns, "cursor.style", "não vale em perfil") {
		t.Errorf("avisos: %+v", warns)
	}
}

func TestParseProfileOutOfRange(t *testing.T) {
	p, warns, err := ParseProfile([]byte("scrollback = 5\n"))
	if err != nil {
		t.Fatal(err)
	}
	c := Default()
	c.Scrollback = 777
	_, _, aw := p.Apply(&c)
	warns = append(warns, aw...)
	if c.Scrollback != 777 || !hasWarn(warns, "scrollback", "") {
		t.Fatalf("scrollback %d, avisos %+v", c.Scrollback, warns)
	}
}

func writeConf(t *testing.T, dir, name, data string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadWithProfile(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "profile = \"Noite\"\n\n[font]\nsize = 12.0\n")
	writeConf(t, dir, "profiles/noite.toml", "cwd = \"/tmp\"\n\n[font]\nsize = 18.0\n")
	l, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if l.Config.Font.Size != 18 || l.Profile.Name != "noite" || l.Profile.Cwd != "/tmp" || len(l.Warnings) != 0 {
		t.Fatalf("size %v perfil %+v avisos %q", l.Config.Font.Size, l.Profile, l.Warnings)
	}
}

func TestLoadMissingProfile(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "profile = \"sumiu\"\n[font]\nsize = 12.0\n")
	l, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if l.Profile.Name != "" || l.Config.Font.Size != 12 || !strings.Contains(strings.Join(l.Warnings, "\n"), `perfil "sumiu" não existe`) {
		t.Fatalf("perfil %+v size %v avisos %q", l.Profile, l.Config.Font.Size, l.Warnings)
	}
}

func TestLoadProfileSyntaxError(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "profile = \"x\"\n[font]\nsize = 12.0\n")
	writeConf(t, dir, "profiles/x.toml", "[font]\nsize = \n")
	l, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if l.Profile.Name != "" || l.Config.Font.Size != 12 || !strings.Contains(strings.Join(l.Warnings, "\n"), `perfil "x"`) {
		t.Fatalf("perfil %+v size %v avisos %q", l.Profile, l.Config.Font.Size, l.Warnings)
	}
}

func TestLoadProfileUnknownTheme(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "profile = \"x\"\n[theme]\nname = \"dracula\"\n")
	writeConf(t, dir, "profiles/x.toml", "[theme]\nname = \"nao-existe\"\n")
	l, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if l.Config.Theme.Name != "dracula" || len(l.Warnings) == 0 {
		t.Fatalf("tema %q avisos %q", l.Config.Theme.Name, l.Warnings)
	}
	ths, _ := Themes("")
	if l.Theme != ths["dracula"] {
		t.Errorf("tema resolvido errado")
	}
}

func TestListProfiles(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"b.toml", "A.toml", ".x.toml", "c.txt"} {
		writeConf(t, dir, "profiles/"+f, "")
	}
	if got := ListProfiles(dir); !slices.Equal(got, []string{"A", "b"}) {
		t.Fatalf("got %q", got)
	}
}
