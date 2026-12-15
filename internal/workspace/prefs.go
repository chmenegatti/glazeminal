package workspace

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/config"
	"github.com/chmenegatti/glazeminal/internal/fonts"
)

type fontList struct {
	Mono []string `json:"mono"`
	All  []string `json:"all"`
	OK   bool     `json:"ok"`
}

// prefsMsg é o controle {t:"prefs"}: estado da tela, fontes e o aviso do
// último prefs-set, se houver.
type prefsMsg struct {
	T       string            `json:"t"`
	State   config.PrefsState `json:"state"`
	Fonts   fontList          `json:"fonts"`
	Warning *prefsWarning     `json:"warning,omitempty"`
	// Selected é o perfil que um profile-op new/dup acabou de criar
	Selected string `json:"selected,omitempty"`
	// Reply marca a resposta de um theme-save (o editor espera por ela)
	Reply string `json:"reply,omitempty"`
	// Files diz se há diálogo de arquivo (importar arquivo, exportar)
	Files bool `json:"files"`
}

type prefsWarning struct {
	Key     string `json:"key"`
	Text    string `json:"text"`
	Profile string `json:"profile,omitempty"` // aviso de um campo de perfil
}

var (
	fontsOnce sync.Once
	fontsVal  fontList
)

// systemFonts lista as fontes uma vez por processo.
func systemFonts() fontList {
	fontsOnce.Do(func() {
		m, a, ok := fonts.List(context.Background())
		fontsVal = fontList{Mono: m, All: a, OK: ok}
	})
	return fontsVal
}

// prefsQueue enfileira o pedido para um único worker: gravações em ordem e
// nunca duas ao mesmo tempo (duas leituras-e-gravações cruzadas perderiam
// uma edição). Fila cheia descarta o pedido mais novo, o que nunca deve
// acontecer com uma pessoa digitando.
func (w *Workspace) prefsQueue(m bridge.ClientMsg) {
	w.prefsOnce.Do(func() {
		w.prefsQ = make(chan bridge.ClientMsg, 256)
		go func() {
			for m := range w.prefsQ {
				w.prefs(m)
			}
		}()
	})
	select {
	case w.prefsQ <- m:
	default:
	}
}

// prefs atende prefs-get, prefs-set, keys-set, profile-op, theme-set e theme-preview: grava (se for o caso) e responde
// com o estado relido do disco. O watcher aplica a config gravada.
func (w *Workspace) prefs(m bridge.ClientMsg) {
	if m.T == "theme-preview" {
		w.previewWith(m.Name, m.Colors)
		return
	}
	dir := w.o.ConfigDir
	if dir == "" {
		w.send(bridge.EncodeControl(prefsMsg{T: "prefs",
			State: config.PrefsState{Error: "preferências indisponíveis", Fields: []config.PrefField{}}}))
		return
	}
	var warn *prefsWarning
	var selected, reply string
	if m.T == "theme-set" {
		var name, prof string
		text, err := "", json.Unmarshal(m.Value, &name)
		if err == nil {
			prof, text, err = config.SetTheme(dir, name)
		}
		if err != nil {
			text = err.Error()
		}
		if text != "" {
			// nada gravado: a lista já fechou, então desfaz a prévia
			warn = &prefsWarning{"theme.name", text, prof}
			w.previewTheme("")
		} else {
			w.endPreview() // gravou: a recarga pinta o tema escolhido
		}
	}
	if m.T == "theme-save" {
		// falha: o editor segue aberto e a prévia com as cores editadas
		reply = m.T
		var key string
		err := errors.New("cores ausentes")
		if c := m.Colors; c != nil {
			key, err = config.SaveTheme(dir, m.Name, m.Text, config.Theme{FG: c.FG, BG: c.BG, Cursor: c.Cursor, SelBG: c.Selection, ANSI: c.ANSI})
		}
		if err != nil {
			warn = &prefsWarning{"theme.edit", err.Error(), ""}
		} else {
			// arquivo gravado: a prévia acaba (o watcher recarrega) e o editor
			// fecha; se não deu para ativar, o aviso vai para a linha do tema
			w.endPreview()
			prof, text, err := config.SetTheme(dir, key)
			if err != nil {
				text = err.Error()
			}
			if text != "" {
				warn = &prefsWarning{"theme.name", fmt.Sprintf("gravado como %q, mas não ativado: %s", key, text), prof}
			}
		}
	}
	if m.T == "profile-op" {
		var err error
		switch m.Op {
		case "new":
			if err = config.NewProfile(dir, m.Text); err == nil {
				selected = m.Text
			}
		case "dup":
			selected, err = config.DuplicateProfile(dir, m.Profile)
		case "rename":
			if err = config.RenameProfile(dir, m.Profile, m.Text); err == nil {
				selected = m.Text
			}
		case "delete":
			err = config.DeleteProfile(dir, m.Profile)
		default:
			err = fmt.Errorf("operação %q desconhecida", m.Op)
		}
		if err != nil {
			warn, selected = &prefsWarning{"profile", err.Error(), ""}, ""
		}
	}
	if m.T == "keys-set" {
		text, err := config.SetKeys(dir, m.Keys)
		if err != nil {
			text = err.Error()
		}
		if text != "" {
			warn = &prefsWarning{"keys", text, ""}
		}
	}
	if m.T == "prefs-set" {
		var v any
		if len(m.Value) > 0 {
			if err := json.Unmarshal(m.Value, &v); err != nil {
				warn = &prefsWarning{m.Name, err.Error(), m.Profile}
			}
		}
		if warn == nil {
			set := config.Set
			if m.Profile != "" {
				set = func(dir, key string, v any) (string, error) { return config.SetProfile(dir, m.Profile, key, v) }
			}
			text, err := set(dir, m.Name, v)
			if err != nil {
				text = err.Error()
			}
			if text != "" {
				warn = &prefsWarning{m.Name, text, m.Profile}
			}
		}
		if warn != nil && m.Name == "theme.name" {
			w.previewTheme("") // clique na galeria que não gravou: sai da prévia
		} else if m.Name == "theme.name" {
			w.endPreview() // gravou: a recarga pinta o tema escolhido
		}
	}
	w.send(bridge.EncodeControl(prefsMsg{T: "prefs", State: config.Prefs(dir), Fonts: systemFonts(), Warning: warn, Selected: selected, Reply: reply, Files: w.o.Files != nil}))
}
