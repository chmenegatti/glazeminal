package catalog

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"
)

func gz(s string) []byte {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	w.Write([]byte(s))
	w.Close()
	return b.Bytes()
}

func manifestTOML(name, ver, desc, cat string) []byte {
	return []byte("api = 1\nname = \"" + name + "\"\nversion = \"" + ver + "\"\ndescription = \"" + desc + "\"\ncategory = \"" + cat + "\"\n")
}

// catálogo: jq (com wasm e painel) e yaml (só painel), fora de ordem
func testFS() fstest.MapFS {
	return fstest.MapFS{
		"yaml/plugin.toml":      {Data: manifestTOML("yaml", "0.2.0", "YAML para JSON", "JSON e dados")},
		"yaml/panel/index.html": {Data: []byte("<p>yaml</p>")},
		"jq/plugin.toml":        {Data: manifestTOML("jq", "0.1.0", "Filtros jq", "JSON e dados")},
		"jq/plugin.wasm.gz":     {Data: gz("WASM")},
		"jq/panel/index.html":   {Data: []byte("<p>jq</p>")},
		"jq/panel/css/a.css":    {Data: []byte("p{}")},
		"solto.txt":             {Data: []byte("x")},
		"vazio/README":          {Data: []byte("sem toml")},
	}
}

// pasta de plugin instalada à mão (marked: com a marca do catálogo)
func put(t *testing.T, dir, name, ver string, marked bool) string {
	t.Helper()
	d := filepath.Join(dir, name)
	os.MkdirAll(d, 0o755)
	os.WriteFile(filepath.Join(d, "plugin.toml"), manifestTOML(name, ver, "x", "y"), 0o644)
	if marked {
		os.WriteFile(filepath.Join(d, Marker), []byte(ver), 0o644)
	}
	return d
}

func TestList(t *testing.T) {
	es, err := List(testFS())
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{{"jq", "0.1.0", "Filtros jq", "JSON e dados"}, {"yaml", "0.2.0", "YAML para JSON", "JSON e dados"}}
	if !slices.Equal(es, want) {
		t.Fatalf("%+v", es)
	}
}

func TestActions(t *testing.T) {
	es, _ := List(testFS())
	dir := filepath.Join(t.TempDir(), "plugins") // ainda não existe
	got := Actions(es, dir)
	want := []Action{{Kind: "install", Name: "jq", Description: "Filtros jq"}, {Kind: "install", Name: "yaml", Description: "YAML para JSON"}}
	if !slices.Equal(got, want) {
		t.Fatalf("sem pasta: %+v", got)
	}
	put(t, dir, "jq", "0.1.0", true)
	put(t, dir, "yaml", "0.1.0", true)
	got = Actions(es, dir)
	want = []Action{{Kind: "remove", Name: "jq"}, {Kind: "update", Name: "yaml", From: "0.1.0", To: "0.2.0"}, {Kind: "remove", Name: "yaml"}}
	if !slices.Equal(got, want) {
		t.Fatalf("instalados: %+v", got)
	}
	put(t, dir, "yaml", "0.3.0", true) // catálogo mais velho: sem update
	if got = Actions(es, dir); slices.ContainsFunc(got, func(a Action) bool { return a.Kind == "update" }) {
		t.Fatalf("mais velho: %+v", got)
	}
	put(t, dir, "yaml", "banana", true) // versão que não parseia
	if got = Actions(es, dir); slices.ContainsFunc(got, func(a Action) bool { return a.Kind == "update" }) {
		t.Fatalf("banana: %+v", got)
	}
	os.RemoveAll(filepath.Join(dir, "jq"))
	put(t, dir, "jq", "0.0.1", false) // do usuário: nada
	if got = Actions(es, dir); slices.ContainsFunc(got, func(a Action) bool { return a.Name == "jq" }) {
		t.Fatalf("do usuário: %+v", got)
	}
}

func TestInstall(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "plugins")
	if err := Install(testFS(), dir, "jq"); err != nil {
		t.Fatal(err)
	}
	read := func(p string) string { b, _ := os.ReadFile(filepath.Join(dir, "jq", p)); return string(b) }
	if read("plugin.wasm") != "WASM" || read("panel/index.html") != "<p>jq</p>" || read("panel/css/a.css") != "p{}" || !Marked(dir, "jq") {
		t.Fatal("instalação incompleta")
	}
	if _, err := os.Stat(filepath.Join(dir, "jq", "plugin.wasm.gz")); err == nil {
		t.Fatal("ficou o .gz")
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 1 {
		t.Fatalf("sobras: %v", ents)
	}
}

func TestInstallReplacesAndCleans(t *testing.T) {
	dir := t.TempDir()
	d := put(t, dir, "jq", "0.0.9", true)
	os.MkdirAll(filepath.Join(d, "panel"), 0o755)
	os.WriteFile(filepath.Join(d, "panel", "velho.js"), []byte("x"), 0o644)
	os.MkdirAll(filepath.Join(dir, ".jq.tmp"), 0o755)
	os.WriteFile(filepath.Join(dir, ".jq.tmp", "lixo"), []byte("x"), 0o644)
	if err := Install(testFS(), dir, "jq"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(d, "panel", "velho.js")); err == nil {
		t.Fatal("arquivo velho ficou")
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 1 || ents[0].Name() != "jq" {
		t.Fatalf("sobras: %v", ents)
	}
}

func TestInstallRefusesUserPlugin(t *testing.T) {
	dir := t.TempDir()
	d := put(t, dir, "jq", "0.0.1", false)
	err := Install(testFS(), dir, "jq")
	if err == nil || err.Error() != "já existe um plugin jq que não veio do catálogo" {
		t.Fatalf("%v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(d, "plugin.toml")); !bytes.Contains(b, []byte("0.0.1")) {
		t.Fatal("mexeu na pasta do usuário")
	}
}

func TestInstallUnknown(t *testing.T) {
	for _, n := range []string{"nada", "solto.txt", "vazio", "../x", ""} {
		if err := Install(testFS(), t.TempDir(), n); err == nil || err.Error() != n+" não está no catálogo" {
			t.Errorf("%q: %v", n, err)
		}
	}
}

func TestRemove(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "jq", "0.1.0", true)
	if err := Remove(dir, "jq"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "jq")); err == nil {
		t.Fatal("não apagou")
	}
	put(t, dir, "meu", "0.1.0", false)
	if err := Remove(dir, "meu"); err == nil || err.Error() != "meu não veio do catálogo; apague a pasta à mão" {
		t.Fatalf("%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "meu")); err != nil {
		t.Fatal("apagou plugin do usuário")
	}
	if err := Remove(dir, "../x"); err == nil {
		t.Fatal("nome inválido")
	}
}
