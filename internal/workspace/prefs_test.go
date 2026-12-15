package workspace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/bridge"
)

type prefsReply struct {
	T     string `json:"t"`
	State struct {
		Fields []struct {
			Key    string `json:"key"`
			InFile bool   `json:"inFile"`
		} `json:"fields"`
		Error string `json:"error"`
		Keys  []struct {
			Action string   `json:"action"`
			Keys   []string `json:"keys"`
			InFile bool     `json:"inFile"`
		} `json:"keys"`
	} `json:"state"`
	Fonts struct {
		OK bool `json:"ok"`
	} `json:"fonts"`
	Warning *struct{ Key, Text, Profile string } `json:"warning"`
	Reply   string                               `json:"reply"`
}

type prefsSink struct {
	mu   sync.Mutex
	msgs []prefsReply
}

func (p *prefsSink) out(b []byte) {
	if b[0] != 'C' {
		return
	}
	var m prefsReply
	if json.Unmarshal(b[1:], &m) == nil && m.T == "prefs" {
		p.mu.Lock()
		p.msgs = append(p.msgs, m)
		p.mu.Unlock()
	}
}

func (p *prefsSink) next(t *testing.T, n int) prefsReply {
	t.Helper()
	waitFor(t, "resposta prefs", func() bool { p.mu.Lock(); defer p.mu.Unlock(); return len(p.msgs) >= n })
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.msgs[n-1]
}

func newWSPrefs(t *testing.T, dir string) (*Workspace, *prefsSink) {
	k := &prefsSink{}
	w := New(Options{Cmd: []string{"sh"}, Dir: "/", Out: k.out, OnQuit: func() {}, ConfigDir: dir})
	t.Cleanup(w.Close)
	return w, k
}

func setMsg(name, value string) bridge.ClientMsg {
	return bridge.ClientMsg{T: "prefs-set", Name: name, Value: json.RawMessage(value)}
}

func TestPrefsGetSendsState(t *testing.T) {
	w, k := newWSPrefs(t, t.TempDir())
	w.Handle(bridge.ClientMsg{T: "prefs-get"})
	if r := k.next(t, 1); len(r.State.Fields) != 13 || r.State.Error != "" {
		t.Fatalf("%+v", r)
	}
}

func TestPrefsSetWritesAndReplies(t *testing.T) {
	dir := t.TempDir()
	w, k := newWSPrefs(t, dir)
	w.Handle(setMsg("font.size", "16"))
	r := k.next(t, 1)
	if r.Warning != nil {
		t.Fatalf("aviso: %+v", r.Warning)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "config.toml"))
	if !strings.Contains(string(b), "size = 16.0") {
		t.Fatalf("arquivo:\n%s", b)
	}
	found := false
	for _, f := range r.State.Fields {
		if f.Key == "font.size" {
			found = f.InFile
		}
	}
	if !found {
		t.Fatal("font.size não aparece como no arquivo")
	}
}

func TestPrefsSetWarningNoWrite(t *testing.T) {
	dir := t.TempDir()
	w, k := newWSPrefs(t, dir)
	w.Handle(setMsg("scrollback", "50"))
	r := k.next(t, 1)
	if r.Warning == nil || r.Warning.Key != "scrollback" || !strings.Contains(r.Warning.Text, "fora de") {
		t.Fatalf("%+v", r.Warning)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "config.toml"))
	if strings.Contains(string(b), "\nscrollback = 50") {
		t.Fatalf("gravou:\n%s", b)
	}
}

func TestPrefsSetNullRemoves(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("scrollback = 500\n"), 0o600)
	w, k := newWSPrefs(t, dir)
	w.Handle(setMsg("scrollback", "null"))
	k.next(t, 1)
	b, _ := os.ReadFile(filepath.Join(dir, "config.toml"))
	if string(b) != "" {
		t.Fatalf("arquivo: %q", b)
	}
}

func TestPrefsNoConfigDir(t *testing.T) {
	w, k := newWSPrefs(t, "")
	w.Handle(bridge.ClientMsg{T: "prefs-get"})
	if r := k.next(t, 1); r.State.Error == "" {
		t.Fatalf("%+v", r)
	}
}

func TestPrefsSetsInOrderNoLostEdit(t *testing.T) {
	dir := t.TempDir()
	w, k := newWSPrefs(t, dir)
	for i := range 20 {
		w.Handle(setMsg("font.padding", fmt.Sprint(i)))
		w.Handle(setMsg("scrollback", fmt.Sprint(1000+i)))
	}
	k.next(t, 40)
	b, _ := os.ReadFile(filepath.Join(dir, "config.toml"))
	if !strings.Contains(string(b), "padding = 19") || !strings.Contains(string(b), "scrollback = 1019") {
		t.Fatalf("edição perdida ou fora de ordem:\n%s", b)
	}
}

type opReply struct {
	T        string                      `json:"t"`
	Selected string                      `json:"selected"`
	Warning  *struct{ Key, Text string } `json:"warning"`
}

func TestProfileOpMessages(t *testing.T) {
	dir := t.TempDir()
	var mu sync.Mutex
	var got []opReply
	w := New(Options{Cmd: []string{"sh"}, Dir: "/", OnQuit: func() {}, ConfigDir: dir, Out: func(b []byte) {
		var m opReply
		if b[0] == 'C' && json.Unmarshal(b[1:], &m) == nil && m.T == "prefs" {
			mu.Lock()
			got = append(got, m)
			mu.Unlock()
		}
	}})
	t.Cleanup(w.Close)
	lastOp := func(n int) opReply {
		t.Helper()
		waitFor(t, "resposta", func() bool { mu.Lock(); defer mu.Unlock(); return len(got) >= n })
		mu.Lock()
		defer mu.Unlock()
		return got[n-1]
	}
	w.Handle(bridge.ClientMsg{T: "profile-op", Op: "new", Text: "a"})
	if r := lastOp(1); r.Selected != "a" || r.Warning != nil {
		t.Fatalf("new: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(dir, "profiles", "a.toml")); err != nil {
		t.Fatal(err)
	}
	w.Handle(bridge.ClientMsg{T: "profile-op", Op: "dup", Profile: "a"})
	if r := lastOp(2); r.Selected != "a (cópia)" {
		t.Fatalf("dup: %+v", r)
	}
	w.Handle(bridge.ClientMsg{T: "profile-op", Op: "rename", Profile: "a", Text: "x/y"})
	if r := lastOp(3); r.Warning == nil || r.Warning.Key != "profile" {
		t.Fatalf("rename: %+v", r)
	}
	w.Handle(bridge.ClientMsg{T: "profile-op", Op: "rename", Profile: "a", Text: "b"})
	if r := lastOp(4); r.Selected != "b" || r.Warning != nil {
		t.Fatalf("rename ok: %+v", r)
	}
}

func TestPrefsSetProfile(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "profiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "profiles", "a.toml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	w, k := newWSPrefs(t, dir)
	m := setMsg("font.size", "16")
	m.Profile = "a"
	w.Handle(m)
	if r := k.next(t, 1); r.Warning != nil {
		t.Fatalf("aviso: %+v", r.Warning)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "profiles", "a.toml"))
	if !strings.Contains(string(b), "size = 16.0") {
		t.Fatalf("perfil: %q", b)
	}
}

func TestPrefsSetProfileWarningNamesProfile(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "profiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "profiles", "a.toml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var raw []string
	w := New(Options{Cmd: []string{"sh"}, Dir: "/", OnQuit: func() {}, ConfigDir: dir, Out: func(b []byte) {
		if b[0] == 'C' && strings.Contains(string(b), `"t":"prefs"`) {
			mu.Lock()
			raw = append(raw, string(b[1:]))
			mu.Unlock()
		}
	}})
	t.Cleanup(w.Close)
	m := setMsg("font.size", "99")
	m.Profile = "a"
	w.Handle(m)
	waitFor(t, "resposta", func() bool { mu.Lock(); defer mu.Unlock(); return len(raw) == 1 })
	mu.Lock()
	defer mu.Unlock()
	if !strings.Contains(raw[0], `"warning":{"key":"font.size","text":`) || !strings.Contains(raw[0], `"profile":"a"}`) {
		t.Fatalf("%s", raw[0])
	}
}

func keysMsg(t *testing.T, js string) bridge.ClientMsg {
	t.Helper()
	var m bridge.ClientMsg
	if err := json.Unmarshal([]byte(`{"t":"keys-set","keys":`+js+`}`), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestKeysSetWritesAndReplies(t *testing.T) {
	dir := t.TempDir()
	w, k := newWSPrefs(t, dir)
	w.Handle(keysMsg(t, `{"zoom":["f11"]}`))
	r := k.next(t, 1)
	if r.Warning != nil {
		t.Fatalf("aviso: %+v", r.Warning)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "config.toml"))
	if !strings.Contains(string(b), `zoom = ["f11"]`) {
		t.Fatalf("arquivo:\n%s", b)
	}
	ok := false
	for _, ks := range r.State.Keys {
		if ks.Action == "zoom" {
			ok = ks.InFile && len(ks.Keys) == 1 && ks.Keys[0] == "f11"
		}
	}
	if !ok {
		t.Fatalf("zoom no estado: %+v", r.State.Keys)
	}
	w.Handle(keysMsg(t, `{"zoom":null}`))
	k.next(t, 2)
	if b, _ := os.ReadFile(filepath.Join(dir, "config.toml")); strings.Contains(string(b), "zoom =") {
		t.Fatalf("null não removeu:\n%s", b)
	}
}

func TestKeysSetConflictWarns(t *testing.T) {
	w, k := newWSPrefs(t, t.TempDir())
	w.Handle(keysMsg(t, `{"zoom":["ctrl+shift+f"]}`))
	if r := k.next(t, 1); r.Warning == nil || r.Warning.Key != "keys" || r.Warning.Text == "" {
		t.Fatalf("%+v", r.Warning)
	}
}
