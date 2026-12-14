// Package state guarda a sessão (abas, splits e cwds) entre aberturas do
// Glazeminal em $XDG_STATE_HOME/glazeminal/session.json. Só uma instância
// por vez é dona do arquivo: Open pega um flock em session.lock.
package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"

	"github.com/chmenegatti/glazeminal/internal/layout"
)

var ErrLocked = errors.New("state: outra instância é dona da sessão")

// Dir é $XDG_STATE_HOME/glazeminal, ou ~/.local/state/glazeminal.
func Dir() string {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(base, "glazeminal")
}

type Store struct {
	dir  string
	lock *os.File
}

// Open cria o diretório (0700) e pega o lock; ErrLocked se outra instância
// já o tem.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	os.Chmod(dir, 0o700)
	f, err := os.OpenFile(filepath.Join(dir, "session.lock"), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrLocked
		}
		return nil, err
	}
	return &Store{dir: dir, lock: f}, nil
}

func (s *Store) path() string { return filepath.Join(s.dir, "session.json") }

// Load lê a sessão salva; sem arquivo, o erro satisfaz os.ErrNotExist.
func (s *Store) Load() (layout.Saved, error) {
	var v layout.Saved
	b, err := os.ReadFile(s.path())
	if err != nil {
		return v, err
	}
	err = json.Unmarshal(b, &v)
	return v, err
}

// Save grava de forma atômica: arquivo temporário no mesmo diretório e
// rename por cima.
func (s *Store) Save(v layout.Saved) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(s.dir, "session-*.json")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp) // sem efeito depois do rename
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, s.path())
}

// Remove apaga a sessão salva (sem erro se ela não existe).
func (s *Store) Remove() error {
	if err := os.Remove(s.path()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Close solta o lock.
func (s *Store) Close() error { return s.lock.Close() }
