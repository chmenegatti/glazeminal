package workspace

import (
	"context"
	"encoding/json"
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
}

type prefsWarning struct {
	Key  string `json:"key"`
	Text string `json:"text"`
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

// prefs atende prefs-get e prefs-set: grava (se for o caso) e responde
// com o estado relido do disco. O watcher aplica a config gravada.
func (w *Workspace) prefs(m bridge.ClientMsg) {
	dir := w.o.ConfigDir
	if dir == "" {
		w.send(bridge.EncodeControl(prefsMsg{T: "prefs",
			State: config.PrefsState{Error: "preferências indisponíveis", Fields: []config.PrefField{}}}))
		return
	}
	var warn *prefsWarning
	if m.T == "prefs-set" {
		var v any
		if len(m.Value) > 0 {
			if err := json.Unmarshal(m.Value, &v); err != nil {
				warn = &prefsWarning{m.Name, err.Error()}
			}
		}
		if warn == nil {
			text, err := config.Set(dir, m.Name, v)
			if err != nil {
				text = err.Error()
			}
			if text != "" {
				warn = &prefsWarning{m.Name, text}
			}
		}
	}
	w.send(bridge.EncodeControl(prefsMsg{T: "prefs", State: config.Prefs(dir), Fonts: systemFonts(), Warning: warn}))
}
