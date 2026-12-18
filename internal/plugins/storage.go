package plugins

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
)

// MaxStorageBytes é o teto dos dados de um plugin (o arquivo inteiro).
const MaxStorageBytes = 1 << 20

// Storage guarda os dados dos plugins, um arquivo JSON {chave: valor} por
// plugin em Dir. Várias janelas (processos) usam os mesmos arquivos: Set
// relê, troca só a chave e grava atômico.
type Storage struct{ Dir string }

// DataDir é $XDG_DATA_HOME/glazeminal/plugin-data.
func DataDir() string { return xdg("XDG_DATA_HOME", ".local/share", "plugin-data") }

var storageMu sync.Mutex // leitura-troca-gravação dentro do processo

func (s Storage) path(name string) string { return filepath.Join(s.Dir, name+".json") }

func (s Storage) read(name string) (map[string]json.RawMessage, error) {
	b, err := os.ReadFile(s.path(name))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]json.RawMessage{}, nil
	}
	if err != nil {
		return nil, err
	}
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("dados de %s ilegíveis: %v", name, err)
	}
	return m, nil
}

// Get devolve o valor da chave (nil se não existe).
func (s Storage) Get(name, key string) (json.RawMessage, error) {
	m, err := s.read(name)
	if err != nil {
		return nil, err
	}
	return m[key], nil
}

// Keys devolve as chaves em ordem.
func (s Storage) Keys(name string) ([]string, error) {
	m, err := s.read(name)
	if err != nil {
		return nil, err
	}
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks, nil
}

// Set grava o valor JSON v na chave; null apaga.
func (s Storage) Set(name, key string, v json.RawMessage) error {
	if !json.Valid(v) {
		return errors.New("valor não é JSON")
	}
	storageMu.Lock()
	defer storageMu.Unlock()
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	unlock, err := lockFile(filepath.Join(s.Dir, "."+name+".lock"))
	if err != nil {
		return err
	}
	defer unlock()
	m, err := s.read(name)
	if err != nil {
		return err
	}
	if bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
		delete(m, key)
	} else {
		var c bytes.Buffer
		json.Compact(&c, v)
		m[key] = c.Bytes()
	}
	b, _ := json.Marshal(m)
	if len(b) > MaxStorageBytes {
		return errors.New("dados grandes demais (máximo 1 MiB)")
	}
	tmp, err := os.CreateTemp(s.Dir, "."+name+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path(name))
}

// Watch avisa changed(plugin, chaves) quando o arquivo de um plugin muda
// (outra janela, ou esta), com as chaves novas, trocadas ou apagadas.
func (s Storage) Watch(ctx context.Context, changed func(name string, keys []string)) {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return
	}
	defer w.Close()
	if err := w.Add(s.Dir); err != nil {
		return
	}
	last := map[string]map[string]json.RawMessage{}
	ents, _ := os.ReadDir(s.Dir)
	for _, e := range ents {
		if name, ok := strings.CutSuffix(e.Name(), ".json"); ok && !strings.HasPrefix(name, ".") {
			last[name], _ = s.read(name)
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-w.Events:
			if !ok {
				return
			}
			name, isJSON := strings.CutSuffix(filepath.Base(ev.Name), ".json")
			if !isJSON || strings.HasPrefix(name, ".") || ev.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Rename|fsnotify.Remove) == 0 {
				continue
			}
			now, err := s.read(name)
			if err != nil {
				continue
			}
			var keys []string
			for k, v := range now {
				if !bytes.Equal(last[name][k], v) {
					keys = append(keys, k)
				}
			}
			for k := range last[name] {
				if _, ok := now[k]; !ok {
					keys = append(keys, k)
				}
			}
			last[name] = now
			if len(keys) > 0 {
				sort.Strings(keys)
				changed(name, keys)
			}
		case <-w.Errors:
		}
	}
}
