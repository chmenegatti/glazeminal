// Package app liga a janela Glaze ao front embutido.
package app

import (
	"fmt"
	"io/fs"
	"net"
	"net/http"

	"github.com/chmenegatti/glazeminal/ui"
	"github.com/crgimenes/glaze"
)

type Options struct {
	Debug bool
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
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer ln.Close()
	go http.Serve(ln, http.FileServerFS(Assets()))

	w, err := glaze.New(opts.Debug)
	if err != nil {
		return err
	}
	defer w.Destroy()
	w.SetTitle("Glazeminal")
	w.SetSize(1000, 700, glaze.HintNone)
	w.Navigate(fmt.Sprintf("http://%s/", ln.Addr()))
	w.Run()
	return nil
}
