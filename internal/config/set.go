package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// PrefKeys são as chaves que a tela de preferências edita, com o tipo do
// valor: "string", "bool", "int" ou "float".
var PrefKeys = []struct{ Key, Kind string }{
	{"shell", "string"},
	{"scrollback", "int"},
	{"shell_integration", "bool"},
	{"notify_after", "int"},
	{"restore_session", "bool"},
	{"theme.name", "string"},
	{"font.family", "string"},
	{"font.size", "float"},
	{"font.line_height", "float"},
	{"font.ligatures", "bool"},
	{"font.padding", "int"},
	{"cursor.style", "string"},
	{"cursor.blink", "bool"},
}

func prefKind(key string) string {
	for _, k := range PrefKeys {
		if k.Key == key {
			return k.Kind
		}
	}
	return ""
}

// coerce converte o valor vindo do JSON (números chegam como float64) para
// o tipo da chave; nil passa (remover).
func coerce(key string, v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	kind := prefKind(key)
	switch kind {
	case "":
		return nil, fmt.Errorf("chave %q não editável pela tela", key)
	case "string":
		s, ok := v.(string)
		if !ok {
			break
		}
		if key == "theme.name" {
			s = strings.ToLower(strings.TrimSpace(s))
		}
		return s, nil
	case "bool":
		if b, ok := v.(bool); ok {
			return b, nil
		}
	case "int":
		switch n := v.(type) {
		case int:
			return n, nil
		case float64:
			if n == math.Trunc(n) && math.Abs(n) < 1e15 {
				return int(n), nil
			}
			return nil, fmt.Errorf("%s: %v não é inteiro", key, n)
		}
	case "float":
		switch n := v.(type) {
		case float64:
			return n, nil
		case int:
			return float64(n), nil
		}
	}
	return nil, fmt.Errorf("%s: valor %v de tipo errado", key, v)
}

// Set grava uma chave no dir/config.toml pela tela de preferências: relê o
// arquivo (edições à mão não se perdem), cria-o pelo template se faltar,
// edita só a linha da chave e valida com o Parse. Valor que o Parse
// rejeitaria volta em warning e nada é gravado; err é erro de sintaxe do
// arquivo, chave/valor inválido ou falha de E/S. value nil remove a chave.
func Set(dir, key string, value any) (warning string, err error) {
	value, err = coerce(key, value)
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, "config.toml")
	src, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		if _, err = EnsureFile(dir); err != nil {
			return "", err
		}
		src, err = os.ReadFile(p)
	}
	if err != nil {
		return "", err
	}
	if _, _, err := ParseDetailed(src); err != nil {
		return "", err
	}
	out, err := SetKey(src, key, value)
	if err != nil {
		return "", err
	}
	oldCfg, oldWarns, _ := ParseDetailed(src)
	newCfg, warns, err := ParseDetailed(out)
	if err != nil {
		return "", err
	}
	for _, w := range warns {
		if w.Key == key {
			return w.Text, nil
		}
	}
	// rede de segurança: a edição só pode mudar a própria chave e não pode
	// criar aviso novo em outra
	had := map[string]bool{}
	for _, w := range oldWarns {
		had[w.Text] = true
	}
	for _, w := range warns {
		if !had[w.Text] {
			return "", ErrUnsupported
		}
	}
	ov, nv := prefValues(oldCfg), prefValues(newCfg)
	for k := range ov {
		if k != key && ov[k] != nv[k] {
			return "", ErrUnsupported
		}
	}
	if !maps.EqualFunc(oldCfg.Keys, newCfg.Keys, slices.Equal) {
		return "", ErrUnsupported
	}
	if key == "theme.name" && value != nil {
		themes, _ := Themes(filepath.Join(dir, "themes"))
		if _, ok := themes[value.(string)]; !ok {
			return fmt.Sprintf("tema %q não existe", value), nil
		}
	}
	return "", writeFile(p, out)
}

// writeFile grava atômico (temporário + rename) no alvo real de path,
// seguindo symlink (dotfiles continuam link) e mantendo a permissão do
// arquivo existente (0600 se novo).
func writeFile(path string, data []byte) error {
	real := path
	if r, err := filepath.EvalSymlinks(path); err == nil {
		real = r
	}
	perm := fs.FileMode(0o600)
	if st, err := os.Stat(real); err == nil {
		perm = st.Mode().Perm()
	}
	f, err := os.CreateTemp(filepath.Dir(real), ".config-*.toml")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp) // sem efeito depois do rename
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Chmod(perm); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, real)
}
