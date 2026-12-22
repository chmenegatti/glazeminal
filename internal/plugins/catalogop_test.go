package plugins

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/chmenegatti/glazeminal/internal/catalog"
)

func catFS() fstest.MapFS {
	only := func(name string) []byte {
		return []byte("api = 1\nname = \"" + name + "\"\nversion = \"0.1.0\"\ndescription = \"Desc " + name + "\"\n" +
			"permissions = [\"ui.panel\", \"storage\"]\n[panel]\ntitle = \"T\"\nentry = \"panel/index.html\"\n")
	}
	return fstest.MapFS{
		"aa/plugin.toml": {Data: only("aa")}, "aa/panel/index.html": {Data: []byte("a")},
		"bb/plugin.toml": {Data: only("bb")}, "bb/panel/index.html": {Data: []byte("b")},
	}
}

func (e *env) catManager() *Manager {
	m := New(Options{Dir: e.dir, StatePath: e.state, CacheDir: e.cache, Version: "0.1.0", Catalog: catFS(),
		DataDir: filepath.Join(filepath.Dir(e.dir), "data"),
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

func catalogOf(msg map[string]any) []catalog.Action {
	a, _ := msg["catalog"].([]catalog.Action)
	return a
}

func TestPublishCatalog(t *testing.T) {
	e := newEnv(t)
	m := e.catManager()
	m.Load()
	a := catalogOf(e.last())
	if len(a) != 2 || a[0] != (catalog.Action{Kind: "install", Name: "aa", Description: "Desc aa"}) || a[1].Name != "bb" {
		t.Fatalf("%+v", a)
	}
	// sem catálogo: lista vazia, não nil
	e2 := newEnv(t)
	e2.manager(nil).Load()
	if a, ok := e2.last()["catalog"].([]catalog.Action); !ok || a == nil || len(a) != 0 {
		t.Fatalf("sem catálogo: %#v", e2.last()["catalog"])
	}
}

func TestCatalogOpInstallUpdateRemove(t *testing.T) {
	e := newEnv(t)
	m := e.catManager()
	m.Load()
	if msg, err := m.CatalogOp("install", "aa"); err != nil || msg != "Plugin aa instalado" {
		t.Fatalf("%q %v", msg, err)
	}
	if n := pendingNames(e.last()); len(n) != 1 || n[0] != "aa" {
		t.Fatalf("pendentes: %v", n)
	}
	e.allowAll(m)
	data := filepath.Join(filepath.Dir(e.dir), "data", "aa.json")
	os.MkdirAll(filepath.Dir(data), 0o755)
	os.WriteFile(data, []byte(`{"k":1}`), 0o644)
	if msg, err := m.CatalogOp("update", "aa"); err != nil || msg != "Plugin aa atualizado" {
		t.Fatalf("%q %v", msg, err)
	}
	if msg, err := m.CatalogOp("remove", "aa"); err != nil || msg != "Plugin aa desinstalado" {
		t.Fatalf("%q %v", msg, err)
	}
	if _, ok := m.consent.Load()["aa"]; ok {
		t.Fatal("permissão ficou")
	}
	if _, err := os.Stat(data); err != nil {
		t.Fatal("apagou os dados")
	}
	if a := catalogOf(e.last()); len(a) != 2 || a[0].Kind != "install" {
		t.Fatalf("depois: %+v", a)
	}
	if _, err := m.CatalogOp("voar", "aa"); err == nil {
		t.Fatal("kind desconhecido")
	}
	if _, err := m.CatalogOp("remove", "zz"); err == nil {
		t.Fatal("remove fora do catálogo")
	}
}

// o .wasm do jq de verdade, pelo painel: filtro, erro dentro da resposta e
// filtro sem fim que volta no prazo sem desligar o plugin
func TestJQPluginRun(t *testing.T) {
	e := newEnv(t)
	e.install("jq", "jq", "")
	os.MkdirAll(filepath.Join(e.dir, "jq", "panel"), 0o755)
	os.WriteFile(filepath.Join(e.dir, "jq", "panel", "index.html"), []byte("<p>jq</p>"), 0o644)
	m := New(Options{Dir: e.dir, StatePath: e.state, CacheDir: e.cache, Version: "0.1.0",
		DataDir: filepath.Join(filepath.Dir(e.dir), "data")})
	t.Cleanup(m.Close)
	m.Load()
	e.allowAllM(m)
	f := &fakeEnv{}
	call := func(req string) string {
		t.Helper()
		v, err := m.API("jq", "call", args(map[string]string{"fn": "run", "input": req}), f.env())
		if err != nil {
			t.Fatalf("%s: %v", req, err)
		}
		return v.(string)
	}
	if got := call(`{"filter":".a","input":"{\"a\":[1,2]}","compact":true}`); got != `{"ok":true,"out":"[1,2]\n"}` {
		t.Fatalf("filtro: %s", got)
	}
	if got := call(`{"filter":".[","input":"{}"}`); !strings.Contains(got, `"error":"filtro: `) {
		t.Fatalf("erro: %s", got)
	}
	if got := call(`{"filter":"[range(1e9)]","input":"null"}`); !strings.Contains(got, "tempo") {
		t.Fatalf("prazo: %s", got)
	}
	if got := call(`{"filter":".","input":"1"}`); got != `{"ok":true,"out":"1\n"}` {
		t.Fatalf("depois do prazo: %s", got)
	}
}

// entradas comuns que não podem desligar o jq: saída enorme, JSON grande
// selecionado, e um filtro que estoura a memória do plugin (reinicia)
func TestJQPluginSurvivesBigWork(t *testing.T) {
	e := newEnv(t)
	e.install("jq", "jq", "")
	os.MkdirAll(filepath.Join(e.dir, "jq", "panel"), 0o755)
	os.WriteFile(filepath.Join(e.dir, "jq", "panel", "index.html"), []byte("<p>jq</p>"), 0o644)
	m := New(Options{Dir: e.dir, StatePath: e.state, CacheDir: e.cache, Version: "0.1.0",
		DataDir: filepath.Join(filepath.Dir(e.dir), "data")})
	t.Cleanup(m.Close)
	m.Load()
	e.allowAllM(m)
	f := &fakeEnv{}
	call := func(req any) (string, error) {
		b, _ := json.Marshal(req)
		v, err := m.API("jq", "call", args(map[string]string{"fn": "run", "input": string(b)}), f.env())
		s, _ := v.(string)
		return s, err
	}
	alive := func(why string) {
		t.Helper()
		if got, err := call(map[string]string{"filter": ".", "input": "1"}); err != nil || got != `{"ok":true,"out":"1\n"}` {
			t.Fatalf("depois de %s: %q %v", why, got, err)
		}
	}
	got, err := call(map[string]string{"filter": `"a" * 10000000`, "input": "null"})
	if err != nil || !strings.Contains(got, `"truncated":true`) {
		t.Fatalf("saída enorme: %.200q %v", got, err)
	}
	alive("saída enorme")
	// JSON grande selecionado: pode não caber no prazo, mas o plugin segue
	big := "[" + strings.Repeat("1,", 300000) + "1]"
	got, err = call(map[string]string{"filter": ".", "input": big})
	if err != nil && !strings.Contains(err.Error(), "reiniciado") {
		t.Fatalf("entrada grande: %v %.200q", err, got)
	}
	alive("entrada grande")
	_, err = call(map[string]string{"filter": `"a" * 100000000 | length`, "input": "null"})
	if err != nil && strings.Contains(err.Error(), "wasm stack") {
		t.Fatalf("pilha do wasm no aviso: %.300v", err)
	}
	alive("memória estourada")
}

// instalar pela paleta recarrega uma vez só: a vigia da pasta não repete
// a carga que o próprio CatalogOp já fez
func TestCatalogOpLoadsOnce(t *testing.T) {
	e := newEnv(t)
	m := e.catManager()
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
	if _, err := m.CatalogOp("install", "aa"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(900 * time.Millisecond)
	if n := pubs() - before; n != 1 {
		t.Fatalf("%d cargas", n)
	}
}
