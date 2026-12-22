package catalog

import (
	"embed"
	"io/fs"
)

// dist é montado pelo make plugins (um plugin por pasta, .wasm em gzip);
// num checkout limpo só tem o .gitkeep e o catálogo fica vazio.
//
//go:embed all:dist
var dist embed.FS

// FS é o catálogo embutido no executável.
func FS() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // "dist" é fixo: não acontece
	}
	return sub
}
