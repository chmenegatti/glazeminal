package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
)

// ProfileInfo é o perfil ativo já aplicado: o nome (como está no disco) e
// o que só vale ao abrir painel. Name vazio = sem perfil.
type ProfileInfo struct {
	Name string
	Cwd  string   // vazio = não definido
	Env  []string // "NOME=valor", somado ao ambiente do processo
}

// profileAllowed são as chaves que um perfil pode definir.
var profileAllowed = map[string]bool{
	"shell": true, "cwd": true, "env": true, "scrollback": true, "theme.name": true,
	"font.family": true, "font.size": true, "font.line_height": true, "font.ligatures": true,
}

// ProfileFile é um profiles/<nome>.toml lido: os campos da config que ele
// define (só os permitidos) mais cwd e env.
type ProfileFile struct {
	file
	Cwd *string  `toml:"cwd"`
	Env []string `toml:"env"`

	keys []string // chaves permitidas presentes, em ordem de PrefKeys/arquivo
}

// Keys são as chaves TOML (permitidas) que o perfil define.
func (p ProfileFile) Keys() []string { return p.keys }

// ValidProfileName diz se name serve de nome de perfil (e de arquivo).
func ValidProfileName(name string) error {
	n := utf8.RuneCountInString(name)
	if n == 0 || n > 40 {
		return fmt.Errorf("nome de perfil deve ter de 1 a 40 caracteres")
	}
	if name[0] == ' ' || name[0] == '.' {
		return fmt.Errorf("nome de perfil não pode começar por espaço ou ponto")
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(" -_()", r) {
			return fmt.Errorf("nome de perfil com caractere inválido %q", r)
		}
	}
	return nil
}

// ProfilesDir é o diretório dos perfis.
func ProfilesDir(dir string) string { return filepath.Join(dir, "profiles") }

// ProfilePath acha o arquivo do perfil sem diferenciar maiúsculas.
func ProfilePath(dir, name string) (string, bool) {
	if ValidProfileName(name) != nil {
		return "", false
	}
	for _, n := range ListProfiles(dir) {
		if strings.EqualFold(n, name) {
			return filepath.Join(ProfilesDir(dir), n+".toml"), true
		}
	}
	return "", false
}

// ListProfiles lista os nomes dos perfis em ordem alfabética (sem
// diferenciar maiúsculas); arquivos de nome inválido ficam de fora.
func ListProfiles(dir string) []string {
	es, _ := os.ReadDir(ProfilesDir(dir))
	out := []string{}
	for _, e := range es {
		name, ok := strings.CutSuffix(e.Name(), ".toml")
		if !ok || e.IsDir() || ValidProfileName(name) != nil {
			continue
		}
		out = append(out, name)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := strings.ToLower(out[i]), strings.ToLower(out[j])
		if a != b {
			return a < b
		}
		return out[i] < out[j]
	})
	return out
}

// ParseProfile lê um perfil. Chave que não vale em perfil vira aviso e é
// ignorada; o erro é só de sintaxe. Avisos saem sem prefixo de arquivo.
func ParseProfile(data []byte) (ProfileFile, []Warning, error) {
	var p ProfileFile
	md, err := toml.Decode(string(data), &p)
	if err != nil {
		return ProfileFile{}, nil, errors.New(tomlError(data, err))
	}
	var warn []Warning
	for _, k := range md.Keys() {
		key := k.String()
		if md.Type(k...) == "Hash" {
			continue // cabeçalho de tabela: as chaves dela contam
		}
		if !profileAllowed[key] {
			warn = append(warn, Warning{key, fmt.Sprintf("chave %q não vale em perfil", key)})
			continue
		}
		p.keys = append(p.keys, key)
	}
	// só as permitidas chegam ao apply
	f := file{Shell: p.Shell, Scrollback: p.Scrollback}
	f.Theme.Name = p.Theme.Name
	f.Font.Family, f.Font.Size, f.Font.LineHeight, f.Font.Ligatures = p.Font.Family, p.Font.Size, p.Font.LineHeight, p.Font.Ligatures
	p.file = f
	return p, warn, nil
}

// Apply aplica o perfil sobre c com as mesmas faixas do config.toml e
// devolve cwd (com ~ expandido) e env válidos, mais os avisos.
func (p ProfileFile) Apply(c *Config) (cwd string, env []string, warns []Warning) {
	p.file.apply(c, func(key, format string, a ...any) {
		warns = append(warns, Warning{key, fmt.Sprintf(format, a...)})
	})
	if p.Cwd != nil {
		cwd = strings.TrimSpace(*p.Cwd)
		if cwd == "~" || strings.HasPrefix(cwd, "~/") {
			if home, err := os.UserHomeDir(); err == nil {
				cwd = filepath.Join(home, cwd[1:])
			}
		}
	}
	for _, e := range p.Env {
		if i := strings.IndexByte(e, '='); i > 0 {
			env = append(env, e)
		} else {
			warns = append(warns, Warning{"env", fmt.Sprintf("env: %q não tem a forma NOME=valor", e)})
		}
	}
	return cwd, env, warns
}

// applyProfile sobrepõe o perfil c.Profile à config; sem perfil, perfil
// sumido ou quebrado, devolve só avisos (prefixados com o nome).
func applyProfile(dir string, c *Config) (ProfileInfo, []string) {
	if c.Profile == "" {
		return ProfileInfo{}, nil
	}
	path, ok := ProfilePath(dir, c.Profile)
	if !ok {
		return ProfileInfo{}, []string{fmt.Sprintf("perfil %q não existe; usando a config sem perfil", c.Profile)}
	}
	name := strings.TrimSuffix(filepath.Base(path), ".toml")
	pre := fmt.Sprintf("perfil %q: ", name)
	data, err := os.ReadFile(path)
	if err != nil {
		return ProfileInfo{}, []string{pre + err.Error()}
	}
	p, ws, err := ParseProfile(data)
	if err != nil {
		return ProfileInfo{}, []string{pre + err.Error() + "; usando a config sem perfil"}
	}
	cwd, env, aw := p.Apply(c)
	var out []string
	for _, w := range append(ws, aw...) {
		out = append(out, pre+w.Text)
	}
	return ProfileInfo{Name: name, Cwd: cwd, Env: env}, out
}
