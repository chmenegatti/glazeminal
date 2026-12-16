package workspace

import (
	"context"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/update"
)

// UpdateResult guarda r como o último resultado da verificação de
// atualizações e o manda à tela. toast pede o aviso do canto (só a
// verificação automática): se nenhuma tela conectou ainda, o aviso fica
// pendente para a primeira. Durante um Reattach (saída descartada) o
// resultado espera e vai no fim dele. Recargas reenviam sem aviso.
func (w *Workspace) UpdateResult(r update.Result, toast bool) {
	w.mu.Lock()
	w.upd = &r
	if w.reattaching || !w.attached {
		if toast {
			w.updToast = true
		}
		w.mu.Unlock()
		return
	}
	w.mu.Unlock()
	w.send(updateMsg(r, toast))
}

// checkUpdate é o botão "Verificar atualizações": consulta na hora, fora
// do Handle.
func (w *Workspace) checkUpdate() {
	w.send(updateMsg(update.Result{State: update.StateChecking}, false))
	go func() {
		r := update.Result{State: update.StateDev}
		if w.o.CheckUpdate != nil {
			r = w.o.CheckUpdate(context.Background())
		}
		w.UpdateResult(r, false)
	}()
}

// resendUpdate manda à tela nova o último resultado, com o aviso pendente
// se houver (com w.mu).
func (w *Workspace) resendUpdate(out func([]byte)) {
	w.attached = true
	if w.upd == nil {
		return
	}
	out(updateMsg(*w.upd, w.updToast))
	w.updToast = false
}

func updateMsg(r update.Result, toast bool) []byte {
	m := map[string]any{"t": "update", "state": r.State}
	for k, v := range map[string]string{"version": r.Version, "url": r.URL, "notes": r.Notes, "error": r.Error} {
		if v != "" {
			m[k] = v
		}
	}
	if toast {
		m["toast"] = true
	}
	return bridge.EncodeControl(m)
}
