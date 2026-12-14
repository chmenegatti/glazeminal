package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const profileHeader = "# Perfil do Glazeminal: só as chaves definidas aqui mudam a config.\n"

// activeProfile é o perfil ativo escrito no config.toml ("" = nenhum).
func activeProfile(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		return ""
	}
	c, _, _ := ParseDetailed(data)
	return c.Profile
}

// checkNew valida o nome e garante que não há outro perfil com ele (sem
// diferenciar maiúsculas); except é o próprio perfil num rename.
func checkNew(dir, name, except string) error {
	if err := ValidProfileName(name); err != nil {
		return err
	}
	for _, n := range ListProfiles(dir) {
		if strings.EqualFold(n, name) && !strings.EqualFold(n, except) {
			return fmt.Errorf("perfil %q já existe", name)
		}
	}
	return nil
}

// createExcl cria o arquivo só se ele não existir.
func createExcl(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("perfil %q já existe", strings.TrimSuffix(filepath.Base(path), ".toml"))
	}
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// NewProfile cria um perfil vazio (só o comentário de cabeçalho).
func NewProfile(dir, name string) error {
	if err := checkNew(dir, name, ""); err != nil {
		return err
	}
	return createExcl(filepath.Join(ProfilesDir(dir), name+".toml"), []byte(profileHeader))
}

// DuplicateProfile copia o perfil como "<nome> (cópia)", "(cópia 2)"…
// e devolve o nome criado.
func DuplicateProfile(dir, name string) (string, error) {
	src, ok := ProfilePath(dir, name)
	if !ok {
		return "", fmt.Errorf("perfil %q não existe", name)
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return "", err
	}
	base := strings.TrimSuffix(filepath.Base(src), ".toml")
	for i := 1; i < 1000; i++ {
		suf := " (cópia)"
		if i > 1 {
			suf = fmt.Sprintf(" (cópia %d)", i)
		}
		b := base
		for utf8.RuneCountInString(b+suf) > 40 {
			_, size := utf8.DecodeLastRuneInString(b)
			b = b[:len(b)-size]
		}
		b = strings.TrimRight(b, " ")
		n := b + suf
		if checkNew(dir, n, "") != nil {
			continue
		}
		return n, createExcl(filepath.Join(ProfilesDir(dir), n+".toml"), data)
	}
	return "", fmt.Errorf("cópias demais de %q", name)
}

// RenameProfile renomeia o arquivo; se era o ativo, o config.toml passa a
// apontar para o nome novo.
func RenameProfile(dir, old, name string) error {
	src, ok := ProfilePath(dir, old)
	if !ok {
		return fmt.Errorf("perfil %q não existe", old)
	}
	cur := strings.TrimSuffix(filepath.Base(src), ".toml")
	if err := checkNew(dir, name, cur); err != nil {
		return err
	}
	dst := filepath.Join(ProfilesDir(dir), name+".toml")
	// só maiúsculas mudam: passa por um nome temporário (sistemas de
	// arquivos que não diferenciam maiúsculas)
	tmp := filepath.Join(ProfilesDir(dir), ".renomeando-"+name+".toml")
	if err := os.Rename(src, tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Rename(tmp, src)
		return err
	}
	if strings.EqualFold(activeProfile(dir), cur) {
		if _, err := Set(dir, "profile", name); err != nil {
			return err
		}
	}
	return nil
}

// DeleteProfile apaga o arquivo do perfil; se era o ativo, o config.toml
// fica sem perfil.
func DeleteProfile(dir, name string) error {
	p, ok := ProfilePath(dir, name)
	if !ok {
		return fmt.Errorf("perfil %q não existe", name)
	}
	if err := os.Remove(p); err != nil {
		return err
	}
	if strings.EqualFold(activeProfile(dir), name) {
		if _, err := Set(dir, "profile", nil); err != nil {
			return err
		}
	}
	return nil
}
