package workspace

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/config"
)

// FileDialogs são os diálogos nativos de arquivo da janela. Bloqueiam quem
// chama e devolvem "" se a pessoa cancelar.
type FileDialogs interface {
	OpenFile(title string, exts []string) (string, error)
	SaveFile(title, filename string) (string, error)
}

// extensões dos temas que ImportTheme reconhece
var themeExts = []string{"itermcolors", "toml", "json", "yaml", "yml", "sh", "conf"}

type themeFileMsg struct {
	T         string              `json:"t"`
	Name      string              `json:"name,omitempty"`
	Colors    *bridge.ThemeColors `json:"colors,omitempty"`
	Path      string              `json:"path,omitempty"`
	Text      string              `json:"text,omitempty"`
	Error     string              `json:"error,omitempty"`
	Cancelled bool                `json:"cancelled,omitempty"`
}

// themeFile atende theme-import e theme-export. Roda numa goroutine própria:
// o diálogo bloqueia e não pode segurar a fila das preferências.
func (w *Workspace) themeFile(m bridge.ClientMsg) {
	r := themeFileMsg{T: m.T}
	var err error
	if m.T == "theme-import" {
		err = w.importTheme(m.Text, &r)
	} else {
		err = w.exportTheme(&r)
	}
	if err != nil {
		r = themeFileMsg{T: m.T, Error: err.Error()}
	}
	w.send(bridge.EncodeControl(r))
}

func (w *Workspace) importTheme(text string, r *themeFileMsg) error {
	data, file := []byte(text), ""
	if text == "" {
		if w.o.Files == nil {
			return errors.New("diálogo de arquivo indisponível; use Colar tema")
		}
		path, err := w.o.Files.OpenFile("Importar tema", themeExts)
		if err != nil {
			return err
		}
		if path == "" {
			r.Cancelled = true
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		// um byte além do limite: ImportTheme recusa o grande demais
		if data, err = io.ReadAll(io.LimitReader(f, 1<<20+1)); err != nil {
			return err
		}
		file = path
	}
	name, th, err := config.ImportTheme(data, file)
	if err != nil {
		return err
	}
	r.Name = name
	r.Colors = &bridge.ThemeColors{FG: th.FG, BG: th.BG, Cursor: th.Cursor, Selection: th.SelBG, ANSI: th.ANSI}
	return nil
}

// exportTheme grava (ou, sem diálogo, devolve) o .toml do tema em vigor.
func (w *Workspace) exportTheme(r *themeFileMsg) error {
	w.mu.Lock()
	cfg := w.cfg
	w.mu.Unlock()
	l := config.Loaded{Config: config.Default()}
	if cfg != nil {
		l = *cfg
	} else {
		th, _ := config.Themes("")
		l.Theme = th[l.Config.Theme.Name]
	}
	key := l.Config.Theme.Name
	if key == "" {
		key = config.ThemeKey(l.Theme.Name)
	}
	data := config.FormatTheme(l.Theme.Name, l.Theme)
	if w.o.Files == nil {
		r.Text = string(data)
		return nil
	}
	path, err := w.o.Files.SaveFile("Exportar tema", key+".toml")
	if err != nil {
		return err
	}
	if path == "" {
		r.Cancelled = true
		return nil
	}
	// O_EXCL: o diálogo do GTK3 sem portal não pergunta antes de
	// sobrescrever, então arquivo existente é recusado
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("já existe um arquivo em %s; escolha outro nome", path)
	}
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	r.Path = path
	return nil
}
