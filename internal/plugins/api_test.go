package plugins

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// tp com painel e as permissões perms
func (e *env) apiManager(perms string) *Manager {
	e.t.Helper()
	e.installPanel("tp")
	toml := strings.Replace(panelToml, `permissions = ["ui.panel"]`, "permissions = ["+perms+"]", 1) +
		"[[commands]]\nid = \"panel\"\ntitle = \"Abrir\"\n"
	e.install("testplug", "tp", toml)
	m := New(Options{Dir: e.dir, StatePath: e.state, CacheDir: e.cache, Version: "0.1.0",
		DataDir: filepath.Join(filepath.Dir(e.dir), "data")})
	e.t.Cleanup(m.Close)
	m.Load()
	e.allowAllM(m)
	return m
}

// allowAll sem depender do Send do env
func (e *env) allowAllM(m *Manager) {
	m.mu.Lock()
	ps := append([]Pending{}, m.pending...)
	m.mu.Unlock()
	for _, p := range ps {
		if err := m.Allow(p.Name, p.SHA); err != nil {
			e.t.Fatal(err)
		}
	}
}

type fakeEnv struct {
	sel                   int
	pasted, copied, toast []string
}

func (f *fakeEnv) env() APIEnv {
	return APIEnv{
		Selection: func() string { f.sel++; return "selecionado" },
		Paste:     func(s string) error { f.pasted = append(f.pasted, s); return nil },
		Copy:      func(s string) { f.copied = append(f.copied, s) },
		Toast:     func(s string) { f.toast = append(f.toast, s) },
	}
}

func args(v any) json.RawMessage { b, _ := json.Marshal(v); return b }

func TestAPIPermissions(t *testing.T) {
	e := newEnv(t)
	m := e.apiManager(`"ui.panel"`)
	f := &fakeEnv{}
	for op, perm := range map[string]string{"selection": "pane.read", "storage.get": "storage", "storage.set": "storage",
		"storage.keys": "storage", "paste": "pane.write"} {
		_, err := m.API("tp", op, args(map[string]any{"key": "k", "value": 1, "text": "x"}), f.env())
		if err == nil || err.Error() != "sem permissão: "+perm {
			t.Errorf("%s: %v", op, err)
		}
	}
	if f.sel != 0 || len(f.pasted) != 0 {
		t.Fatal("chamou o terminal sem permissão")
	}
	if _, err := m.API("nada", "toast", args(map[string]string{"text": "x"}), f.env()); err == nil {
		t.Fatal("plugin inexistente")
	}
	if _, err := m.API("tp", "voar", nil, f.env()); err == nil {
		t.Fatal("op desconhecida")
	}
}

func TestAPIOps(t *testing.T) {
	e := newEnv(t)
	m := e.apiManager(`"ui.panel", "pane.read", "storage", "pane.write"`)
	f := &fakeEnv{}
	call := func(op string, a any) any {
		t.Helper()
		v, err := m.API("tp", op, args(a), f.env())
		if err != nil {
			t.Fatalf("%s: %v", op, err)
		}
		return v
	}
	if v := call("selection", nil); v != "selecionado" {
		t.Fatal(v)
	}
	call("storage.set", map[string]any{"key": "s:1", "value": map[string]string{"name": "a"}})
	if v := call("storage.get", map[string]string{"key": "s:1"}); string(v.(json.RawMessage)) != `{"name":"a"}` {
		t.Fatalf("%v", v)
	}
	if v := call("storage.keys", nil); strings.Join(v.([]string), ",") != "s:1" {
		t.Fatal(v)
	}
	call("paste", map[string]string{"text": "ls -la\x1b[31m\r\n\n"})
	call("paste", map[string]string{"text": "a\tb\nc\x07\u009b"})
	if len(f.pasted) != 2 || f.pasted[0] != "ls -la[31m" || f.pasted[1] != "a\tb\nc" {
		t.Fatalf("paste %q", f.pasted)
	}
	call("toast", map[string]string{"text": strings.Repeat("é", 400)})
	call("copy", map[string]string{"text": "x"})
	if len([]rune(f.toast[0])) != MaxToastRunes || f.copied[0] != "x" {
		t.Fatalf("toast %d copy %q", len([]rune(f.toast[0])), f.copied)
	}
	if v := call("call", map[string]string{"fn": "echo2", "input": "oi"}); v != "oi" {
		t.Fatal(v)
	}
	for _, fn := range []string{"links", "command", "_start"} {
		if _, err := m.API("tp", "call", args(map[string]string{"fn": fn}), f.env()); err == nil {
			t.Errorf("call %s aceito", fn)
		}
	}
	if _, err := m.API("tp", "storage.set", json.RawMessage(`{"key":"k","value":"`+strings.Repeat("a", MaxAPIBytes)+`"}`), f.env()); err == nil || err.Error() != "mensagem grande demais" {
		t.Fatalf("grande: %v", err)
	}
	if _, err := m.API("tp", "call", args(map[string]string{"fn": "echo2", "input": "loop"}), f.env()); err == nil || !strings.Contains(err.Error(), "reiniciado") {
		t.Fatalf("laço: %v", err)
	}
	// o painel continua: o plugin foi reiniciado
	if v, err := m.API("tp", "call", args(map[string]string{"fn": "echo2", "input": "oi"}), f.env()); err != nil || v != "oi" {
		t.Fatalf("depois do laço: %v %v", v, err)
	}
}

func TestRunPanel(t *testing.T) {
	e := newEnv(t)
	m := e.apiManager(`"ui.panel", "pane.read"`)
	r, err := m.Run("tp", "panel", func() string { return "s" })
	if err != nil || string(r.Panel) != `{"kind":"json","sel":"s"}` || r.Toast != "abriu" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestRunPanelIgnoredWithoutPanel(t *testing.T) {
	e := newEnv(t)
	e.install("testplug", "tp", "api = 1\nname = \"tp\"\nversion = \"0.1.0\"\n[[commands]]\nid = \"panel\"\ntitle = \"A\"\n")
	m := New(Options{Dir: e.dir, StatePath: e.state, CacheDir: e.cache, Version: "0.1.0"})
	t.Cleanup(m.Close)
	m.Load()
	e.allowAllM(m)
	r, err := m.Run("tp", "panel", nil)
	if err != nil || r.Panel != nil || r.Toast != "abriu" {
		t.Fatalf("%+v %v", r, err)
	}
}
