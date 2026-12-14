package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/config"
	"github.com/chmenegatti/glazeminal/internal/layout"
)

type memStore struct {
	mu      sync.Mutex
	saved   *layout.Saved
	loadErr error
	log     []string
}

func (m *memStore) Load() (layout.Saved, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.loadErr != nil {
		return layout.Saved{}, m.loadErr
	}
	if m.saved == nil {
		return layout.Saved{}, os.ErrNotExist
	}
	return *m.saved, nil
}

func (m *memStore) Save(v layout.Saved) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.saved = &v
	m.log = append(m.log, "save")
	return nil
}

func (m *memStore) Remove() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.saved = nil
	m.log = append(m.log, "remove")
	return nil
}

func (m *memStore) snapshot() (*layout.Saved, []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.saved, append([]string(nil), m.log...)
}

func newWSState(t *testing.T, st *memStore, cfg *config.Loaded) (*Workspace, *sink) {
	t.Helper()
	old := saveDelay
	saveDelay = 30 * time.Millisecond
	t.Cleanup(func() { saveDelay = old })
	k := &sink{panes: map[uint32]int{}}
	w := New(Options{Cmd: []string{"sh"}, Dir: "/", Out: k.out, OnQuit: func() {}, State: st})
	if cfg != nil {
		w.Apply(*cfg)
	}
	t.Cleanup(w.Close)
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	go func() {
		for {
			select {
			case <-stop:
				return
			case <-time.After(20 * time.Millisecond):
				for _, p := range w.paneIDs() {
					w.Handle(bridge.ClientMsg{T: "ack", Pane: uint32(p), N: 2})
				}
			}
		}
	}()
	return w, k
}

func countPanes(s layout.Snapshot) int {
	n := 0
	var walk func(x layout.NodeSnap)
	walk = func(x layout.NodeSnap) {
		if x.A == nil {
			n++
			return
		}
		walk(*x.A)
		walk(*x.B)
	}
	for _, t := range s.Tabs {
		walk(t.Root)
	}
	return n
}

func twoTabs(a, b, c string) *layout.Saved {
	na, nb, nc := layout.SavedNode{Cwd: a}, layout.SavedNode{Cwd: b}, layout.SavedNode{Cwd: c}
	return &layout.Saved{Version: 1, Active: 1, Tabs: []layout.SavedTab{
		{Root: na},
		{Root: layout.SavedNode{Dir: layout.Horizontal, Ratio: 0.4, A: &nb, B: &nc}, Focus: 1},
	}}
}

func TestRestoresSavedLayout(t *testing.T) {
	d1, d2, d3 := t.TempDir(), t.TempDir(), t.TempDir()
	st := &memStore{saved: twoTabs(d1, d2, d3)}
	w, k := newWSState(t, st, nil)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "layout restaurado", func() bool { return len(k.last().Layout.Tabs) == 2 })
	l := k.last().Layout
	if countPanes(l) != 3 || l.Active != 1 {
		t.Fatalf("layout = %+v", l)
	}
	want := []string{d1, d2, d3}
	for i, id := range []layout.PaneID{1, 2, 3} {
		waitFor(t, fmt.Sprintf("cwd do painel %d", id), func() bool {
			s := w.session(id)
			return s != nil && s.Cwd() == want[i]
		})
	}
	if l.Tabs[1].Focus != 3 {
		t.Fatalf("foco = %d, queria 3", l.Tabs[1].Focus)
	}
}

func TestRestoreMissingCwdUsesHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	st := &memStore{saved: &layout.Saved{Version: 1, Tabs: []layout.SavedTab{{Root: layout.SavedNode{Cwd: filepath.Join(home, "sumiu")}}}}}
	w, _ := newWSState(t, st, nil)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "cwd = HOME", func() bool { s := w.session(1); return s != nil && s.Cwd() == home })
}

func TestRestoreBadFileOpensOneTab(t *testing.T) {
	st := &memStore{loadErr: errors.New("json quebrado")}
	w, k := newWSState(t, st, nil)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "uma aba", func() bool { return len(k.last().Layout.Tabs) == 1 })
	st2 := &memStore{saved: &layout.Saved{Version: 9, Tabs: []layout.SavedTab{{}}}}
	w2, k2 := newWSState(t, st2, nil)
	w2.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "uma aba (versão desconhecida)", func() bool { return len(k2.last().Layout.Tabs) == 1 })
}

func TestSavesAfterSplit(t *testing.T) {
	st := &memStore{}
	w, _ := newWSState(t, st, nil)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "split", 1, func(m *bridge.ClientMsg) { m.Dir = uint8(layout.Vertical) })
	waitFor(t, "gravado com 2 painéis", func() bool {
		s, _ := st.snapshot()
		return s != nil && len(s.Tabs) == 1 && s.Tabs[0].Root.A != nil
	})
}

func TestLastCloseRemovesAndPendingSaveDoesNot(t *testing.T) {
	st := &memStore{}
	w, _ := newWSState(t, st, nil)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "split", 1, nil)
	waitFor(t, "painel 2", func() bool { return w.session(2) != nil })
	act(w, "close", 2, nil)
	act(w, "close", 1, nil)
	waitFor(t, "remove", func() bool { _, log := st.snapshot(); return len(log) > 0 && log[len(log)-1] == "remove" })
	time.Sleep(4 * saveDelay)
	w.Close()
	if s, log := st.snapshot(); s != nil || log[len(log)-1] != "remove" {
		t.Fatalf("gravou depois do remove: %v", log)
	}
}

func TestCloseSavesKnownCwdOfDeadShell(t *testing.T) {
	dir := t.TempDir()
	st := &memStore{}
	w, _ := newWSState(t, st, nil)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	w.Handle(bridge.ClientMsg{T: "text", Pane: 1, Text: fmt.Sprintf("printf '\\033]7;file://localhost%s\\007'; exit\r", dir)})
	waitFor(t, "shell saiu", func() bool { return w.session(1).Exited() })
	w.Close()
	s, _ := st.snapshot()
	if s == nil || s.Tabs[0].Root.Cwd != dir {
		t.Fatalf("gravado = %+v, queria cwd %s", s, dir)
	}
}

func TestReattachDoesNotRestoreAgain(t *testing.T) {
	st := &memStore{saved: twoTabs("/", "/", "/")}
	w, k := newWSState(t, st, nil)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "restaurado", func() bool { return len(k.last().Layout.Tabs) == 2 })
	w.Reattach(k.out)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	time.Sleep(50 * time.Millisecond)
	if got := len(k.last().Layout.Tabs); got != 2 || len(w.paneIDs()) != 3 {
		t.Fatalf("depois do Reattach: %d abas, %d painéis", got, len(w.paneIDs()))
	}
}

func TestNilStateNoRestore(t *testing.T) {
	w, k, _ := newWS(t, "sh")
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "uma aba", func() bool { return len(k.last().Layout.Tabs) == 1 })
}

func TestRestoreDisabled(t *testing.T) {
	st := &memStore{saved: twoTabs("/", "/", "/")}
	l := config.Fallback()
	l.Config.RestoreSession = false
	w, k := newWSState(t, st, &l)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "uma aba", func() bool { return len(k.last().Layout.Tabs) == 1 })
	act(w, "split", 1, nil)
	time.Sleep(4 * saveDelay)
	w.Close()
	if _, log := st.snapshot(); len(log) != 0 {
		t.Fatalf("com restore_session = false gravou/apagou: %v", log)
	}
}

func TestOpenConfigAction(t *testing.T) {
	cfgHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgHome)
	opened := make(chan string, 1)
	k := &sink{panes: map[uint32]int{}}
	w := New(Options{Cmd: []string{"sh"}, Dir: "/", Out: k.out, OnQuit: func() {},
		Open: func(p string) error { opened <- p; return nil }})
	t.Cleanup(w.Close)
	act(w, "open-config", 0, nil)
	select {
	case p := <-opened:
		if p != filepath.Join(cfgHome, "glazeminal", "config.toml") {
			t.Fatalf("abriu %q", p)
		}
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("config.toml não foi criado: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("open-config não abriu nada")
	}
}

func TestSaveNotPostponedByFrequentPublishes(t *testing.T) {
	st := &memStore{}
	w, _ := newWSState(t, st, nil)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	stop, done := make(chan struct{}), make(chan struct{})
	defer func() { close(stop); <-done }()
	tick := saveDelay / 3
	go func() { // título mudando mais rápido que o debounce
		defer close(done)
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			case <-time.After(tick):
				w.setTitle(1, fmt.Sprint("t", i))
				w.noteCwd(1, "/")
			}
		}
	}()
	deadline := time.Now().Add(10 * saveDelay)
	for {
		if s, _ := st.snapshot(); s != nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("gravação adiada para sempre por publicações seguidas")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
