package workspace

import (
	"errors"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/layout"
	"github.com/chmenegatti/glazeminal/internal/media"
)

type quickItem struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// showImage abre a visualização rápida de abs (imagem já validada pela
// sessão do painel pane): as imagens da pasta viram a visualização atual,
// servida pelo registro, e a tela recebe {t:"quicklook"}.
func (w *Workspace) showImage(pane layout.PaneID, abs string) error {
	if w.o.Media == nil {
		return errors.New("visualização indisponível")
	}
	v, err := media.List(abs)
	if err != nil {
		return err
	}
	// Set e envio juntos: com dois pedidos ao mesmo tempo, a tela fica com
	// a visualização que o registro serve (não com uma já esquecida)
	w.qlMu.Lock()
	defer w.qlMu.Unlock()
	id := w.o.Media.Set(v)
	items := make([]quickItem, len(v.Items))
	for i, it := range v.Items {
		items[i] = quickItem{Name: it.Name, Size: it.Size}
	}
	w.send(bridge.EncodeControl(map[string]any{
		"t": "quicklook", "pane": uint32(pane), "id": id, "index": v.Index, "items": items}))
	return nil
}

// quicklookMsg trata quicklook-close (a tela fechou) e quicklook-open (O:
// abrir a imagem n no visualizador do sistema).
func (w *Workspace) quicklookMsg(m bridge.ClientMsg) {
	if w.o.Media == nil {
		return
	}
	switch m.T {
	case "quicklook-close":
		w.o.Media.Clear(m.Text)
	case "quicklook-open":
		if it, ok := w.o.Media.Item(m.Text, m.N); ok && w.o.Open != nil {
			w.o.Open(it.Path)
		}
	}
}
