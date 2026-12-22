package catalog

import (
	"io/fs"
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

// o catálogo inteiro cabe no limite do spec (até 8 MB a mais no executável)
func TestEmbeddedCatalogSize(t *testing.T) {
	var total int64
	err := fs.WalkDir(FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if total > 8<<20 {
		t.Fatalf("catálogo com %d bytes (limite 8 MiB)", total)
	}
	t.Logf("catálogo: %d bytes", total)
}
