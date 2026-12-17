package player

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/radio"
)

func TestStoreConcurrentFavorites(t *testing.T) {
	p := filepath.Join(t.TempDir(), "player.json")
	a, b := Store{Path: p}, Store{Path: p}
	var wg sync.WaitGroup
	for i := range 20 {
		for k, s := range []Store{a, b} {
			wg.Go(func() {
				if err := s.Update(func(v *Saved) {
					v.Favorites = append(v.Favorites, radio.Station{UUID: fmt.Sprintf("%d-%d", k, i)})
				}); err != nil {
					t.Error(err)
				}
			})
		}
	}
	wg.Wait()
	if n := len(a.Load().Favorites); n != 40 {
		t.Fatalf("favoritas: %d", n)
	}
}

func TestStoreDefaults(t *testing.T) {
	d := t.TempDir()
	s := Store{Path: filepath.Join(d, "player.json")}
	if v := s.Load(); v.Volume != 0.8 || v.Repeat != "off" {
		t.Fatalf("%+v", v)
	}
	os.WriteFile(s.Path, []byte("{lixo"), 0o644)
	if v := s.Load(); v.Volume != 0.8 || v.Repeat != "off" {
		t.Fatalf("%+v", v)
	}
	s.Update(func(v *Saved) { v.Volume = 0 }) // volume zero é escolha, não falta
	if v := s.Load(); v.Volume != 0 {
		t.Fatalf("%+v", v)
	}
}
