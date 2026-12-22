package catalog

import (
	"testing"
	"unicode/utf8"
)

// o catálogo embutido (make plugins) é válido: descrição curta e categoria
func TestEmbeddedCatalog(t *testing.T) {
	es, err := List(FS())
	if err != nil {
		t.Fatal(err)
	}
	if len(es) == 0 {
		t.Skip("catálogo vazio: rode make plugins")
	}
	for _, e := range es {
		if n := utf8.RuneCountInString(e.Description); n == 0 || n > 60 {
			t.Errorf("%s: descrição com %d caracteres (1 a 60)", e.Name, n)
		}
		if e.Category == "" || e.Version == "" {
			t.Errorf("%s: sem category ou version", e.Name)
		}
	}
}
