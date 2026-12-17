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
	hub    *hub // conexão com a rádio atual, dividida entre os pedidos
}

// hub é uma conexão com a rádio repartida entre os pedidos do mesmo id (o
// player que toca e o gêmeo mudo que alimenta o espectro).
type hub struct {
	cancel context.CancelFunc
	ready  chan struct{} // fechado quando ct/err valem
	ct     string
	err    error

	mu   sync.Mutex
	subs map[chan []byte]struct{}
	done bool
}

// subBuffer: pedaços guardados por ouvinte; quem não lê a tempo (pausado)
// perde pedaços em vez de segurar os outros.
const subBuffer = 128

func (h *hub) join() chan []byte {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.done {
		return nil
	}
	ch := make(chan []byte, subBuffer)
	h.subs[ch] = struct{}{}
	return ch
}

// leave tira o ouvinte; o último a sair fecha a conexão com a rádio.
func (h *hub) leave(ch chan []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.subs[ch]; !ok {
		return
	}
	delete(h.subs, ch)
	close(ch)
	if len(h.subs) == 0 {
		h.done = true
		h.cancel()
	}
}

func (h *hub) send(b []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- b:
		default: // ouvinte parado: perde este pedaço
		}
	}
}

func (h *hub) end() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.done = true
	for ch := range h.subs {
		close(ch)
	}
	h.subs = nil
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
	r.hub = nil
	return r.id
}

// Clear para o repasse (nenhum id vale).
func (r *Relay) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
	}
	r.id, r.st, r.ctx, r.cancel, r.hub = "", Station{}, nil, nil, nil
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
	if id == "" || id != r.id {
		r.mu.Unlock()
		http.NotFound(w, req)
		return
	}
	h := r.hub
	var ch chan []byte
	if h != nil {
		ch = h.join()
	}
	if ch == nil { // primeiro pedido, ou a conexão anterior acabou
		ctx, cancel := context.WithCancel(r.ctx) // trocar de rádio fecha
		h = &hub{cancel: cancel, ready: make(chan struct{}), subs: map[chan []byte]struct{}{}}
		ch = h.join() // entra antes de ler: recebe desde o primeiro byte
		r.hub = h
		go r.pump(ctx, h, r.httpClient(), r.st.URL)
	}
	r.mu.Unlock()
	defer h.leave(ch)

	select {
	case <-h.ready:
	case <-req.Context().Done():
		return
	}
	if h.err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusBadGateway)
		io.WriteString(w, "Rádio fora do ar")
		return
	}
	w.Header().Set("Content-Type", h.ct)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	flush, _ := w.(http.Flusher)
	for {
		select {
		case b, ok := <-ch:
			if !ok {
				return
			}
			if _, err := w.Write(b); err != nil {
				return
			}
			if flush != nil {
				flush.Flush()
			}
		case <-req.Context().Done():
			return
		}
	}
}

// pump lê a rádio uma vez e reparte entre os ouvintes do hub.
func (r *Relay) pump(ctx context.Context, h *hub, client *http.Client, u string) {
	defer h.end()
	defer h.cancel()
	resp, err := r.open(ctx, client, u)
	if err != nil {
		h.err = err
		close(h.ready)
		return
	}
	defer resp.Body.Close()
	h.ct = resp.Header.Get("Content-Type")
	if h.ct == "" {
		h.ct = "audio/mpeg"
	}
	close(h.ready)
	var body io.Reader = resp.Body
	if mi, err := strconv.Atoi(resp.Header.Get("icy-metaint")); err == nil && mi > 0 {
		body = NewICYReader(resp.Body, mi, r.OnTitle)
	}
	for {
		buf := make([]byte, 16*1024) // novo a cada leitura: os ouvintes guardam o pedaço
		n, err := body.Read(buf)
		if n > 0 {
			h.send(buf[:n])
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
