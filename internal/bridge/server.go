package bridge

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"sync"

	"github.com/coder/websocket"
)

// Server serve o front e um único WebSocket em 127.0.0.1. Tudo fica sob
// /<token>/: quem não sabe o token (128 bits) leva 403. Uma conexão nova
// (página recarregada) substitui a anterior: a antiga é fechada e o onConn
// dela termina antes do onConn da nova começar.
type Server struct {
	ln     net.Listener
	srv    *http.Server
	token  string
	onConn func(*Conn)

	turn sync.Mutex // serializa a troca de conexão
	mu   sync.Mutex
	cur  *slot // conexão em uso (mu)
}

type slot struct {
	ws     *websocket.Conn
	cancel context.CancelFunc
	done   chan struct{}
}

// Conn é a conexão WebSocket com o front.
type Conn struct {
	ws  *websocket.Conn
	ctx context.Context
	mu  sync.Mutex
}

// NewServer sobe a ponte: o front embutido, o WebSocket e, em
// /<prefixo>/…, os handlers de routes (media: imagens da visualização
// rápida; music e radio: o player; handler nil = 404), tudo atrás do token.
// NewServer sobe o servidor da janela. routes ficam sob o token mestre
// (/<token>/<prefixo>/…); open são atendidas sem ele (/<prefixo>/…, caminho
// inteiro para o handler): os painéis de plugin, que têm token próprio.
func NewServer(assets fs.FS, routes map[string]http.Handler, onConn func(c *Conn), open map[string]http.Handler) (*Server, error) {
	tok := make([]byte, 16)
	if _, err := rand.Read(tok); err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &Server{ln: ln, token: hex.EncodeToString(tok), onConn: onConn}
	files := http.FileServerFS(assets)
	s.srv = &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if prefix, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/"); open[prefix] != nil && strings.Count(r.URL.Path, "/") >= 2 {
			open[prefix].ServeHTTP(w, r)
			return
		}
		rest, ok := s.checkToken(r.URL.Path)
		if !ok {
			http.Error(w, "proibido", http.StatusForbidden)
			return
		}
		if rest == "/ws" {
			s.serveWS(w, r)
			return
		}
		if prefix, sub, ok := strings.Cut(strings.TrimPrefix(rest, "/"), "/"); ok {
			if h, known := routes[prefix]; known {
				if h == nil {
					http.NotFound(w, r)
					return
				}
				r2 := r.Clone(r.Context())
				r2.URL.Path = "/" + sub
				h.ServeHTTP(w, r2)
				return
			}
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = rest
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r2)
	})}
	go s.srv.Serve(ln)
	return s, nil
}

func (s *Server) checkToken(path string) (string, bool) {
	p := strings.TrimPrefix(path, "/")
	tok, rest, _ := strings.Cut(p, "/")
	if subtle.ConstantTimeCompare([]byte(tok), []byte(s.token)) != 1 {
		return "", false
	}
	return "/" + rest, true
}

func (s *Server) serveWS(w http.ResponseWriter, r *http.Request) {
	s.turn.Lock()
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		s.turn.Unlock()
		return
	}
	ws.SetReadLimit(4 << 20)
	s.mu.Lock()
	prev := s.cur
	s.mu.Unlock()
	if prev != nil {
		prev.cancel()
		go prev.ws.Close(websocket.StatusGoingAway, "substituída por outra conexão")
		<-prev.done
	}
	ctx, cancel := context.WithCancel(r.Context())
	me := &slot{ws: ws, cancel: cancel, done: make(chan struct{})}
	s.mu.Lock()
	s.cur = me
	s.mu.Unlock()
	s.turn.Unlock()

	defer func() {
		s.mu.Lock()
		if s.cur == me {
			s.cur = nil
		}
		s.mu.Unlock()
		cancel()
		close(me.done)
	}()
	s.onConn(&Conn{ws: ws, ctx: ctx})
	ws.Close(websocket.StatusNormalClosure, "")
}

// URL é o endereço da página, já com o token.
// Origin é o esquema e o endereço do servidor, sem barra no fim.
func (s *Server) Origin() string { return "http://" + s.ln.Addr().String() }

func (s *Server) URL() string { return "http://" + s.ln.Addr().String() + "/" + s.token + "/" }

func (s *Server) Close() error { return s.srv.Close() }

func (c *Conn) Send(b []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ws.Write(c.ctx, websocket.MessageBinary, b)
}

var ErrBinary = errors.New("mensagem binária inesperada do front")

func (c *Conn) Recv() (ClientMsg, error) {
	typ, b, err := c.ws.Read(c.ctx)
	if err != nil {
		return ClientMsg{}, err
	}
	if typ != websocket.MessageText {
		return ClientMsg{}, ErrBinary
	}
	return ParseClientMsg(b)
}
