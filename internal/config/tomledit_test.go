package config

import (
	"errors"
	"strings"
	"testing"
)

func setOK(t *testing.T, src, key string, v any) string {
	t.Helper()
	out, err := SetKey([]byte(src), key, v)
	if err != nil {
		t.Fatalf("SetKey(%q): %v", key, err)
	}
	return string(out)
}

func TestSetKeyReplaceKeepsComment(t *testing.T) {
	got := setOK(t, "[font]\nsize = 14   # grande\n", "font.size", 16.0)
	if want := "[font]\nsize = 16.0   # grande\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got = setOK(t, "  scrollback=500\n", "scrollback", 900)
	if want := "  scrollback=900\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got = setOK(t, "shell = \"a # b\" # nota\n", "shell", "zsh")
	if want := "shell = \"zsh\" # nota\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSetKeyUncommentsTemplate(t *testing.T) {
	got := setOK(t, template, "font.size", 16.0)
	if !strings.Contains(got, "\n[font]\n") {
		t.Fatalf("[font] não descomentado:\n%s", got)
	}
	if !strings.Contains(got, "\nsize = 16.0                  # 6–72") {
		t.Fatalf("size não descomentado no lugar:\n%s", got)
	}
	// o resto fica igual: só duas linhas mudaram
	a, b := strings.Split(template, "\n"), strings.Split(got, "\n")
	if len(a) != len(b) {
		t.Fatalf("linhas: %d → %d", len(a), len(b))
	}
	diff := 0
	for i := range a {
		if a[i] != b[i] {
			diff++
		}
	}
	if diff != 2 {
		t.Fatalf("%d linhas mudaram", diff)
	}
	c, w, err := Parse([]byte(got))
	if err != nil || len(w) != 0 || c.Font.Size != 16 {
		t.Fatalf("Parse: %v %v %v", c.Font.Size, w, err)
	}
	// segunda chave da mesma tabela: tabela já ativa
	got = setOK(t, got, "font.line_height", 1.5)
	if c, _, _ := Parse([]byte(got)); c.Font.LineHeight != 1.5 || c.Font.Size != 16 {
		t.Fatalf("depois de line_height: %+v", c.Font)
	}
	// chave de topo comentada no template
	got = setOK(t, got, "scrollback", 5000)
	if !strings.Contains(got, "\nscrollback = 5000\n") {
		t.Fatalf("scrollback:\n%s", got)
	}
}

func TestSetKeyTopLevelBeforeFirstTable(t *testing.T) {
	got := setOK(t, "[font]\nsize = 14\n", "scrollback", 5000)
	if want := "scrollback = 5000\n[font]\nsize = 14\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got = setOK(t, "# só comentário\n", "scrollback", 5000)
	if want := "# só comentário\nscrollback = 5000\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSetKeyAppendsTable(t *testing.T) {
	got := setOK(t, "scrollback = 500\n", "cursor.style", "bar")
	if want := "scrollback = 500\n\n[cursor]\nstyle = \"bar\"\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got = setOK(t, "", "cursor.blink", false)
	if want := "[cursor]\nblink = false\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSetKeyInsertsInExistingTable(t *testing.T) {
	src := "[font]\nsize = 14\n\n# fim da fonte\n[cursor]\nblink = true\n"
	got := setOK(t, src, "font.padding", 4)
	if want := "[font]\nsize = 14\npadding = 4\n\n# fim da fonte\n[cursor]\nblink = true\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got = setOK(t, "[font]\n", "font.size", 15.5)
	if want := "[font]\nsize = 15.5\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSetKeyRemove(t *testing.T) {
	src := "# tamanho grande\n[font]\n# meu tamanho\nsize = 20 # x\nfamily = \"A\"\n"
	got := setOK(t, src, "font.size", nil)
	if want := "# tamanho grande\n[font]\n# meu tamanho\nfamily = \"A\"\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if got := setOK(t, src, "scrollback", nil); got != src {
		t.Fatalf("remover ausente mudou: %q", got)
	}
}

func TestSetKeyRefusesUnsafeForms(t *testing.T) {
	cases := map[string]struct{ src, key string }{
		"pontilhada":   {"font.size = 14\n", "font.size"},
		"inline":       {"font = { size = 14 }\n", "font.size"},
		"repetida":     {"[font]\nsize=1\nsize=2\n", "font.size"},
		"multilinha":   {"shell = \"\"\"\nx\n\"\"\"\n", "shell"},
		"multilinha '": {"shell = '''\nx\n'''\n", "shell"},
		"tabela dupla": {"[font]\nsize=1\n[font]\nfamily=\"x\"\n", "font.padding"},
	}
	for name, c := range cases {
		out, err := SetKey([]byte(c.src), c.key, 15.0)
		if !errors.Is(err, ErrUnsupported) || out != nil {
			t.Errorf("%s: out=%q err=%v", name, out, err)
		}
	}
}

func TestSetKeyCRLF(t *testing.T) {
	got := setOK(t, "[font]\r\nsize = 14\r\n", "font.padding", 2)
	if want := "[font]\r\nsize = 14\r\npadding = 2\r\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got = setOK(t, "scrollback = 500\r\n", "cursor.blink", true)
	if want := "scrollback = 500\r\n\r\n[cursor]\r\nblink = true\r\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSetKeyNoTrailingNewline(t *testing.T) {
	got := setOK(t, "scrollback = 500", "cursor.blink", true)
	if want := "scrollback = 500\n\n[cursor]\nblink = true\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got = setOK(t, "[font]\nsize = 14", "font.padding", 2)
	if want := "[font]\nsize = 14\npadding = 2"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSetKeyStringEscapes(t *testing.T) {
	shell := `zsh -c "echo \x"` + "\t"
	got := setOK(t, "", "shell", shell)
	got = setOK(t, got, "font.family", "Fira Côde")
	c, w, err := Parse([]byte(got))
	if err != nil || len(w) != 0 {
		t.Fatalf("%v %v\n%s", w, err, got)
	}
	if c.ShellLine != strings.TrimSpace(shell) || c.Font.Family != "Fira Côde" {
		t.Fatalf("shell %q família %q", c.ShellLine, c.Font.Family)
	}
}

func TestTomlValue(t *testing.T) {
	for v, want := range map[any]string{14.0: "14.0", 1.25: "1.25", 500: "500", true: "true", "a\"b": `"a\"b"`} {
		if got := tomlValue(v); got != want {
			t.Errorf("tomlValue(%v) = %q, want %q", v, got, want)
		}
	}
}

func TestSetKeyUnknownHeadersAreTables(t *testing.T) {
	got := setOK(t, "[font]\nfamily = \"x\"\n[font.sub]\nsize = 3\n", "font.size", 20.0)
	if want := "[font]\nfamily = \"x\"\nsize = 20.0\n[font.sub]\nsize = 3\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got = setOK(t, "[theme.x]\nshell = \"a\"\n", "shell", "zsh")
	if want := "shell = \"zsh\"\n[theme.x]\nshell = \"a\"\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSetKeyCommentedHeaderWithActiveKeysBelow(t *testing.T) {
	got := setOK(t, "# [cursor]\n# style = \"block\"\nscrollback = 5000\n", "cursor.style", "bar")
	c, w, err := Parse([]byte(got))
	if err != nil || len(w) != 0 || c.Scrollback != 5000 || c.Cursor.Style != "bar" {
		t.Fatalf("%v %v %+v\n%s", w, err, c.Cursor, got)
	}
}

func TestTomlValueList(t *testing.T) {
	if got := tomlValue([]string{"A=1", `B="x"`}); got != `["A=1", "B=\"x\""]` {
		t.Errorf("got %s", got)
	}
	if got := tomlValue([]string{}); got != "[]" {
		t.Errorf("vazia: %s", got)
	}
}

func TestSetKeyList(t *testing.T) {
	got := setOK(t, "env = [\"x\"]  # c\n", "env", []string{"A=1", "B=2"})
	if want := "env = [\"A=1\", \"B=2\"]  # c\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got = setOK(t, "", "env", []string{"A=1"})
	if want := "env = [\"A=1\"]\n"; got != want {
		t.Fatalf("vazio: got %q want %q", got, want)
	}
}

func TestSetKeyKeysList(t *testing.T) {
	got := setOK(t, "[keys]\nsearch = \"ctrl+f\"\n", "keys.search", []string{"ctrl+shift+f", "f3"})
	if want := "[keys]\nsearch = [\"ctrl+shift+f\", \"f3\"]\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	got = setOK(t, got, "keys.search", []string{})
	if want := "[keys]\nsearch = []\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSetKeyListUnderCommentedTable(t *testing.T) {
	src := strings.Replace(template, "# scrollback = 10000", "scrollback = 5000", 1)
	if src == template {
		t.Fatal("template sem a linha de scrollback esperada")
	}
	out := setOK(t, src, "keys.zoom", []string{"f11"})
	c, ws, err := Parse([]byte(out))
	if err != nil || len(ws) > 0 {
		t.Fatalf("err %v, avisos %v\n%s", err, ws, out)
	}
	if c.Scrollback != 5000 || len(c.Keys["zoom"]) != 1 || c.Keys["zoom"][0] != "f11" {
		t.Fatalf("scrollback %d, zoom %v\n%s", c.Scrollback, c.Keys["zoom"], out)
	}
}
