package workspace

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/update"
)

// ctrlLog junta os controles (C…) mandados a uma saída.
type ctrlLog struct {
	mu  sync.Mutex
	got []string
}

func (l *ctrlLog) out(b []byte) {
	if len(b) > 0 && b[0] == 'C' {
		l.mu.Lock()
		l.got = append(l.got, string(b[1:]))
		l.mu.Unlock()
	}
}

// updates devolve só os controles {t:"update"}.
func (l *ctrlLog) updates() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var u []string
	for _, s := range l.got {
		if strings.Contains(s, `"t":"update"`) {
			u = append(u, s)
		}
	}
	return u
}

var avail = update.Result{State: update.StateAvailable, Version: "0.2.0", URL: "https://x/r", Notes: "novidades"}

func newWSUpdate(t *testing.T, check func(context.Context) update.Result) (*Workspace, *ctrlLog) {
	t.Helper()
	l := &ctrlLog{}
	w := New(Options{Out: l.out, CheckUpdate: check})
	t.Cleanup(w.Close)
	return w, l
}

func TestUpdateCheckButton(t *testing.T) {
	w, l := newWSUpdate(t, func(context.Context) update.Result { return avail })
	w.Reattach(l.out)
	w.Handle(bridge.ClientMsg{T: "update-check"})
	waitFor(t, "resultado", func() bool { return len(l.updates()) >= 2 })
	u := l.updates()
	if !strings.Contains(u[0], `"state":"checking"`) {
		t.Fatalf("primeiro: %v", u)
	}
	if !strings.Contains(u[1], `"state":"available"`) || !strings.Contains(u[1], `"version":"0.2.0"`) || !strings.Contains(u[1], `"url":"https://x/r"`) {
		t.Fatalf("resultado: %v", u)
	}
	for _, s := range u {
		if strings.Contains(s, `"toast"`) {
			t.Fatalf("botão não gera aviso: %v", u)
		}
	}
}

func TestUpdateCheckNilChecker(t *testing.T) {
	w, l := newWSUpdate(t, nil)
	w.Reattach(l.out)
	w.Handle(bridge.ClientMsg{T: "update-check"})
	waitFor(t, "dev", func() bool {
		u := l.updates()
		return len(u) > 0 && strings.Contains(u[len(u)-1], `"state":"dev"`)
	})
}

func TestUpdateResultResentOnReattachWithoutToast(t *testing.T) {
	w, l1 := newWSUpdate(t, nil)
	w.Reattach(l1.out)
	w.UpdateResult(avail, true)
	if u := l1.updates(); len(u) != 1 || !strings.Contains(u[0], `"toast":true`) {
		t.Fatalf("primeira tela: %v", u)
	}
	l2 := &ctrlLog{}
	w.Reattach(l2.out)
	u := l2.updates()
	if len(u) != 1 || !strings.Contains(u[0], `"state":"available"`) || strings.Contains(u[0], `"toast"`) {
		t.Fatalf("recarga: %v", u)
	}
}

func TestUpdateToastPendingUntilFirstReattach(t *testing.T) {
	w, _ := newWSUpdate(t, nil)
	w.UpdateResult(avail, true) // ninguém conectado ainda
	l1 := &ctrlLog{}
	w.Reattach(l1.out)
	if u := l1.updates(); len(u) != 1 || !strings.Contains(u[0], `"toast":true`) {
		t.Fatalf("primeira conexão: %v", u)
	}
	l2 := &ctrlLog{}
	w.Reattach(l2.out)
	if u := l2.updates(); len(u) != 1 || strings.Contains(u[0], `"toast"`) {
		t.Fatalf("segunda: %v", u)
	}
}

func TestUpdateCheckingNotStored(t *testing.T) {
	release := make(chan struct{})
	w, l := newWSUpdate(t, func(context.Context) update.Result { <-release; return avail })
	w.Reattach(l.out)
	w.Handle(bridge.ClientMsg{T: "update-check"})
	waitFor(t, "checking", func() bool { return len(l.updates()) == 1 })
	l2 := &ctrlLog{}
	w.Reattach(l2.out)
	if u := l2.updates(); len(u) != 0 {
		t.Fatalf("recarga durante a consulta reenviou: %v", u)
	}
	close(release)
	waitFor(t, "resultado na tela nova", func() bool { return len(l2.updates()) == 1 })
}

// resultado que chega enquanto a tela reconecta (saída descartada) não se
// perde: vai à tela nova no fim do Reattach, com o aviso.
func TestUpdateResultDuringReattachNotLost(t *testing.T) {
	w, _ := newWSUpdate(t, nil)
	reattachHook = func() { w.UpdateResult(avail, true) }
	t.Cleanup(func() { reattachHook = nil })
	l := &ctrlLog{}
	w.Reattach(l.out)
	u := l.updates()
	if len(u) != 1 || !strings.Contains(u[0], `"state":"available"`) || !strings.Contains(u[0], `"toast":true`) {
		t.Fatalf("tela nova: %v", u)
	}
}
