package config

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Loaded é a config pronta para aplicar: valores, tema resolvido e avisos.
type Loaded struct {
	Config   Config
	Theme    Theme
	Warnings []string
}

// Load lê dir/config.toml e dir/themes. Arquivo ausente = padrões. O erro é
// só de sintaxe do config.toml: quem chama mantém a config anterior.
func Load(dir string) (Loaded, error) {
	data, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Loaded{}, fmt.Errorf("config.toml: %v", err)
	}
	c, warn, err := Parse(data)
	if err != nil {
		return Loaded{}, err
	}
	themes, tw := Themes(filepath.Join(dir, "themes"))
	warn = append(warn, tw...)
	th, ok := themes[c.Theme.Name]
	if !ok {
		warn = append(warn, fmt.Sprintf("config.toml: tema %q não existe; usando glazeminal", c.Theme.Name))
		th = themes["glazeminal"]
	}
	return Loaded{Config: c, Theme: th, Warnings: warn}, nil
}

// Fallback são os padrões sem arquivo (config com erro já na partida).
func Fallback() Loaded {
	th, _ := Themes("")
	return Loaded{Config: Default(), Theme: th["glazeminal"]}
}

// Watch vigia dir e dir/themes (criando-os se preciso) e chama onChange
// com a config relida a cada mudança, agrupando rajadas em 100 ms. Vigiar
// o diretório, e não o arquivo, pega editores que salvam por rename. Só
// config.toml e themes/*.toml contam (o .swp do vim não recarrega nada), e
// se eles forem symlinks (dotfiles) o diretório do alvo também é vigiado.
// ready (opcional) fecha quando a vigilância começou.
func Watch(ctx context.Context, dir string, onChange func(Loaded, error), ready chan<- struct{}) error {
	themes := filepath.Join(dir, "themes")
	if err := os.MkdirAll(themes, 0o755); err != nil {
		return err
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()
	for _, d := range []string{dir, themes} {
		if err := w.Add(d); err != nil {
			return err
		}
	}
	watched := map[string]bool{dir: true, themes: true}
	targets := map[string]bool{} // alvos de symlinks que contam
	follow := func() {
		links := []string{filepath.Join(dir, "config.toml")}
		ts, _ := filepath.Glob(filepath.Join(themes, "*.toml"))
		links = append(links, ts...)
		for _, l := range links {
			real, err := filepath.EvalSymlinks(l)
			if err != nil || real == l {
				continue
			}
			targets[real] = true
			if d := filepath.Dir(real); !watched[d] && w.Add(d) == nil {
				watched[d] = true
			}
		}
	}
	relevant := func(name string) bool {
		switch filepath.Dir(name) {
		case dir:
			return filepath.Base(name) == "config.toml"
		case themes:
			return filepath.Ext(name) == ".toml"
		}
		return targets[name]
	}
	follow()
	if ready != nil {
		close(ready)
	}
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case e, ok := <-w.Events:
			if !ok {
				return nil
			}
			if relevant(e.Name) {
				timer.Reset(100 * time.Millisecond)
			}
		case err, ok := <-w.Errors:
			if !ok {
				return nil
			}
			onChange(Loaded{}, fmt.Errorf("vigiando a config: %v", err))
		case <-timer.C:
			follow() // symlink novo ou trocado
			onChange(Load(dir))
		}
	}
}
