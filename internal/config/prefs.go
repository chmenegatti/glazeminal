package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"github.com/BurntSushi/toml"
)

// PrefField é um campo da tela de preferências: o valor escrito no arquivo
// (cru, mesmo inválido), o efetivo, o padrão e o aviso da chave.
type PrefField struct {
	Key       string `json:"key"`
	InFile    bool   `json:"inFile"`
	File      any    `json:"file,omitempty"`
	Effective any    `json:"effective"`
	Default   any    `json:"default"`
	Warning   string `json:"warning,omitempty"`
}

// ThemeInfo é o que a tela precisa para a amostra de um tema.
type ThemeInfo struct {
	Name string    `json:"name"`
	FG   uint32    `json:"fg"`
	BG   uint32    `json:"bg"`
	ANSI [8]uint32 `json:"ansi"`
}

// PrefsState é o estado da tela, sempre relido do disco. Com erro de
// sintaxe, Fields vem vazio (a tela mostra só o erro).
type PrefsState struct {
	Fields []PrefField `json:"fields"`
	Themes []ThemeInfo `json:"themes"`
	Error  string      `json:"error,omitempty"`
	Path   string      `json:"path"`
}

// prefValues são os valores das chaves da tela numa Config.
func prefValues(c Config) map[string]any {
	return map[string]any{
		"shell": c.ShellLine, "scrollback": c.Scrollback, "shell_integration": c.ShellIntegration,
		"notify_after": c.NotifyAfter, "restore_session": c.RestoreSession, "theme.name": c.Theme.Name,
		"font.family": c.Font.Family, "font.size": c.Font.Size, "font.line_height": c.Font.LineHeight,
		"font.ligatures": c.Font.Ligatures, "font.padding": c.Font.Padding,
		"cursor.style": c.Cursor.Style, "cursor.blink": c.Cursor.Blink,
	}
}

// Prefs lê dir/config.toml e dir/themes e monta o estado da tela.
func Prefs(dir string) PrefsState {
	p := filepath.Join(dir, "config.toml")
	st := PrefsState{Path: p, Fields: []PrefField{}}
	themes, _ := Themes(filepath.Join(dir, "themes"))
	for name, th := range themes {
		ti := ThemeInfo{Name: name, FG: th.FG, BG: th.BG}
		copy(ti.ANSI[:], th.ANSI[:8])
		st.Themes = append(st.Themes, ti)
	}
	sort.Slice(st.Themes, func(i, j int) bool { return st.Themes[i].Name < st.Themes[j].Name })

	data, err := os.ReadFile(p)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		st.Error = fmt.Sprintf("config.toml: %v", err)
		return st
	}
	c, warns, err := ParseDetailed(data)
	if err != nil {
		st.Error = err.Error()
		return st
	}
	raw := map[string]any{}
	_, _ = toml.Decode(string(data), &raw)
	wmap := map[string]string{}
	for _, w := range warns {
		wmap[w.Key] = w.Text
	}
	eff, def := prefValues(c), prefValues(Default())
	if _, ok := themes[c.Theme.Name]; !ok {
		wmap["theme.name"] = fmt.Sprintf("tema %q não existe; usando glazeminal", c.Theme.Name)
		eff["theme.name"] = "glazeminal"
	}
	for _, k := range PrefKeys {
		f := PrefField{Key: k.Key, Effective: eff[k.Key], Default: def[k.Key], Warning: wmap[k.Key]}
		f.File, f.InFile = lookup(raw, k.Key)
		st.Fields = append(st.Fields, f)
	}
	return st
}

// lookup acha "tabela.chave" no TOML decodificado em mapas.
func lookup(raw map[string]any, key string) (any, bool) {
	for i := 0; i < len(key); i++ {
		if key[i] == '.' {
			t, ok := raw[key[:i]].(map[string]any)
			if !ok {
				return nil, false
			}
			v, ok := t[key[i+1:]]
			return v, ok
		}
	}
	v, ok := raw[key]
	return v, ok
}
