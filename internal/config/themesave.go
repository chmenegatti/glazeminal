package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var accents = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n",
)

// ThemeKey é o nome de arquivo (sem .toml) de um tema chamado name:
// minúsculas, sem acento, só [a-z0-9-], cada sequência de outros caracteres
// vira um "-", sem "-" nas pontas. "" se nada sobra.
func ThemeKey(name string) string {
	s := accents.Replace(strings.ToLower(name))
	var b strings.Builder
	sep := false
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if sep && b.Len() > 0 {
				b.WriteByte('-')
			}
			sep = false
			b.WriteRune(r)
			continue
		}
		sep = true
	}
	return b.String()
}

// userThemes são os temas próprios de dir/themes: chave → arquivo.
func userThemes(themesDir string) map[string]string {
	out := map[string]string{}
	files, _ := filepath.Glob(filepath.Join(themesDir, "*.toml"))
	for _, f := range files {
		if filepath.Base(f) != "config.toml" {
			out[themeKey(f)] = f
		}
	}
	return out
}

func isBuiltinTheme(key string) bool {
	_, err := builtin.ReadFile("themes/" + key + ".toml")
	return err == nil
}

// SaveTheme grava t como tema próprio chamado name em dir/themes e devolve
// a chave (nome do arquivo). base é a chave do tema próprio editado (""
// para uma cópia): só ele pode ser sobrescrito. Recusa nome vazio, nome de
// tema de fábrica e nome de outro tema próprio.
func SaveTheme(dir, name, base string, t Theme) (string, error) {
	name = strings.TrimSpace(name)
	key := ThemeKey(name)
	switch {
	case name == "":
		return "", errors.New("nome vazio")
	case key == "":
		return "", errors.New("use letras de a a z ou números no nome")
	case key == "config": // Themes ignora themes/config.toml
		return "", fmt.Errorf("%q é nome reservado", key)
	}
	themesDir := filepath.Join(dir, "themes")
	mine := userThemes(themesDir)
	// "Editar" sem mudar o nome: o arquivo do tema editado, mesmo que o
	// nome dele não seja o slug do título (tokyo_night.toml, "Tokyo Night")
	if bp, ok := mine[base]; ok && key != base && key == ThemeKey(themeTitle(bp)) {
		key = base
	}
	path, own := mine[key]
	switch {
	case own && key == base:
	case isBuiltinTheme(key):
		return "", fmt.Errorf("%q é nome de tema de fábrica", key)
	case own:
		return "", fmt.Errorf("tema %q já existe", key)
	default:
		path = filepath.Join(themesDir, key+".toml")
	}
	if err := os.MkdirAll(themesDir, 0o755); err != nil {
		return "", err
	}
	tmp := path + ".tmp"
	if err := writeSynced(tmp, FormatTheme(name, t)); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return "", err
	}
	return key, nil
}

// writeSynced grava data em path e força a ida ao disco antes do rename.
func writeSynced(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	return err
}

// themeTitle é o nome de dentro do arquivo de tema ("" se não lê).
func themeTitle(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	th, err := parseTheme(data, filepath.Base(path))
	if err != nil {
		return ""
	}
	return th.Name
}

// FormatTheme é o .toml de um tema próprio (mesmo formato dos embutidos).
func FormatTheme(name string, t Theme) []byte {
	c := func(v uint32) string { return fmt.Sprintf("%q", fmt.Sprintf("#%06x", v&0xffffff)) }
	var b strings.Builder
	fmt.Fprintf(&b, "name = %q\nforeground = %s\nbackground = %s\ncursor = %s\nselection = %s\nansi = [\n",
		name, c(t.FG), c(t.BG), c(t.Cursor), c(t.SelBG))
	for i := 0; i < 16; i += 4 {
		fmt.Fprintf(&b, "  %s, %s, %s, %s,\n", c(t.ANSI[i]), c(t.ANSI[i+1]), c(t.ANSI[i+2]), c(t.ANSI[i+3]))
	}
	b.WriteString("]\n")
	return []byte(b.String())
}
