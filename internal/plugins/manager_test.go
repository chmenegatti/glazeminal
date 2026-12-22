package plugins

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chmenegatti/glazeminal/internal/hints"
)

// .wasm dos plugins do repositório, compilados uma vez para os testes
var wasm = map[string]string{}
var buildErr error

// cache de compilação do wazero dividido entre os testes (compilar é caro)
var sharedCache string

func TestMain(m *testing.M) {
	tmp, _ := os.MkdirTemp("", "glzplug")
	sharedCache = filepath.Join(tmp, "cache")
	src, _ := filepath.Abs("../../plugins")
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, p := range []string{"links", "fmt", "jq", "testplug"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out := filepath.Join(tmp, p+".wasm")
			cmd := exec.Command("go", "build", "-buildmode=c-shared", "-o", out, "./"+p)
			cmd.Dir = src
			cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
			b, err := cmd.CombinedOutput()
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				buildErr = fmt.Errorf("%s: %v\n%s", p, err, b)
				return
			}
			wasm[p] = out
		}()
	}
	wg.Wait()
	code := m.Run()
	os.RemoveAll(tmp)
	os.Exit(code)
}

type env struct {
	t     *testing.T
	dir   string
	state string
	cache string
	mu    sync.Mutex
	sent  []map[string]any
}

func newEnv(t *testing.T) *env {
	t.Helper()
	if buildErr != nil {
		t.Skipf("sem compilar plugins para wasip1: %v", buildErr)
	}
	d := t.TempDir()
	return &env{t: t, dir: filepath.Join(d, "plugins"), state: filepath.Join(d, "state", "plugins.json"), cache: sharedCache}
}

// install copia o plugin src (links, fmt, testplug) para a pasta como name,
// com o manifesto toml (vazio = o do repositório, com name trocado)
func (e *env) install(src, name, toml string) {
	e.t.Helper()
	d := filepath.Join(e.dir, name)
	os.MkdirAll(d, 0o755)
	b, _ := os.ReadFile(wasm[src])
	os.WriteFile(filepath.Join(d, "plugin.wasm"), b, 0o644)
	if toml == "" {
		m, _ := os.ReadFile(filepath.Join("../../plugins", src, "plugin.toml"))
		toml = strings.Replace(string(m), `name = "`+src+`"`, `name = "`+name+`"`, 1)
	}
	os.WriteFile(filepath.Join(d, "plugin.toml"), []byte(toml), 0o644)
}

func (e *env) manager(cfg map[string]map[string]string) *Manager {
	m := New(Options{Dir: e.dir, StatePath: e.state, CacheDir: e.cache, Version: "0.1.0", Config: cfg,
		Send: func(v any) {
			e.mu.Lock()
			defer e.mu.Unlock()
			if mm, ok := v.(map[string]any); ok {
				e.sent = append(e.sent, mm)
			}
		}})
	e.t.Cleanup(m.Close)
	return m
}

// último {"t":"plugins"} publicado
func (e *env) last() map[string]any {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i := len(e.sent) - 1; i >= 0; i-- {
		if e.sent[i]["t"] == "plugins" {
			return e.sent[i]
		}
	}
	return nil
}

func pendingNames(msg map[string]any) []string {
	var out []string
	for _, p := range msg["pending"].([]Pending) {
		out = append(out, p.Name)
	}
	return out
}

func (e *env) allowAll(m *Manager) {
	e.t.Helper()
	for _, p := range e.last()["pending"].([]Pending) {
		if err := m.Allow(p.Name, p.SHA); err != nil {
			e.t.Fatal(err)
		}
	}
}

var jira = map[string]map[string]string{"links": {"rules": `[{"pattern":"PROJ-\\d+","url":"https://j/$0"}]`}}

func TestPendingUntilAllowed(t *testing.T) {
	e := newEnv(t)
	e.install("links", "links", "")
	m := e.manager(jira)
	m.Load()
	if got := pendingNames(e.last()); !slices.Equal(got, []string{"links"}) {
		t.Fatalf("pending = %v", got)
	}
	if got := m.Links([]string{"PROJ-1"}); len(got) != 0 {
		t.Fatalf("rodou sem permissão: %v", got)
	}
	e.allowAll(m)
	got := m.Links([]string{"x PROJ-1"})
	if len(got) != 1 || got[0] != (hints.Hint{Row: 0, Col: 2, Len: 6, Text: "https://j/PROJ-1", Kind: "url"}) {
		t.Fatalf("links = %v", got)
	}
	if len(pendingNames(e.last())) != 0 {
		t.Fatal("ainda pendente")
	}
}

func TestLinksDropsBadSchemes(t *testing.T) {
	e := newEnv(t)
	e.install("testplug", "testplug", "")
	m := e.manager(nil)
	m.Load()
	e.allowAll(m)
	got := m.Links([]string{"abc de"})
	if len(got) != 1 || got[0].Text != "https://ok" {
		t.Fatalf("%v", got)
	}
}

func TestCommandsAndSelection(t *testing.T) {
	e := newEnv(t)
	e.install("testplug", "testplug", "")
	e.install("testplug", "semler", "api = 1\nname = \"semler\"\nversion = \"1.0.0\"\n[[commands]]\nid = \"echo\"\ntitle = \"Eco\"\n")
	m := e.manager(nil)
	m.Load()
	e.allowAll(m)
	cmds := e.last()["commands"].([]CommandRef)
	if !slices.Contains(cmds, CommandRef{Plugin: "testplug", ID: "echo", Title: "Eco"}) || !slices.Contains(cmds, CommandRef{Plugin: "semler", ID: "echo", Title: "Eco"}) {
		t.Fatalf("commands = %v", cmds)
	}
	r, err := m.Run("testplug", "echo", func() string { return "oi" })
	c := r.Copy
	if err != nil || c != "oi" {
		t.Fatalf("%q %v", c, err)
	}
	called := false
	r, err = m.Run("semler", "echo", func() string { called = true; return "segredo" })
	c = r.Copy
	if err != nil || c != "" || called {
		t.Fatalf("seleção sem pane.read: %q %v called=%v", c, err, called)
	}
}

func TestPluginErrorAndTimeout(t *testing.T) {
	e := newEnv(t)
	e.install("testplug", "testplug", "")
	m := e.manager(nil)
	m.Load()
	e.allowAll(m)
	if _, err := m.Run("testplug", "boom", nil); err == nil || err.Error() != "testplug: deu ruim" {
		t.Fatalf("boom: %v", err)
	}
	t0 := time.Now()
	if _, err := m.Run("testplug", "loop", nil); err == nil || !strings.Contains(err.Error(), "reiniciado") {
		t.Fatalf("laço: %v", err)
	}
	if d := time.Since(t0); d > 2500*time.Millisecond {
		t.Fatalf("demorou %v", d)
	}
	// comando é do usuário: o plugin reinicia e segue respondendo
	if r, err := m.Run("testplug", "echo", func() string { return "x" }); err != nil || r.Copy != "x" {
		t.Fatalf("depois do laço: %q %v", r.Copy, err)
	}
	m.Load()
	if r, err := m.Run("testplug", "echo", func() string { return "x" }); err != nil || r.Copy != "x" {
		t.Fatalf("depois de recarregar: %q %v", r.Copy, err)
	}
}

func TestChangedWasmAsksAgain(t *testing.T) {
	e := newEnv(t)
	e.install("links", "links", "")
	m := e.manager(nil)
	m.Load()
	e.allowAll(m)
	f, _ := os.OpenFile(filepath.Join(e.dir, "links", "plugin.wasm"), os.O_APPEND|os.O_WRONLY, 0)
	f.Write([]byte{0})
	f.Close()
	m.Load()
	if got := pendingNames(e.last()); !slices.Equal(got, []string{"links"}) {
		t.Fatalf("pending = %v", got)
	}
}

func TestBadManifestReported(t *testing.T) {
	e := newEnv(t)
	e.install("links", "links", "api = 7\nname = \"links\"\n")
	m := e.manager(nil)
	m.Load()
	errs := e.last()["errors"].([]string)
	if len(errs) != 1 || !strings.HasPrefix(errs[0], "links: api 7") {
		t.Fatalf("%v", errs)
	}
}

func TestDenyHidesUntilReload(t *testing.T) {
	e := newEnv(t)
	e.install("links", "links", "")
	m := e.manager(nil)
	m.Load()
	m.Deny("links")
	if len(pendingNames(e.last())) != 0 {
		t.Fatal("ainda pendente depois do Agora não")
	}
	m.Load()
	if len(pendingNames(e.last())) != 1 {
		t.Fatal("recarregar volta a perguntar")
	}
}

func TestAllowInOtherWindow(t *testing.T) {
	e := newEnv(t)
	e.install("links", "links", "")
	a, b := e.manager(jira), e.manager(jira)
	a.Load()
	b.Load()
	ctx := t.Context()
	go b.Watch(ctx)
	time.Sleep(100 * time.Millisecond) // o Watch começar
	e.allowAll(a)
	deadline := time.Now().Add(2 * time.Second)
	for len(b.Links([]string{"PROJ-9"})) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("a outra janela não carregou")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// config antes do primeiro Load não carrega nada (a janela abre sem esperar)
func TestSetConfigBeforeLoad(t *testing.T) {
	e := newEnv(t)
	e.install("links", "links", "")
	m := e.manager(nil)
	m.SetConfig(jira)
	if e.last() != nil {
		t.Fatal("carregou antes do Load")
	}
}

func TestDirs(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/d")
	t.Setenv("XDG_CACHE_HOME", "/c")
	if Dir() != "/d/glazeminal/plugins" || CacheDir() != "/c/glazeminal/wasm" {
		t.Fatal(Dir(), CacheDir())
	}
}

func TestOnLoadAfterLoad(t *testing.T) {
	e := newEnv(t)
	n := 0
	m := New(Options{Dir: e.dir, StatePath: e.state, CacheDir: e.cache, Version: "dev", OnLoad: func() { n++ }})
	m.Load()
	if n != 1 {
		t.Fatalf("OnLoad = %d", n)
	}
}

// plugin que devolve demais: limite de links, de tamanho e de colunas
func TestLinksLimits(t *testing.T) {
	e := newEnv(t)
	e.install("testplug", "testplug", "")
	row := strings.Repeat("x", 3000)
	for _, c := range []struct {
		n    string
		want int
	}{{"2000", MaxLinks}, {"100000", 0}} {
		m := e.manager(map[string]map[string]string{"testplug": {"n": c.n}})
		m.Load()
		e.allowAll(m)
		t0 := time.Now()
		got := m.Links([]string{row})
		if len(got) != c.want || time.Since(t0) > 2*time.Second {
			t.Fatalf("n=%s: %d links em %v", c.n, len(got), time.Since(t0))
		}
	}
	m := e.manager(nil)
	m.Load()
	if got := m.Links([]string{"ab"}); len(got) != 0 { // col 4 fora da linha
		t.Fatalf("fora da linha: %v", got)
	}
}

// config nova durante a carga inicial: no fim vale a config nova
func TestConcurrentLoadKeepsNewestConfig(t *testing.T) {
	e := newEnv(t)
	e.install("links", "links", "")
	a := map[string]map[string]string{"links": {"rules": `[{"pattern":"AAA-\\d","url":"https://a/$0"}]`}}
	b := map[string]map[string]string{"links": {"rules": `[{"pattern":"BBB-\\d","url":"https://b/$0"}]`}}
	m0 := e.manager(a)
	m0.Load()
	e.allowAll(m0)
	for i := range 6 {
		m := e.manager(a)
		var wg sync.WaitGroup
		wg.Add(1)
		go func() { defer wg.Done(); m.Load() }()
		time.Sleep(time.Duration(i) * time.Millisecond)
		m.mu.Lock()
		m.loaded = true // SetConfig recarrega como se a carga já tivesse começado
		m.mu.Unlock()
		m.SetConfig(b)
		wg.Wait()
		if got := m.Links([]string{"BBB-1 AAA-1"}); len(got) != 1 || got[0].Text != "https://b/BBB-1" {
			t.Fatalf("rodada %d: %v", i, got)
		}
	}
}

// o init do plugin (runtime do Go no guest) roda no start, não dentro do
// prazo curto da primeira chamada de links
func TestStartWarmsUp(t *testing.T) {
	newEnv(t)
	code, _ := os.ReadFile(wasm["links"])
	p, err := newRuntime(sharedCache).start(Manifest{Name: "links", Links: true}, code, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer p.close()
	if _, err := p.call("links", []byte(`{"rows":["x"]}`), 3*time.Millisecond); err != nil {
		t.Fatalf("primeira chamada: %v", err)
	}
}

// plugin copiado para a pasta (outra janela instalou) aparece sem recarregar
// à mão; sobra de instalação (.x.tmp) não recarrega
func TestWatchPluginsDir(t *testing.T) {
	e := newEnv(t)
	m := e.manager(nil)
	m.Load()
	go m.Watch(t.Context())
	time.Sleep(100 * time.Millisecond)
	pubs := func() int {
		e.mu.Lock()
		defer e.mu.Unlock()
		n := 0
		for _, s := range e.sent {
			if s["t"] == "plugins" {
				n++
			}
		}
		return n
	}
	before := pubs()
	os.MkdirAll(filepath.Join(e.dir, ".x.tmp"), 0o755)
	time.Sleep(600 * time.Millisecond)
	if pubs() != before {
		t.Fatal(".x.tmp recarregou")
	}
	e.installOnly("po")
	deadline := time.Now().Add(2 * time.Second)
	for !slices.Contains(pendingNames(e.last()), "po") {
		if time.Now().After(deadline) {
			t.Fatal("não recarregou")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
