package workspace

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/hints"
	"github.com/chmenegatti/glazeminal/internal/plugins"
)

// plugins falso: comando "eco" devolve a seleção; "erro" falha
type fakePlugins struct {
	mu               sync.Mutex
	loads, publishes int
	allowed, denied  []string
	links            []hints.Hint
	ui               []string
	uiv              plugins.PanelUI
}

func (f *fakePlugins) Links([]string) []hints.Hint { return f.links }
func (f *fakePlugins) Run(name, id string, sel func() string) (plugins.RunResult, error) {
	switch id {
	case "erro":
		return plugins.RunResult{}, errors.New(name + ": deu ruim")
	case "painel":
		return plugins.RunResult{Panel: json.RawMessage(`{"kind":"json"}`)}, nil
	}
	return plugins.RunResult{Copy: sel(), Toast: "copiado"}, nil
}

// API falsa: paste/copy/toast/selection vão ao env; "erro" falha; o resto ecoa os args
func (f *fakePlugins) API(name, op string, args json.RawMessage, env plugins.APIEnv) (any, error) {
	var a struct{ Text string }
	json.Unmarshal(args, &a)
	switch op {
	case "paste":
		return nil, env.Paste(a.Text)
	case "copy":
		env.Copy(a.Text)
	case "toast":
		env.Toast(a.Text)
	case "selection":
		return env.Selection(), nil
	case "erro":
		return nil, errors.New("sem permissão: pane.write")
	}
	return args, nil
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
func (f *fakePlugins) SavePanelUI(name string, ui plugins.PanelUI) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ui = append(f.ui, name)
	f.uiv = ui
	return nil
}
func (f *fakePlugins) CatalogOp(kind, name string) (string, error) {
	if name == "ruim" {
		return "", errors.New("ruim não está no catálogo")
	}
	return "Plugin " + name + " " + kind, nil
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

func TestWorkspacePluginPanel(t *testing.T) {
	l, fp := &ctrlLog{}, &fakePlugins{}
	// bracketed paste ligado; cat -v mostra o que chega
	w := New(Options{Out: l.out, Cmd: []string{"sh", "-c", `printf 'oi\033[?2004h'; stty raw -echo; cat -v`}, Plugins: fp})
	t.Cleanup(w.Close)
	w.Reattach(l.out)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 60, Rows: 5})
	waitFor(t, "painel", func() bool { return w.session(1) != nil && strings.Contains(w.session(1).Dump(), "oi") })
	w.Handle(bridge.ClientMsg{T: "select", Pane: 1, All: true})

	w.Handle(bridge.ClientMsg{T: "plugin-cmd", Name: "fmt", Text: "painel"})
	waitCtrl(t, "abre o painel", func() bool { return l.has(`"t":"plugin-panel"`, `"name":"fmt"`, `"data":{"kind":"json"}`) })

	w.Handle(bridge.ClientMsg{T: "plugin-api", Name: "fmt", ID: 7, Op: "selection", Pane: 1})
	waitCtrl(t, "seleção", func() bool { return l.has(`"t":"plugin-api-res"`, `"id":7`, `"ok":true`, `"value":"oi`) })
	w.Handle(bridge.ClientMsg{T: "plugin-api", Name: "fmt", ID: 8, Op: "erro", Pane: 1})
	waitCtrl(t, "erro", func() bool { return l.has(`"id":8`, `"ok":false`, `"error":"sem permissão: pane.write"`) })
	w.Handle(bridge.ClientMsg{T: "plugin-api", Name: "fmt", ID: 9, Op: "toast", Args: json.RawMessage(`{"text":"olá"}`)})
	waitCtrl(t, "toast", func() bool { return l.has(`"t":"toast"`, "olá") && l.has(`"id":9`, `"ok":true`) })
	w.Handle(bridge.ClientMsg{T: "plugin-api", Name: "fmt", ID: 10, Op: "paste", Pane: 1, Args: json.RawMessage(`{"text":"ls -la"}`)})
	waitFor(t, "colou com bracketed paste", func() bool { return strings.Contains(w.session(1).Dump(), "^[[200~ls -la^[[201~") })
}

// sem bracketed paste, \n vira Enter: várias linhas executariam
func TestWorkspacePluginPasteMultilineNeedsBracketed(t *testing.T) {
	l, fp := &ctrlLog{}, &fakePlugins{}
	w := New(Options{Out: l.out, Cmd: []string{"sh", "-c", `printf 'oi'; stty raw -echo; cat -v`}, Plugins: fp})
	t.Cleanup(w.Close)
	w.Reattach(l.out)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 60, Rows: 5})
	waitFor(t, "shell", func() bool { return w.session(1) != nil && strings.Contains(w.session(1).Dump(), "oi") })
	w.Handle(bridge.ClientMsg{T: "plugin-api", Name: "snippets", ID: 1, Op: "paste", Pane: 1, Args: json.RawMessage(`{"text":"cd /tmp\nrm -rf x"}`)})
	waitCtrl(t, "recusou", func() bool { return l.has(`"id":1`, `"ok":false`, "várias linhas") })
	w.Handle(bridge.ClientMsg{T: "plugin-api", Name: "snippets", ID: 2, Op: "paste", Pane: 1, Args: json.RawMessage(`{"text":"ls -la"}`)})
	waitFor(t, "uma linha cola", func() bool { return strings.Contains(w.session(1).Dump(), "ls -la") })
	if strings.Contains(w.session(1).Dump(), "cd /tmp") {
		t.Fatal("várias linhas chegaram ao terminal")
	}
}

func TestWorkspacePanelUI(t *testing.T) {
	l, fp := &ctrlLog{}, &fakePlugins{}
	w := New(Options{Out: l.out, Cmd: []string{"sh", "-c", "sleep 30"}, Plugins: fp})
	t.Cleanup(w.Close)
	w.Handle(bridge.ClientMsg{T: "plugin-panel-ui", Name: "fmt", Value: json.RawMessage(`{"x":1,"y":2,"w":300,"h":200}`)})
	waitCtrl(t, "guardou", func() bool {
		fp.mu.Lock()
		defer fp.mu.Unlock()
		return len(fp.ui) == 1 && fp.ui[0] == "fmt" && fp.uiv == plugins.PanelUI{X: 1, Y: 2, W: 300, H: 200}
	})
}

type offPlugins struct {
	fakePlugins
	why string
}

func (o *offPlugins) DisablePanels(why string) { o.why = why }

func TestWorkspaceDisablePanels(t *testing.T) {
	op := &offPlugins{}
	w := New(Options{Out: func([]byte) {}, Cmd: []string{"sh", "-c", "sleep 30"}, Plugins: op})
	t.Cleanup(w.Close)
	w.DisablePanels("sem guarda")
	if op.why != "sem guarda" {
		t.Fatalf("%q", op.why)
	}
}

func TestWorkspacePluginCatalog(t *testing.T) {
	l, fp := &ctrlLog{}, &fakePlugins{}
	w := New(Options{Out: l.out, Cmd: []string{"sh", "-c", "sleep 30"}, Plugins: fp})
	t.Cleanup(w.Close)
	w.Reattach(l.out)
	w.Handle(bridge.ClientMsg{T: "plugin-catalog", Name: "jq", Text: "install"})
	waitCtrl(t, "ok", func() bool { return l.has(`"t":"toast"`, "Plugin jq install") })
	w.Handle(bridge.ClientMsg{T: "plugin-catalog", Name: "ruim", Text: "remove"})
	waitCtrl(t, "erro", func() bool { return l.has(`"t":"toast"`, "ruim não está no catálogo") })
}
