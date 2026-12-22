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
	mu       sync.Mutex
	bgs      []uint32
	previews []bool
	fg, acc  uint32
	ansi     []uint32
}

func (c *configSink) out(b []byte) {
	if b[0] != 'C' {
		return
	}
	var m struct {
		T       string   `json:"t"`
		BG      uint32   `json:"background"`
		FG      uint32   `json:"foreground"`
		Acc     uint32   `json:"accent"`
		ANSI    []uint32 `json:"ansi"`
		Preview bool     `json:"preview"`
	}
	if json.Unmarshal(b[1:], &m) == nil && m.T == "config" {
		c.mu.Lock()
		c.fg, c.acc, c.ansi = m.FG, m.Acc, m.ANSI
		c.bgs = append(c.bgs, m.BG)
		c.previews = append(c.previews, m.Preview)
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

func TestThemeSetFailureNamesProfile(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "profiles"), 0o755)
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("profile = \"escuro\"\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "profiles", "escuro.toml"), []byte("[theme]\nname = \"dracula\"\n"), 0o644)
	w, k := newWSPrefs(t, dir)
	w.Handle(bridge.ClientMsg{T: "theme-set", Value: json.RawMessage(`"naoexiste"`)})
	r := k.next(t, 1)
	if r.Warning == nil || r.Warning.Key != "theme.name" || r.Warning.Profile != "escuro" {
		t.Fatalf("aviso: %+v", r.Warning)
	}
}

// galeria das preferências: clique num tema que não grava desfaz a prévia
func TestPrefsSetThemeFailureRestoresPreview(t *testing.T) {
	w, _, _ := newWSTheme(t)
	th, _ := config.Themes("")
	w.Handle(previewMsg("nord"))
	waitFor(t, "nord", func() bool { return w.session(1).Palette().BG == th["nord"].BG })
	w.Handle(setMsg("theme.name", `"naoexiste"`))
	waitFor(t, "volta ao dracula", func() bool { return w.session(1).Palette().BG == 0x282a36 })
}

// Esc na lista (prévia "") ao mesmo tempo que a config recarrega: o tema
// que fica é sempre o recarregado, nunca o de antes.
func TestThemePreviewRestoreVsApply(t *testing.T) {
	w, _, _ := newWSTheme(t)
	th, _ := config.Themes("")
	a, b := dracula(t), dracula(t)
	b.Theme = th["nord"]
	for i := 0; i < 2000; i++ {
		old, nu := a, b
		if i%2 == 1 {
			old, nu = b, a
		}
		w.Apply(old)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); w.previewTheme("") }()
		go func() { defer wg.Done(); w.Apply(nu) }()
		wg.Wait()
		if got := w.session(1).Palette().BG; got != nu.Theme.BG {
			t.Fatalf("rodada %d: BG %#x, esperava %#x (tema recarregado)", i, got, nu.Theme.BG)
		}
	}
}

func colorsOf(th config.Theme) *bridge.ThemeColors {
	return &bridge.ThemeColors{FG: th.FG, BG: th.BG, Cursor: th.Cursor, Selection: th.SelBG, ANSI: th.ANSI}
}

func TestThemePreviewColors(t *testing.T) {
	w, k, _ := newWSTheme(t)
	th, _ := config.Themes("")
	c := colorsOf(th["dracula"])
	c.BG = 0x101010
	w.Handle(bridge.ClientMsg{T: "theme-preview", Colors: c})
	waitFor(t, "fundo editado", func() bool { return w.session(1).Palette().BG == 0x101010 })
	waitFor(t, "config com fundo editado", func() bool { bg, _ := k.last(); return bg == 0x101010 })
	w.Handle(previewMsg(""))
	waitFor(t, "volta ao dracula", func() bool { return w.session(1).Palette().BG == 0x282a36 })
}

func TestThemeSaveWritesAndActivates(t *testing.T) {
	dir := t.TempDir()
	w, k := newWSPrefs(t, dir)
	th, _ := config.Themes("")
	w.Handle(bridge.ClientMsg{T: "theme-save", Name: "Meu Tema", Colors: colorsOf(th["dracula"])})
	if r := k.next(t, 1); r.Warning != nil {
		t.Fatalf("aviso: %+v", r.Warning)
	}
	if _, err := os.Stat(filepath.Join(dir, "themes", "meu-tema.toml")); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "config.toml"))
	if !strings.Contains(string(b), `name = "meu-tema"`) {
		t.Fatalf("config.toml: %q", b)
	}
}

func TestThemeSaveRefusedWarns(t *testing.T) {
	dir := t.TempDir()
	w, k := newWSPrefs(t, dir)
	th, _ := config.Themes("")
	w.Handle(bridge.ClientMsg{T: "theme-save", Name: "Nord", Colors: colorsOf(th["nord"])})
	r := k.next(t, 1)
	if r.Warning == nil || r.Warning.Key != "theme.edit" || r.Warning.Text != `"nord" é nome de tema de fábrica` {
		t.Fatalf("aviso: %+v", r.Warning)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.toml")); err == nil {
		t.Fatal("gravou config.toml")
	}
}

// a recarga da config (watcher) não apaga a prévia do editor
func TestThemePreviewSurvivesApply(t *testing.T) {
	w, _, _ := newWSTheme(t)
	th, _ := config.Themes("")
	c := colorsOf(th["dracula"])
	c.BG = 0x101010
	w.Handle(bridge.ClientMsg{T: "theme-preview", Colors: c})
	waitFor(t, "fundo editado", func() bool { return w.session(1).Palette().BG == 0x101010 })
	w.Apply(dracula(t))
	if bg := w.session(1).Palette().BG; bg != 0x101010 {
		t.Fatalf("recarga apagou a prévia: BG %#x", bg)
	}
	w.Handle(previewMsg(""))
	waitFor(t, "volta ao dracula", func() bool { return w.session(1).Palette().BG == 0x282a36 })
}

// Enter na lista grava: a prévia acaba e a recarga pinta o tema novo
func TestThemeSetEndsPreview(t *testing.T) {
	w, _, _ := newWSTheme(t)
	th, _ := config.Themes("")
	w.Handle(previewMsg("nord"))
	waitFor(t, "nord", func() bool { return w.session(1).Palette().BG == th["nord"].BG })
	w.Handle(bridge.ClientMsg{T: "theme-set", Value: json.RawMessage(`"one-dark"`)})
	l := dracula(t)
	l.Theme = th["one-dark"]
	waitFor(t, "gravou", func() bool { w.Apply(l); return w.session(1).Palette().BG == th["one-dark"].BG })
}

func TestThemeSaveReplyTagged(t *testing.T) {
	dir := t.TempDir()
	w, k := newWSPrefs(t, dir)
	th, _ := config.Themes("")
	w.Handle(bridge.ClientMsg{T: "prefs-get"})
	w.Handle(bridge.ClientMsg{T: "theme-save", Name: "Meu", Colors: colorsOf(th["dracula"])})
	if r := k.next(t, 1); r.Reply != "" {
		t.Fatalf("prefs-get marcado: %q", r.Reply)
	}
	if r := k.next(t, 2); r.Reply != "theme-save" {
		t.Fatalf("theme-save sem marca: %q", r.Reply)
	}
}

// gravou o arquivo mas não ativou (config.toml quebrado): aviso no tema
func TestThemeSaveWrittenNotActivated(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[[[\n"), 0o644)
	w, k := newWSPrefs(t, dir)
	th, _ := config.Themes("")
	w.Handle(bridge.ClientMsg{T: "theme-save", Name: "Meu", Colors: colorsOf(th["dracula"])})
	r := k.next(t, 1)
	if r.Warning == nil || r.Warning.Key != "theme.name" || !strings.Contains(r.Warning.Text, `gravado como "meu", mas não ativado`) {
		t.Fatalf("aviso: %+v", r.Warning)
	}
	if _, err := os.Stat(filepath.Join(dir, "themes", "meu.toml")); err != nil {
		t.Fatal(err)
	}
}

// o config de uma prévia vem marcado: o front não relê as preferências a
// cada cor mexida
func TestThemePreviewConfigMarked(t *testing.T) {
	w, k, _ := newWSTheme(t)
	_, n := k.last()
	w.Handle(previewMsg("nord"))
	waitFor(t, "config da prévia", func() bool { _, m := k.last(); return m == n+1 })
	w.Apply(dracula(t))
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.previews[n] || k.previews[n+1] {
		t.Fatalf("marcas: %v", k.previews[n:])
	}
}

// o painel de plugin usa as cores do tema (texto e destaque)
func TestConfigCarriesThemeColors(t *testing.T) {
	_, k, _ := newWSTheme(t)
	th := dracula(t).Theme
	k.mu.Lock()
	defer k.mu.Unlock()
	if len(k.ansi) != 16 || [16]uint32(k.ansi) != th.ANSI {
		t.Fatalf("ansi %v, quer %v", k.ansi, th.ANSI)
	}
	if k.fg != th.FG || k.acc != th.ANSI[4] || k.fg == 0 {
		t.Fatalf("fg %06x acc %06x, quer %06x %06x", k.fg, k.acc, th.FG, th.ANSI[4])
	}
}
