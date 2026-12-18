package plugins

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pasta temp <name>/ com plugin.toml e um plugin.wasm qualquer
func pluginDir(t *testing.T, name, toml string, wasm bool) string {
	t.Helper()
	d := filepath.Join(t.TempDir(), name)
	os.MkdirAll(d, 0o755)
	os.WriteFile(filepath.Join(d, "plugin.toml"), []byte(toml), 0o644)
	if wasm {
		os.WriteFile(filepath.Join(d, "plugin.wasm"), []byte("\x00asm"), 0o644)
	}
	return d
}

const head = "api = 1\nname = \"links\"\nversion = \"0.1.0\"\n"

func TestReadManifest(t *testing.T) {
	m, err := ReadManifest(pluginDir(t, "links", head+"permissions = [\"pane.read\"]\n[links]\n[[commands]]\nid = \"a\"\ntitle = \"A\"\n", true), "0.1.0")
	if err != nil || !m.Links || m.Name != "links" || len(m.Commands) != 1 || m.Commands[0] != (Command{"a", "A"}) {
		t.Fatalf("%+v %v", m, err)
	}
}

func TestReadManifestErrors(t *testing.T) {
	cases := []struct {
		dir, toml, ver, want string
		wasm                 bool
	}{
		{"links", "api = 2\nname = \"links\"\nversion = \"1\"\n", "0.1.0", "api 2", true},
		{"outro", head, "0.1.0", "nome", true},
		{"Links", "api = 1\nname = \"Links\"\nversion = \"1\"\n", "0.1.0", "nome", true},
		{"links", head + "permissions = [\"net\"]\n", "0.1.0", "permissão não suportada: net", true},
		{"links", head + "[links]\n", "0.1.0", "[links] precisa de pane.read", true},
		{"links", head + "min_glazeminal = \"0.2.0\"\n", "0.1.0-rc.2", "0.2.0", true},
		{"links", head + "[[commands]]\nid = \"a\"\n", "0.1.0", "comando", true},
		{"links", head, "0.1.0", "plugin.wasm", false},
		{"links", "api = [", "0.1.0", "plugin.toml", true},
	}
	for _, c := range cases {
		_, err := ReadManifest(pluginDir(t, c.dir, c.toml, c.wasm), c.ver)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s %q: erro = %v, quer %q", c.dir, c.toml, err, c.want)
		}
	}
}

func TestMinVersionIgnoresPrerelease(t *testing.T) {
	d := pluginDir(t, "links", head+"min_glazeminal = \"0.1.0\"\n", true)
	for _, v := range []string{"0.1.0-rc.2", "0.1.0", "0.2.0", "dev"} {
		if _, err := ReadManifest(d, v); err != nil {
			t.Errorf("%s: %v", v, err)
		}
	}
	if _, err := ReadManifest(pluginDir(t, "links", head+"min_glazeminal = \"9.0.0\"\n", true), "dev"); err != nil {
		t.Errorf("dev aceita tudo: %v", err)
	}
}

// painel: pasta panel/ com index.html
func panelDir(t *testing.T, toml string) string {
	t.Helper()
	d := pluginDir(t, "links", toml, true)
	os.MkdirAll(filepath.Join(d, "panel"), 0o755)
	os.WriteFile(filepath.Join(d, "panel", "index.html"), []byte("<p>oi</p>"), 0o644)
	return d
}

const panelHead = head + "permissions = [\"ui.panel\"]\n[panel]\ntitle = \"Painel\"\nentry = \"panel/index.html\"\n"

func TestManifestPanel(t *testing.T) {
	m, err := ReadManifest(panelDir(t, panelHead), "0.1.0")
	if err != nil || m.Panel == nil || *m.Panel != (Panel{Title: "Painel", Entry: "panel/index.html", Width: 420, Height: 360}) {
		t.Fatalf("%+v %v", m.Panel, err)
	}
	m, err = ReadManifest(panelDir(t, panelHead+"width = 100\nheight = 50\n"), "0.1.0")
	if err != nil || m.Panel.Width != 240 || m.Panel.Height != 160 {
		t.Fatalf("mínimo: %+v %v", m.Panel, err)
	}
	perms := head + "permissions = [\"ui.panel\", \"storage\", \"pane.write\", \"pane.read\"]\n[panel]\ntitle = \"P\"\nentry = \"panel/index.html\"\n"
	if _, err := ReadManifest(panelDir(t, perms), "0.1.0"); err != nil {
		t.Fatalf("permissões novas: %v", err)
	}
	for _, c := range []struct{ toml, want string }{
		{head + "[panel]\ntitle = \"P\"\nentry = \"panel/index.html\"\n", "[panel] precisa de ui.panel"},
		{head + "permissions = [\"ui.panel\"]\n[panel]\ntitle = \"P\"\nentry = \"../x.html\"\n", "entry fora da pasta"},
		{head + "permissions = [\"ui.panel\"]\n[panel]\ntitle = \"P\"\nentry = \"/etc/passwd\"\n", "entry fora da pasta"},
		{head + "permissions = [\"ui.panel\"]\n[panel]\ntitle = \"P\"\nentry = \"panel/nada.html\"\n", "falta o entry"},
		{head + "permissions = [\"ui.panel\"]\n[panel]\nentry = \"panel/index.html\"\n", "[panel] sem title"},
		{head + "permissions = [\"storage\"]\n", "storage precisa de [panel]"},
		{head + "permissions = [\"pane.write\"]\n", "pane.write precisa de [panel]"},
	} {
		_, err := ReadManifest(panelDir(t, c.toml), "0.1.0")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: erro = %v, quer %q", c.toml, err, c.want)
		}
	}
}
