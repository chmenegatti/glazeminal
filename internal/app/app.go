// Package app liga a janela Glaze, a ponte e a sessão do terminal.
package app

import (
	"io/fs"
	"log"
	"sync"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/session"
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

	var (
		mu   sync.Mutex
		sess *session.Session
	)
	srv, err := bridge.NewServer(Assets(), func(c *bridge.Conn) {
		out := func(b []byte) { c.Send(b) }
		attached := false
		for {
			m, err := c.Recv()
			if err != nil {
				return
			}
			if m.T == "perf" { // ?perf=1: medição do front, por segundo
				log.Printf("perf %s", m.Text)
				continue
			}
			mu.Lock()
			if sess == nil {
				if m.T != "resize" { // a sessão nasce com o tamanho real da janela
					mu.Unlock()
					continue
				}
				s, err := session.Start(session.Options{
					Cmd: opts.Cmd, Cols: m.Cols, Rows: m.Rows, Out: out,
					OnTitle: func(t string) { w.Dispatch(func() { w.SetTitle(t) }) },
					OnClose: func() { w.Dispatch(w.Terminate) },
				})
				if err != nil {
					mu.Unlock()
					log.Printf("glazeminal: %v", err)
					c.Send(bridge.EncodeControl(map[string]string{"t": "error", "text": err.Error()}))
					return
				}
				sess, attached = s, true
			} else if !attached { // página recarregada: novo front, mesma sessão
				sess.Reattach(out)
				attached = true
			}
			s := sess
			mu.Unlock()
			s.Handle(m)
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

	mu.Lock()
	if sess != nil {
		sess.Close()
	}
	mu.Unlock()
	return nil
}
