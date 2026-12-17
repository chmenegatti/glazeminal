package radio

import (
	"bufio"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Relay repassa o fluxo da rádio atual em /<id>: a tela toca da mesma
// origem (o espectro com Web Audio só funciona assim), sem os metadados
// ICY, e cada "tocando agora" vai para OnTitle. Nunca recebe URL de fora:
// só toca a estação dada a Set.
type Relay struct {
	HTTP         *http.Client // nil = cliente com o discador guardado
	UA           string
	OnTitle      func(title string)
	AllowPrivate bool // só para testes (httptest é loopback)

	mu     sync.Mutex
	id     string
	st     Station
	ctx    context.Context
	cancel context.CancelFunc
	client *http.Client
}

// Set troca a rádio atual e devolve o id novo; o id anterior deixa de valer
// e a conexão dele é fechada.
func (r *Relay) Set(st Station) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
	}
	r.id = rand.Text()
	r.st = st
	r.ctx, r.cancel = context.WithCancel(context.Background())
	return r.id
}

// Clear para o repasse (nenhum id vale).
func (r *Relay) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
	}
	r.id, r.st, r.ctx, r.cancel = "", Station{}, nil, nil
}

func (r *Relay) httpClient() *http.Client {
	if r.HTTP != nil {
		return r.HTTP
	}
	if r.client == nil {
		d := guardedDialer(r.AllowPrivate)
		r.client = &http.Client{Transport: &http.Transport{
			DialContext:           d.DialContext,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 10 * time.Second,
		}}
	}
	return r.client
}

const maxPlaylistDepth = 3

func (r *Relay) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	id := strings.TrimPrefix(req.URL.Path, "/")
	r.mu.Lock()
	ok := id != "" && id == r.id
	st, rctx, client := r.st, r.ctx, r.httpClient()
	r.mu.Unlock()
	if !ok {
		http.NotFound(w, req)
		return
	}
	ctx, cancel := context.WithCancel(req.Context())
	defer cancel()
	stop := context.AfterFunc(rctx, cancel) // trocar de rádio fecha esta conexão
	defer stop()

	resp, err := r.open(ctx, client, st.URL)
	if err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusBadGateway)
		io.WriteString(w, "Rádio fora do ar")
		return
	}
	defer resp.Body.Close()
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = "audio/mpeg"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	var body io.Reader = resp.Body
	if mi, err := strconv.Atoi(resp.Header.Get("icy-metaint")); err == nil && mi > 0 {
		body = NewICYReader(resp.Body, mi, r.OnTitle)
	}
	flush, _ := w.(http.Flusher)
	buf := make([]byte, 16*1024)
	for {
		n, err := body.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return
			}
			if flush != nil {
				flush.Flush()
			}
		}
		if err != nil {
			return
		}
	}
}

// open abre o fluxo, resolvendo listas .pls/.m3u até maxPlaylistDepth.
func (r *Relay) open(ctx context.Context, client *http.Client, u string) (*http.Response, error) {
	for range maxPlaylistDepth + 1 {
		pu, err := url.Parse(u)
		if err != nil || (pu.Scheme != "http" && pu.Scheme != "https") {
			return nil, errors.New("endereço inválido")
		}
		req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Icy-MetaData", "1")
		if r.UA != "" {
			req.Header.Set("User-Agent", r.UA)
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, errors.New(resp.Status)
		}
		if !isPlaylist(pu.Path, resp.Header.Get("Content-Type")) {
			return resp, nil
		}
		next, err := firstEntry(io.LimitReader(resp.Body, 64*1024))
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if ref, err := pu.Parse(next); err == nil {
			next = ref.String()
		}
		u = next
	}
	return nil, errors.New("listas demais")
}

func isPlaylist(path, ct string) bool {
	ct = strings.ToLower(ct)
	p := strings.ToLower(path)
	if strings.HasSuffix(p, ".m3u8") || strings.Contains(ct, "vnd.apple.mpegurl") {
		return false // HLS não passa pelo repasse
	}
	return strings.HasSuffix(p, ".pls") || strings.HasSuffix(p, ".m3u") ||
		strings.Contains(ct, "scpls") || strings.Contains(ct, "mpegurl")
}

// firstEntry lê o primeiro endereço de uma lista .pls (File1=) ou .m3u
// (primeira linha que não é comentário).
func firstEntry(r io.Reader) (string, error) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "[") {
			continue
		}
		if k, v, ok := strings.Cut(l, "="); ok && strings.HasPrefix(strings.ToLower(k), "file") && !strings.Contains(k, "/") {
			return strings.TrimSpace(v), nil
		}
		if strings.Contains(l, "://") {
			return l, nil
		}
	}
	return "", errors.New("lista vazia")
}
