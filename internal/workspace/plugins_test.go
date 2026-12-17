package workspace

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/hints"
)

// plugins falso: comando "eco" devolve a seleção; "erro" falha
type fakePlugins struct {
	mu               sync.Mutex
	loads, publishes int
	allowed, denied  []string
	links            []hints.Hint
}

func (f *fakePlugins) Links([]string) []hints.Hint { return f.links }
func (f *fakePlugins) Run(name, id string, sel func() string) (string, string, error) {
	if id == "erro" {
		return "", "", errors.New(name + ": deu ruim")
	}
	return sel(), "copiado", nil
}
func (f *fakePlugins) Allow(name, sha string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.allowed = append(f.allowed, name+"@"+sha)
	return nil
}
func (f *fakePlugins) Deny(name string) {
	f.mu.Lock()
	f.denied = append(f.denied, name)
	f.mu.Unlock()
}
func (f *fakePlugins) Load()    { f.mu.Lock(); f.loads++; f.mu.Unlock() }
func (f *fakePlugins) Publish() { f.mu.Lock(); f.publishes++; f.mu.Unlock() }
func (f *fakePlugins) count() (int, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.loads, f.publishes
}

func TestWorkspacePlugins(t *testing.T) {
	l, fp := &ctrlLog{}, &fakePlugins{}
	w := New(Options{Out: l.out, Cmd: []string{"sh", "-c", "printf oi; sleep 30"}, Plugins: fp})
	t.Cleanup(w.Close)
	w.Reattach(l.out)
	if _, p := fp.count(); p != 1 {
		t.Fatalf("Reattach publica os plugins: %d", p)
	}
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 40, Rows: 5})
	waitFor(t, "painel", func() bool { return w.session(1) != nil && strings.Contains(w.session(1).Dump(), "oi") })
	w.Handle(bridge.ClientMsg{T: "select", Pane: 1, All: true})

	w.Handle(bridge.ClientMsg{T: "plugin-cmd", Name: "fmt", Text: "eco"})
	waitCtrl(t, "cópia", func() bool { return l.has(`"t":"copy"`, `"text":"oi`) && l.has(`"t":"toast"`, "copiado") })
	w.Handle(bridge.ClientMsg{T: "plugin-cmd", Name: "fmt", Text: "erro"})
	waitCtrl(t, "erro", func() bool { return l.has(`"t":"toast"`, "fmt: deu ruim") })

	w.Handle(bridge.ClientMsg{T: "plugin-allow", Name: "links", Text: "abc"})
	w.Handle(bridge.ClientMsg{T: "plugin-deny", Name: "fmt"})
	w.Handle(bridge.ClientMsg{T: "plugins-reload"})
	waitCtrl(t, "allow/deny/reload", func() bool {
		fp.mu.Lock()
		defer fp.mu.Unlock()
		return len(fp.allowed) == 1 && fp.allowed[0] == "links@abc" && len(fp.denied) == 1 && fp.loads == 1
	})
}

func (l *ctrlLog) has(parts ...string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, s := range l.got {
		ok := true
		for _, p := range parts {
			ok = ok && strings.Contains(s, p)
		}
		if ok {
			return true
		}
	}
	return false
}
