package plugins

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"mime"
	"net/http"
	"path"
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
}

func newToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// panelRef do plugin p (nil sem painel).
func panelRef(p *plugin) *PanelRef {
	if p.man.Panel == nil || p.panel == nil {
		return nil
	}
	pn := p.man.Panel
	return &PanelRef{Plugin: p.man.Name, Title: pn.Title, URL: "/p/" + p.token + "/" + path.Base(pn.Entry),
		Width: pn.Width, Height: pn.Height}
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
			if p.token == tok && p.panel != nil && !p.isBroken() {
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
			"; connect-src 'none'; form-action 'none'; frame-src 'none'; base-uri 'none'")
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
