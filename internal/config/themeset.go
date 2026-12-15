package config

import (
	"os"
	"path/filepath"
	"slices"
)

// SetTheme grava o tema escolhido na troca rápida: no perfil ativo se ele
// define theme.name (senão a troca não teria efeito), e no config.toml nos
// outros casos (sem perfil, perfil sem tema, sumido ou quebrado).
func SetTheme(dir, name string) (warning string, err error) {
	if prof := activeProfileWithTheme(dir); prof != "" {
		return SetProfile(dir, prof, "theme.name", name)
	}
	return Set(dir, "theme.name", name)
}

// activeProfileWithTheme é o perfil do config.toml quando o arquivo dele
// existe, lê sem erro e define theme.name; senão "".
func activeProfileWithTheme(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		return ""
	}
	c, _, err := Parse(data)
	if err != nil || c.Profile == "" {
		return ""
	}
	p, ok := ProfilePath(dir, c.Profile)
	if !ok {
		return ""
	}
	pd, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	pf, _, err := ParseProfile(pd)
	if err != nil || !slices.Contains(pf.Keys(), "theme.name") {
		return ""
	}
	return c.Profile
}
