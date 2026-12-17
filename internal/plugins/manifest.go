// Package plugins carrega e roda os plugins WASM (Extism) da janela:
// manifesto, consentimento, links na saída e comandos da paleta.
package plugins

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/BurntSushi/toml"
	"github.com/chmenegatti/glazeminal/internal/update"
)

// APIVersion é a versão da API de plugins que este terminal fala.
const APIVersion = 1

// PermPaneRead deixa o plugin ler o texto da tela e a seleção.
const PermPaneRead = "pane.read"

// Manifest é o plugin.toml de um plugin.
type Manifest struct {
	API           int
	Name          string
	Version       string
	Description   string
	Author        string
	MinGlazeminal string
	Permissions   []string
	Links         bool // tem o ponto de extensão [links]
	Commands      []Command
}

// Command é um item da paleta oferecido pelo plugin.
type Command struct {
	ID    string `toml:"id" json:"id"`
	Title string `toml:"title" json:"title"`
}

var nameRE = regexp.MustCompile(`^[a-z0-9-]+$`)

// ReadManifest lê e valida dir/plugin.toml (e confere o plugin.wasm) para a
// versão appVersion do terminal.
func ReadManifest(dir, appVersion string) (Manifest, error) {
	var f struct {
		API           int       `toml:"api"`
		Name          string    `toml:"name"`
		Version       string    `toml:"version"`
		Description   string    `toml:"description"`
		Author        string    `toml:"author"`
		MinGlazeminal string    `toml:"min_glazeminal"`
		Permissions   []string  `toml:"permissions"`
		Links         *struct{} `toml:"links"`
		Commands      []Command `toml:"commands"`
	}
	if _, err := toml.DecodeFile(filepath.Join(dir, "plugin.toml"), &f); err != nil {
		return Manifest{}, fmt.Errorf("plugin.toml: %v", err)
	}
	m := Manifest{API: f.API, Name: f.Name, Version: f.Version, Description: f.Description, Author: f.Author,
		MinGlazeminal: f.MinGlazeminal, Permissions: f.Permissions, Links: f.Links != nil, Commands: f.Commands}
	if m.API != APIVersion {
		return m, fmt.Errorf("api %d não suportada (este Glazeminal fala a %d)", m.API, APIVersion)
	}
	if !nameRE.MatchString(m.Name) || m.Name != filepath.Base(dir) {
		return m, fmt.Errorf("nome %q inválido: use [a-z0-9-] e o mesmo nome da pasta", m.Name)
	}
	for _, p := range m.Permissions {
		if p != PermPaneRead {
			return m, fmt.Errorf("permissão não suportada: %s", p)
		}
	}
	if m.Links && !slices.Contains(m.Permissions, PermPaneRead) {
		return m, errors.New("[links] precisa de pane.read")
	}
	for _, c := range m.Commands {
		if c.ID == "" || c.Title == "" {
			return m, errors.New("comando sem id ou title")
		}
	}
	if m.MinGlazeminal != "" && appVersion != "dev" {
		min, ok1 := update.ParseVersion(m.MinGlazeminal)
		cur, ok2 := update.ParseVersion(appVersion)
		min.Pre, cur.Pre = nil, nil // 0.1.0-rc.2 conta como 0.1.0
		if !ok1 {
			return m, fmt.Errorf("min_glazeminal %q inválido", m.MinGlazeminal)
		}
		if ok2 && cur.Compare(min) < 0 {
			return m, fmt.Errorf("precisa do Glazeminal %s ou mais novo", m.MinGlazeminal)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "plugin.wasm")); err != nil {
		return m, errors.New("falta o plugin.wasm")
	}
	return m, nil
}
