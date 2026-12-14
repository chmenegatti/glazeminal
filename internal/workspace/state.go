package workspace

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"time"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/config"
	"github.com/chmenegatti/glazeminal/internal/layout"
	"github.com/chmenegatti/glazeminal/internal/session"
)

// Restauração de sessão: o layout e o cwd de cada painel vão para o
// StateStore a cada mudança (com debounce) e ao fechar a janela; fechar o
// último painel apaga; a primeira aba de uma abertura nova restaura.

// restoreOn diz se restore_session está ligado (com w.mu).
func (w *Workspace) restoreOn() bool {
	return w.o.State != nil && (w.cfg == nil || w.cfg.Config.RestoreSession)
}

func (w *Workspace) noteCwd(id layout.PaneID, p string) {
	w.mu.Lock()
	if _, ok := w.sess[id]; ok {
		w.cwds[id] = p
	}
	w.mu.Unlock()
	w.scheduleSave()
}

// scheduleSave agenda uma gravação saveDelay depois da primeira mudança.
// Mudanças seguintes não adiam o timer pendente: um título ou OSC 7 que
// muda o tempo todo não pode impedir a gravação.
func (w *Workspace) scheduleSave() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.restoreOn() || w.removed || w.quit || w.savePending {
		return
	}
	w.savePending = true
	if w.saveT == nil {
		w.saveT = time.AfterFunc(saveDelay, w.saveNow)
	} else {
		w.saveT.Reset(saveDelay)
	}
}

// saveNow grava o layout com o último cwd conhecido de cada painel; o de
// um shell vivo é lido de novo (cobre o shell sem OSC 7).
func (w *Workspace) saveNow() {
	w.stMu.Lock()
	defer w.stMu.Unlock()
	w.mu.Lock()
	w.savePending = false // mudanças daqui em diante agendam outra
	if !w.restoreOn() || w.removed || len(w.lay.Tabs) == 0 {
		w.mu.Unlock()
		return
	}
	ss := make(map[layout.PaneID]*session.Session, len(w.sess))
	for id, s := range w.sess {
		ss[id] = s
	}
	w.mu.Unlock()
	live := map[layout.PaneID]string{}
	for id, s := range ss {
		if !s.Exited() {
			live[id] = s.Cwd() // fora da trava: lê o PTY e o /proc
		}
	}
	w.mu.Lock()
	for id, c := range live {
		// Exited de novo: o shell pode ter morrido durante a leitura e o
		// Cwd ter caído no diretório inicial
		if _, ok := w.sess[id]; ok && c != "" && !ss[id].Exited() {
			w.cwds[id] = c
		}
	}
	saved := w.lay.Save(func(p layout.PaneID) string { return w.cwds[p] })
	st := w.o.State
	w.mu.Unlock()
	if err := st.Save(saved); err != nil {
		log.Printf("glazeminal: gravar sessão: %v", err)
	}
}

// dropState: o usuário fechou o último painel, a próxima abertura começa
// limpa.
func (w *Workspace) dropState() {
	w.stMu.Lock()
	defer w.stMu.Unlock()
	w.mu.Lock()
	w.removed = true
	if w.saveT != nil {
		w.saveT.Stop()
	}
	on, st := w.restoreOn(), w.o.State
	w.mu.Unlock()
	if on {
		if err := st.Remove(); err != nil {
			log.Printf("glazeminal: apagar sessão: %v", err)
		}
	}
}

// restore recria a sessão salva na primeira aba (com w.mu). false = não
// havia o que restaurar ou falhou: quem chama abre uma aba normal.
func (w *Workspace) restore(cols, rows int) bool {
	if !w.restoreOn() {
		return false
	}
	saved, err := w.o.State.Load()
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			log.Printf("glazeminal: sessão salva ilegível: %v", err)
		}
		return false
	}
	lay, err := layout.Restore(saved, func(cwd string) (layout.PaneID, error) {
		if fi, err := os.Stat(cwd); cwd == "" || err != nil || !fi.IsDir() {
			cwd = "" // sumiu: abre no $HOME
		}
		return w.startPane(cwd, cols, rows)
	})
	if err != nil {
		log.Printf("glazeminal: restaurar sessão: %v", err)
		var opened []*session.Session
		for id, s := range w.sess {
			opened = append(opened, s)
			delete(w.sess, id)
			delete(w.sizes, id)
			delete(w.cwds, id)
		}
		go func() { // OnClose de cada um acha o mapa vazio e não faz nada
			for _, s := range opened {
				s.Close()
			}
		}()
		return false
	}
	w.lay = lay
	return true
}

// openConfig abre o config.toml no editor (criado com os padrões
// comentados se ainda não existir); a tela de preferências vem na Fase 3.
func (w *Workspace) openConfig() {
	p, err := config.EnsureFile(config.Dir())
	if err == nil && w.o.Open != nil {
		err = w.o.Open(p)
	}
	if err != nil {
		w.send(bridge.EncodeControl(map[string]string{"t": "notice", "text": "abrir a configuração: " + err.Error()}))
	}
}
