package media

import (
	"crypto/rand"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// Registry guarda a visualização aberta (uma por vez) e serve à tela só os
// arquivos dela. O valor zero está pronto para uso.
type Registry struct {
	mu   sync.Mutex
	id   string
	view View
}

// Set troca a visualização atual por v e devolve o id novo; as URLs da
// anterior deixam de servir.
func (r *Registry) Set(v View) string {
	id := rand.Text()
	r.mu.Lock()
	r.id, r.view = id, v
	r.mu.Unlock()
	return id
}

// Clear esquece a visualização id, se ainda for a atual.
func (r *Registry) Clear(id string) {
	r.mu.Lock()
	if r.id == id {
		r.id, r.view = "", View{}
	}
	r.mu.Unlock()
}

// Item é a imagem n da visualização id, se id for a atual.
func (r *Registry) Item(id string, n int) (Item, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if id == "" || id != r.id || n < 0 || n >= len(r.view.Items) {
		return Item{}, false
	}
	return r.view.Items[n], true
}

var mimes = map[string]string{".svg": "image/svg+xml", ".avif": "image/avif", ".ico": "image/x-icon", ".bmp": "image/bmp",
	".mp4": "video/mp4", ".webm": "video/webm", ".mkv": "video/x-matroska", ".mov": "video/quicktime", ".m4v": "video/x-m4v", ".ogv": "video/ogg"}

// ServeHTTP entrega /<id>/<n>: só arquivos da visualização atual.
func (r *Registry) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	id, ns, ok := strings.Cut(strings.TrimPrefix(req.URL.Path, "/"), "/")
	n, err := strconv.Atoi(ns)
	if !ok || err != nil || strconv.Itoa(n) != ns {
		http.NotFound(w, req)
		return
	}
	it, ok := r.Item(id, n)
	if !ok {
		http.NotFound(w, req)
		return
	}
	f, err := os.Open(it.Path)
	if err != nil {
		http.NotFound(w, req)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		http.NotFound(w, req)
		return
	}
	ext := strings.ToLower(filepath.Ext(it.Path))
	ct := mimes[ext]
	if ct == "" {
		ct = mime.TypeByExtension(ext)
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	if ext == ".svg" {
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	}
	http.ServeContent(w, req, "", fi.ModTime(), f)
}
