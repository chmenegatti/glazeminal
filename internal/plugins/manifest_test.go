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
