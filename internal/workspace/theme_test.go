package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/config"
)

type configSink struct {
	mu  sync.Mutex
	bgs []uint32
}

func (c *configSink) out(b []byte) {
	if b[0] != 'C' {
		return
	}
	var m struct {
		T  string `json:"t"`
		BG uint32 `json:"background"`
	}
	if json.Unmarshal(b[1:], &m) == nil && m.T == "config" {
		c.mu.Lock()
		c.bgs = append(c.bgs, m.BG)
		c.mu.Unlock()
	}
}

func (c *configSink) last() (uint32, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.bgs) == 0 {
		return 0, 0
	}
	return c.bgs[len(c.bgs)-1], len(c.bgs)
}

func newWSTheme(t *testing.T) (*Workspace, *configSink, string) {
	t.Helper()
	dir := t.TempDir()
	k := &configSink{}
	w := New(Options{Cmd: []string{"sh"}, Dir: "/", Out: k.out, OnQuit: func() {}, ConfigDir: dir})
	t.Cleanup(w.Close)
	w.Apply(dracula(t))
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	return w, k, dir
}

func previewMsg(name string) bridge.ClientMsg {
	return bridge.ClientMsg{T: "theme-preview", Name: name}
}

func TestThemePreviewAppliesAndRestores(t *testing.T) {
	w, k, _ := newWSTheme(t)
	th, _ := config.Themes("")
	nord := th["nord"].BG
	w.Handle(previewMsg("nord"))
	waitFor(t, "paleta do nord", func() bool { return w.session(1).Palette().BG == nord })
	waitFor(t, "config com fundo do nord", func() bool { bg, _ := k.last(); return bg == nord })
	w.Handle(previewMsg(""))
	waitFor(t, "volta ao dracula", func() bool { return w.session(1).Palette().BG == 0x282a36 })
	waitFor(t, "config com fundo do dracula", func() bool { bg, _ := k.last(); return bg == 0x282a36 })
}

func TestThemePreviewUnknownIgnored(t *testing.T) {
	w, k, _ := newWSTheme(t)
	_, n := k.last()
	w.Handle(previewMsg("naoexiste"))
	w.Handle(previewMsg("nord")) // fila em ordem: quando o nord chega, o desconhecido já passou
	th, _ := config.Themes("")
	waitFor(t, "nord", func() bool { return w.session(1).Palette().BG == th["nord"].BG })
	if _, m := k.last(); m != n+1 {
		t.Fatalf("configs enviados: %d, esperava %d (o desconhecido não envia)", m, n+1)
	}
}

func TestThemePreviewWritesNothing(t *testing.T) {
	w, _, dir := newWSTheme(t)
	th, _ := config.Themes("")
	w.Handle(previewMsg("nord"))
	waitFor(t, "nord", func() bool { return w.session(1).Palette().BG == th["nord"].BG })
	if _, err := os.Stat(filepath.Join(dir, "config.toml")); err == nil {
		t.Fatal("prévia gravou config.toml")
	}
}

func TestThemeSetWrites(t *testing.T) {
	dir := t.TempDir()
	w, k := newWSPrefs(t, dir)
	w.Handle(bridge.ClientMsg{T: "theme-set", Value: json.RawMessage(`"nord"`)})
	if r := k.next(t, 1); r.Warning != nil {
		t.Fatalf("aviso: %+v", r.Warning)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "config.toml"))
	if !strings.Contains(string(b), `name = "nord"`) {
		t.Fatalf("config.toml: %q", b)
	}
}

func TestThemeSetFailureRestoresPreview(t *testing.T) {
	w, _, _ := newWSTheme(t)
	th, _ := config.Themes("")
	w.Handle(previewMsg("nord"))
	waitFor(t, "nord", func() bool { return w.session(1).Palette().BG == th["nord"].BG })
	w.Handle(bridge.ClientMsg{T: "theme-set", Value: json.RawMessage(`"naoexiste"`)})
	waitFor(t, "volta ao dracula", func() bool { return w.session(1).Palette().BG == 0x282a36 })
}
