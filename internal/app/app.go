// Package app liga a janela Glaze, a ponte e o workspace de painéis.
package app

import (
	"io/fs"
	"log"

	"github.com/chmenegatti/glazeminal/assets/icons"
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

// Serve sobe a ponte com o workspace de painéis, sem janela (a janela, ou
// tools/webrun para testar num navegador).
func Serve(cmd []string, onTitle func(string), onQuit func()) (*bridge.Server, *workspace.Workspace, error) {
	ws := workspace.New(workspace.Options{
		Cmd: cmd, Out: func([]byte) {}, // trocado pela conexão abaixo
		OnTitle: onTitle, OnQuit: onQuit,
	})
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
		ws.Close()
		return nil, nil, err
	}
	return srv, ws, nil
}

// Run abre a janela e bloqueia até ela fechar.
func Run(opts Options) error {
	w, err := glaze.New(opts.Debug)
	if err != nil {
		return err
	}
	defer w.Destroy()

	srv, ws, err := Serve(opts.Cmd,
		func(t string) { w.Dispatch(func() { w.SetTitle(t) }) },
		func() { w.Dispatch(w.Terminate) })
	if err != nil {
		return err
	}
	defer srv.Close()
	defer ws.Close()

	// macOS: ícone do Dock. Linux e Windows: vem do .desktop / do executável
	// (glaze devolve ErrIconUnsupported), então o erro é ignorado.
	_ = glaze.SetAppIcon(icons.PNG256)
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
