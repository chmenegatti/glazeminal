package media

import (
	listpkg "container/list"
	"crypto/rand"
	"net/http"
	"strings"
	"sync"
)

// DefaultStoreMax é o limite padrão de bytes guardados numa Store.
const DefaultStoreMax = 256 << 20

// Store guarda em memória as imagens da saída do terminal (iTerm2, Sixel,
// Kitty) e as serve por chave. Passou do limite, as mais antigas saem. O
// valor zero está pronto para uso.
type Store struct {
	Max int64 // 0 = DefaultStoreMax

	mu    sync.Mutex
	items map[string]*listpkg.Element // valor: *storeItem
	order listpkg.List                // da mais antiga para a mais nova
	total int64
}

type storeItem struct {
	key  string
	data []byte
	mime string
}

func (s *Store) max() int64 {
	if s.Max > 0 {
		return s.Max
	}
	return DefaultStoreMax
}

// Put guarda data e devolve uma chave nova. Maior que o limite: não guarda
// (a chave devolvida não serve nada).
func (s *Store) Put(data []byte, mime string) string {
	key := rand.Text()
	n := int64(len(data))
	s.mu.Lock()
	defer s.mu.Unlock()
	if n > s.max() {
		return key
	}
	if s.items == nil {
		s.items = map[string]*listpkg.Element{}
	}
	for s.total+n > s.max() && s.order.Len() > 0 {
		s.dropLocked(s.order.Front().Value.(*storeItem).key)
	}
	s.items[key] = s.order.PushBack(&storeItem{key, data, mime})
	s.total += n
	return key
}

// Has diz se a chave ainda está guardada.
func (s *Store) Has(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.items[key]
	return ok
}

// Get devolve os bytes da chave (nil se não houver). Não copie para alterar.
func (s *Store) Get(key string) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e := s.items[key]; e != nil {
		return e.Value.(*storeItem).data
	}
	return nil
}

// Drop esquece a chave.
func (s *Store) Drop(key string) {
	s.mu.Lock()
	s.dropLocked(key)
	s.mu.Unlock()
}

func (s *Store) dropLocked(key string) {
	e := s.items[key]
	if e == nil {
		return
	}
	delete(s.items, key)
	s.order.Remove(e)
	s.total -= int64(len(e.Value.(*storeItem).data))
}

// ServeHTTP entrega /<chave>.
func (s *Store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/")
	s.mu.Lock()
	e := s.items[key]
	s.mu.Unlock()
	if e == nil {
		http.NotFound(w, r)
		return
	}
	it := e.Value.(*storeItem)
	h := w.Header()
	h.Set("Content-Type", it.mime)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	if it.mime == "image/svg+xml" {
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	}
	w.Write(it.data)
}
