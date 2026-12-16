package config

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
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
	{"check_updates", "bool"},
	{"theme.name", "string"},
	{"font.family", "string"},
	{"font.size", "float"},
	{"font.line_height", "float"},
	{"font.ligatures", "bool"},
	{"font.padding", "int"},
	{"cursor.style", "string"},
	{"cursor.blink", "bool"},
}

// ProfileKeys são as chaves que um perfil pode definir, na ordem da tela.
var ProfileKeys = []struct{ Key, Kind string }{
	{"shell", "string"},
	{"cwd", "string"},
	{"env", "list"},
	{"scrollback", "int"},
	{"theme.name", "string"},
	{"font.family", "string"},
	{"font.size", "float"},
	{"font.line_height", "float"},
	{"font.ligatures", "bool"},
}

// baseKeys são as chaves que Set grava no config.toml: as da tela mais o
// perfil ativo.
var baseKeys = append(PrefKeys[:len(PrefKeys):len(PrefKeys)], struct{ Key, Kind string }{"profile", "string"})

func kindOf(keys []struct{ Key, Kind string }, key string) string {
	for _, k := range keys {
		if k.Key == key {
			return k.Kind
		}
	}
	return ""
}

// coerce converte o valor vindo do JSON (números chegam como float64) para
// o tipo da chave; nil passa (remover).
func coerce(keys []struct{ Key, Kind string }, key string, v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	kind := kindOf(keys, key)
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
		if key == "profile" && s != "" {
			if err := ValidProfileName(s); err != nil {
				return nil, err
			}
		}
		return s, nil
	case "list":
		var out []string
		switch l := v.(type) {
		case []string:
			out = l
		case []any:
			out = []string{}
			for _, e := range l {
				str, ok := e.(string)
				if !ok {
					return nil, fmt.Errorf("%s: item %v não é texto", key, e)
				}
				out = append(out, str)
			}
		default:
			return nil, fmt.Errorf("%s: valor %v de tipo errado", key, v)
		}
		return out, nil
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
	value, err = coerce(baseKeys, key, value)
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, "config.toml")
	if _, err := os.Stat(p); errors.Is(err, fs.ErrNotExist) {
		if _, err = EnsureFile(dir); err != nil {
			return "", err
		}
	}
	return setIn(dir, p, key, value, configValues)
}

// SetProfile é o Set no arquivo de um perfil existente.
func SetProfile(dir, name, key string, value any) (warning string, err error) {
	value, err = coerce(ProfileKeys, key, value)
	if err != nil {
		return "", err
	}
	p, ok := ProfilePath(dir, name)
	if !ok {
		return "", fmt.Errorf("perfil %q não existe", name)
	}
	return setIn(dir, p, key, value, profileValues)
}

// configValues são os valores de um config.toml que a rede de segurança
// compara (os atalhos entram como texto).
func configValues(data []byte) (map[string]any, []Warning, error) {
	c, ws, err := ParseDetailed(data)
	if err != nil {
		return nil, nil, err
	}
	v := prefValues(c)
	v["profile"] = c.Profile
	v["\x00keys"] = fmt.Sprint(c.Keys)
	return v, ws, nil
}

// profileValues são os valores efetivos das chaves que o perfil define
// (nil = não definida), com os avisos de leitura e de faixa.
func profileValues(data []byte) (map[string]any, []Warning, error) {
	p, ws, err := ParseProfile(data)
	if err != nil {
		return nil, nil, err
	}
	c := Default()
	cwd, env, aw := p.Apply(&c)
	all := prefValues(c)
	all["cwd"], all["env"] = cwd, fmt.Sprint(env)
	v := map[string]any{}
	for _, k := range ProfileKeys {
		v[k.Key] = nil
	}
	for _, k := range p.Keys() {
		v[k] = all[k]
	}
	return v, append(ws, aw...), nil
}

// setIn é o miolo de Set e SetProfile sobre o arquivo path.
func setIn(dir, path, key string, value any, values func([]byte) (map[string]any, []Warning, error)) (string, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	ov, oldWarns, err := values(src)
	if err != nil {
		return "", err
	}
	out, err := SetKey(src, key, value)
	if err != nil {
		return "", err
	}
	nv, warns, err := values(out)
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
	for k := range ov {
		if k != key && ov[k] != nv[k] {
			return "", ErrUnsupported
		}
	}
	if key == "theme.name" && value != nil {
		themes, _ := Themes(filepath.Join(dir, "themes"))
		if _, ok := themes[value.(string)]; !ok {
			return fmt.Sprintf("tema %q não existe", value), nil
		}
	}
	return "", writeFile(path, out)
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
