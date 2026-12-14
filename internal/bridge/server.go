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
	"sync/atomic"

	"github.com/coder/websocket"
)

// Server serve o front e um único WebSocket em 127.0.0.1. Tudo fica sob
// /<token>/: quem não sabe o token (128 bits) leva 403.
type Server struct {
	ln     net.Listener
	srv    *http.Server
	token  string
	busy   atomic.Bool
	onConn func(*Conn)
}

// Conn é a conexão WebSocket com o front.
type Conn struct {
	ws  *websocket.Conn
	ctx context.Context
	mu  sync.Mutex
}

func NewServer(assets fs.FS, onConn func(c *Conn)) (*Server, error) {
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
		rest, ok := s.checkToken(r.URL.Path)
		if !ok {
			http.Error(w, "proibido", http.StatusForbidden)
			return
		}
		if rest == "/ws" {
			s.serveWS(w, r)
			return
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
	if !s.busy.CompareAndSwap(false, true) {
		http.Error(w, "já existe uma conexão", http.StatusConflict)
		return
	}
	defer s.busy.Store(false)
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	ws.SetReadLimit(4 << 20)
	c := &Conn{ws: ws, ctx: r.Context()}
	s.onConn(c)
	ws.Close(websocket.StatusNormalClosure, "")
}

// URL é o endereço da página, já com o token.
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
