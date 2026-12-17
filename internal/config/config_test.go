package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func mustParse(t *testing.T, src string) (Config, []string) {
	t.Helper()
	c, w, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return c, w
}

func TestDefaultsWhenEmpty(t *testing.T) {
	c, w := mustParse(t, "")
	if len(w) != 0 {
		t.Fatalf("avisos: %v", w)
	}
	if !reflect.DeepEqual(c, Default()) {
		t.Fatalf("config vazia ≠ padrão:\n%+v\n%+v", c, Default())
	}
}

func TestPartialFillsDefaults(t *testing.T) {
	c, _ := mustParse(t, "[font]\nsize = 16\n")
	d := Default()
	if c.Font.Size != 16 || c.Font.Family != d.Font.Family || c.Font.LineHeight != 1.2 {
		t.Fatalf("font = %+v", c.Font)
	}
}

func TestUnknownKeyWarns(t *testing.T) {
	c, w := mustParse(t, "fonte = 1\n")
	if len(w) != 1 || !strings.Contains(w[0], "fonte") {
		t.Fatalf("avisos: %v", w)
	}
	if !reflect.DeepEqual(c, Default()) {
		t.Fatal("chave desconhecida mudou a config")
	}
}

func TestBadValuesWarnAndFallBack(t *testing.T) {
	c, w := mustParse(t, "scrollback = -5\n[cursor]\nstyle = \"x\"\n[font]\nsize = 0\n")
	if len(w) != 3 {
		t.Fatalf("avisos: %v", w)
	}
	d := Default()
	if c.Scrollback != d.Scrollback || c.Cursor.Style != d.Cursor.Style || c.Font.Size != d.Font.Size {
		t.Fatalf("não voltou ao padrão: %+v", c)
	}
}

func TestSyntaxErrorIsFatal(t *testing.T) {
	_, _, err := Parse([]byte("a = 1\n[font\n"))
	if err == nil || !strings.Contains(err.Error(), "linha 2") {
		t.Fatalf("err = %v", err)
	}
}

func TestKeysStringOrList(t *testing.T) {
	c, w := mustParse(t, `[keys]
sync = ""
zoom = "Ctrl+Shift+Z"
split_down = ["ctrl+alt+d", "shift+ctrl+o"]
`)
	if len(w) != 0 {
		t.Fatalf("avisos: %v", w)
	}
	if len(c.Keys["sync"]) != 0 {
		t.Fatalf("sync = %v", c.Keys["sync"])
	}
	if !reflect.DeepEqual(c.Keys["zoom"], Keys{"ctrl+shift+z"}) {
		t.Fatalf("zoom = %v", c.Keys["zoom"])
	}
	if !reflect.DeepEqual(c.Keys["split_down"], Keys{"ctrl+alt+d", "ctrl+shift+o"}) {
		t.Fatalf("split_down = %v", c.Keys["split_down"])
	}
	if !reflect.DeepEqual(c.Keys["new_tab"], Default().Keys["new_tab"]) {
		t.Fatal("ação não citada perdeu o padrão")
	}
}

func TestBadKeyAndConflict(t *testing.T) {
	c, w := mustParse(t, "[keys]\nzoom = \"ctrl+banana\"\nnew_tab = \"ctrl+alt+r\"\nvoar = \"f1\"\n")
	if len(w) != 3 {
		t.Fatalf("avisos: %v", w)
	}
	joined := strings.Join(w, "\n")
	for _, want := range []string{"ctrl+banana", "ctrl+alt+r", "voar"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("faltou aviso sobre %s: %v", want, w)
		}
	}
	if !reflect.DeepEqual(c.Keys["zoom"], Default().Keys["zoom"]) {
		t.Fatal("zoom inválido deveria manter o padrão")
	}
	// new_tab < split_right na ordem alfabética: a tecla fica com new_tab
	if !reflect.DeepEqual(c.Keys["new_tab"], Keys{"ctrl+alt+r"}) {
		t.Fatalf("new_tab = %v", c.Keys["new_tab"])
	}
	if !reflect.DeepEqual(c.Keys["split_right"], Keys{"ctrl+shift+e"}) {
		t.Fatalf("split_right = %v", c.Keys["split_right"])
	}
}

func TestShellSplit(t *testing.T) {
	c, _ := mustParse(t, `shell = "/bin/zsh -l"`)
	if !reflect.DeepEqual(c.Shell, []string{"/bin/zsh", "-l"}) {
		t.Fatalf("shell = %q", c.Shell)
	}
}

func TestDefaultSplitAlternatives(t *testing.T) {
	d := Default()
	if !reflect.DeepEqual(d.Keys["split_right"], Keys{"ctrl+alt+r", "ctrl+shift+e"}) ||
		!reflect.DeepEqual(d.Keys["split_down"], Keys{"ctrl+alt+d", "ctrl+shift+o"}) {
		t.Fatalf("splits padrão: %v %v", d.Keys["split_right"], d.Keys["split_down"])
	}
}

func TestCopyOutputDefault(t *testing.T) {
	if got, ok := Default().Keys["copy_output"]; !ok || len(got) != 0 {
		t.Fatalf("copy_output = %q, %v", got, ok)
	}
	if !slices.Contains(Actions, "copy_output") {
		t.Fatal("copy_output fora de Actions")
	}
}

func TestCommandPaletteDefault(t *testing.T) {
	if got := Default().Keys["command_palette"]; len(got) != 1 || got[0] != "ctrl+shift+p" {
		t.Fatalf("command_palette = %q", got)
	}
	if !slices.Contains(Actions, "command_palette") {
		t.Fatal("command_palette fora de Actions")
	}
}

// Os atalhos padrão do front (ui/src/keys.ts, usados até a config chegar)
// têm que ser os mesmos do Go.
func TestDefaultKeysMatchUI(t *testing.T) {
	src, err := os.ReadFile("../../ui/src/keys.ts")
	if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?s)export const DEFAULT_KEYS[^{]*\{(.*?)\n\};`).FindSubmatch(src)
	if block == nil {
		t.Fatal("DEFAULT_KEYS não encontrado em keys.ts")
	}
	ui := map[string]Keys{}
	for _, m := range regexp.MustCompile(`(\w+): \[([^\]]*)\]`).FindAllSubmatch(block[1], -1) {
		ks := Keys{}
		for _, q := range regexp.MustCompile(`'([^']*)'`).FindAllSubmatch(m[2], -1) {
			ks = append(ks, string(q[1]))
		}
		ui[string(m[1])] = ks
	}
	if !reflect.DeepEqual(ui, Default().Keys) {
		t.Fatalf("keys.ts ≠ Default():\n%v\n%v", ui, Default().Keys)
	}
}

// Atalho escrito pelo usuário vence um padrão na mesma tecla, mesmo que a
// ação padrão venha antes na ordem alfabética.
func TestExplicitKeyBeatsDefault(t *testing.T) {
	c, w := mustParse(t, "[keys]\nzoom = \"ctrl+shift+w\"\n")
	if !reflect.DeepEqual(c.Keys["zoom"], Keys{"ctrl+shift+w"}) {
		t.Fatalf("zoom = %v", c.Keys["zoom"])
	}
	if len(c.Keys["close"]) != 0 {
		t.Fatalf("close ainda tem %v", c.Keys["close"])
	}
	if len(w) != 1 || !strings.Contains(w[0], "close") {
		t.Fatalf("avisos: %v", w)
	}
}

func TestShellIntegrationSetting(t *testing.T) {
	if !Default().ShellIntegration {
		t.Fatal("padrão deveria ser ligado")
	}
	c, _ := mustParse(t, "shell_integration = false\n")
	if c.ShellIntegration {
		t.Fatal("false não aplicou")
	}
}

// Ctrl+Shift+U é a entrada Unicode do IBus no GNOME: hints ficam no H.
func TestHintsDefaultAvoidsIBus(t *testing.T) {
	if got := Default().Keys["hints"]; fmt.Sprint(got) != "[ctrl+shift+h]" {
		t.Fatalf("%v", got)
	}
}

func TestHelpDefaultF1(t *testing.T) {
	if got := Default().Keys["help"]; fmt.Sprint(got) != "[f1]" {
		t.Fatalf("%v", got)
	}
}

func TestRestoreDefault(t *testing.T) {
	if !Default().RestoreSession {
		t.Fatal("restore_session deveria vir ligado")
	}
	c, _ := mustParse(t, "restore_session = false\n")
	if c.RestoreSession {
		t.Fatal("false não aplicou")
	}
}

func TestCheckUpdates(t *testing.T) {
	if !Default().CheckUpdates {
		t.Fatal("check_updates deveria vir ligado")
	}
	c, _ := mustParse(t, "check_updates = false\n")
	if c.CheckUpdates {
		t.Fatal("check_updates = false ignorado")
	}
}

func TestEnsureFileCreatesCommentedDefaults(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "glazeminal")
	p, err := EnsureFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	if p != filepath.Join(dir, "config.toml") {
		t.Fatalf("caminho = %q", p)
	}
	fi, err := os.Stat(p)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("arquivo: %v %v", fi, err)
	}
	l, err := Load(dir)
	if err != nil {
		t.Fatalf("arquivo criado não carrega: %v", err)
	}
	if !reflect.DeepEqual(l.Config, Default()) {
		t.Fatalf("padrões diferentes:\n%+v\n%+v", l.Config, Default())
	}
	os.WriteFile(p, []byte("scrollback = 500\n"), 0o600)
	if _, err := EnsureFile(dir); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "scrollback = 500\n" {
		t.Fatalf("sobrescreveu o arquivo editado: %q", b)
	}
}

func TestParseDetailedKeys(t *testing.T) {
	data := []byte("scrollback = 50\n[font]\nsize = 100\n")
	_, ws, err := ParseDetailed(data)
	if err != nil {
		t.Fatal(err)
	}
	_, plain, _ := Parse(data)
	if len(ws) != 2 || len(plain) != 2 {
		t.Fatalf("avisos: %v / %v", ws, plain)
	}
	keys := map[string]string{}
	for i, w := range ws {
		keys[w.Key] = w.Text
		if w.Text != plain[i] {
			t.Errorf("texto %q != %q", w.Text, plain[i])
		}
	}
	if keys["scrollback"] == "" || keys["font.size"] == "" {
		t.Fatalf("chaves: %v", keys)
	}
}

func TestLigaturesDefaultAndParse(t *testing.T) {
	if Default().Font.Ligatures {
		t.Fatal("padrão deve ser false")
	}
	c, _, err := Parse([]byte("[font]\nligatures = true\n"))
	if err != nil || !c.Font.Ligatures {
		t.Fatalf("ligatures: %v %v", c.Font.Ligatures, err)
	}
}

func TestPreferencesAction(t *testing.T) {
	if k := Default().Keys["preferences"]; len(k) != 1 || k[0] != "ctrl+comma" {
		t.Fatalf("preferences = %v", k)
	}
	if n, err := NormalizeKey("Ctrl+Comma"); err != nil || n != "ctrl+comma" {
		t.Fatalf("NormalizeKey = %q %v", n, err)
	}
}

func TestDefaultKeysProfileSwitch(t *testing.T) {
	if got := Default().Keys["profile_switch"]; len(got) != 1 || got[0] != "ctrl+shift+comma" {
		t.Fatalf("profile_switch = %q", got)
	}
}

func TestDefaultKeysThemeSwitch(t *testing.T) {
	if got := Default().Keys["theme_switch"]; len(got) != 1 || got[0] != "ctrl+shift+period" {
		t.Fatalf("theme_switch = %q", got)
	}
}

func TestNormalizeKeyPeriod(t *testing.T) {
	if n, err := NormalizeKey("Ctrl+Shift+Period"); err != nil || n != "ctrl+shift+period" {
		t.Fatalf("NormalizeKey = %q %v", n, err)
	}
}

func TestDefaultPlayerKey(t *testing.T) {
	if k := Default().Keys["player"]; len(k) != 1 || k[0] != "ctrl+shift+m" {
		t.Fatal(k)
	}
}

// [plugin.<nome>] vai inteiro para o plugin: string fica, o resto vira JSON
func TestPluginTables(t *testing.T) {
	c, warn := mustParse(t, `[plugin.links]
rules = [{pattern = "PROJ-\\d+", url = "https://j/$0"}]
label = "x"
[plugin.fmt]
n = 3
`)
	if len(warn) != 0 {
		t.Fatalf("avisos: %v", warn)
	}
	if c.Plugins["links"]["label"] != "x" || c.Plugins["fmt"]["n"] != "3" {
		t.Fatalf("%#v", c.Plugins)
	}
	var rules []struct{ Pattern, URL string }
	if err := json.Unmarshal([]byte(c.Plugins["links"]["rules"]), &rules); err != nil || len(rules) != 1 ||
		rules[0].Pattern != `PROJ-\d+` || rules[0].URL != "https://j/$0" {
		t.Fatalf("rules = %q (%v)", c.Plugins["links"]["rules"], err)
	}
}
