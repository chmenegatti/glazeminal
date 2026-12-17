// Package config lê ~/.config/glazeminal/config.toml: padrões, validação,
// temas e hot reload. Erro de valor vira aviso e o campo fica no padrão;
// só erro de sintaxe impede a carga (aí vale a última config boa).
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Shell      []string // ShellLine dividida por espaços; vazio = $SHELL -l
	ShellLine  string
	Scrollback int
	// ShellIntegration injeta OSC 133/7 em bash, zsh e fish
	ShellIntegration bool
	// NotifyAfter: segundos de comando para avisar ao terminar fora de vista (0 = nunca)
	NotifyAfter int
	// RestoreSession reabre abas, splits e cwds da última sessão
	RestoreSession bool
	// CheckUpdates consulta o GitHub ao abrir, no máximo uma vez por dia
	CheckUpdates bool
	Font         Font
	Theme        ThemeRef
	Cursor       Cursor
	Keys         map[string]Keys // ação → teclas normalizadas
	// Profile é o perfil ativo (profiles/<nome>.toml); vazio = nenhum
	Profile string
	// Plugins é a configuração de cada plugin ([plugin.<nome>]): valor
	// string como está, o resto em JSON (vira a config do Extism)
	Plugins map[string]map[string]string
}

type Font struct {
	Family     string  `json:"family"` // vazio = pilha padrão do front
	Size       float64 `json:"size"`
	LineHeight float64 `json:"lineHeight"`
	Padding    int     `json:"padding"`
	Ligatures  bool    `json:"ligatures"` // desenha sequências como texto para formar ligaduras
}

type ThemeRef struct{ Name string }

type Cursor struct {
	Style string `json:"style"` // block | underline | bar
	Blink bool   `json:"blink"`
}

// Keys aceita no TOML uma string ("" desliga) ou uma lista.
type Keys []string

func (k *Keys) UnmarshalTOML(v any) error {
	switch x := v.(type) {
	case string:
		if x == "" {
			*k = Keys{}
		} else {
			*k = Keys{x}
		}
	case []any:
		out := Keys{}
		for _, e := range x {
			s, ok := e.(string)
			if !ok {
				return fmt.Errorf("tecla %v não é texto", e)
			}
			if s != "" {
				out = append(out, s)
			}
		}
		*k = out
	default:
		return fmt.Errorf("esperava texto ou lista de textos")
	}
	return nil
}

// Actions são as ações que podem ter atalho, em ordem alfabética (a ordem
// decide quem fica com a tecla num conflito).
var Actions = []string{
	"close", "command_palette", "copy", "copy_output", "focus_down", "focus_left", "focus_right", "focus_up",
	"font_down", "font_reset", "font_up", "help", "hints", "new_tab", "paste", "player", "preferences", "profile_switch", "prompt_next",
	"prompt_prev", "search", "split_down", "split_right", "sync", "tab_next",
	"tab_prev", "theme_switch", "zoom",
}

func Default() Config {
	return Config{
		Scrollback: 10_000, ShellIntegration: true, NotifyAfter: 10, RestoreSession: true, CheckUpdates: true,
		Font:   Font{Size: 14, LineHeight: 1.2},
		Theme:  ThemeRef{Name: "glazeminal"},
		Cursor: Cursor{Style: "block", Blink: true},
		Keys: map[string]Keys{
			"close":           {"ctrl+shift+w"},
			"command_palette": {"ctrl+shift+p"},
			"copy":            {"ctrl+shift+c"},
			"copy_output":     {},
			"focus_down":      {"alt+down"},
			"focus_left":      {"alt+left"},
			"focus_right":     {"alt+right"},
			"focus_up":        {"alt+up"},
			"font_down":       {"ctrl+minus"},
			"font_reset":      {"ctrl+0"},
			"font_up":         {"ctrl+equal", "ctrl+shift+equal", "ctrl+plus"},
			"help":            {"f1"},
			"hints":           {"ctrl+shift+h"},
			"new_tab":         {"ctrl+shift+t"},
			"paste":           {"ctrl+shift+v"},
			"player":          {"ctrl+shift+m"},
			"preferences":     {"ctrl+comma"},
			"profile_switch":  {"ctrl+shift+comma"},
			"prompt_next":     {"ctrl+shift+down"},
			"prompt_prev":     {"ctrl+shift+up"},
			"search":          {"ctrl+shift+f"},
			"split_down":      {"ctrl+alt+d", "ctrl+shift+o"},
			"split_right":     {"ctrl+alt+r", "ctrl+shift+e"},
			"sync":            {"ctrl+alt+s"},
			"tab_next":        {"ctrl+pagedown"},
			"tab_prev":        {"ctrl+pageup"},
			"theme_switch":    {"ctrl+shift+period"},
			"zoom":            {"ctrl+shift+x"},
		},
	}
}

// Path é o config.toml do usuário ($XDG_CONFIG_HOME ou ~/.config).
func Path() string { return filepath.Join(Dir(), "config.toml") }

// Dir é o diretório da config (temas em Dir()/themes).
func Dir() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "glazeminal")
}

// file espelha o TOML com ponteiros: nil = não está no arquivo.
type file struct {
	Shell      *string `toml:"shell"`
	Profile    *string `toml:"profile"`
	Scrollback *int    `toml:"scrollback"`
	ShellInt   *bool   `toml:"shell_integration"`
	NotifyAft  *int    `toml:"notify_after"`
	Restore    *bool   `toml:"restore_session"`
	Updates    *bool   `toml:"check_updates"`
	Font       struct {
		Family     *string  `toml:"family"`
		Size       *float64 `toml:"size"`
		LineHeight *float64 `toml:"line_height"`
		Padding    *int     `toml:"padding"`
		Ligatures  *bool    `toml:"ligatures"`
	} `toml:"font"`
	Theme struct {
		Name *string `toml:"name"`
	} `toml:"theme"`
	Cursor struct {
		Style *string `toml:"style"`
		Blink *bool   `toml:"blink"`
	} `toml:"cursor"`
	Keys map[string]Keys `toml:"keys"`
	// Plugin: [plugin.<nome>], entregue ao plugin sem validar
	Plugin map[string]map[string]any `toml:"plugin"`
}

// Warning é um aviso de valor ruim com a chave TOML a que se refere
// ("scrollback", "font.size", "keys.split_right").
type Warning struct{ Key, Text string }

// Parse lê o TOML sobre os padrões. Devolve avisos para valores ruins
// (o campo fica no padrão) e erro só para sintaxe.
func Parse(data []byte) (Config, []string, error) {
	c, ws, err := ParseDetailed(data)
	var out []string
	for _, w := range ws {
		out = append(out, w.Text)
	}
	return c, out, err
}

// ParseDetailed é o Parse com cada aviso ligado à sua chave.
func ParseDetailed(data []byte) (Config, []Warning, error) {
	c := Default()
	var f file
	md, err := toml.Decode(string(data), &f)
	if err != nil {
		return c, nil, fmt.Errorf("config.toml, %s", tomlError(data, err))
	}
	var warn []Warning
	wk := func(key, format string, a ...any) { warn = append(warn, Warning{key, fmt.Sprintf(format, a...)}) }
	for _, k := range md.Undecoded() {
		if len(k) > 0 && k[0] == "plugin" { // tabela livre do plugin
			continue
		}
		wk(k.String(), "config.toml: chave desconhecida %q", k.String())
	}

	f.apply(&c, func(key, format string, a ...any) { wk(key, "config.toml: "+format, a...) })
	if v := f.Profile; v != nil {
		c.Profile = strings.TrimSpace(*v)
	}
	c.Plugins = pluginTables(f.Plugin)

	explicit := map[string]bool{}
	for action, keys := range f.Keys {
		if !slices.Contains(Actions, action) {
			wk("keys."+action, "config.toml: [keys] ação desconhecida %q", action)
			continue
		}
		norm := Keys{}
		ok := true
		for _, k := range keys {
			n, err := NormalizeKey(k)
			if err != nil {
				wk("keys."+action, "config.toml: [keys] %s: %v; mantendo o padrão", action, err)
				ok = false
				break
			}
			norm = append(norm, n)
		}
		if ok {
			c.Keys[action] = norm
			explicit[action] = true
		}
	}
	// conflitos: atalho escrito pelo usuário vence o padrão; entre dois do
	// mesmo tipo, fica a primeira ação em ordem alfabética
	order := make([]string, 0, len(Actions))
	for _, a := range Actions {
		if explicit[a] {
			order = append(order, a)
		}
	}
	for _, a := range Actions {
		if !explicit[a] {
			order = append(order, a)
		}
	}
	owner := map[string]string{}
	for _, a := range order {
		kept := Keys{}
		for _, k := range c.Keys[a] {
			if o, dup := owner[k]; dup {
				wk("keys."+a, "config.toml: [keys] %q está em %s e %s; fica com %s", k, o, a, o)
				continue
			}
			owner[k] = a
			kept = append(kept, k)
		}
		c.Keys[a] = kept
	}
	return c, warn, nil
}

// apply valida e aplica sobre c os campos presentes em f (sem [keys] nem
// profile); wk recebe a chave e o aviso sem prefixo de arquivo.
func (f file) apply(c *Config, wk func(key, format string, a ...any)) {
	if f.Shell != nil {
		c.ShellLine = strings.TrimSpace(*f.Shell)
		c.Shell = strings.Fields(c.ShellLine)
	}
	if v := f.Scrollback; v != nil {
		if *v < 100 || *v > 1_000_000 {
			wk("scrollback", "scrollback = %d fora de 100–1000000; usando %d", *v, c.Scrollback)
		} else {
			c.Scrollback = *v
		}
	}
	if v := f.NotifyAft; v != nil {
		if *v < 0 || *v > 86400 {
			wk("notify_after", "notify_after = %d fora de 0–86400; usando %d", *v, c.NotifyAfter)
		} else {
			c.NotifyAfter = *v
		}
	}
	if v := f.ShellInt; v != nil {
		c.ShellIntegration = *v
	}
	if v := f.Restore; v != nil {
		c.RestoreSession = *v
	}
	if v := f.Updates; v != nil {
		c.CheckUpdates = *v
	}
	if v := f.Font.Family; v != nil {
		c.Font.Family = strings.TrimSpace(*v)
	}
	if v := f.Font.Size; v != nil {
		if *v < 6 || *v > 72 {
			wk("font.size", "font.size = %v fora de 6–72; usando %v", *v, c.Font.Size)
		} else {
			c.Font.Size = *v
		}
	}
	if v := f.Font.LineHeight; v != nil {
		if *v < 0.8 || *v > 3 {
			wk("font.line_height", "font.line_height = %v fora de 0,8–3; usando %v", *v, c.Font.LineHeight)
		} else {
			c.Font.LineHeight = *v
		}
	}
	if v := f.Font.Ligatures; v != nil {
		c.Font.Ligatures = *v
	}
	if v := f.Font.Padding; v != nil {
		if *v < 0 || *v > 100 {
			wk("font.padding", "font.padding = %d fora de 0–100; usando %d", *v, c.Font.Padding)
		} else {
			c.Font.Padding = *v
		}
	}
	if v := f.Theme.Name; v != nil && strings.TrimSpace(*v) != "" {
		c.Theme.Name = strings.ToLower(strings.TrimSpace(*v))
	}
	if v := f.Cursor.Style; v != nil {
		switch s := strings.ToLower(*v); s {
		case "block", "underline", "bar":
			c.Cursor.Style = s
		default:
			wk("cursor.style", "cursor.style = %q inválido (block, underline ou bar); usando %q", *v, c.Cursor.Style)
		}
	}
	if v := f.Cursor.Blink; v != nil {
		c.Cursor.Blink = *v
	}
}

var modOrder = []string{"ctrl", "alt", "shift", "meta"}

var namedKeys = []string{
	"left", "right", "up", "down", "pageup", "pagedown", "home", "end", "tab", "enter",
	"space", "insert", "delete", "equal", "minus", "plus", "comma", "period", "escape", "backspace",
}

// NormalizeKey valida "Ctrl+Shift+T" e devolve "ctrl+shift+t", com os
// modificadores sempre na ordem ctrl, alt, shift, meta.
func NormalizeKey(s string) (string, error) {
	parts := strings.Split(strings.ToLower(strings.ReplaceAll(s, " ", "")), "+")
	key := parts[len(parts)-1]
	mods := map[string]bool{}
	for _, m := range parts[:len(parts)-1] {
		if !slices.Contains(modOrder, m) {
			return "", fmt.Errorf("tecla %q: modificador %q desconhecido", s, m)
		}
		if mods[m] {
			return "", fmt.Errorf("tecla %q: %s repetido", s, m)
		}
		mods[m] = true
	}
	if !validKey(key) {
		return "", fmt.Errorf("tecla %q: %q não é uma tecla conhecida", s, key)
	}
	var b strings.Builder
	for _, m := range modOrder {
		if mods[m] {
			b.WriteString(m + "+")
		}
	}
	b.WriteString(key)
	return b.String(), nil
}

func validKey(k string) bool {
	if len(k) == 1 && (k[0] >= 'a' && k[0] <= 'z' || k[0] >= '0' && k[0] <= '9') {
		return true
	}
	if len(k) >= 2 && k[0] == 'f' {
		var n int
		if _, err := fmt.Sscanf(k[1:], "%d", &n); err == nil && n >= 1 && n <= 12 && fmt.Sprint(n) == k[1:] {
			return true
		}
	}
	return slices.Contains(namedKeys, k)
}

var typeErrRe = regexp.MustCompile(`^toml: (?:line (\d+) )?\(last key "([^"]*)"\): incompatible types`)

// tomlError resume um erro do toml em pt-BR: "linha N: motivo". Tipo
// errado vira "campo X com tipo errado" em vez do texto do decodificador.
func tomlError(data []byte, err error) string {
	var pe toml.ParseError
	if !errors.As(err, &pe) {
		// erro de tipo do decodificador não é ParseError: só texto
		if m := typeErrRe.FindStringSubmatch(err.Error()); m != nil {
			if m[1] == "" {
				return fmt.Sprintf("campo %q com tipo errado", m[2])
			}
			return fmt.Sprintf("linha %s: campo %q com tipo errado", m[1], m[2])
		}
		return err.Error()
	}
	// o erro num fim de linha sai com a linha seguinte; conta pelo byte
	line := pe.Position.Line
	if s := pe.Position.Start; s > 0 && s <= len(data) {
		line = strings.Count(string(data[:s]), "\n") + 1
	}
	if strings.Contains(pe.Message, "incompatible types") || strings.Contains(pe.Message, "type mismatch") {
		key := pe.LastKey
		if key == "" {
			key = "?"
		}
		return fmt.Sprintf("linha %d: campo %q com tipo errado", line, key)
	}
	return fmt.Sprintf("linha %d: %s", line, pe.Message)
}

// pluginTables passa [plugin.<nome>] para strings: string fica como está,
// número, booleano, lista e tabela viram JSON.
func pluginTables(in map[string]map[string]any) map[string]map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]map[string]string, len(in))
	for name, tbl := range in {
		m := make(map[string]string, len(tbl))
		for k, v := range tbl {
			if s, ok := v.(string); ok {
				m[k] = s
				continue
			}
			if b, err := json.Marshal(v); err == nil {
				m[k] = string(b)
			}
		}
		out[name] = m
	}
	return out
}
