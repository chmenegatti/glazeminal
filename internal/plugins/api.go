package plugins

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Limites da API do painel.
const (
	MaxAPIBytes   = 1 << 20 // mensagem do painel
	MaxCopyBytes  = 1 << 20
	MaxToastRunes = 300
)

// APIEnv é o que a API do painel pode fazer no terminal (o workspace dá).
type APIEnv struct {
	Selection func() string      // seleção do painel do terminal em foco
	Paste     func(string) error // cola (já limpo) no painel do terminal; erro = recusou
	Copy      func(string)
	Toast     func(string)
}

// API atende uma chamada do painel do plugin name: confere a permissão do
// manifesto permitido e executa. Erros em pt-BR, prontos para o painel.
func (m *Manager) API(name, op string, args json.RawMessage, env APIEnv) (any, error) {
	if len(args) > MaxAPIBytes {
		return nil, errors.New("mensagem grande demais")
	}
	m.mu.Lock()
	i := slices.IndexFunc(m.ready, func(p *plugin) bool { return p.man.Name == name })
	var p *plugin
	if i >= 0 {
		p = m.ready[i]
	}
	m.mu.Unlock()
	if p == nil || p.man.Panel == nil {
		return nil, fmt.Errorf("%s: plugin não carregado", name)
	}
	var a struct {
		Key   string          `json:"key"`
		Value json.RawMessage `json:"value"`
		Text  string          `json:"text"`
		Fn    string          `json:"fn"`
		Input string          `json:"input"`
	}
	if len(args) > 0 {
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, errors.New("argumentos inválidos")
		}
	}
	need := map[string]string{"selection": PermPaneRead, "storage.get": PermStorage, "storage.set": PermStorage,
		"storage.keys": PermStorage, "paste": PermPaneWrite, "copy": "", "toast": "", "call": ""}
	perm, known := need[op]
	if !known {
		return nil, fmt.Errorf("operação desconhecida: %s", op)
	}
	if perm != "" && !slices.Contains(p.man.Permissions, perm) {
		return nil, errors.New("sem permissão: " + perm)
	}
	st := Storage{Dir: m.o.DataDir}
	switch op {
	case "selection":
		return env.Selection(), nil
	case "storage.get":
		return st.Get(name, a.Key)
	case "storage.set":
		if a.Value == nil {
			a.Value = json.RawMessage("null")
		}
		return nil, st.Set(name, a.Key, a.Value)
	case "storage.keys":
		return st.Keys(name)
	case "paste":
		if err := env.Paste(cleanPaste(a.Text)); err != nil {
			return nil, err
		}
	case "copy":
		env.Copy(clip(a.Text, MaxCopyBytes))
	case "toast":
		env.Toast(clipRunes(a.Text, MaxToastRunes))
	case "call":
		if a.Fn == "" || a.Fn == "links" || a.Fn == "command" || strings.HasPrefix(a.Fn, "_") {
			return nil, fmt.Errorf("export não pode ser chamado: %q", a.Fn)
		}
		b, err := p.call(a.Fn, []byte(a.Input), CommandTimeout)
		if err != nil {
			m.failed(p, err, false)
			return nil, fmt.Errorf("%s: %v", name, err)
		}
		return string(b), nil
	}
	return nil, nil
}

// cleanPaste tira o Enter do fim e os caracteres de controle (menos tab e
// quebra de linha): o plugin cola, quem roda é você.
func cleanPaste(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' {
			return r
		}
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || r == utf8.RuneError {
			return -1
		}
		return r
	}, s)
	return strings.TrimRight(s, "\n")
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[:n]
	for !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

func clipRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
