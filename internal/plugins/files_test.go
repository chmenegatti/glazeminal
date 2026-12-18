package plugins

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readFiles(t *testing.T, d string) (map[string][]byte, string) {
	t.Helper()
	man, err := ReadManifest(d, "dev")
	if err != nil {
		t.Fatal(err)
	}
	code, panel, sha, err := ReadFiles(d, man)
	if err != nil || !bytes.Equal(code, []byte("\x00asm")) {
		t.Fatalf("%q %v", code, err)
	}
	return panel, sha
}

func TestReadFilesSHA(t *testing.T) {
	d := panelDir(t, panelHead)
	os.MkdirAll(filepath.Join(d, "panel", "css"), 0o755)
	os.WriteFile(filepath.Join(d, "panel", "css", "a.css"), []byte("p{}"), 0o644)
	panel, sha := readFiles(t, d)
	if string(panel["index.html"]) != "<p>oi</p>" || string(panel["css/a.css"]) != "p{}" || len(panel) != 2 {
		t.Fatalf("painel: %v", panel)
	}
	same := func(why string, want bool) {
		t.Helper()
		_, s := readFiles(t, d)
		if (s == sha) != want {
			t.Errorf("%s: sha igual = %v", why, s == sha)
		}
		sha = s
	}
	os.WriteFile(filepath.Join(d, "velho.js"), []byte("x"), 0o644)
	same("arquivo fora do painel", true)
	os.Symlink("/etc/hostname", filepath.Join(d, "panel", "link"))
	same("symlink no painel", true)
	os.WriteFile(filepath.Join(d, "panel", "css", "a.css"), []byte("p{color:red}"), 0o644)
	same("arquivo do painel", false)
	os.WriteFile(filepath.Join(d, "plugin.toml"), []byte(panelHead+"description = \"x\"\n"), 0o644)
	same("plugin.toml", false)
	os.WriteFile(filepath.Join(d, "plugin.wasm"), []byte("\x00asm"), 0o644)
	same("wasm igual", true)
	if p, _ := readFiles(t, d); p["link"] != nil {
		t.Error("symlink servido")
	}
}

func TestReadFilesNoPanel(t *testing.T) {
	d := pluginDir(t, "links", head, true)
	panel, sha := readFiles(t, d)
	if panel != nil || sha == "" {
		t.Fatalf("%v %q", panel, sha)
	}
	os.MkdirAll(filepath.Join(d, "panel"), 0o755)
	os.WriteFile(filepath.Join(d, "panel", "a"), []byte("x"), 0o644)
	if _, s := readFiles(t, d); s != sha {
		t.Error("sem [panel], a pasta panel/ não conta")
	}
}

func TestReadFilesTooBig(t *testing.T) {
	d := panelDir(t, panelHead)
	os.WriteFile(filepath.Join(d, "panel", "big.bin"), bytes.Repeat([]byte{1}, MaxPanelBytes+1), 0o644)
	man, _ := ReadManifest(d, "dev")
	if _, _, _, err := ReadFiles(d, man); err == nil || !strings.Contains(err.Error(), "painel grande demais") {
		t.Fatalf("err = %v", err)
	}
}
