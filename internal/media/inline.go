package media

import (
	"crypto/rand"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// InlineCSP é o CSP das páginas HTML na saída (glz html): sem rede, só os
// arquivos da própria pasta.
const InlineCSP = "default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; media-src 'self'; font-src 'self'; connect-src 'none'; form-action 'none'; frame-ancestors 'self'"

const (
	maxInline     = 256      // posições lembradas (a mais antiga sai)
	maxInlineHTML = 16 << 20 // tamanho máximo do HTML
)

// Inline guarda os arquivos de vídeo, áudio e HTML postos na saída (glz
// video -i, audio -i, html) e os serve em /inline/<chave>/…: a chave
// aleatória é a credencial, como nos painéis de plugin (a página HTML lê a
// própria URL, então não fica sob o token da janela). O valor zero está
// pronto para uso.
type Inline struct {
	mu    sync.Mutex
	items map[string]inlineItem
	order []string
}

type inlineItem struct {
	kind, path, dir string // dir: pasta resolvida do HTML
}

// Add registra o arquivo path (absoluto, regular) de kind video, audio ou
// html e devolve a chave.
func (in *Inline) Add(kind, path string) (string, error) {
	if kind != "video" && kind != "audio" && kind != "html" {
		return "", fmt.Errorf("tipo desconhecido: %s", kind)
	}
	fi, err := os.Stat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return "", fmt.Errorf("arquivo não encontrado: %s", path)
	}
	it := inlineItem{kind: kind, path: path}
	if kind == "html" {
		if fi.Size() > maxInlineHTML {
			return "", fmt.Errorf("arquivo grande demais (máx. 16 MiB): %s", path)
		}
		if it.dir, err = filepath.EvalSymlinks(filepath.Dir(path)); err != nil {
			return "", fmt.Errorf("arquivo não encontrado: %s", path)
		}
	}
	key := rand.Text()
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.items == nil {
		in.items = map[string]inlineItem{}
	}
	if len(in.order) >= maxInline {
		delete(in.items, in.order[0])
		in.order = in.order[1:]
	}
	in.items[key] = it
	in.order = append(in.order, key)
	return key, nil
}

// Path devolve o arquivo da chave.
func (in *Inline) Path(key string) (string, bool) {
	in.mu.Lock()
	defer in.mu.Unlock()
	it, ok := in.items[key]
	return it.path, ok
}

// URL é o endereço (a partir da raiz) que serve a chave: /inline/<chave>/
// é o próprio arquivo, e no HTML a pasta dele é a base dos relativos.
func (in *Inline) URL(key string) string { return "/inline/" + key + "/" }

// ServeHTTP entrega /inline/<chave>/<resto>.
func (in *Inline) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/inline/")
	key, sub, _ := strings.Cut(rest, "/")
	in.mu.Lock()
	it, ok := in.items[key]
	in.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	file := it.path
	if it.kind == "html" && sub != "" { // "" = a página (a pasta é a base dos relativos)
		var err error
		if file, err = inside(it.dir, sub); err != nil {
			http.NotFound(w, r)
			return
		}
	}
	f, err := os.Open(file)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() || (it.kind == "html" && sub == "" && fi.Size() > maxInlineHTML) {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	ct := mimes[strings.ToLower(filepath.Ext(file))]
	if ct == "" {
		ct = mime.TypeByExtension(filepath.Ext(file))
	}
	if ct == "" {
		ct = "application/octet-stream"
	}
	h.Set("Content-Type", ct)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	// em toda resposta: um documento aberto a partir da página (xhtml, xml,
	// svg…) continua sem rede
	h.Set("Content-Security-Policy", InlineCSP)
	http.ServeContent(w, r, "", fi.ModTime(), f)
}

// inside resolve sub dentro de dir (já resolvida); fora dela é erro.
func inside(dir, sub string) (string, error) {
	p := filepath.Join(dir, filepath.Clean("/"+sub))
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", err
	}
	if real != dir && !strings.HasPrefix(real, dir+string(filepath.Separator)) {
		return "", errors.New("fora da pasta")
	}
	return real, nil
}
