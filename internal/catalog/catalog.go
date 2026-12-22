// Package catalog é a coleção de plugins que vem dentro do Glazeminal:
// listar, instalar, atualizar e desinstalar na pasta de plugins. Plugin
// instalado daqui leva a marca .catalog; pasta sem ela é do usuário e o
// catálogo nunca mexe nela.
package catalog

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/BurntSushi/toml"
	"github.com/chmenegatti/glazeminal/internal/update"
)

// Marker é o arquivo que marca um plugin instalado pelo catálogo (conteúdo:
// a versão instalada).
const Marker = ".catalog"

// Entry é um plugin do catálogo.
type Entry struct{ Name, Version, Description, Category string }

// Action é um item da paleta: instalar, atualizar ou desinstalar.
type Action struct {
	Kind        string `json:"kind"` // "install" | "update" | "remove"
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	From        string `json:"from,omitempty"`
	To          string `json:"to,omitempty"`
}

var nameRE = regexp.MustCompile(`^[a-z0-9-]+$`)

type manifest struct {
	Name        string `toml:"name"`
	Version     string `toml:"version"`
	Description string `toml:"description"`
	Category    string `toml:"category"`
}

// List lê <nome>/plugin.toml de cada pasta do catálogo, em ordem de nome;
// pasta sem plugin.toml fica de fora.
func List(fsys fs.FS) ([]Entry, error) {
	if fsys == nil {
		return nil, nil
	}
	ents, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, e := range ents {
		if !e.IsDir() || !nameRE.MatchString(e.Name()) {
			continue
		}
		var m manifest
		if _, err := toml.DecodeFS(fsys, path.Join(e.Name(), "plugin.toml"), &m); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("catálogo: %s: %v", e.Name(), err)
		}
		out = append(out, Entry{Name: e.Name(), Version: m.Version, Description: m.Description, Category: m.Category})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Marked diz se dir/name foi instalado pelo catálogo.
func Marked(dir, name string) bool {
	if !nameRE.MatchString(name) {
		return false
	}
	st, err := os.Stat(filepath.Join(dir, name, Marker))
	return err == nil && st.Mode().IsRegular()
}

// Actions diz o que a paleta oferece para cada plugin do catálogo, dado o
// que está em dir: instalar (nome livre), atualizar (com a marca e versão
// do catálogo mais nova) e desinstalar (com a marca).
func Actions(entries []Entry, dir string) []Action {
	out := []Action{}
	for _, e := range entries {
		d := filepath.Join(dir, e.Name)
		if _, err := os.Lstat(d); err != nil {
			out = append(out, Action{Kind: "install", Name: e.Name, Description: e.Description})
			continue
		}
		if !Marked(dir, e.Name) {
			continue // pasta do usuário
		}
		var m manifest
		toml.DecodeFile(filepath.Join(d, "plugin.toml"), &m)
		if newer(e.Version, m.Version) {
			out = append(out, Action{Kind: "update", Name: e.Name, From: m.Version, To: e.Version})
		}
		out = append(out, Action{Kind: "remove", Name: e.Name})
	}
	return out
}

// newer: cat é versão mais nova que inst (as duas válidas).
func newer(cat, inst string) bool {
	c, ok1 := update.ParseVersion(cat)
	i, ok2 := update.ParseVersion(inst)
	return ok1 && ok2 && c.Compare(i) > 0
}

// Install instala (ou atualiza) name do catálogo em dir: monta tudo em
// .<name>.tmp e troca a pasta de uma vez; plugin.wasm.gz é descomprimido.
// Pasta existente sem a marca é do usuário: recusa.
func Install(fsys fs.FS, dir, name string) error {
	if fsys == nil || !nameRE.MatchString(name) {
		return fmt.Errorf("%s não está no catálogo", name)
	}
	if st, err := fs.Stat(fsys, path.Join(name, "plugin.toml")); err != nil || !st.Mode().IsRegular() {
		return fmt.Errorf("%s não está no catálogo", name)
	}
	dest := filepath.Join(dir, name)
	if _, err := os.Lstat(dest); err == nil && !Marked(dir, name) {
		return fmt.Errorf("já existe um plugin %s que não veio do catálogo", name)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, old := filepath.Join(dir, "."+name+".tmp"), filepath.Join(dir, "."+name+".old")
	os.RemoveAll(tmp)
	os.RemoveAll(old)
	if err := copyTree(fsys, name, tmp); err != nil {
		os.RemoveAll(tmp)
		return err
	}
	var m manifest
	toml.DecodeFS(fsys, path.Join(name, "plugin.toml"), &m)
	if err := os.WriteFile(filepath.Join(tmp, Marker), []byte(m.Version+"\n"), 0o644); err != nil {
		os.RemoveAll(tmp)
		return err
	}
	if _, err := os.Lstat(dest); err == nil {
		if err := os.Rename(dest, old); err != nil {
			os.RemoveAll(tmp)
			return err
		}
	}
	if err := os.Rename(tmp, dest); err != nil {
		os.Rename(old, dest) // devolve o que estava
		os.RemoveAll(tmp)
		return err
	}
	os.RemoveAll(old)
	return nil
}

// copyTree copia fsys/src para dst (plugin.wasm.gz na raiz vira plugin.wasm).
func copyTree(fsys fs.FS, src, dst string) error {
	return fs.WalkDir(fsys, src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := p[len(src):]
		if rel != "" {
			rel = rel[1:]
		}
		out := filepath.Join(dst, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		in, err := fsys.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		var r io.Reader = in
		if rel == "plugin.wasm.gz" {
			zr, err := gzip.NewReader(in)
			if err != nil {
				return fmt.Errorf("plugin.wasm.gz: %v", err)
			}
			defer zr.Close()
			r, out = zr, filepath.Join(dst, "plugin.wasm")
		}
		f, err := os.OpenFile(out, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			return err
		}
		_, werr := io.Copy(f, r)
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		return werr
	})
}

// Remove apaga dir/name, só se foi instalado pelo catálogo (os dados do
// plugin ficam em outra pasta e não são tocados).
func Remove(dir, name string) error {
	if !Marked(dir, name) {
		return fmt.Errorf("%s não veio do catálogo; apague a pasta à mão", name)
	}
	return os.RemoveAll(filepath.Join(dir, name))
}
