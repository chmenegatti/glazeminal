package app

import (
	"io/fs"
	"testing"
)

func TestAssetsHaveIndex(t *testing.T) {
	if _, err := fs.Stat(Assets(), "index.html"); err != nil {
		t.Fatalf("index.html ausente nos assets embutidos (rode make ui): %v", err)
	}
}

// temas do Ghostty não têm extensão: "Todos" vem primeiro no diálogo
func TestThemeFiltersAllFirst(t *testing.T) {
	f := themeFilters([]string{"toml"})
	if len(f) != 2 || f[0].Name != "Todos" || f[0].Extensions[0] != "*" || f[1].Extensions[0] != "toml" {
		t.Fatalf("%+v", f)
	}
}
