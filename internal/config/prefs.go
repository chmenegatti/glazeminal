package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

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
	// Profile é o perfil ativo que define a chave (só nos campos da base)
	Profile string `json:"profile,omitempty"`
}

// ProfileState é um perfil na tela: InFile/File = no arquivo do perfil,
// Effective = base + perfil, Default = valor da base (o que "Herdar" dá).
type ProfileState struct {
	Name   string      `json:"name"`
	Fields []PrefField `json:"fields"`
	Error  string      `json:"error,omitempty"`
}

// ThemeInfo é o que a tela precisa para a amostra de um tema.
// Name é a chave (arquivo), Title o nome de dentro do arquivo; User diz se
// é tema próprio (dir/themes).
type ThemeInfo struct {
	Name      string     `json:"name"`
	Title     string     `json:"title"`
	FG        uint32     `json:"fg"`
	BG        uint32     `json:"bg"`
	Cursor    uint32     `json:"cursor"`
	Selection uint32     `json:"selection"`
	ANSI      [16]uint32 `json:"ansi"`
	User      bool       `json:"user"`
}

// PrefsState é o estado da tela, sempre relido do disco. Com erro de
// sintaxe, Fields vem vazio (a tela mostra só o erro).
type PrefsState struct {
	Fields []PrefField `json:"fields"`
	Themes []ThemeInfo `json:"themes"`
	Error  string      `json:"error,omitempty"`
	Path   string      `json:"path"`
	// Profile é o perfil ativo (nome como no disco; "" = nenhum ou sumido)
	Profile string `json:"profile"`
	// Configured é o profile escrito no config.toml, mesmo sumido ou quebrado
	Configured string         `json:"configured"`
	Profiles   []ProfileState `json:"profiles"`
	// Keys são os atalhos, na ordem de Actions
	Keys []KeyState `json:"keys"`
}

// prefValues são os valores das chaves da tela numa Config.
func prefValues(c Config) map[string]any {
	return map[string]any{
		"shell": c.ShellLine, "scrollback": c.Scrollback, "shell_integration": c.ShellIntegration,
		"notify_after": c.NotifyAfter, "restore_session": c.RestoreSession, "check_updates": c.CheckUpdates, "theme.name": c.Theme.Name,
		"font.family": c.Font.Family, "font.size": c.Font.Size, "font.line_height": c.Font.LineHeight,
		"font.ligatures": c.Font.Ligatures, "font.padding": c.Font.Padding,
		"cursor.style": c.Cursor.Style, "cursor.blink": c.Cursor.Blink,
	}
}

// Prefs lê dir/config.toml e dir/themes e monta o estado da tela.
func Prefs(dir string) PrefsState {
	p := filepath.Join(dir, "config.toml")
	st := PrefsState{Path: p, Fields: []PrefField{}, Profiles: []ProfileState{}, Keys: []KeyState{}}
	themes, _ := Themes(filepath.Join(dir, "themes"))
	mine := userThemes(filepath.Join(dir, "themes"))
	for name, th := range themes {
		_, user := mine[name]
		st.Themes = append(st.Themes, ThemeInfo{Name: name, Title: th.Name, FG: th.FG, BG: th.BG,
			Cursor: th.Cursor, Selection: th.SelBG, ANSI: th.ANSI, User: user})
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
	st.Configured = c.Profile
	base := prefValues(c)
	base["cwd"], base["env"] = "", []string{}
	// perfil ativo: os campos que ele define mostram o valor dele
	from := map[string]bool{}
	if path, ok := ProfilePath(dir, c.Profile); ok && c.Profile != "" {
		if data, err := os.ReadFile(path); err == nil {
			if pf, _, err := ParseProfile(data); err == nil {
				st.Profile = strings.TrimSuffix(filepath.Base(path), ".toml")
				merged := c
				pf.Apply(&merged)
				mv := prefValues(merged)
				if _, ok := themes[merged.Theme.Name]; !ok {
					mv["theme.name"] = eff["theme.name"]
				}
				for _, k := range pf.Keys() {
					if _, ok := eff[k]; ok {
						eff[k], from[k] = mv[k], true
					}
				}
			}
		}
	}
	for _, k := range PrefKeys {
		f := PrefField{Key: k.Key, Effective: eff[k.Key], Default: def[k.Key], Warning: wmap[k.Key]}
		f.File, f.InFile = lookup(raw, k.Key)
		if from[k.Key] {
			f.Profile = st.Profile
		}
		st.Fields = append(st.Fields, f)
	}
	st.Keys = keyStates(c, raw, wmap)
	for _, name := range ListProfiles(dir) {
		st.Profiles = append(st.Profiles, profileState(dir, name, c, base))
	}
	return st
}

// profileState lê um perfil para a tela, sobre a config base c.
func profileState(dir, name string, c Config, base map[string]any) ProfileState {
	ps := ProfileState{Name: name, Fields: []PrefField{}}
	data, err := os.ReadFile(filepath.Join(ProfilesDir(dir), name+".toml"))
	if err != nil {
		ps.Error = err.Error()
		return ps
	}
	pf, ws, err := ParseProfile(data)
	if err != nil {
		ps.Error = err.Error()
		return ps
	}
	merged := c
	cwd, env, aw := pf.Apply(&merged)
	mv := prefValues(merged)
	if env == nil {
		env = []string{}
	}
	mv["cwd"], mv["env"] = cwd, env
	wmap := map[string]string{}
	for _, w := range append(ws, aw...) {
		wmap[w.Key] = w.Text
	}
	raw := map[string]any{}
	_, _ = toml.Decode(string(data), &raw)
	in := map[string]bool{}
	for _, k := range pf.Keys() {
		in[k] = true
	}
	for _, k := range ProfileKeys {
		f := PrefField{Key: k.Key, Effective: mv[k.Key], Default: base[k.Key], Warning: wmap[k.Key], InFile: in[k.Key]}
		if f.InFile {
			f.File, _ = lookup(raw, k.Key)
		}
		ps.Fields = append(ps.Fields, f)
	}
	return ps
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
