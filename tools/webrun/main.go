// webrun sobe o Glazeminal sem janela e imprime a URL, para testar o front
// num navegador comum (DevTools, automação). Só para desenvolvimento.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/chmenegatti/glazeminal/internal/app"
)

func main() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	srv, ws, err := app.Serve(context.Background(), os.Args[1:], nil, nil, func(string) {}, func() { quit <- os.Interrupt },
		os.Getenv("GLAZEMINAL_VERSION")) // vazio = dev; GLAZEMINAL_UPDATE_API troca a API (teste)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer srv.Close()
	defer ws.Close()
	fmt.Println(srv.URL())
	<-quit
}
