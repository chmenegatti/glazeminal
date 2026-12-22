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

// Permissões conhecidas.
const (
	PermPaneRead  = "pane.read"  // ler o texto da tela e a seleção
	PermUIPanel   = "ui.panel"   // mostrar uma janela própria
	PermStorage   = "storage"    // guardar dados próprios
	PermPaneWrite = "pane.write" // escrever no terminal (colar)
)

var knownPerms = []string{PermPaneRead, PermUIPanel, PermStorage, PermPaneWrite}

// Panel é a janela própria do plugin ([panel]).
type Panel struct {
	Title  string `toml:"title"`
	Entry  string `toml:"entry"` // relativo à pasta do plugin; a pasta dele é a do painel
	Width  int    `toml:"width"`
	Height int    `toml:"height"`
}

// Tamanho do painel: padrão e mínimo.
const (
	PanelWidth, PanelHeight       = 420, 360
	PanelMinWidth, PanelMinHeight = 240, 160
)

// Manifest é o plugin.toml de um plugin.
type Manifest struct {
	API           int
	Name          string
	Version       string
	Description   string
	Category      string // grupo no catálogo ("JSON e dados")
	Author        string
	MinGlazeminal string
	Permissions   []string
	Links         bool // tem o ponto de extensão [links]
	Commands      []Command
	Panel         *Panel // tem o ponto de extensão [panel]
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
		Category      string    `toml:"category"`
		Author        string    `toml:"author"`
		MinGlazeminal string    `toml:"min_glazeminal"`
		Permissions   []string  `toml:"permissions"`
		Links         *struct{} `toml:"links"`
		Commands      []Command `toml:"commands"`
		Panel         *Panel    `toml:"panel"`
	}
	if _, err := toml.DecodeFile(filepath.Join(dir, "plugin.toml"), &f); err != nil {
		return Manifest{}, fmt.Errorf("plugin.toml: %v", err)
	}
	m := Manifest{API: f.API, Name: f.Name, Version: f.Version, Description: f.Description, Category: f.Category, Author: f.Author,
		MinGlazeminal: f.MinGlazeminal, Permissions: f.Permissions, Links: f.Links != nil, Commands: f.Commands, Panel: f.Panel}
	if m.API != APIVersion {
		return m, fmt.Errorf("api %d não suportada (este Glazeminal fala a %d)", m.API, APIVersion)
	}
	if !nameRE.MatchString(m.Name) || m.Name != filepath.Base(dir) {
		return m, fmt.Errorf("nome %q inválido: use [a-z0-9-] e o mesmo nome da pasta", m.Name)
	}
	for _, p := range m.Permissions {
		if !slices.Contains(knownPerms, p) {
			return m, fmt.Errorf("permissão não suportada: %s", p)
		}
	}
	if m.Links && !slices.Contains(m.Permissions, PermPaneRead) {
		return m, errors.New("[links] precisa de pane.read")
	}
	if err := checkPanel(dir, &m); err != nil {
		return m, err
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
	// com painel e sem links nem comandos, o plugin pode ser só de painel
	// (sem .wasm)
	if m.Panel == nil || m.Links || len(m.Commands) > 0 {
		if _, err := os.Stat(filepath.Join(dir, "plugin.wasm")); err != nil {
			return m, errors.New("falta o plugin.wasm")
		}
	}
	return m, nil
}

// checkPanel valida o [panel] (e as permissões que só fazem sentido com ele)
// e aplica os tamanhos padrão e mínimo.
func checkPanel(dir string, m *Manifest) error {
	has := func(p string) bool { return slices.Contains(m.Permissions, p) }
	if m.Panel == nil {
		for _, p := range []string{PermStorage, PermPaneWrite} {
			if has(p) {
				return fmt.Errorf("%s precisa de [panel]", p)
			}
		}
		return nil
	}
	p := m.Panel
	if !has(PermUIPanel) {
		return errors.New("[panel] precisa de ui.panel")
	}
	if p.Title == "" {
		return errors.New("[panel] sem title")
	}
	if p.Entry == "" || !filepath.IsLocal(p.Entry) {
		return errors.New("[panel] entry fora da pasta do plugin")
	}
	if st, err := os.Lstat(filepath.Join(dir, p.Entry)); err != nil || !st.Mode().IsRegular() {
		return errors.New("[panel] falta o entry " + p.Entry)
	}
	if p.Width == 0 {
		p.Width = PanelWidth
	}
	if p.Height == 0 {
		p.Height = PanelHeight
	}
	p.Width = max(p.Width, PanelMinWidth)
	p.Height = max(p.Height, PanelMinHeight)
	return nil
}
