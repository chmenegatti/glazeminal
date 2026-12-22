package workspace

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/hints"
	"github.com/chmenegatti/glazeminal/internal/layout"
	"github.com/chmenegatti/glazeminal/internal/plugins"
	"github.com/chmenegatti/glazeminal/internal/session"
)

// Plugins é o que a janela usa dos plugins (plugins.Manager).
type Plugins interface {
	Links(rows []string) []hints.Hint
	Run(name, id string, sel func() string) (plugins.RunResult, error)
	API(name, op string, args json.RawMessage, env plugins.APIEnv) (any, error)
	Allow(name, sha string) error
	Deny(name string)
	CatalogOp(kind, name string) (string, error)
	SavePanelUI(name string, ui plugins.PanelUI) error
	Load()
	Publish()
}

// pluginMsg trata as mensagens de plugin do front (fora do Handle).
func (w *Workspace) pluginMsg(m bridge.ClientMsg) {
	pl := w.o.Plugins
	toast := func(text string) { w.SendControl(map[string]any{"t": "toast", "text": text}) }
	switch m.T {
	case "plugin-cmd": // Name = plugin, Text = id do comando
		w.mu.Lock()
		p := w.lay.Focused()
		s := w.sess[p]
		w.mu.Unlock()
		sel := func() string {
			if s == nil {
				return ""
			}
			return s.SelectionText()
		}
		r, err := pl.Run(m.Name, m.Text, sel)
		if err != nil {
			toast(err.Error())
			return
		}
		if r.Copy != "" {
			w.SendControl(map[string]any{"t": "copy", "pane": uint32(p), "text": r.Copy})
		}
		if r.Toast != "" {
			toast(r.Toast)
		}
		if r.Panel != nil {
			w.SendControl(map[string]any{"t": "plugin-panel", "name": m.Name, "data": r.Panel})
		}
	case "plugin-api": // painel do plugin; Pane = painel do terminal que tinha o foco
		w.mu.Lock()
		s := w.sess[layout.PaneID(m.Pane)]
		w.mu.Unlock()
		env := plugins.APIEnv{
			Selection: func() string {
				if s == nil {
					return ""
				}
				return s.SelectionText()
			},
			Paste: func(text string) error {
				if s == nil || text == "" {
					return nil
				}
				// sem bracketed paste, cada \n vira Enter: colar várias
				// linhas rodaria comandos sem você confirmar
				if strings.Contains(text, "\n") && !s.BracketedPaste() {
					return errors.New("este terminal não protege colagem de várias linhas; use uma linha só")
				}
				s.Handle(bridge.ClientMsg{T: "paste", Text: text})
				return nil
			},
			Copy:  func(text string) { w.SendControl(map[string]any{"t": "copy", "pane": m.Pane, "text": text}) },
			Toast: toast,
		}
		v, err := pl.API(m.Name, m.Op, m.Args, env)
		res := map[string]any{"t": "plugin-api-res", "name": m.Name, "id": m.ID, "ok": err == nil}
		if err != nil {
			res["error"] = err.Error()
		} else {
			res["value"] = v
		}
		w.SendControl(res)
	case "plugin-allow": // Text = sha256 do .wasm que o usuário viu
		if err := pl.Allow(m.Name, m.Text); err != nil {
			toast(err.Error())
		}
	case "plugin-deny":
		pl.Deny(m.Name)
	case "plugin-catalog": // Name = plugin, Text = install | update | remove
		msg, err := pl.CatalogOp(m.Text, m.Name)
		if err != nil {
			toast(err.Error())
		} else {
			toast(msg)
		}
	case "plugins-reload":
		pl.Load()
	case "plugin-panel-ui": // Value = {x,y,w,h}
		var ui plugins.PanelUI
		if json.Unmarshal(m.Value, &ui) == nil {
			pl.SavePanelUI(m.Name, ui)
		}
	}
}

// RefreshLinks faz todos os painéis consultarem os plugins de links de novo.
func (w *Workspace) RefreshLinks() {
	w.mu.Lock()
	ss := make([]*session.Session, 0, len(w.sess))
	for _, s := range w.sess {
		ss = append(ss, s)
	}
	w.mu.Unlock()
	for _, s := range ss {
		s.RefreshLinks()
	}
}

// DisablePanels desliga os painéis de plugin da janela (sem a guarda de
// navegação, um painel poderia mandar dados para fora).
func (w *Workspace) DisablePanels(why string) {
	if d, ok := w.o.Plugins.(interface{ DisablePanels(string) }); ok {
		d.DisablePanels(why)
	}
}
