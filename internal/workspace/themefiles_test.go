package workspace

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/config"
)

type fakeFiles struct {
	mu        sync.Mutex
	open      string
	save      string
	err       error
	opened    int
	savedName string
}

func (f *fakeFiles) OpenFile(title string, exts []string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.opened++
	return f.open, f.err
}

func (f *fakeFiles) SaveFile(title, filename string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.savedName = filename
	return f.save, f.err
}

type fileReply struct {
	T      string `json:"t"`
	Name   string `json:"name"`
	Colors *struct {
		BG uint32 `json:"bg"`
	} `json:"colors"`
	Path      string `json:"path"`
	Text      string `json:"text"`
	Error     string `json:"error"`
	Cancelled bool   `json:"cancelled"`
	Files     *bool  `json:"files"`
}

type replySink struct {
	mu   sync.Mutex
	msgs []fileReply
}

func (r *replySink) out(b []byte) {
	if b[0] != 'C' {
		return
	}
	var m fileReply
	if json.Unmarshal(b[1:], &m) == nil {
		r.mu.Lock()
		r.msgs = append(r.msgs, m)
		r.mu.Unlock()
	}
}

func (r *replySink) wait(t *testing.T, typ string) fileReply {
	t.Helper()
	var got fileReply
	waitFor(t, "resposta "+typ, func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		for _, m := range r.msgs {
			if m.T == typ {
				got = m
				return true
			}
		}
		return false
	})
	return got
}

func newWSFiles(t *testing.T, files FileDialogs) (*Workspace, *replySink) {
	t.Helper()
	k := &replySink{}
	w := New(Options{Cmd: []string{"sh"}, Dir: "/", Out: k.out, OnQuit: func() {}, ConfigDir: t.TempDir(), Files: files})
	t.Cleanup(w.Close)
	return w, k
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	p, _ := filepath.Abs(filepath.Join("..", "config", "testdata", "import", name))
	return p
}

func TestThemeImportText(t *testing.T) {
	f := &fakeFiles{}
	w, k := newWSFiles(t, f)
	data, _ := os.ReadFile(fixture(t, "dracula-wt.json"))
	w.Handle(bridge.ClientMsg{T: "theme-import", Text: string(data)})
	r := k.wait(t, "theme-import")
	if r.Name != "Dracula" || r.Colors == nil || r.Colors.BG != 0x282a36 || f.opened != 0 {
		t.Fatalf("%+v opened=%d", r, f.opened)
	}
}

func TestThemeImportFile(t *testing.T) {
	w, k := newWSFiles(t, &fakeFiles{open: fixture(t, "dracula.itermcolors")})
	w.Handle(bridge.ClientMsg{T: "theme-import"})
	r := k.wait(t, "theme-import")
	if r.Name != "dracula" || r.Colors == nil || r.Colors.BG != 0x282a36 {
		t.Fatalf("%+v", r)
	}
}

func TestThemeImportCancelled(t *testing.T) {
	w, k := newWSFiles(t, &fakeFiles{})
	w.Handle(bridge.ClientMsg{T: "theme-import"})
	if r := k.wait(t, "theme-import"); !r.Cancelled || r.Error != "" {
		t.Fatalf("%+v", r)
	}
}

func TestThemeImportNoDialog(t *testing.T) {
	w, k := newWSFiles(t, nil)
	w.Handle(bridge.ClientMsg{T: "theme-import"})
	if r := k.wait(t, "theme-import"); r.Error == "" {
		t.Fatalf("%+v", r)
	}
}

func TestThemeImportBadText(t *testing.T) {
	w, k := newWSFiles(t, nil)
	w.Handle(bridge.ClientMsg{T: "theme-import", Text: "oi"})
	if r := k.wait(t, "theme-import"); r.Error != "formato não reconhecido" {
		t.Fatalf("%+v", r)
	}
}

func applyNord(t *testing.T, w *Workspace) {
	th, _ := config.Themes("")
	l := dracula(t)
	l.Config.Theme.Name = "nord"
	l.Theme = th["nord"]
	w.Apply(l)
}

func TestThemeExportFile(t *testing.T) {
	dir := t.TempDir()
	f := &fakeFiles{save: filepath.Join(dir, "x.toml")}
	w, k := newWSFiles(t, f)
	applyNord(t, w)
	w.Handle(bridge.ClientMsg{T: "theme-export"})
	r := k.wait(t, "theme-export")
	if r.Path != f.save || f.savedName != "nord.toml" {
		t.Fatalf("%+v nome sugerido %q", r, f.savedName)
	}
	th, warn := config.Themes(dir)
	if th["x"].BG != 0x2e3440 || len(warn) != 0 {
		t.Fatalf("relido: %+v %v", th["x"], warn)
	}
}

func TestThemeExportNoDialog(t *testing.T) {
	w, k := newWSFiles(t, nil)
	applyNord(t, w)
	w.Handle(bridge.ClientMsg{T: "theme-export"})
	if r := k.wait(t, "theme-export"); !strings.Contains(r.Text, `background = "#2e3440"`) {
		t.Fatalf("%+v", r)
	}
}

func TestThemeExportCancelled(t *testing.T) {
	w, k := newWSFiles(t, &fakeFiles{})
	applyNord(t, w)
	w.Handle(bridge.ClientMsg{T: "theme-export"})
	if r := k.wait(t, "theme-export"); !r.Cancelled {
		t.Fatalf("%+v", r)
	}
}

func TestThemeExportWriteError(t *testing.T) {
	w, k := newWSFiles(t, &fakeFiles{save: filepath.Join(t.TempDir(), "nao", "existe", "x.toml")})
	applyNord(t, w)
	w.Handle(bridge.ClientMsg{T: "theme-export"})
	if r := k.wait(t, "theme-export"); r.Error == "" {
		t.Fatalf("%+v", r)
	}
}

func TestThemeDialogError(t *testing.T) {
	w, k := newWSFiles(t, &fakeFiles{err: errors.New("sem portal")})
	w.Handle(bridge.ClientMsg{T: "theme-import"})
	if r := k.wait(t, "theme-import"); r.Error != "sem portal" {
		t.Fatalf("%+v", r)
	}
}

func TestPrefsStateFiles(t *testing.T) {
	for _, files := range []FileDialogs{&fakeFiles{}, nil} {
		w, k := newWSFiles(t, files)
		w.Handle(bridge.ClientMsg{T: "prefs-get"})
		r := k.wait(t, "prefs")
		if r.Files == nil || *r.Files != (files != nil) {
			t.Fatalf("files=%v com %v", r.Files, files)
		}
	}
}

// GTK3 sem portal não pergunta antes de sobrescrever: o export recusa
func TestThemeExportRefusesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.toml")
	os.WriteFile(path, []byte("meu"), 0o644)
	w, k := newWSFiles(t, &fakeFiles{save: path})
	applyNord(t, w)
	w.Handle(bridge.ClientMsg{T: "theme-export"})
	r := k.wait(t, "theme-export")
	if !strings.Contains(r.Error, "já existe") {
		t.Fatalf("%+v", r)
	}
	if b, _ := os.ReadFile(path); string(b) != "meu" {
		t.Fatalf("sobrescreveu: %q", b)
	}
}
