package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/screen"
)

func TestBuiltinThemesComplete(t *testing.T) {
	th, w := Themes("")
	if len(w) != 0 {
		t.Fatalf("avisos: %v", w)
	}
	for _, k := range []string{"glazeminal", "glazeminal-claro", "dracula", "nord", "gruvbox-escuro",
		"solarized-escuro", "solarized-claro", "catppuccin-mocha", "tokyo-night", "one-dark"} {
		x, ok := th[k]
		if !ok {
			t.Fatalf("falta o tema %s", k)
		}
		if x.Name == "" || x.BG == x.FG {
			t.Fatalf("tema %s incompleto: %+v", k, x)
		}
	}
	if len(th) != 10 {
		t.Fatalf("%d temas", len(th))
	}
}

func TestGlazeminalMatchesDefaultPalette(t *testing.T) {
	th, _ := Themes("")
	if got := th["glazeminal"].Palette(); got != screen.DefaultPalette() {
		t.Fatal("tema glazeminal ≠ DefaultPalette: quem não tem config veria cores diferentes")
	}
}

func writeTheme(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

const ansi16 = `ansi = ["#000000","#000001","#000002","#000003","#000004","#000005","#000006","#000007",
"#000008","#000009","#00000a","#00000b","#00000c","#00000d","#00000e","#00000f"]`

func TestUserThemeOverrides(t *testing.T) {
	dir := t.TempDir()
	writeTheme(t, dir, "dracula.toml", "name = \"Meu Dracula\"\nforeground = \"#ffffff\"\nbackground = \"#000000\"\n"+ansi16)
	writeTheme(t, dir, "Novo.toml", "foreground = \"#ffffff\"\nbackground = \"#101010\"\n"+ansi16)
	th, w := Themes(dir)
	if len(w) != 0 {
		t.Fatalf("avisos: %v", w)
	}
	if th["dracula"].BG != 0 || th["dracula"].Name != "Meu Dracula" {
		t.Fatalf("dracula = %+v", th["dracula"])
	}
	n := th["novo"]
	if n.BG != 0x101010 || n.Name != "Novo" || n.Cursor != 0xffffff || n.ANSI[15] != 0x0f {
		t.Fatalf("novo = %+v (cursor e nome caem para fg e arquivo)", n)
	}
}

func TestBadUserTheme(t *testing.T) {
	dir := t.TempDir()
	writeTheme(t, dir, "ruim.toml", "foreground = \"#12\"\nbackground = \"#000000\"\n"+ansi16)
	writeTheme(t, dir, "curto.toml", "foreground = \"#ffffff\"\nbackground = \"#000000\"\nansi = [\"#000000\"]\n")
	th, w := Themes(dir)
	if len(w) != 2 || !strings.Contains(strings.Join(w, " "), "ruim.toml") || !strings.Contains(strings.Join(w, " "), "curto.toml") {
		t.Fatalf("avisos: %v", w)
	}
	if _, ok := th["ruim"]; ok {
		t.Fatal("tema ruim não deveria entrar")
	}
}

func TestConfigInThemesDirWarning(t *testing.T) {
	dir := t.TempDir()
	writeTheme(t, dir, "config.toml", "[font]\nsize = 18\n[cursor]\nstyle = \"bar\"\n")
	_, w := Themes(dir)
	if len(w) != 1 || w[0] != "config.toml está em themes/; mova para ~/.config/glazeminal/" {
		t.Fatalf("avisos: %q", w)
	}
}

func TestThemeErrorIsShort(t *testing.T) {
	dir := t.TempDir()
	writeTheme(t, dir, "ruim.toml", "foreground = 3\n")
	_, w := Themes(dir)
	if len(w) != 1 || !strings.HasPrefix(w[0], "tema ruim.toml: ") || strings.Contains(w[0], dir) || strings.Contains(w[0], "incompatible") {
		t.Fatalf("aviso: %q", w)
	}
}
