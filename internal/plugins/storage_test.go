package plugins

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestStorageSetGet(t *testing.T) {
	s := Storage{Dir: t.TempDir()}
	if v, err := s.Get("x", "k"); err != nil || v != nil {
		t.Fatalf("vazio: %s %v", v, err)
	}
	if err := s.Set("x", "k", json.RawMessage(`{"a":[1,2]}`)); err != nil {
		t.Fatal(err)
	}
	s.Set("x", "b", json.RawMessage(`"oi"`))
	if v, _ := s.Get("x", "k"); string(v) != `{"a":[1,2]}` {
		t.Fatalf("%s", v)
	}
	if ks, _ := s.Keys("x"); !slices.Equal(ks, []string{"b", "k"}) {
		t.Fatalf("keys %v", ks)
	}
	if ks, _ := s.Keys("outro"); len(ks) != 0 {
		t.Fatal("plugins misturados")
	}
	if err := s.Set("x", "k", json.RawMessage(`não json`)); err == nil {
		t.Fatal("aceitou valor inválido")
	}
}

func TestStorageNullDeletes(t *testing.T) {
	s := Storage{Dir: t.TempDir()}
	s.Set("x", "k", json.RawMessage(`1`))
	s.Set("x", "k", json.RawMessage(`null`))
	if v, _ := s.Get("x", "k"); v != nil {
		t.Fatalf("%s", v)
	}
	if ks, _ := s.Keys("x"); len(ks) != 0 {
		t.Fatal(ks)
	}
}

func TestStorageLimit(t *testing.T) {
	s := Storage{Dir: t.TempDir()}
	s.Set("x", "a", json.RawMessage(`1`))
	big := json.RawMessage(`"` + strings.Repeat("a", MaxStorageBytes) + `"`)
	if err := s.Set("x", "b", big); err == nil || !strings.Contains(err.Error(), "dados grandes demais") {
		t.Fatalf("err = %v", err)
	}
	if v, _ := s.Get("x", "a"); string(v) != "1" {
		t.Fatal("arquivo mexido")
	}
}

func TestStorageMerge(t *testing.T) {
	d := t.TempDir()
	a, b := Storage{Dir: d}, Storage{Dir: d}
	for i := range 20 {
		a.Set("x", "a"+string(rune('a'+i)), json.RawMessage(`1`))
		b.Set("x", "b"+string(rune('a'+i)), json.RawMessage(`2`))
	}
	if ks, _ := a.Keys("x"); len(ks) != 40 {
		t.Fatalf("%d chaves", len(ks))
	}
}

func TestStorageCorrupt(t *testing.T) {
	s := Storage{Dir: t.TempDir()}
	os.MkdirAll(s.Dir, 0o755)
	os.WriteFile(filepath.Join(s.Dir, "x.json"), []byte("{quebrado"), 0o644)
	if _, err := s.Get("x", "k"); err == nil {
		t.Fatal("Get sem erro")
	}
	if err := s.Set("x", "k", json.RawMessage(`1`)); err == nil {
		t.Fatal("Set apagou arquivo que não entende")
	}
	if b, _ := os.ReadFile(filepath.Join(s.Dir, "x.json")); string(b) != "{quebrado" {
		t.Fatal("arquivo trocado")
	}
}

func TestStorageWatch(t *testing.T) {
	d := t.TempDir()
	s := Storage{Dir: d}
	s.Set("x", "fica", json.RawMessage(`1`))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	var got [][]string
	go s.Watch(ctx, func(name string, keys []string) {
		mu.Lock()
		got = append(got, append([]string{name}, keys...))
		mu.Unlock()
	})
	time.Sleep(200 * time.Millisecond)
	other := Storage{Dir: d}
	other.Set("x", "nova", json.RawMessage(`2`))
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		n := len(got)
		mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) == 0 || !slices.Equal(got[len(got)-1], []string{"x", "nova"}) {
		t.Fatalf("%v", got)
	}
}

// duas janelas são dois processos: a trava de Set vale entre processos
func TestStorageCrossProcess(t *testing.T) {
	if os.Getenv("GLZ_STORAGE_CHILD") != "" {
		st := Storage{Dir: os.Getenv("GLZ_STORAGE_DIR")}
		for i := 0; i < 60; i++ {
			if err := st.Set("snippets", fmt.Sprintf("%s:%d", os.Getenv("GLZ_STORAGE_CHILD"), i), json.RawMessage(`1`)); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	dir := t.TempDir()
	var cmds []*exec.Cmd
	for _, c := range []string{"a", "b", "c"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestStorageCrossProcess$")
		cmd.Env = append(os.Environ(), "GLZ_STORAGE_CHILD="+c, "GLZ_STORAGE_DIR="+dir)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		cmds = append(cmds, cmd)
	}
	for _, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			t.Fatal(err)
		}
	}
	keys, err := Storage{Dir: dir}.Keys("snippets")
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 180 {
		t.Fatalf("ficaram %d chaves de 180", len(keys))
	}
}
