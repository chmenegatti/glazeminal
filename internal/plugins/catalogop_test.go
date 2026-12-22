package plugins

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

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
