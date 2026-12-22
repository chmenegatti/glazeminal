package plugins

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
)

// Grant é o que o usuário permitiu a um plugin: o .wasm exato (sha256) e
// as permissões.
type Grant struct {
	SHA   string   `json:"sha256"`
	Perms []string `json:"perms"`
}

// ConsentStore guarda as permissões em Path (plugins.json), dividido entre
// as janelas abertas: cada gravação relê e mescla.
type ConsentStore struct{ Path string }

// Load devolve as permissões; arquivo ausente ou quebrado = nenhuma.
func (c ConsentStore) Load() map[string]Grant {
	g := map[string]Grant{}
	if b, err := os.ReadFile(c.Path); err == nil {
		if json.Unmarshal(b, &g) != nil {
			return map[string]Grant{}
		}
	}
	return g
}

// Allow grava a permissão de name, mantendo as outras (atômico: temp +
// rename).
func (c ConsentStore) Allow(name string, gr Grant) error {
	g := c.Load()
	g[name] = gr
	return c.save(g)
}

// Remove apaga a permissão de name (plugin desinstalado), mantendo as
// outras; name sem permissão não muda nada.
func (c ConsentStore) Remove(name string) error {
	g := c.Load()
	if _, ok := g[name]; !ok {
		return nil
	}
	delete(g, name)
	return c.save(g)
}

func (c ConsentStore) save(g map[string]Grant) error {
	b, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(c.Path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(c.Path), ".plugins-*.json")
	if err != nil {
		return err
	}
	_, werr := f.Write(append(b, '\n'))
	cerr := f.Close()
	if werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(f.Name(), c.Path)
	}
	if werr != nil {
		os.Remove(f.Name())
	}
	return werr
}

// Granted diz se a permissão g (ok: existe) cobre o .wasm sha pedindo perms.
func Granted(g Grant, ok bool, sha string, perms []string) bool {
	if !ok || g.SHA != sha {
		return false
	}
	for _, p := range perms {
		if !slices.Contains(g.Perms, p) {
			return false
		}
	}
	return true
}
