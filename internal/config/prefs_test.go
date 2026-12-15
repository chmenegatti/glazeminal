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

func TestPrefsProfiles(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "profile = \"noite\"\n[font]\nsize = 12.0\n")
	writeConf(t, dir, "profiles/noite.toml", "[font]\nsize = 18.0\n")
	writeConf(t, dir, "profiles/dia.toml", "")
	st := Prefs(dir)
	if st.Profile != "noite" || len(st.Profiles) != 2 || st.Profiles[1].Name != "noite" {
		t.Fatalf("perfil %q perfis %+v", st.Profile, st.Profiles)
	}
	var base PrefField
	for _, f := range st.Fields {
		if f.Key == "font.size" {
			base = f
		}
	}
	if base.Profile != "noite" || base.Effective != 18.0 {
		t.Fatalf("campo base: %+v", base)
	}
	var pf PrefField
	for _, f := range st.Profiles[1].Fields {
		if f.Key == "font.size" {
			pf = f
		}
	}
	if !pf.InFile || pf.Default != 12.0 || pf.Effective != 18.0 {
		t.Fatalf("campo do perfil: %+v", pf)
	}
	if len(st.Profiles[1].Fields) != len(ProfileKeys) {
		t.Fatalf("campos: %d", len(st.Profiles[1].Fields))
	}
}

func TestPrefsProfileSyntaxError(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "profiles/a.toml", "x = \n")
	writeConf(t, dir, "profiles/b.toml", "")
	st := Prefs(dir)
	if len(st.Profiles) != 2 || st.Profiles[0].Error == "" || st.Profiles[1].Error != "" {
		t.Fatalf("%+v", st.Profiles)
	}
}

func TestProfileKeysMatchUI(t *testing.T) {
	b, err := os.ReadFile("../../ui/src/prefs.ts")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`PROFILE_KEYS = \[([^\]]*)\]`).FindSubmatch(b)
	if m == nil {
		t.Fatal("PROFILE_KEYS não encontrado em prefs.ts")
	}
	var ui []string
	for _, k := range regexp.MustCompile(`'([^']+)'`).FindAllSubmatch(m[1], -1) {
		ui = append(ui, string(k[1]))
	}
	var goKeys []string
	for _, k := range ProfileKeys {
		goKeys = append(goKeys, k.Key)
	}
	if !slices.Equal(ui, goKeys) {
		t.Fatalf("PROFILE_KEYS %v ≠ ProfileKeys %v", ui, goKeys)
	}
}

func TestPrefsStaleProfileConfigured(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "profile = \"sumiu\"\n")
	st := Prefs(dir)
	if st.Profile != "" || st.Configured != "sumiu" {
		t.Fatalf("profile %q configured %q", st.Profile, st.Configured)
	}
}

func TestPrefsThemeInfoFull(t *testing.T) {
	dir := t.TempDir()
	th, _ := Themes("")
	mine := th["nord"]
	mine.Cursor, mine.SelBG, mine.ANSI[15] = 0x010203, 0x040506, 0x0a0b0c
	if _, err := SaveTheme(dir, "Meu", "", mine); err != nil {
		t.Fatal(err)
	}
	var meu, dra ThemeInfo
	for _, ti := range Prefs(dir).Themes {
		switch ti.Name {
		case "meu":
			meu = ti
		case "dracula":
			dra = ti
		}
	}
	if !meu.User || meu.Title != "Meu" || meu.Cursor != 0x010203 || meu.Selection != 0x040506 || meu.ANSI != mine.ANSI {
		t.Fatalf("meu: %+v", meu)
	}
	if dra.User || dra.Title != "Dracula" || dra.ANSI != th["dracula"].ANSI || dra.Selection != th["dracula"].SelBG {
		t.Fatalf("dracula: %+v", dra)
	}
}
