package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// KeyState é um atalho na tela de preferências: as teclas em vigor, as do
// padrão, se a ação está escrita no config.toml e o aviso de leitura dela.
type KeyState struct {
	Action  string   `json:"action"`
	Keys    []string `json:"keys"`
	Default []string `json:"default"`
	InFile  bool     `json:"inFile"`
	Warning string   `json:"warning,omitempty"`
}

// keyStates monta o estado dos atalhos na ordem de Actions.
func keyStates(c Config, raw map[string]any, wmap map[string]string) []KeyState {
	def := Default()
	tbl, _ := raw["keys"].(map[string]any)
	out := make([]KeyState, 0, len(Actions))
	for _, a := range Actions {
		_, in := tbl[a]
		out = append(out, KeyState{Action: a, Keys: append([]string{}, c.Keys[a]...),
			Default: append([]string{}, def.Keys[a]...), InFile: in, Warning: wmap["keys."+a]})
	}
	return out
}

// SetKeys grava atalhos no dir/config.toml numa escrita só: cada ação com
// lista vira keys.<ação> = [...] (teclas normalizadas; lista vazia desliga) e
// nil remove a linha (volta ao padrão). Ação ou tecla inválida é erro. Se o
// resultado gerar aviso novo (uma tecla em duas ações, por exemplo), nada é
// gravado e o aviso volta em warning.
func SetKeys(dir string, keys map[string][]string) (warning string, err error) {
	norm := map[string][]string{}
	for a, ks := range keys {
		if !slices.Contains(Actions, a) {
			return "", fmt.Errorf("ação %q desconhecida", a)
		}
		if ks == nil {
			norm[a] = nil
			continue
		}
		out := []string{}
		for _, k := range ks {
			n, err := NormalizeKey(k)
			if err != nil {
				return "", err
			}
			if !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
		norm[a] = out
	}
	p := filepath.Join(dir, "config.toml")
	if _, err := os.Stat(p); errors.Is(err, fs.ErrNotExist) {
		if _, err = EnsureFile(dir); err != nil {
			return "", err
		}
	}
	src, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	ov, oldWarns, err := configValues(src)
	if err != nil {
		return "", err
	}
	out := src
	for _, a := range Actions { // ordem fixa: gravação determinística
		ks, ok := norm[a]
		if !ok {
			continue
		}
		var v any
		if ks != nil {
			v = ks
		}
		if out, err = SetKey(out, "keys."+a, v); err != nil {
			return "", err
		}
	}
	nv, warns, err := configValues(out)
	if err != nil {
		return "", err
	}
	had := map[string]bool{}
	for _, w := range oldWarns {
		had[w.Text] = true
	}
	for _, w := range warns {
		if !had[w.Text] {
			return w.Text, nil
		}
	}
	for k := range ov {
		if k != "\x00keys" && ov[k] != nv[k] {
			return "", ErrUnsupported
		}
	}
	return "", writeFile(p, out)
}
