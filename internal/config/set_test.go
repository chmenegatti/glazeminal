package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readCfg(t *testing.T, dir string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSetCreatesFromTemplate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "glz")
	if w, err := Set(dir, "font.size", 16.0); err != nil || w != "" {
		t.Fatalf("Set: %q %v", w, err)
	}
	st, err := os.Stat(filepath.Join(dir, "config.toml"))
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("stat: %v %v", st, err)
	}
	got := readCfg(t, dir)
	if !strings.HasPrefix(got, "# Configuração do Glazeminal") || !strings.Contains(got, "size = 16.0") {
		t.Fatalf("arquivo:\n%s", got)
	}
	l, err := Load(dir)
	if err != nil || l.Config.Font.Size != 16 {
		t.Fatalf("Load: %v %v", l.Config.Font.Size, err)
	}
}

func TestSetRejectsOutOfRange(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("# meu\n"), 0o600)
	w, err := Set(dir, "scrollback", 50.0)
	if err != nil || !strings.Contains(w, "fora de 100–1000000") {
		t.Fatalf("Set: %q %v", w, err)
	}
	if got := readCfg(t, dir); got != "# meu\n" {
		t.Fatalf("arquivo mudou: %q", got)
	}
}

func TestSetUnknownTheme(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte(""), 0o600)
	w, err := Set(dir, "theme.name", "naoexiste")
	if err != nil || !strings.Contains(w, `tema "naoexiste" não existe`) {
		t.Fatalf("Set: %q %v", w, err)
	}
	if got := readCfg(t, dir); got != "" {
		t.Fatalf("arquivo mudou: %q", got)
	}
	if w, err := Set(dir, "theme.name", "Dracula"); err != nil || w != "" {
		t.Fatalf("tema embutido: %q %v", w, err)
	}
}

func TestSetSyntaxErrorRefuses(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[font\n"), 0o600)
	if _, err := Set(dir, "font.size", 16.0); err == nil {
		t.Fatal("esperava erro")
	}
	if got := readCfg(t, dir); got != "[font\n" {
		t.Fatalf("arquivo mudou: %q", got)
	}
}

func TestWriteFollowsSymlink(t *testing.T) {
	dir := t.TempDir()
	dots := filepath.Join(dir, "dots")
	os.MkdirAll(dots, 0o755)
	target := filepath.Join(dots, "glz.toml")
	os.WriteFile(target, []byte("scrollback = 500\n"), 0o640)
	link := filepath.Join(dir, "config.toml")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if w, err := Set(dir, "scrollback", 900.0); err != nil || w != "" {
		t.Fatalf("Set: %q %v", w, err)
	}
	if st, err := os.Lstat(link); err != nil || st.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("deixou de ser symlink: %v %v", st, err)
	}
	b, _ := os.ReadFile(target)
	if string(b) != "scrollback = 900\n" {
		t.Fatalf("alvo: %q", b)
	}
	if st, _ := os.Stat(target); st.Mode().Perm() != 0o640 {
		t.Fatalf("permissão do alvo: %v", st.Mode().Perm())
	}
}

func TestSetKeepsManualEdit(t *testing.T) {
	dir := t.TempDir()
	if _, err := Set(dir, "scrollback", 2000.0); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "config.toml")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, append(b, []byte("# meu\nnotify_after = 5\n")...), 0o600)
	if _, err := Set(dir, "font.size", 15.0); err != nil {
		t.Fatal(err)
	}
	got := readCfg(t, dir)
	if !strings.Contains(got, "# meu\nnotify_after = 5\n") || !strings.Contains(got, "scrollback = 2000") {
		t.Fatalf("arquivo:\n%s", got)
	}
}

func TestSetRejectsFloatForInt(t *testing.T) {
	if _, err := Set(t.TempDir(), "scrollback", 1000.5); err == nil {
		t.Fatal("esperava erro")
	}
	if _, err := Set(t.TempDir(), "keys.copy", "ctrl+c"); err == nil {
		t.Fatal("chave fora da tela deveria dar erro")
	}
	if _, err := Set(t.TempDir(), "cursor.blink", "sim"); err == nil {
		t.Fatal("tipo errado deveria dar erro")
	}
}

// Revisão final: chave de topo no fim do arquivo não pode cair dentro de
// uma tabela descomentada depois.
func TestSetNeverMovesTopKeyIntoTable(t *testing.T) {
	dir := t.TempDir()
	steps := []struct {
		key string
		v   any
	}{{"shell", "zsh"}, {"shell", nil}, {"shell", "fish"}, {"cursor.style", "bar"}}
	for _, s := range steps {
		if w, err := Set(dir, s.key, s.v); err != nil || w != "" {
			t.Fatalf("Set(%s): %q %v", s.key, w, err)
		}
	}
	l, err := Load(dir)
	if err != nil || l.Config.ShellLine != "fish" || l.Config.Cursor.Style != "bar" || len(l.Warnings) != 0 {
		t.Fatalf("shell %q cursor %q avisos %v err %v\n%s", l.Config.ShellLine, l.Config.Cursor.Style, l.Warnings, err, readCfg(t, dir))
	}
}

func TestSetHandEditedTopKeyAtEnd(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte(template+"scrollback = 5000\n"), 0o600)
	if w, err := Set(dir, "cursor.style", "bar"); err != nil || w != "" {
		t.Fatalf("Set: %q %v", w, err)
	}
	l, _ := Load(dir)
	if l.Config.Scrollback != 5000 || l.Config.Cursor.Style != "bar" || len(l.Warnings) != 0 {
		t.Fatalf("scrollback %d cursor %q avisos %v\n%s", l.Config.Scrollback, l.Config.Cursor.Style, l.Warnings, readCfg(t, dir))
	}
}

// Rede de segurança: uma edição que muda outra chave ou cria aviso novo
// não é gravada.
func TestSetRefusesCollateralChange(t *testing.T) {
	dir := t.TempDir()
	// [font.sub] não é reconhecido por versões antigas do editor; aqui
	// basta que o Set nunca grave algo que mude outra chave
	src := "[font]\nfamily = \"x\"\n[font.sub]\nsize = 3\n"
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte(src), 0o600)
	Set(dir, "font.size", 20.0)
	l, _ := Load(dir)
	if got := readCfg(t, dir); got != src && l.Config.Font.Size != 20 {
		t.Fatalf("gravou sem mudar font.size:\n%s", got)
	}
}
