package state

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/layout"
)

func sample() layout.Saved {
	return layout.Saved{Version: 1, Tabs: []layout.SavedTab{{Root: layout.SavedNode{Cwd: "/tmp"}}}}
}

func TestSaveLoadRemove(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "glazeminal")
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.Save(sample()); err != nil {
		t.Fatal(err)
	}
	got, err := st.Load()
	if err != nil || !reflect.DeepEqual(got, sample()) {
		t.Fatalf("Load = %+v, %v", got, err)
	}
	if fi, _ := os.Stat(filepath.Join(dir, "session.json")); fi.Mode().Perm() != 0o600 {
		t.Fatalf("arquivo com modo %v", fi.Mode().Perm())
	}
	if fi, _ := os.Stat(dir); fi.Mode().Perm() != 0o700 {
		t.Fatalf("diretório com modo %v", fi.Mode().Perm())
	}
	if err := st.Remove(); err != nil {
		t.Fatal(err)
	}
	if err := st.Remove(); err != nil {
		t.Fatalf("Remove sem arquivo: %v", err)
	}
	if _, err := st.Load(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Load depois do Remove: %v", err)
	}
}

func TestSecondOpenLocked(t *testing.T) {
	dir := t.TempDir()
	a, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); !errors.Is(err, ErrLocked) {
		t.Fatalf("segunda instância: %v", err)
	}
	a.Close()
	b, err := Open(dir)
	if err != nil {
		t.Fatalf("depois de soltar o lock: %v", err)
	}
	b.Close()
}

func TestDirXDG(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "/x/state")
	if got := Dir(); got != "/x/state/glazeminal" {
		t.Fatalf("Dir = %q", got)
	}
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("HOME", "/h")
	if got := Dir(); got != "/h/.local/state/glazeminal" {
		t.Fatalf("Dir sem XDG = %q", got)
	}
}

func TestLoadCorrupt(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	os.WriteFile(filepath.Join(dir, "session.json"), []byte("{quebrado"), 0o600)
	if _, err := st.Load(); err == nil {
		t.Fatal("JSON quebrado deveria dar erro")
	}
}
