package plugins

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const onlyToml = "api = 1\nname = \"po\"\nversion = \"0.1.0\"\ncategory = \"JSON e dados\"\n" +
	"permissions = [\"pane.read\", \"ui.panel\", \"storage\"]\n[panel]\ntitle = \"Só painel\"\nentry = \"panel/index.html\"\n"

// pasta po/ só com plugin.toml e panel/index.html
func onlyDir(t *testing.T, parent, toml string) string {
	t.Helper()
	d := filepath.Join(parent, "po")
	os.MkdirAll(filepath.Join(d, "panel"), 0o755)
	os.WriteFile(filepath.Join(d, "plugin.toml"), []byte(toml), 0o644)
	os.WriteFile(filepath.Join(d, "panel", "index.html"), []byte("<p>po</p>"), 0o644)
	return d
}

func TestManifestPanelOnly(t *testing.T) {
	m, err := ReadManifest(onlyDir(t, t.TempDir(), onlyToml), "0.1.0")
	if err != nil || m.Category != "JSON e dados" || m.Panel == nil {
		t.Fatalf("%+v %v", m, err)
	}
}

func TestManifestWasmRequiredForLinksAndCommands(t *testing.T) {
	for _, extra := range []string{"[links]\n", "[[commands]]\nid = \"a\"\ntitle = \"A\"\n"} {
		_, err := ReadManifest(onlyDir(t, t.TempDir(), onlyToml+extra), "0.1.0")
		if err == nil || err.Error() != "falta o plugin.wasm" {
			t.Errorf("%q: %v", extra, err)
		}
	}
}

func TestReadFilesPanelOnly(t *testing.T) {
	d := onlyDir(t, t.TempDir(), onlyToml)
	want := "<p>po</p>"
	sha := func() string {
		t.Helper()
		man, err := ReadManifest(d, "dev")
		if err != nil {
			t.Fatal(err)
		}
		code, panel, s, err := ReadFiles(d, man)
		if err != nil || code != nil || string(panel["index.html"]) != want {
			t.Fatalf("%q %v %v", code, panel, err)
		}
		return s
	}
	a := sha()
	if sha() != a {
		t.Fatal("sha instável")
	}
	want = "<p>x</p>"
	os.WriteFile(filepath.Join(d, "panel", "index.html"), []byte(want), 0o644)
	b := sha()
	if b == a {
		t.Fatal("painel mudou e o sha não")
	}
	os.WriteFile(filepath.Join(d, "plugin.toml"), []byte(onlyToml+"description = \"x\"\n"), 0o644)
	if sha() == b {
		t.Fatal("toml mudou e o sha não")
	}
}

func TestReadFilesSkipsDotFiles(t *testing.T) {
	toml := strings.Replace(onlyToml, "panel/index.html", "index.html", 1)
	d := onlyDir(t, t.TempDir(), toml)
	os.WriteFile(filepath.Join(d, "index.html"), []byte("<p>raiz</p>"), 0o644)
	man, err := ReadManifest(d, "dev")
	if err != nil {
		t.Fatal(err)
	}
	_, _, before, _ := ReadFiles(d, man)
	os.WriteFile(filepath.Join(d, ".catalog"), []byte("0.1.0"), 0o644)
	os.MkdirAll(filepath.Join(d, ".x"), 0o755)
	os.WriteFile(filepath.Join(d, ".x", "y.js"), []byte("y"), 0o644)
	_, panel, after, err := ReadFiles(d, man)
	if err != nil || panel[".catalog"] != nil || panel[".x/y.js"] != nil || after != before {
		t.Fatalf("%v %v", panel, err)
	}
}

// plugin só de painel instalado no env
func (e *env) installOnly(name string) {
	e.t.Helper()
	d := onlyDir(e.t, e.t.TempDir(), strings.Replace(onlyToml, `"po"`, `"`+name+`"`, 1))
	os.MkdirAll(e.dir, 0o755)
	if err := os.Rename(d, filepath.Join(e.dir, name)); err != nil {
		e.t.Fatal(err)
	}
}

func TestAPICallPanelOnly(t *testing.T) {
	e := newEnv(t)
	e.installOnly("po")
	m := New(Options{Dir: e.dir, StatePath: e.state, CacheDir: e.cache, Version: "0.1.0",
		DataDir: filepath.Join(filepath.Dir(e.dir), "data")})
	t.Cleanup(m.Close)
	m.Load()
	e.allowAllM(m)
	f := &fakeEnv{}
	if _, err := m.API("po", "call", args(map[string]string{"fn": "run"}), f.env()); err == nil || err.Error() != "po: plugin sem wasm" {
		t.Fatalf("call: %v", err)
	}
	if _, err := m.API("po", "selection", nil, f.env()); err != nil || f.sel != 1 {
		t.Fatalf("selection: %v", err)
	}
	if _, err := m.API("po", "storage.set", args(map[string]any{"key": "k", "value": 1}), f.env()); err != nil {
		t.Fatalf("storage: %v", err)
	}
}

func TestLoadSkipsDotEntries(t *testing.T) {
	e := newEnv(t)
	e.installOnly("po")
	os.MkdirAll(filepath.Join(e.dir, ".fmt.tmp"), 0o755)
	os.MkdirAll(filepath.Join(e.dir, ".fmt.old"), 0o755)
	m := e.manager(nil)
	m.Load()
	if errs := e.last()["errors"].([]string); len(errs) != 0 {
		t.Fatalf("erros: %v", errs)
	}
	if n := pendingNames(e.last()); !slices.Equal(n, []string{"po"}) {
		t.Fatalf("pendentes: %v", n)
	}
}

func TestPanelOnlyPluginPublished(t *testing.T) {
	e := newEnv(t)
	e.installOnly("po")
	m := e.manager(nil)
	m.Load()
	e.allowAll(m)
	ps := e.panels()
	if len(ps) != 1 || ps[0].Plugin != "po" || len(e.last()["commands"].([]CommandRef)) != 0 {
		t.Fatalf("%+v", ps)
	}
}
