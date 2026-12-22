// Package session liga um processo no PTY à tela e à ponte com o front.
package session

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/hints"
	"github.com/chmenegatti/glazeminal/internal/input"
	"github.com/chmenegatti/glazeminal/internal/media"
	"github.com/chmenegatti/glazeminal/internal/opener"
	"github.com/chmenegatti/glazeminal/internal/screen"
	"github.com/creack/pty"
)

const maxInflight = 2

type Options struct {
	Cmd []string // vazio = $SHELL -l
	Dir string   // vazio = $HOME
	Env []string // ambiente base do filho; nil = o do processo
	// OnCommand: comando terminou (OSC 133;D) depois de um 133;C, com a
	// duração entre os dois. Chamado fora da trava da tela.
	// Token, se não vazio, é o que a shell integration manda em OSC 133;C/D;
	// marcas sem ele (saída de programas) não contam como comando.
	Token     string
	OnCommand func(exit int, d time.Duration)
	// Open abre um alvo já validado pelo opener (nil = não abre)
	Open       func(target string) error
	Cols, Rows int
	Pane       uint32          // id do painel nos frames (frame v2)
	Scrollback int             // 0 = padrão do screen
	Palette    *screen.Palette // tema; nil = paleta padrão
	Cursor     screen.CursorStyle
	Blink      bool
	Out        func([]byte) // frames e controles prontos para o front
	OnTitle    func(string)
	OnClose    func()         // tecla depois que o processo terminou
	OnExit     func(code int) // o processo terminou (a mensagem já está na tela)
	// OnCwd recebe o caminho de cada OSC 7 local aceito. Chamado com a
	// tela travada: quem recebe não pode chamar de volta a sessão.
	OnCwd func(path string)
	// GlzToken é a senha do comando glz deste painel: vai ao ambiente como
	// GLAZEMINAL_GLZ e o OSC 7777 só vale com ela ("" = glz desligado).
	GlzToken string
	// Gfx guarda as imagens da saída (iTerm2, Sixel, Kitty); nil = ignoradas
	Gfx screen.GfxStore
	// CellW, CellH: tamanho da célula em px (0 = ainda não informado)
	CellW, CellH int
	// ShowImage abre a visualização rápida de uma imagem (caminho absoluto
	// já existente); nil = imagem abre como qualquer arquivo (xdg-open).
	ShowImage func(path string) error
	// PlayMusic toca no player a pasta da música path (absoluto, vindo do
	// glz play); RadioSearch mostra o player com a busca q (glz radio).
	PlayMusic   func(path string) error
	RadioSearch func(q string)
	// PlayVideo toca no player o vídeo target (caminho absoluto ou link, do
	// glz video ou do Ctrl+clique num caminho de vídeo); erro vira aviso.
	PlayVideo func(target string) error
	// Inline registra os arquivos de vídeo, áudio e HTML que o glz põe na
	// saída (nil = ignorados); OpenMpv abre target no mpv (glz video --mpv).
	Inline  screen.InlineStore
	OpenMpv func(target string) error
	// Links: plugins de links; recebe as linhas visíveis (uma runa por
	// coluna) e devolve os trechos com a URL em Text (nil = sem plugins)
	Links func(rows []string) []hints.Hint
}

type Session struct {
	// trechos de plugin da tela atual (Links) e a consulta remarcada
	plMu    sync.Mutex
	plinks  []hints.Hint
	plTimer *time.Timer
	plGen   uint64 // sobe a cada tela nova: consulta velha não grava

	o    Options
	scr  *screen.Screen
	ptmx *os.File
	cmd  *exec.Cmd

	mu       sync.Mutex
	inflight int
	seq      uint32
	exited   bool
	sentMods *modesMsg

	out  atomic.Pointer[func([]byte)]
	osc7 atomic.Pointer[string] // último OSC 7 local (ver cwd.go) // troca no Reattach; lido sem trava

	cmdStart time.Time // último OSC 133;C (só a goroutine de leitura mexe)

	searchQ      chan func() // buscas em ordem (searchLoop)
	searchMu     sync.Mutex
	searchCancel context.CancelFunc

	syncTimer bool // redesenho agendado para o fim do sync output (s.mu)

	kick    chan struct{}
	replies chan []byte
	done    chan int
	stop    chan struct{}
}

// send entrega ao front atual. Não pega s.mu: é chamado com a tela travada.
func (s *Session) send(b []byte) { (*s.out.Load())(b) }

// DefaultCmd é o comando de um painel sem -- cmd nem shell na config.
func DefaultCmd() []string { return defaultCmd() }

// Cmd devolve o comando que a sessão rodou.
func (s *Session) Cmd() []string { return s.cmd.Args }

func defaultCmd() []string {
	sh := os.Getenv("SHELL")
	if sh == "" {
		sh = "/bin/sh"
	}
	return []string{sh, "-l"}
}

func childEnv(base []string, glz string) []string {
	if base == nil {
		base = os.Environ()
	}
	var env []string
	for _, e := range base {
		k, _, _ := strings.Cut(e, "=")
		switch k {
		case "TERM", "COLORTERM", "TERM_PROGRAM", "TERM_PROGRAM_VERSION", "GLAZEMINAL_GLZ",
			"VTE_VERSION": // não somos o VTE (o vte.sh do Ubuntu liga com ela)
			continue
		}
		env = append(env, e)
	}
	env = append(env, "TERM=xterm-256color", "COLORTERM=truecolor",
		"TERM_PROGRAM=glazeminal", "TERM_PROGRAM_VERSION="+screen.Version)
	if glz != "" {
		env = append(env, "GLAZEMINAL_GLZ="+glz)
	}
	return env
}

func Start(o Options) (*Session, error) {
	if len(o.Cmd) == 0 {
		o.Cmd = defaultCmd()
	}
	if o.Dir == "" {
		o.Dir, _ = os.UserHomeDir()
	}
	o.Cols, o.Rows = screen.ClampSize(o.Cols, o.Rows)
	s := &Session{o: o, kick: make(chan struct{}, 1), replies: make(chan []byte, 256),
		done: make(chan int, 1), stop: make(chan struct{}), searchQ: make(chan func(), 16)}
	s.out.Store(&o.Out)
	s.scr = screen.New(o.Cols, o.Rows, screen.Options{
		MarkToken: o.Token,
		GlzToken:  o.GlzToken,
		Gfx:       o.Gfx,
		Inline:    o.Inline,
		// chamado com a tela travada: só enfileira (cópia) e descarta se a
		// fila encher; quem escreve no PTY é replyLoop
		Reply: func(b []byte) {
			select {
			case s.replies <- append([]byte(nil), b...):
			default:
			}
		},
		Event:      s.onEvent,
		Scrollback: o.Scrollback,
	})
	if o.Palette != nil {
		s.scr.SetBase(*o.Palette, o.Cursor, o.Blink)
	}
	s.cmd = exec.Command(o.Cmd[0], o.Cmd[1:]...)
	s.cmd.Dir = o.Dir
	s.cmd.Env = childEnv(o.Env, o.GlzToken)
	s.scr.SetCellPx(o.CellW, o.CellH)
	ptmx, err := pty.StartWithSize(s.cmd, s.winsize(o.Cols, o.Rows))
	if err != nil {
		return nil, fmt.Errorf("iniciando %s: %w", o.Cmd[0], err)
	}
	s.ptmx = ptmx
	go s.flushLoop()
	go s.replyLoop()
	go s.searchLoop()
	go func() {
		s.readLoop()
		code := 0
		if err := s.cmd.Wait(); err != nil {
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				code = ee.ExitCode()
			} else {
				code = -1
			}
		}
		// marca antes de escrever: quem vê a mensagem e aperta uma tecla
		// precisa encontrar a sessão já encerrada (senão a tecla vai ao PTY)
		s.mu.Lock()
		s.exited = true
		s.mu.Unlock()
		s.scr.Write(fmt.Appendf(nil, "\r\n\x1b[0m[processo terminou com código %d — pressione uma tecla para fechar]", code))
		s.poke()
		if s.o.OnExit != nil {
			s.o.OnExit(code)
		}
		s.done <- code
	}()
	return s, nil
}

// onEvent é chamado com a tela travada: só despacha, não toca na tela.
func (s *Session) onEvent(e screen.Event) {
	switch ev := e.(type) {
	case screen.EvTitle:
		if s.o.OnTitle != nil {
			s.o.OnTitle(ev.Title)
		}
	case screen.EvCwd:
		s.noteCwd(ev)
	case screen.EvCommandStart:
		if ev.Token == s.o.Token {
			s.cmdStart = time.Now()
		}
	case screen.EvCommandEnd:
		if ev.Token != s.o.Token {
			break
		}
		if !s.cmdStart.IsZero() && s.o.OnCommand != nil {
			go s.o.OnCommand(ev.Exit, time.Since(s.cmdStart))
		}
		s.cmdStart = time.Time{}
	case screen.EvShowImage:
		go s.showImage(ev.Path) // tela travada aqui
	case screen.EvPlay:
		if f := s.o.PlayMusic; f != nil {
			go func() {
				if err := f(ev.Path); err != nil {
					s.send(bridge.EncodeControl(map[string]any{"t": "toast", "text": "Não foi possível abrir: " + err.Error()}))
				}
			}()
		}
	case screen.EvRadio:
		if f := s.o.RadioSearch; f != nil {
			go f(ev.Query)
		}
	case screen.EvVideo:
		go s.playVideo(ev.Target)
	case screen.EvMpv:
		if f := s.o.OpenMpv; f != nil {
			go func() {
				if err := f(ev.Target); err != nil {
					s.send(bridge.EncodeControl(map[string]any{"t": "toast", "text": "Não foi possível abrir: " + err.Error()}))
				}
			}()
		}
	case screen.EvInlineError:
		s.send(bridge.EncodeControl(map[string]any{"t": "toast", "text": "Não foi possível mostrar: " + ev.Text}))
	case screen.EvBell:
		s.send(bridge.EncodeControl(map[string]any{"t": "bell", "pane": s.o.Pane}))
	case screen.EvClipboard:
		s.send(bridge.EncodeControl(map[string]any{
			"t": "clipboard", "pane": s.o.Pane, "data": base64.StdEncoding.EncodeToString(ev.Data)}))
	}
}

// replyLoop escreve no PTY as respostas do terminal (DA, DSR...) fora da
// trava da tela: se o filho não lê a entrada, só esta goroutine bloqueia.
func (s *Session) replyLoop() {
	for {
		select {
		case <-s.stop:
			return
		case b := <-s.replies:
			s.ptmx.Write(b)
		}
	}
}

func (s *Session) readLoop() {
	buf := make([]byte, 64*1024)
	for {
		n, err := s.ptmx.Read(buf)
		if n > 0 {
			s.scr.Write(buf[:n])
			s.poke()
		}
		if err != nil {
			return
		}
	}
}

func (s *Session) poke() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// flushLoop manda um frame a cada mudança, com no máximo 2 em voo: o eco
// de tecla sai na hora e a enxurrada se limita ao ritmo do desenho.
func (s *Session) flushLoop() {
	for {
		select {
		case <-s.stop:
			return
		case <-s.kick:
		}
		s.mu.Lock()
		if s.inflight >= maxInflight {
			s.mu.Unlock()
			continue
		}
		f := s.scr.TakeFrame()
		if f == nil {
			if d, ok := s.scr.SyncDeadline(); ok && !s.syncTimer {
				s.syncTimer = true
				time.AfterFunc(time.Until(d)+time.Millisecond, func() {
					s.mu.Lock()
					s.syncTimer = false
					s.mu.Unlock()
					s.poke()
				})
			}
			s.mu.Unlock()
			continue
		}
		s.inflight++
		s.seq++
		seq := s.seq
		// out lido junto com o TakeFrame: um frame tirado antes de um
		// Reattach vai para o front antigo, nunca na frente do frame cheio
		out := *s.out.Load()
		var ctl []byte
		if m := s.modesNow(); s.sentMods == nil || *s.sentMods != m {
			s.sentMods = &m
			ctl = bridge.EncodeControl(m)
		}
		s.mu.Unlock()
		if ctl != nil {
			out(ctl)
		}
		out(bridge.EncodeFrame(s.o.Pane, seq, f))
		if len(f.Lines) > 0 {
			s.linksKick()
		}
	}
}

// modesMsg é o que o front precisa saber dos modos para decidir entre
// relatar o mouse ou selecionar.
type modesMsg struct {
	T     string `json:"t"`
	Pane  uint32 `json:"pane"`
	Mouse bool   `json:"mouse"`
	Alt   bool   `json:"alt"` // tela alternativa (vim, less): sem nomes de mídia clicáveis
}

func (s *Session) modesNow() modesMsg {
	return modesMsg{T: "modes", Pane: s.o.Pane, Mouse: s.scr.Modes().Mouse != screen.MouseOff, Alt: s.scr.Modes().AltScreen}
}

// SelectionText é o texto selecionado no painel (vazio = nada).
func (s *Session) SelectionText() string { return s.scr.SelectionText() }

// BracketedPaste diz se o programa no terminal ligou o modo 2004 (colagem
// marcada, que não executa ao colar).
func (s *Session) BracketedPaste() bool { return s.scr.Modes().BracketedPaste }

// Done entrega o código de saída quando o processo termina.
func (s *Session) Done() <-chan int { return s.done }

// Reattach prepara a sessão para um front novo (recarga da página).
// A troca de saída e a invalidação acontecem sob s.mu, a mesma trava do
// TakeFrame no flushLoop: o primeiro frame do front novo é o cheio.
func (s *Session) Reattach(out func([]byte)) {
	s.mu.Lock()
	s.out.Store(&out)
	s.inflight = 0
	s.sentMods = nil
	s.scr.Invalidate()
	s.mu.Unlock()
	s.poke()
}

func (s *Session) write(b []byte) {
	if len(b) > 0 {
		s.ptmx.Write(b)
	}
}

// Handle trata uma mensagem do front.
func (s *Session) Handle(m bridge.ClientMsg) {
	s.mu.Lock()
	exited := s.exited
	s.mu.Unlock()
	switch m.T {
	case "key", "text", "paste":
		if exited {
			if s.o.OnClose != nil && (m.Key == nil || m.Key.Kind != input.Release) {
				s.o.OnClose()
			}
			return
		}
		if v := s.scr.Viewport(); v > 0 {
			s.scr.ScrollViewport(-v)
		}
		modes := s.scr.Modes()
		switch m.T {
		case "key":
			if m.Key != nil {
				s.write(input.EncodeKey(*m.Key, modes))
			}
		case "text":
			s.write([]byte(m.Text))
		case "paste":
			s.write(input.EncodePaste(m.Text, modes))
		}
	case "mouse":
		if m.Mouse != nil && !exited {
			s.write(input.EncodeMouse(*m.Mouse, s.scr.Modes()))
		}
	case "focus":
		if !exited {
			s.write(input.EncodeFocus(m.In, s.scr.Modes()))
		}
	case "resize":
		if m.Cols > 0 && m.Rows > 0 {
			cols, rows := screen.ClampSize(m.Cols, m.Rows)
			s.scr.SetCellPx(int(m.CW+0.5), int(m.CH+0.5))
			s.scr.Resize(cols, rows)
			pty.Setsize(s.ptmx, s.winsize(cols, rows))
		}
	case "scroll":
		s.scroll(m.Delta)
	case "search":
		s.search(m)
	case "hints":
		s.send(bridge.EncodeControl(map[string]any{"t": "hints", "pane": s.o.Pane, "hints": s.withPlinks(hints.Find(s.scr.VisibleRunes()))}))
	case "open":
		s.open(m.Text, m.Kind)
	case "open-at":
		if m.Sel != nil {
			s.openAt(screen.Point{Col: m.Sel.Col, Row: m.Sel.Row}, m.Link, m.Text)
		}
	case "copy-link": // menu de contexto: copia o que o Ctrl+clique abriria
		if m.Sel != nil {
			if target, ok := s.linkAt(screen.Point{Col: m.Sel.Col, Row: m.Sel.Row}, m.Link, m.Text); ok {
				s.send(bridge.EncodeControl(map[string]any{"t": "copy", "pane": s.o.Pane, "text": target}))
			}
		}
	case "prompt":
		// na tela alternativa não há prompts: a tecla do atalho vai ao app
		if s.scr.Modes().AltScreen {
			if m.Key != nil && !exited {
				s.write(input.EncodeKey(*m.Key, s.scr.Modes()))
			}
			return
		}
		s.scr.JumpPrompt(m.Delta)
		s.poke()
	case "search-clear":
		s.scr.SearchClear()
		s.poke()
	case "select":
		if m.All {
			s.scr.SelectAll()
		} else if m.Sel != nil {
			p := screen.Point{Col: m.Sel.Col, Row: m.Sel.Row}
			switch m.Sel.Op {
			case "start":
				s.scr.SelectStart(p, screen.SelMode(m.Sel.Mode))
			case "extend":
				s.scr.SelectExtend(p)
			case "clear":
				s.scr.SelectClear()
			}
		}
	case "copy":
		s.send(bridge.EncodeControl(map[string]any{"t": "copy", "pane": s.o.Pane, "text": s.scr.SelectionText()}))
	case "fold": // recolhe/abre a saída do comando na linha clicada
		if m.Sel != nil && !s.scr.Fold(m.Sel.Row) {
			s.send(bridge.EncodeControl(map[string]any{"t": "toast", "text": "Nada para recolher aqui"}))
		}
	case "copy-output": // bloco do comando na linha clicada; sem sel, o último comando
		row := -1
		if m.Sel != nil {
			row = max(m.Sel.Row, 0)
		}
		switch text, ok := s.scr.OutputText(row); {
		case !ok:
			s.send(bridge.EncodeControl(map[string]any{"t": "toast", "text": "Nenhum comando aqui"}))
		case text == "":
			s.send(bridge.EncodeControl(map[string]any{"t": "toast", "text": "Comando sem saída"}))
		default:
			s.send(bridge.EncodeControl(map[string]any{"t": "copy", "pane": s.o.Pane, "text": text}))
		}
	case "ack":
		s.mu.Lock()
		s.inflight = max(s.inflight-m.N, 0)
		s.mu.Unlock()
	}
	s.poke()
}

// scroll rola o histórico; na tela alternativa (modo 1007, ligado por
// padrão) vira setas, como no xterm. Delta > 0 = para cima.
// open valida text com o opener (caminho relativo ao cwd do painel) e
// abre; o que não pode ser aberto vira aviso na janela.
func (s *Session) open(text, kind string) {
	if p, ok := s.mediaPath(text, kind, media.IsImage, s.o.ShowImage != nil); ok {
		s.showImage(p)
		return
	}
	if p, ok := s.mediaPath(text, kind, media.IsVideo, s.o.PlayVideo != nil); ok {
		go s.playVideo(p)
		return
	}
	target, err := opener.Target(text, kind, s.Cwd())
	if err == nil && s.o.Open != nil {
		err = s.o.Open(target)
	}
	if err != nil {
		s.send(bridge.EncodeControl(map[string]any{"t": "toast", "text": err.Error()}))
	}
}

// mediaPath diz se o alvo é um arquivo local (caminho ou link file://) do
// tipo is — imagem para a visualização rápida, vídeo para o player —, com o
// caminho absoluto. on: há quem o abra.
func (s *Session) mediaPath(text, kind string, is func(string) bool, on bool) (string, bool) {
	if !on {
		return "", false
	}
	p := text
	if kind == "url" {
		var ok bool
		if p, ok = media.LocalFilePath(text); !ok {
			return "", false
		}
	} else if kind != "path" {
		return "", false
	}
	if !is(p) {
		return "", false
	}
	t, err := opener.Target(p, "path", s.Cwd())
	return t, err == nil
}

// playVideo manda o vídeo ao player; erro vira aviso no canto.
func (s *Session) playVideo(target string) {
	if s.o.PlayVideo == nil {
		return
	}
	if err := s.o.PlayVideo(target); err != nil {
		s.send(bridge.EncodeControl(map[string]any{"t": "toast", "text": "Não foi possível abrir: " + err.Error()}))
	}
}

// showImage abre a visualização rápida; erro vira aviso no canto.
func (s *Session) showImage(path string) {
	if s.o.ShowImage == nil {
		return
	}
	if err := s.o.ShowImage(path); err != nil {
		s.send(bridge.EncodeControl(map[string]any{"t": "toast", "text": "Não foi possível abrir: " + err.Error()}))
	}
}

// openAt abre o hyperlink OSC 8 da célula, ou a URL/caminho de texto que
// passa por ela; sem nada ali, não faz nada. link e row são o id e a linha
// que o front estava mostrando (a tela do servidor pode ter andado); vazios,
// vale a tela atual. Caminho que não existe não gera aviso (and/or, 1/2).
func (s *Session) openAt(p screen.Point, link int, row string) {
	uri, ok := s.scr.LinkByID(link)
	if !ok && link == 0 {
		uri, ok = s.scr.LinkAt(p)
	}
	if ok {
		s.open(uri, "url")
		return
	}
	if h, ok := s.hintAt(p, row); ok {
		s.open(h.Text, h.Kind)
	}
}

// hintAt acha a URL, o nome de mídia, o trecho de plugin ou o caminho
// existente sob p na linha mandada pelo front (ou na da tela do Go).
func (s *Session) hintAt(p screen.Point, row string) (hints.Hint, bool) {
	var line []rune
	if row != "" {
		line = []rune(row)
	} else if rows := s.scr.VisibleRunes(); p.Row >= 0 && p.Row < len(rows) {
		line = rows[p.Row]
	}
	// URL > nome de mídia > trecho de plugin > caminho
	var path *hints.Hint
	for _, h := range hints.Find([][]rune{line}) {
		if (h.Kind != "url" && h.Kind != "path") || p.Col < h.Col || p.Col >= h.Col+h.Len {
			continue
		}
		if h.Kind == "url" {
			return h, true
		}
		if _, err := opener.Target(h.Text, h.Kind, s.Cwd()); err != nil {
			continue
		}
		if media.IsImage(h.Text) || media.IsVideo(h.Text) {
			return h, true
		}
		path = &h
	}
	if h, ok := s.plinkAt(p); ok {
		return h, true
	}
	if path != nil {
		return *path, true
	}
	return hints.Hint{}, false
}

// linkAt devolve o que o Ctrl+clique em p abriria: o link OSC 8, a URL ou
// o caminho absoluto.
func (s *Session) linkAt(p screen.Point, link int, row string) (string, bool) {
	uri, ok := s.scr.LinkByID(link)
	if !ok && link == 0 {
		uri, ok = s.scr.LinkAt(p)
	}
	if ok {
		return uri, true
	}
	h, ok := s.hintAt(p, row)
	if !ok {
		return "", false
	}
	if h.Kind == "path" {
		t, err := opener.Target(h.Text, h.Kind, s.Cwd())
		return t, err == nil
	}
	return h.Text, true
}

// search: Delta 0 = busca nova com Text; ±1 = próxima mais antiga/nova.
// Roda numa goroutine (a busca no histórico grande leva tempo): uma busca
// nova cancela a anterior, e os passos esperam a vez em ordem.
func (s *Session) search(m bridge.ClientMsg) {
	reply := func(r map[string]any) {
		r["t"], r["pane"] = "search", s.o.Pane
		s.send(bridge.EncodeControl(r))
		s.poke()
	}
	if m.Delta == 0 {
		re, err := compileQuery(m.Text)
		if err != nil {
			reply(map[string]any{"error": "regex inválida: " + err.Error()})
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		s.searchMu.Lock()
		if s.searchCancel != nil {
			s.searchCancel()
		}
		s.searchCancel = cancel
		s.searchMu.Unlock()
		s.searchQ <- func() {
			n, err := s.scr.SearchCtx(ctx, re)
			if err == nil {
				reply(map[string]any{"count": n, "index": n})
			}
		}
		return
	}
	s.searchQ <- func() {
		if s.scr.SearchStale() {
			s.scr.SearchRefresh(context.Background())
		}
		i, n := s.scr.SearchStep(m.Delta)
		reply(map[string]any{"index": i, "count": n})
	}
}

// searchLoop executa as buscas em ordem, fora de Handle.
func (s *Session) searchLoop() {
	for {
		select {
		case f := <-s.searchQ:
			f()
		case <-s.stop:
			return
		}
	}
}

// compileQuery: regex RE2; sem maiúscula na consulta, ignora a caixa.
func compileQuery(q string) (*regexp.Regexp, error) {
	if strings.ToLower(q) == q {
		q = "(?i)" + q
	}
	return regexp.Compile(q)
}

func (s *Session) scroll(delta int) {
	modes := s.scr.Modes()
	if !modes.AltScreen {
		s.scr.ScrollViewport(delta)
		return
	}
	if !modes.AltScroll || delta == 0 {
		return
	}
	code := "ArrowUp"
	if delta < 0 {
		code, delta = "ArrowDown", -delta
	}
	var b []byte
	for range min(delta, 100) {
		b = append(b, input.EncodeKey(input.Key{Code: code, Key: code, Kind: input.Press}, modes)...)
	}
	s.write(b)
}

// Close encerra o processo e libera o PTY.
func (s *Session) Close() {
	select {
	case <-s.stop:
		return
	default:
		close(s.stop)
	}
	s.plMu.Lock()
	if s.plTimer != nil {
		s.plTimer.Stop()
	}
	s.plMu.Unlock()
	if s.cmd.Process != nil {
		s.cmd.Process.Kill()
	}
	s.ptmx.Close()
}

// Dump devolve o texto da tela (testes e, depois, ferramentas MCP).
func (s *Session) Dump() string { return s.scr.Dump() }

// Exited diz se o processo já terminou.
func (s *Session) Exited() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.exited
}

// SetBase aplica tema e cursor da config (ver screen.SetBase).
func (s *Session) SetBase(p screen.Palette, style screen.CursorStyle, blink bool) {
	s.scr.SetBase(p, style, blink)
	s.poke()
}

// Palette é a paleta atual da tela.
func (s *Session) Palette() screen.Palette { return s.scr.Palette() }

// winsize é o tamanho do PTY, com os px da área de texto (programas de
// imagem como chafa e yazi leem daqui o espaço disponível).
func (s *Session) winsize(cols, rows int) *pty.Winsize {
	cw, ch := s.scr.CellPx()
	return &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows), X: uint16(min(cols*cw, 0xffff)), Y: uint16(min(rows*ch, 0xffff))}
}
