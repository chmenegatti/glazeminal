package workspace

import (
	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/hints"
	"github.com/chmenegatti/glazeminal/internal/session"
)

// Plugins é o que a janela usa dos plugins (plugins.Manager).
type Plugins interface {
	Links(rows []string) []hints.Hint
	Run(name, id string, sel func() string) (copyText, toast string, err error)
	Allow(name, sha string) error
	Deny(name string)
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
		c, t, err := pl.Run(m.Name, m.Text, sel)
		if err != nil {
			toast(err.Error())
			return
		}
		if c != "" {
			w.SendControl(map[string]any{"t": "copy", "pane": uint32(p), "text": c})
		}
		if t != "" {
			toast(t)
		}
	case "plugin-allow": // Text = sha256 do .wasm que o usuário viu
		if err := pl.Allow(m.Name, m.Text); err != nil {
			toast(err.Error())
		}
	case "plugin-deny":
		pl.Deny(m.Name)
	case "plugins-reload":
		pl.Load()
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
