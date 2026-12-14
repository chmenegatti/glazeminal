// Package app liga a janela Glaze, a ponte e o workspace de painéis.
package app

import (
	"io/fs"
	"log"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/workspace"
	"github.com/chmenegatti/glazeminal/ui"
	"github.com/crgimenes/glaze"
)

type Options struct {
	Debug bool
	Cmd   []string // vazio = $SHELL -l
	Query string   // parâmetros da página, ex.: perf=1&desync=1
}

// Assets devolve o front compilado, com index.html na raiz.
func Assets() fs.FS {
	sub, err := fs.Sub(ui.Dist, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}

// Run abre a janela e bloqueia até ela fechar.
func Run(opts Options) error {
	w, err := glaze.New(opts.Debug)
	if err != nil {
		return err
	}
	defer w.Destroy()

	ws := workspace.New(workspace.Options{
		Cmd:     opts.Cmd,
		Out:     func([]byte) {}, // trocado pela conexão abaixo
		OnTitle: func(t string) { w.Dispatch(func() { w.SetTitle(t) }) },
		OnQuit:  func() { w.Dispatch(w.Terminate) },
	})
	defer ws.Close()
	srv, err := bridge.NewServer(Assets(), func(c *bridge.Conn) {
		// a primeira conexão e as de página recarregada ligam o front às
		// mesmas sessões; o primeiro resize cria a primeira aba
		ws.Reattach(func(b []byte) { c.Send(b) })
		for {
			m, err := c.Recv()
			if err != nil {
				return
			}
			if m.T == "perf" { // ?perf=1: medição do front, por segundo
				log.Printf("perf %s", m.Text)
				continue
			}
			ws.Handle(m)
		}
	})
	if err != nil {
		return err
	}
	defer srv.Close()

	w.SetTitle("Glazeminal")
	w.SetSize(1000, 700, glaze.HintNone)
	u := srv.URL()
	if opts.Query != "" {
		u += "?" + opts.Query
	}
	w.Navigate(u)
	w.Run()
	return nil
}
