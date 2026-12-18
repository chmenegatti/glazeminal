package plugins

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

//go:embed glz.js
var glzJS []byte

// PanelRef é o painel de um plugin carregado, para o front.
type PanelRef struct {
	Plugin string `json:"plugin"`
	Title  string `json:"title"`
	URL    string `json:"url"` // /p/<token>/<entry relativo à pasta do painel>
	Width  int    `json:"width"`
	Height int    `json:"height"`
	X      *int   `json:"x,omitempty"` // posição guardada (nil = o front escolhe)
	Y      *int   `json:"y,omitempty"`
}

// PanelUI é a posição e o tamanho de um painel, guardados por plugin.
type PanelUI struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

func (m *Manager) panelUIPath() string {
	return filepath.Join(filepath.Dir(m.o.StatePath), "plugin-panels.json")
}

func (m *Manager) readPanelUI() map[string]PanelUI {
	out := map[string]PanelUI{}
	if b, err := os.ReadFile(m.panelUIPath()); err == nil {
		json.Unmarshal(b, &out)
	}
	return out
}

// SavePanelUI guarda posição e tamanho do painel do plugin name (o front
// manda depois de arrastar ou redimensionar).
func (m *Manager) SavePanelUI(name string, ui PanelUI) error {
	if !nameRE.MatchString(name) {
		return fmt.Errorf("nome de plugin inválido: %q", name)
	}
	ui.W, ui.H = max(ui.W, PanelMinWidth), max(ui.H, PanelMinHeight)
	m.uiMu.Lock()
	defer m.uiMu.Unlock()
	all := m.readPanelUI()
	all[name] = ui
	b, _ := json.Marshal(all)
	return writeAtomic(m.panelUIPath(), b)
}

func newToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// panelRef do plugin p (nil sem painel).
func panelRef(p *plugin, ui map[string]PanelUI) *PanelRef {
	if p.man.Panel == nil || p.panel == nil {
		return nil
	}
	pn := p.man.Panel
	r := &PanelRef{Plugin: p.man.Name, Title: pn.Title, URL: "/p/" + p.token + "/" + path.Base(pn.Entry),
		Width: pn.Width, Height: pn.Height}
	if u, ok := ui[p.man.Name]; ok {
		r.X, r.Y, r.Width, r.Height = &u.X, &u.Y, u.W, u.H
	}
	return r
}

// PanelHandler serve /p/<token>/<arquivo>: os arquivos do painel guardados
// no load (mais o glz.js), com CSP que só deixa carregar da própria pasta e
// nada de rede. Atendido fora do token mestre: o JS do plugin lê a própria
// URL, e ela não pode levar à ponte.
func (m *Manager) PanelHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest, ok := strings.CutPrefix(r.URL.Path, "/p/")
		tok, file, ok2 := strings.Cut(rest, "/")
		if !ok || !ok2 || tok == "" {
			http.NotFound(w, r)
			return
		}
		var body []byte
		m.mu.Lock()
		for _, p := range m.ready {
			if p.token == tok && p.panel != nil && !p.isBroken() && m.noPanel == "" {
				body = p.panel[file]
				if file == "glz.js" {
					body = glzJS
				}
				break
			}
		}
		m.mu.Unlock()
		if body == nil {
			http.NotFound(w, r)
			return
		}
		base := "http://" + r.Host + "/p/" + tok + "/"
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src "+base+"; style-src "+base+
			" 'unsafe-inline'; img-src "+base+" data:; font-src "+base+
			"; connect-src 'none'; form-action 'none'; frame-src 'none'; base-uri 'none'; sandbox allow-scripts")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		ct := mime.TypeByExtension(path.Ext(file))
		if ct == "" {
			ct = "application/octet-stream"
		}
		h.Set("Content-Type", ct)
		w.Write(body)
	})
}

// writeAtomic grava b em path por arquivo temporário + rename.
func writeAtomic(path string, b []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
