package config

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type events struct {
	mu   sync.Mutex
	list []struct {
		l   Loaded
		err error
	}
}

func (e *events) add(l Loaded, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.list = append(e.list, struct {
		l   Loaded
		err error
	}{l, err})
}

// wait espera um evento novo que satisfaça cond.
func (e *events) wait(t *testing.T, what string, cond func(Loaded, error) bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	seen := 0
	for time.Now().Before(deadline) {
		e.mu.Lock()
		for ; seen < len(e.list); seen++ {
			if cond(e.list[seen].l, e.list[seen].err) {
				e.list = e.list[seen+1:]
				e.mu.Unlock()
				return
			}
		}
		e.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timeout esperando %s", what)
}

func startWatch(t *testing.T, dir string) *events {
	t.Helper()
	ev := &events{}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ready := make(chan struct{})
	go func() {
		if err := Watch(ctx, dir, ev.add, ready); err != nil {
			t.Error(err)
		}
	}()
	<-ready
	return ev
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadMissingDirIsDefault(t *testing.T) {
	l, err := Load(filepath.Join(t.TempDir(), "nada"))
	if err != nil || l.Config.Scrollback != Default().Scrollback || l.Theme.Name != "Glazeminal" {
		t.Fatalf("%+v %v", l, err)
	}
}

func TestLoadUnknownThemeWarns(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), "[theme]\nname = \"nao-existe\"\n")
	l, err := Load(dir)
	if err != nil || l.Theme.Name != "Glazeminal" || len(l.Warnings) != 1 {
		t.Fatalf("%+v %v", l, err)
	}
}

func TestWatchReloadsOnWrite(t *testing.T) {
	dir := t.TempDir()
	ev := startWatch(t, dir)
	write(t, filepath.Join(dir, "config.toml"), "scrollback = 500\n")
	ev.wait(t, "scrollback 500", func(l Loaded, err error) bool { return err == nil && l.Config.Scrollback == 500 })
}

func TestWatchCreatesDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "glazeminal")
	ev := startWatch(t, dir)
	write(t, filepath.Join(dir, "config.toml"), "scrollback = 700\n")
	ev.wait(t, "scrollback 700", func(l Loaded, err error) bool { return err == nil && l.Config.Scrollback == 700 })
}

func TestWatchSurvivesRenameSave(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.toml")
	write(t, cfg, "scrollback = 101\n")
	ev := startWatch(t, dir)
	write(t, cfg+".tmp", "scrollback = 102\n")
	if err := os.Rename(cfg+".tmp", cfg); err != nil {
		t.Fatal(err)
	}
	ev.wait(t, "rename", func(l Loaded, err error) bool { return err == nil && l.Config.Scrollback == 102 })
	os.Remove(cfg)
	ev.wait(t, "apagado = padrão", func(l Loaded, err error) bool { return err == nil && l.Config.Scrollback == Default().Scrollback })
	write(t, cfg, "scrollback = 103\n")
	ev.wait(t, "recriado", func(l Loaded, err error) bool { return err == nil && l.Config.Scrollback == 103 })
}

func TestWatchSyntaxErrorThenFix(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.toml")
	ev := startWatch(t, dir)
	write(t, cfg, "[font\n")
	ev.wait(t, "erro", func(_ Loaded, err error) bool { return err != nil })
	write(t, cfg, "[font]\nsize = 20\n")
	ev.wait(t, "corrigido", func(l Loaded, err error) bool { return err == nil && l.Config.Font.Size == 20 })
}

func TestWatchThemeFileChange(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), "[theme]\nname = \"meu\"\n")
	themes := filepath.Join(dir, "themes")
	writeTheme(t, themes, "meu.toml", "foreground = \"#ffffff\"\nbackground = \"#000001\"\n"+ansi16)
	ev := startWatch(t, dir)
	writeTheme(t, themes, "meu.toml", "foreground = \"#ffffff\"\nbackground = \"#000002\"\n"+ansi16)
	ev.wait(t, "tema novo", func(l Loaded, err error) bool { return err == nil && l.Theme.BG == 2 })
}

// dotfiles (stow, chezmoi): config.toml é symlink para outro diretório; o
// editor grava no alvo, e o reload tem que acontecer mesmo assim.
func TestWatchFollowsSymlinkedConfig(t *testing.T) {
	dir, dots := t.TempDir(), t.TempDir()
	target := filepath.Join(dots, "config.toml")
	write(t, target, "scrollback = 101\n")
	if err := os.Symlink(target, filepath.Join(dir, "config.toml")); err != nil {
		t.Fatal(err)
	}
	themeTarget := filepath.Join(dots, "meu.toml")
	writeTheme(t, dots, "meu.toml", "foreground = \"#ffffff\"\nbackground = \"#000001\"\n"+ansi16)
	os.MkdirAll(filepath.Join(dir, "themes"), 0o755)
	if err := os.Symlink(themeTarget, filepath.Join(dir, "themes", "meu.toml")); err != nil {
		t.Fatal(err)
	}
	ev := startWatch(t, dir)
	write(t, target+".tmp", "scrollback = 102\n[theme]\nname = \"meu\"\n")
	if err := os.Rename(target+".tmp", target); err != nil { // vim/VS Code gravam por rename
		t.Fatal(err)
	}
	ev.wait(t, "reload pelo alvo do symlink", func(l Loaded, err error) bool { return err == nil && l.Config.Scrollback == 102 })
	writeTheme(t, dots, "meu.toml", "foreground = \"#ffffff\"\nbackground = \"#000002\"\n"+ansi16)
	ev.wait(t, "tema pelo alvo do symlink", func(l Loaded, err error) bool { return err == nil && l.Theme.BG == 2 })
}

// O vim grava .config.toml.swp a cada poucos segundos enquanto edita: isso
// não pode recarregar (desfaria o zoom de fonte e reabriria o aviso).
func TestWatchIgnoresOtherFiles(t *testing.T) {
	dir := t.TempDir()
	ev := startWatch(t, dir)
	write(t, filepath.Join(dir, ".config.toml.swp"), "lixo")
	write(t, filepath.Join(dir, "themes", "notas.txt"), "lixo")
	time.Sleep(400 * time.Millisecond)
	ev.mu.Lock()
	n := len(ev.list)
	ev.mu.Unlock()
	if n != 0 {
		t.Fatalf("%d reloads por arquivos que não são config", n)
	}
}

func TestWatchProfileChange(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "profile = \"x\"\n")
	ev := startWatch(t, dir)
	writeConf(t, dir, "profiles/x.toml", "[font]\nsize = 21.0\n")
	ev.wait(t, "perfil novo aplicado", func(l Loaded, err error) bool {
		return err == nil && l.Config.Font.Size == 21 && l.Profile.Name == "x"
	})
}
