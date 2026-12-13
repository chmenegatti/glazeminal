// Spike da Fase 0: a ponte Go↔WebView (Glaze) aguenta um terminal?
//
// Modos:
//
//	-mode canvas       parser VT em Go, front só desenha a grade (canvas 2D)
//	-mode xterm-dom    Go só repassa bytes do PTY; xterm.js (renderer DOM)
//	-mode xterm-webgl  idem, xterm.js com addon WebGL
//	-transport ws|eval WebSocket binário em loopback ou Eval/Bind do Glaze
//	-gtk3              força a pilha GTK3 + webkit2gtk-4.1
//	-bench latency|flood|idle  roda o cenário, grava JSON em -out e sai
package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/coder/websocket"
	"github.com/creack/pty"
	"github.com/crgimenes/glaze"
)

var (
	flagMode      = flag.String("mode", "canvas", "canvas | xterm-dom | xterm-webgl")
	flagTransport = flag.String("transport", "ws", "ws | eval")
	flagGTK3      = flag.Bool("gtk3", false, "força GTK3 + webkit2gtk-4.1")
	flagBench     = flag.String("bench", "", "latency | flood | idle (vazio = interativo)")
	flagOut       = flag.String("out", "results.jsonl", "arquivo de resultados (JSON por linha)")
	flagFile      = flag.String("file", "", "arquivo despejado no cenário flood")
	flagProbes    = flag.Int("probes", 300, "amostras de latência")
)

//go:embed web
var webFS embed.FS

type App struct {
	w     glaze.WebView
	scr   *Screen
	ptmx  *os.File
	cmd   *exec.Cmd
	xterm bool

	sendMu sync.Mutex
	send   func([]byte)

	mu         sync.Mutex
	cond       *sync.Cond
	started    bool
	seq        uint32
	inflight   int
	eof        bool
	doneSent   bool
	framesSent int
	bytesSent  int64
	ptyBytes   int64
	unacked    int64

	tStart, tEOF, tDone time.Time
	cpuStart            float64

	notify chan struct{}
	goRes  map[string]any
}

func main() {
	flag.Parse()
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	if *flagGTK3 {
		// Glaze escolhe a pilha na 1ª janela do processo; uma janela Hidden
		// com DisableThrottling prefere GTK3. Cria e descarta.
		h, err := glaze.NewWithOptions(glaze.Options{Hidden: true, DisableThrottling: true})
		if err != nil {
			log.Printf("gtk3: janela oculta falhou: %v", err)
		} else {
			h.Destroy()
		}
	}

	w, err := glaze.New(*flagBench == "")
	if err != nil {
		log.Fatal(err)
	}
	defer w.Destroy()

	a := &App{
		w:      w,
		scr:    NewScreen(80, 24),
		xterm:  strings.HasPrefix(*flagMode, "xterm"),
		notify: make(chan struct{}, 1),
		goRes:  map[string]any{},
	}
	a.cond = sync.NewCond(&a.mu)
	a.scr.reply = func(b []byte) {
		if a.ptmx != nil {
			a.ptmx.Write(b)
		}
	}

	token := randHex(16)
	url := a.serve(token)

	if *flagTransport == "eval" {
		a.send = func(b []byte) {
			js := "__in('" + base64.StdEncoding.EncodeToString(b) + "')"
			w.Dispatch(func() { w.Eval(js) })
		}
		if err := w.Bind("__out", func(msg string) { a.handle([]byte(msg)) }); err != nil {
			log.Fatal(err)
		}
	}

	go a.flushLoop()

	w.SetTitle(fmt.Sprintf("spike-fase0 · %s · %s · %s", *flagMode, *flagTransport, gtkStack()))
	w.SetSize(1200, 800, glaze.HintNone)
	w.Navigate(url)
	w.Run()

	if a.cmd != nil && a.cmd.Process != nil {
		a.cmd.Process.Kill()
	}
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// serve sobe HTTP em loopback com a página e o endpoint /ws.
func (a *App) serve(token string) string {
	sub, _ := fs.Sub(webFS, "web")
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServerFS(sub))
	mux.HandleFunc("/ws", func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") != token {
			http.Error(rw, "forbidden", http.StatusForbidden)
			return
		}
		c, err := websocket.Accept(rw, r, nil)
		if err != nil {
			return
		}
		c.SetReadLimit(1 << 20)
		ctx := context.Background()
		a.sendMu.Lock()
		a.send = func(b []byte) {
			a.sendMu.Lock()
			defer a.sendMu.Unlock()
			c.Write(ctx, websocket.MessageBinary, b)
		}
		a.sendMu.Unlock()
		for {
			_, msg, err := c.Read(ctx)
			if err != nil {
				return
			}
			a.handle(msg)
		}
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go http.Serve(ln, mux)
	return fmt.Sprintf("http://%s/index.html?token=%s&mode=%s&transport=%s&bench=%s&probes=%d",
		ln.Addr(), token, *flagMode, *flagTransport, *flagBench, *flagProbes)
}

func (a *App) sendMsg(b []byte) {
	if *flagTransport == "ws" {
		a.sendMu.Lock()
		f := a.send
		a.sendMu.Unlock()
		if f != nil {
			f(b)
		}
		return
	}
	a.send(b)
}

func (a *App) ctl(v any) {
	j, _ := json.Marshal(v)
	a.sendMsg(append([]byte{'C'}, j...))
}

type inMsg struct {
	T    string          `json:"t"`
	D    string          `json:"d"`
	Cols int             `json:"cols"`
	Rows int             `json:"rows"`
	N    int64           `json:"n"`
	R    json.RawMessage `json:"r"`
}

func (a *App) handle(raw []byte) {
	var m inMsg
	if err := json.Unmarshal(raw, &m); err != nil {
		log.Printf("msg inválida: %v", err)
		return
	}
	switch m.T {
	case "ready":
		a.scr.Resize(m.Cols, m.Rows)
		a.start(m.Cols, m.Rows)
	case "resize":
		a.scr.Resize(m.Cols, m.Rows)
		if a.ptmx != nil {
			pty.Setsize(a.ptmx, &pty.Winsize{Cols: uint16(m.Cols), Rows: uint16(m.Rows)})
		}
		a.kick()
	case "k":
		if a.ptmx != nil {
			a.ptmx.Write([]byte(m.D))
		}
	case "ack": // canvas: n frames desenhados
		a.mu.Lock()
		a.inflight -= int(m.N)
		a.mu.Unlock()
		a.kick()
	case "ackb": // xterm: n bytes processados
		a.mu.Lock()
		a.unacked -= m.N
		a.cond.Broadcast()
		a.mu.Unlock()
		a.checkDoneXterm()
	case "result":
		a.finish(m.R)
	}
}

func (a *App) kick() {
	select {
	case a.notify <- struct{}{}:
	default:
	}
}

func (a *App) start(cols, rows int) {
	a.mu.Lock()
	if a.started {
		a.mu.Unlock()
		return
	}
	a.started = true
	a.mu.Unlock()

	var argv []string
	switch *flagBench {
	case "latency":
		argv = []string{"cat"} // modo canônico: eco feito pelo kernel
	case "flood":
		argv = []string{"cat", *flagFile}
	case "idle":
		argv = []string{"sleep", "3600"}
	default:
		sh := os.Getenv("SHELL")
		if sh == "" {
			sh = "/bin/sh"
		}
		argv = []string{sh, "-l"}
	}
	a.cmd = exec.Command(argv[0], argv[1:]...)
	a.cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor")
	a.cpuStart = treeCPU()
	a.tStart = time.Now()
	ptmx, err := pty.StartWithSize(a.cmd, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	if err != nil {
		log.Fatal(err)
	}
	a.ptmx = ptmx
	go a.readLoop()
	go a.cmd.Wait()
	if *flagBench == "idle" {
		go a.idleBench()
	}
}

func (a *App) readLoop() {
	buf := make([]byte, 64*1024)
	for {
		n, err := a.ptmx.Read(buf)
		if n > 0 {
			a.mu.Lock()
			a.ptyBytes += int64(n)
			a.mu.Unlock()
			if a.xterm {
				a.mu.Lock()
				for a.unacked > 2<<20 { // controle de fluxo: 2 MB pendentes
					a.cond.Wait()
				}
				a.unacked += int64(n)
				a.bytesSent += int64(n)
				a.framesSent++
				a.mu.Unlock()
				a.sendMsg(append([]byte{'D'}, buf[:n]...))
			} else {
				a.scr.Write(buf[:n])
				a.kick()
			}
		}
		if err != nil {
			if err != io.EOF && !errors.Is(err, syscall.EIO) {
				log.Printf("pty: %v", err)
			}
			a.mu.Lock()
			a.eof = true
			a.tEOF = time.Now()
			a.mu.Unlock()
			a.kick()
			a.checkDoneXterm()
			return
		}
	}
}

// flushLoop manda frames sempre que há mudança e no máximo 2 em voo:
// eco de tecla sai na hora; enxurrada se auto-limita ao ritmo do desenho.
func (a *App) flushLoop() {
	for range a.notify {
		if a.xterm {
			continue
		}
		a.mu.Lock()
		if a.inflight >= 2 {
			a.mu.Unlock()
			continue
		}
		a.seq++
		f := a.scr.EncodeDirty(a.seq)
		if f == nil {
			done := a.eof && a.inflight == 0 && !a.doneSent
			if done {
				a.doneSent = true
				a.tDone = time.Now()
			}
			a.mu.Unlock()
			if done {
				a.floodDone()
			}
			continue
		}
		a.inflight++
		a.framesSent++
		a.bytesSent += int64(len(f))
		a.mu.Unlock()
		a.sendMsg(f)
	}
}

func (a *App) checkDoneXterm() {
	if !a.xterm {
		return
	}
	a.mu.Lock()
	done := a.eof && a.unacked <= 0 && !a.doneSent
	if done {
		a.doneSent = true
		a.tDone = time.Now()
	}
	a.mu.Unlock()
	if done {
		a.floodDone()
	}
}

func (a *App) floodDone() {
	if *flagBench != "flood" {
		return
	}
	a.mu.Lock()
	a.goRes["drain_ms"] = ms(a.tEOF.Sub(a.tStart))
	a.goRes["done_ms"] = ms(a.tDone.Sub(a.tStart))
	a.goRes["pty_bytes"] = a.ptyBytes
	a.goRes["msgs_sent"] = a.framesSent
	a.goRes["bytes_sent"] = a.bytesSent
	a.goRes["cpu_s"] = treeCPU() - a.cpuStart
	a.goRes["pss_mb"] = treePSSMB()
	a.mu.Unlock()
	a.ctl(map[string]string{"t": "done"})
}

func (a *App) idleBench() {
	time.Sleep(3 * time.Second)
	c0 := treeCPU()
	time.Sleep(10 * time.Second)
	c1 := treeCPU()
	a.mu.Lock()
	a.goRes["idle_cpu_pct"] = (c1 - c0) / 10 * 100
	a.goRes["pss_mb"] = treePSSMB()
	a.mu.Unlock()
	a.finish(nil)
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func (a *App) finish(jsRes json.RawMessage) {
	rec := map[string]any{
		"bench":     *flagBench,
		"mode":      *flagMode,
		"transport": *flagTransport,
		"gtk":       gtkStack(),
		"time":      time.Now().Format(time.RFC3339),
	}
	a.mu.Lock()
	for k, v := range a.goRes {
		rec[k] = v
	}
	a.mu.Unlock()
	if len(jsRes) > 0 {
		var js map[string]any
		json.Unmarshal(jsRes, &js)
		for k, v := range js {
			rec[k] = v
		}
	}
	line, _ := json.Marshal(rec)
	f, err := os.OpenFile(*flagOut, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		f.Write(append(line, '\n'))
		f.Close()
	}
	log.Printf("resultado: %s", line)
	a.w.Dispatch(func() { a.w.Terminate() })
}
