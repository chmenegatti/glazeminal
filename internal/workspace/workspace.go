// Package workspace junta a árvore de layout e as sessões: cria e fecha
// painéis, aplica as ações do front, roteia as mensagens para o painel
// certo e publica o layout.
//
// Regra de travas: w.mu nunca fica preso enquanto se chama uma sessão
// (Handle, Dump, Resize…). As sessões chamam de volta (título, fim, tecla
// depois do fim) com a tela delas travada, e essas chamadas pegam w.mu.
package workspace

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/config"
	"github.com/chmenegatti/glazeminal/internal/layout"
	"github.com/chmenegatti/glazeminal/internal/media"
	"github.com/chmenegatti/glazeminal/internal/player"
	"github.com/chmenegatti/glazeminal/internal/screen"
	"github.com/chmenegatti/glazeminal/internal/session"
	"github.com/chmenegatti/glazeminal/internal/shellint"
	"github.com/chmenegatti/glazeminal/internal/update"
)

type Options struct {
	Cmd     []string // vazio = $SHELL -l
	Dir     string   // cwd do primeiro painel; vazio = $HOME
	Out     func([]byte)
	OnTitle func(string) // título do painel em foco (janela)
	OnQuit  func()       // o último painel fechou
	// Notify mostra uma notificação do desktop (nil = não notifica)
	Notify func(title, body string) error
	// ConfigDir é o diretório do config.toml que a tela de preferências
	// lê e grava ("" = tela indisponível).
	ConfigDir string
	// Open abre um link ou arquivo já validado (nil = não abre)
	Open func(target string) error
	// State guarda a sessão entre aberturas (nil = não lê, não grava, não
	// apaga: instância com -- cmd ou sem o lock do arquivo)
	State StateStore
	// Files são os diálogos de arquivo (importar/exportar tema); nil = sem
	// diálogo (webrun): importa só texto colado, exporta para o clipboard
	Files FileDialogs
	// CheckUpdate consulta as releases (botão do Sobre); nil = sem
	// verificação (a tela recebe o estado "dev")
	CheckUpdate func(context.Context) update.Result
	// Media guarda a visualização rápida aberta e é servido pela ponte
	// (nil = sem visualização: imagens abrem no visualizador do sistema)
	Media *media.Registry
	// Gfx guarda as imagens da saída dos painéis (servidas na rota gfx)
	Gfx *media.Store
	// Player é o mini-player da janela (nil = sem player)
	Player *player.Player
	// Inline: vídeo, áudio e HTML da saída (glz video -i…); nil = desligado.
	// HasMpv: o mpv está no PATH (o front mostra "Abrir no mpv"); OpenMpv
	// abre um caminho ou link nele.
	Inline  *media.Inline
	HasMpv  bool
	OpenMpv func(target string) error
	// Plugins são os plugins da janela (nil = sem plugins)
	Plugins Plugins
}

// StateStore é o arquivo da sessão (internal/state.Store).
type StateStore interface {
	Load() (layout.Saved, error)
	Save(layout.Saved) error
	Remove() error
}

// saveDelay junta mudanças seguidas numa gravação só.
var saveDelay = time.Second

type Workspace struct {
	cellW, cellH int // px da célula do front (último resize), para painéis novos
	o            Options
	out          atomic.Pointer[func([]byte)]

	// themeMu põe em fila Apply e previewTheme: ler w.cfg e pintar as sessões
	// é um passo só, senão uma prévia que leu a config velha pinta por cima
	// da recarregada. Fica por fora de w.mu (pego antes dele).
	themeMu sync.Mutex
	// preview é o tema em prévia (com themeMu): a recarga da config o mantém
	// na tela até a prévia acabar ("" ou uma gravação de tema)
	preview *config.Theme

	mu     sync.Mutex
	lay    *layout.Layout
	sess   map[layout.PaneID]*session.Session
	titles map[layout.PaneID]string
	sizes  map[layout.PaneID][2]int
	next   layout.PaneID
	quit   bool
	winTit string

	prefsQ    chan bridge.ClientMsg // pedidos da tela de preferências
	prefsOnce sync.Once
	cfg       *config.Loaded         // nil = padrões (sem config.toml)
	notice    string                 // aviso de config em vigor ("" = nenhum)
	shDir     string                 // scripts da shell integration (shellDir)
	active    map[layout.PaneID]bool // painéis com aviso de comando longo pendente
	nfail     bool                   // já logou falha de notificação

	winFocus  bool          // a janela tem o foco do teclado
	paneFocus layout.PaneID // painel que recebeu o último FocusIn

	cwds        map[layout.PaneID]string // último cwd conhecido (vale com o shell morto)
	saveT       *time.Timer              // gravação pendente (debounce)
	savePending bool                     // saveT armado e ainda não disparou
	removed     bool                     // o usuário fechou o último painel: não grava mais
	stMu        sync.Mutex               // serializa gravar e apagar o arquivo

	qlMu sync.Mutex // serializa showImage (registro + envio à tela)

	upd         *update.Result // último resultado da verificação de atualizações
	updToast    bool           // aviso de versão nova à espera da primeira tela
	attached    bool           // alguma tela já conectou (Reattach)
	reattaching bool           // Reattach em curso: w.send está descartando
}

// layoutMsg é o controle {t:"layout"} mandado ao front.
type layoutMsg struct {
	T        string                   `json:"t"`
	Layout   layout.Snapshot          `json:"layout"`
	Titles   map[layout.PaneID]string `json:"titles"`
	Activity []layout.PaneID          `json:"activity,omitempty"` // comando longo terminou fora de vista
}

func New(o Options) *Workspace {
	w := &Workspace{o: o, lay: layout.New(), sess: map[layout.PaneID]*session.Session{},
		titles: map[layout.PaneID]string{}, sizes: map[layout.PaneID][2]int{}, winFocus: true,
		cwds: map[layout.PaneID]string{}}
	w.out.Store(&o.Out)
	return w
}

func (w *Workspace) send(b []byte) { (*w.out.Load())(b) }

// SendControl manda à tela uma mensagem de controle (JSON).
func (w *Workspace) SendControl(v any) { w.send(bridge.EncodeControl(v)) }

func (w *Workspace) session(p layout.PaneID) *session.Session {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.sess[p]
}

func (w *Workspace) paneIDs() []layout.PaneID {
	w.mu.Lock()
	defer w.mu.Unlock()
	ids := make([]layout.PaneID, 0, len(w.sess))
	for id := range w.sess {
		ids = append(ids, id)
	}
	return ids
}

// startPane cria a sessão de um painel novo (chamado com w.mu preso: Start
// não chama de volta de forma síncrona).
func (w *Workspace) startPane(dir string, cols, rows int) (layout.PaneID, error) {
	w.next++
	id := w.next
	so := session.Options{
		Cmd: w.o.Cmd, Dir: dir, Cols: cols, Rows: rows, Pane: uint32(id), Out: w.send,
		OnTitle:   func(t string) { w.setTitle(id, t) },
		OnClose:   func() { w.closePane(id) },
		OnCommand: func(exit int, d time.Duration) { w.commandDone(id, exit, d) },
		// a tela está travada aqui: anota em outra goroutine
		OnCwd: func(p string) { go w.noteCwd(id, p) },
		Open:  w.o.Open,
		// senha do glz deste painel (GLAZEMINAL_GLZ)
		GlzToken: rand.Text(),
		CellW:    w.cellW, CellH: w.cellH,
	}
	if w.o.Gfx != nil { // nil *Store numa interface não seria nil
		so.Gfx = w.o.Gfx
	}
	if w.o.Inline != nil {
		so.Inline = w.o.Inline
	}
	so.OpenMpv = w.o.OpenMpv
	if w.o.Media != nil {
		so.ShowImage = func(p string) error { return w.showImage(id, p) }
	}
	if p := w.o.Player; p != nil {
		so.PlayMusic = p.PlayFolder
		so.RadioSearch = p.OpenSearch
		so.PlayVideo = p.PlayVideo
	}
	if pl := w.o.Plugins; pl != nil {
		so.Links = pl.Links
	}
	if c := w.cfg; c != nil {
		if len(so.Cmd) == 0 { // -- cmd da linha de comando tem prioridade
			so.Cmd = c.Config.Shell
			if len(so.Cmd) == 0 {
				so.Cmd = session.DefaultCmd()
			}
			if c.Config.ShellIntegration {
				if d, err := w.shellDir(); err == nil {
					so.Token = rand.Text()
					so.Cmd, so.Env = shellint.Inject(so.Cmd, profileEnv(c.Profile), d, so.Token)
					if !slices.Contains(so.Env, "GLAZEMINAL_TOKEN="+so.Token) {
						so.Token = "" // shell sem integração
					}
				} else {
					log.Printf("glazeminal: shell integration: %v", err)
				}
			}
		}
		if so.Env == nil && len(c.Profile.Env) > 0 {
			so.Env = profileEnv(c.Profile)
		}
		so.Scrollback = c.Config.Scrollback
		p := c.Theme.Palette()
		so.Palette, so.Cursor, so.Blink = &p, cursorStyle(c.Config.Cursor.Style), c.Config.Cursor.Blink
	}
	s, err := session.Start(so)
	if err != nil {
		return 0, err
	}
	w.sess[id] = s
	w.sizes[id] = [2]int{cols, rows}
	w.cwds[id] = dir
	return id, nil
}

// profileEnv é o ambiente do processo com o env do perfil por cima.
func profileEnv(p config.ProfileInfo) []string {
	def := map[string]bool{}
	for _, e := range p.Env {
		def[e[:strings.IndexByte(e, '=')]] = true
	}
	var out []string
	for _, e := range os.Environ() {
		if i := strings.IndexByte(e, '='); i < 0 || !def[e[:i]] {
			out = append(out, e)
		}
	}
	return append(out, p.Env...)
}

// profileCwd é o cwd do perfil ativo se ele for um diretório ("" senão).
// Chamar com w.mu.
func (w *Workspace) profileCwd() string {
	if w.cfg == nil || w.cfg.Profile.Cwd == "" {
		return ""
	}
	if fi, err := os.Stat(w.cfg.Profile.Cwd); err != nil || !fi.IsDir() {
		return ""
	}
	return w.cfg.Profile.Cwd
}

func (w *Workspace) setTitle(id layout.PaneID, t string) {
	w.mu.Lock()
	w.titles[id] = t
	w.mu.Unlock()
	w.publishTo(w.send) // título não entra na sessão salva: não agenda gravação
}

// closePane mata a sessão e tira o painel do layout.
func (w *Workspace) closePane(id layout.PaneID) {
	w.mu.Lock()
	s := w.sess[id]
	if s == nil {
		w.mu.Unlock()
		return
	}
	delete(w.sess, id)
	delete(w.titles, id)
	delete(w.sizes, id)
	delete(w.cwds, id)
	w.lay.Close(id)
	last := len(w.sess) == 0 && !w.quit
	if last {
		w.quit = true
	}
	w.mu.Unlock()
	s.Close()
	if last {
		w.dropState()
		if w.o.OnQuit != nil {
			w.o.OnQuit()
		}
		return
	}
	w.publish()
}

// publish manda o layout, atualiza o título da janela e avisa a troca de
// painel em foco (FocusOut/FocusIn para apps com DECSET 1004).
func (w *Workspace) publish() {
	w.publishTo(w.send)
	w.scheduleSave()
}

func (w *Workspace) publishTo(send func([]byte)) {
	w.mu.Lock()
	var lost, gained *session.Session
	if f := w.lay.Focused(); f != w.paneFocus {
		lost, gained = w.sess[w.paneFocus], w.sess[f]
		w.paneFocus = f
		if !w.winFocus {
			lost, gained = nil, nil
		}
	}
	if w.winFocus {
		delete(w.active, w.lay.Focused())
	}
	msg := layoutMsg{T: "layout", Layout: w.lay.Snapshot(), Titles: map[layout.PaneID]string{}}
	for id := range w.active {
		if _, ok := w.sess[id]; ok {
			msg.Activity = append(msg.Activity, id)
		} else {
			delete(w.active, id)
		}
	}
	slices.Sort(msg.Activity)
	for k, v := range w.titles {
		msg.Titles[k] = v
	}
	title := w.titles[w.lay.Focused()]
	if title == "" {
		title = "Glazeminal"
	}
	changed := title != w.winTit
	w.winTit = title
	w.mu.Unlock()
	if lost != nil {
		lost.Handle(bridge.ClientMsg{T: "focus", In: false})
	}
	if gained != nil {
		gained.Handle(bridge.ClientMsg{T: "focus", In: true})
	}
	send(bridge.EncodeControl(msg))
	if changed && w.o.OnTitle != nil {
		w.o.OnTitle(title)
	}
}

// Handle trata uma mensagem do front.
func (w *Workspace) Handle(m bridge.ClientMsg) {
	switch m.T {
	case "resize":
		w.resize(m)
	case "action":
		w.action(m)
	case "key", "text", "paste":
		w.input(m)
	case "prefs-get", "prefs-set", "keys-set", "profile-op", "theme-preview", "theme-set", "theme-save":
		w.prefsQueue(m) // em ordem, fora do Handle (disco e fc-list)
	case "quicklook-close", "quicklook-open":
		w.quicklookMsg(m)
	case "player-toggle", "player-close", "player-search", "player-play", "player-track", "player-fav",
		"player-next", "player-prev", "player-stop", "player-status", "player-ui", "player-title":
		if w.o.Player != nil {
			w.o.Player.Handle(m)
		}
	case "plugin-cmd", "plugin-allow", "plugin-deny", "plugin-catalog", "plugins-reload", "plugin-api", "plugin-panel-ui":
		if w.o.Plugins != nil {
			go w.pluginMsg(m) // o plugin pode levar até 2 s; recarregar compila
		}
	case "inline-play": // na ordem das mensagens: um ▶ do mini-player logo depois vale
		if w.o.Player != nil {
			w.o.Player.PauseForInline()
		}
	case "inline-tv", "inline-mpv":
		go w.inlineMsg(m) // o mpv sobe fora do Handle
	case "update-check":
		w.checkUpdate()
	case "theme-import", "theme-export":
		go w.themeFile(m) // diálogo modal: fora da fila e do Handle
	case "focus": // foco da janela: vai para o painel em foco
		w.mu.Lock()
		w.winFocus = m.In
		s := w.sess[w.lay.Focused()]
		w.mu.Unlock()
		if s != nil {
			s.Handle(m)
		}
	default: // ack, mouse, scroll, select, copy
		if s := w.session(layout.PaneID(m.Pane)); s != nil {
			s.Handle(m)
		}
	}
}

func (w *Workspace) resize(m bridge.ClientMsg) {
	w.mu.Lock()
	if len(w.sess) == 0 && !w.quit && len(w.lay.Tabs) == 0 {
		if m.CW > 0 && m.CH > 0 {
			w.cellW, w.cellH = int(m.CW+0.5), int(m.CH+0.5)
		}
		if w.restore(m.Cols, m.Rows) {
			w.mu.Unlock()
			w.publish()
			return
		}
		dir := w.o.Dir
		if pc := w.profileCwd(); dir == "" && pc != "" {
			dir = pc
		}
		id, err := w.startPane(dir, m.Cols, m.Rows)
		if err == nil {
			w.lay.NewTab(id)
		}
		w.mu.Unlock()
		if err != nil {
			log.Printf("glazeminal: %v", err)
			w.send(bridge.EncodeControl(map[string]string{"t": "error", "text": err.Error()}))
			return
		}
		w.publish()
		return
	}
	if m.CW > 0 && m.CH > 0 { // painéis novos nascem com o tamanho da célula
		w.cellW, w.cellH = int(m.CW+0.5), int(m.CH+0.5)
	}
	s := w.sess[layout.PaneID(m.Pane)]
	if s != nil && m.Cols > 0 && m.Rows > 0 {
		w.sizes[layout.PaneID(m.Pane)] = [2]int{m.Cols, m.Rows}
	}
	w.mu.Unlock()
	if s != nil {
		s.Handle(m)
	}
}

// input manda teclas/texto ao painel em foco e, com sync na aba, aos outros
// painéis vivos da mesma aba. O foco é o do Go, não o m.Pane: o front pode
// mandar uma tecla antes de receber o layout de uma ação de foco, e a ordem
// das mensagens no WS é a ordem em que o usuário agiu. Painel encerrado só
// fecha com tecla dirigida a ele.
func (w *Workspace) input(m bridge.ClientMsg) {
	w.mu.Lock()
	p := w.lay.Focused()
	m.Pane = uint32(p)
	targets := []*session.Session{}
	if s := w.sess[p]; s != nil {
		targets = append(targets, s)
	}
	if ti := w.lay.TabOf(p); ti >= 0 && w.lay.Tabs[ti].Sync {
		for _, o := range w.lay.Panes(ti) {
			if s := w.sess[o]; o != p && s != nil {
				targets = append(targets, s)
			}
		}
	}
	w.mu.Unlock()
	if len(targets) > 0 && targets[0].Exited() {
		targets = targets[:1] // a tecla só fecha o painel em foco
	}
	for i, s := range targets {
		if i > 0 && s.Exited() {
			continue
		}
		s.Handle(m)
	}
}

func (w *Workspace) action(m bridge.ClientMsg) {
	p := layout.PaneID(m.Pane)
	w.mu.Lock()
	if p == 0 || w.sess[p] == nil {
		p = w.lay.Focused()
	}
	var closeID layout.PaneID
	switch m.Action {
	case "open-config":
		w.mu.Unlock()
		w.openConfig()
		return
	case "new-tab", "split":
		dir, size := w.o.Dir, [2]int{80, 24}
		if s := w.sess[p]; s != nil {
			dir, size = "", w.sizes[p]
			w.mu.Unlock()
			dir = s.Cwd() // fora da trava: lê o PTY
			w.mu.Lock()
		}
		if pc := w.profileCwd(); m.Action == "new-tab" && pc != "" {
			dir = pc // aba nova abre no cwd do perfil; split herda
		}
		id, err := w.startPane(dir, size[0], size[1])
		if err != nil {
			w.mu.Unlock()
			log.Printf("glazeminal: %v", err)
			return
		}
		if m.Action == "new-tab" || w.lay.TabOf(p) < 0 {
			w.lay.NewTab(id)
		} else {
			w.lay.Split(p, layout.Dir(m.Dir), id)
		}
	case "close":
		closeID = p
	case "focus":
		w.lay.Focus(p)
	case "neighbor":
		if n, ok := w.lay.Neighbor(w.lay.Focused(), layout.Side(m.Side)); ok {
			w.lay.Focus(n)
		}
	case "tab":
		w.lay.SelectTab(m.Tab)
	case "tab-next", "tab-prev":
		if n := len(w.lay.Tabs); n > 0 {
			d := 1
			if m.Action == "tab-prev" {
				d = n - 1
			}
			w.lay.SelectTab((w.lay.Active + d) % n)
		}
	case "ratio": // divisor entre pane (1ª folha de A) e target (1ª folha de B)
		if m.Target != 0 {
			w.lay.SetRatioBetween(layout.PaneID(m.Pane), layout.PaneID(m.Target), m.Ratio)
		} else {
			w.lay.SetRatio(p, layout.Dir(m.Dir), m.Ratio)
		}
	case "move":
		w.lay.Move(p, layout.PaneID(m.Target), layout.Side(m.Side))
	case "zoom":
		w.lay.ToggleZoom()
	case "sync":
		w.lay.ToggleSync()
	}
	w.mu.Unlock()
	if closeID != 0 {
		w.closePane(closeID)
		return
	}
	w.publish()
}

func cursorStyle(s string) screen.CursorStyle {
	switch s {
	case "underline":
		return screen.CursorUnderline
	case "bar":
		return screen.CursorBar
	}
	return screen.CursorBlock
}

// configMsg é o controle {t:"config"}: o que o front aplica sozinho.
type configMsg struct {
	T         string                 `json:"t"`
	Font      config.Font            `json:"font"`
	Cursor    config.Cursor          `json:"cursor"`
	Keys      map[string]config.Keys `json:"keys"`
	Selection uint32                 `json:"selection"`
	BG        uint32                 `json:"background"`
	FG        uint32                 `json:"foreground"` // painéis de plugin
	Accent    uint32                 `json:"accent"`
	ANSI      [16]uint32             `json:"ansi"`              // painéis de plugin (--glz-ansi-N)
	Preview   bool                   `json:"preview,omitempty"` // de uma prévia: o front não relê as preferências
	Mpv       bool                   `json:"mpv,omitempty"`     // mpv no PATH: "Abrir no mpv" nos vídeos da saída
}

func (w *Workspace) sendConfig() { w.sendConfigTo(w.send) }

// previewTheme mostra o tema name em todos os painéis sem gravar nada
// (cores que um app definiu ficam). "" volta ao tema da config; nome
// desconhecido não muda nada.
func (w *Workspace) previewTheme(name string) {
	w.previewWith(name, nil)
}

// endPreview esquece a prévia sem repintar: quem chama gravou um tema e a
// recarga da config pinta o novo.
func (w *Workspace) endPreview() {
	w.themeMu.Lock()
	w.preview = nil
	w.themeMu.Unlock()
}

// previewWith é a prévia por nome ou, com c, pelas cores do editor.
func (w *Workspace) previewWith(name string, c *bridge.ThemeColors) {
	w.themeMu.Lock()
	defer w.themeMu.Unlock()
	w.mu.Lock()
	cfg := w.cfg
	ss := make([]*session.Session, 0, len(w.sess))
	for _, s := range w.sess {
		ss = append(ss, s)
	}
	w.mu.Unlock()
	l := config.Loaded{Config: config.Default()}
	if cfg != nil {
		l = *cfg
	} else {
		th, _ := config.Themes("")
		l.Theme = th[l.Config.Theme.Name]
	}
	w.preview = nil
	if c != nil {
		l.Theme = config.Theme{Name: l.Theme.Name, FG: c.FG, BG: c.BG, Cursor: c.Cursor, SelBG: c.Selection, ANSI: c.ANSI}
		t := l.Theme
		w.preview = &t
	} else if name != "" {
		user := ""
		if w.o.ConfigDir != "" {
			user = filepath.Join(w.o.ConfigDir, "themes")
		}
		th, _ := config.Themes(user)
		t, ok := th[strings.ToLower(name)]
		if !ok {
			return
		}
		l.Theme = t
		w.preview = &t
	}
	p := l.Theme.Palette()
	for _, s := range ss {
		s.SetBase(p, cursorStyle(l.Config.Cursor.Style), l.Config.Cursor.Blink)
	}
	w.send(bridge.EncodeControl(configMsg{T: "config", Font: l.Config.Font, Cursor: l.Config.Cursor,
		Keys: l.Config.Keys, Selection: l.Theme.SelBG, BG: l.Theme.BG, FG: l.Theme.FG, Accent: l.Theme.ANSI[4], ANSI: l.Theme.ANSI, Preview: true, Mpv: w.o.HasMpv}))
}

func (w *Workspace) sendConfigTo(send func([]byte)) {
	w.mu.Lock()
	c := w.cfg
	w.mu.Unlock()
	if c == nil {
		return
	}
	send(bridge.EncodeControl(configMsg{T: "config", Font: c.Config.Font, Cursor: c.Config.Cursor,
		Keys: c.Config.Keys, Selection: c.Theme.SelBG, BG: c.Theme.BG, FG: c.Theme.FG, Accent: c.Theme.ANSI[4], ANSI: c.Theme.ANSI, Mpv: w.o.HasMpv}))
}

// Apply troca a config: tema e cursor em todos os painéis (cores que um
// app definiu ficam), shell e scrollback para os painéis novos, e manda ao
// front fonte, cursor e atalhos.
func (w *Workspace) Apply(l config.Loaded) {
	w.themeMu.Lock()
	defer w.themeMu.Unlock()
	w.mu.Lock()
	w.cfg = &l
	ss := make([]*session.Session, 0, len(w.sess))
	for _, s := range w.sess {
		ss = append(ss, s)
	}
	w.mu.Unlock()
	th := l.Theme         // w.cfg aponta para l: não mexer nele
	if w.preview != nil { // prévia aberta: a config nova vale, o tema da prévia fica
		th = *w.preview
	}
	p := th.Palette()
	for _, s := range ss {
		s.SetBase(p, cursorStyle(l.Config.Cursor.Style), l.Config.Cursor.Blink)
	}
	w.send(bridge.EncodeControl(configMsg{T: "config", Font: l.Config.Font, Cursor: l.Config.Cursor,
		Keys: l.Config.Keys, Selection: th.SelBG, BG: th.BG, FG: th.FG, Accent: th.ANSI[4], ANSI: th.ANSI, Mpv: w.o.HasMpv}))
}

// Notice mostra (ou, com "", esconde) o aviso de config na janela.
func (w *Workspace) Notice(text string) {
	w.mu.Lock()
	w.notice = text
	w.mu.Unlock()
	w.send(bridge.EncodeControl(map[string]string{"t": "notice", "text": text}))
}

// Reattach liga um front novo (recarga da página) às mesmas sessões. O
// layout vai antes: o front descarta frames de painéis que ainda não
// conhece, e só depois as sessões reenviam a tela inteira. Um frame antigo
// que escape antes do layout é descartado e coberto pelo reenvio.
func (w *Workspace) Reattach(out func([]byte)) {
	// Enquanto config, aviso e layout vão direto ao front novo, o que sair
	// por w.send é descartado. Cada sessão troca a saída para o front novo
	// e invalida a tela de uma vez (session.Reattach), então nenhum delta
	// chega antes do frame cheio nem antes do layout.
	discard := func([]byte) {}
	w.out.Store(&discard)
	w.mu.Lock()
	w.reattaching = true // resultado de atualização que chegar agora espera o fim
	w.mu.Unlock()
	w.sendConfigTo(out)
	w.mu.Lock()
	n := w.notice
	w.mu.Unlock()
	if n != "" {
		out(bridge.EncodeControl(map[string]string{"t": "notice", "text": n}))
	}
	w.publishTo(out)
	w.mu.Lock()
	ss := make([]*session.Session, 0, len(w.sess))
	for _, s := range w.sess {
		ss = append(ss, s)
	}
	w.mu.Unlock()
	for _, s := range ss {
		s.Reattach(out)
	}
	if reattachHook != nil {
		reattachHook()
	}
	w.out.Store(&out)
	if w.o.Player != nil {
		w.o.Player.Reattach() // o <audio> novo nasce mudo: o player para
	}
	if w.o.Plugins != nil {
		w.o.Plugins.Publish() // comandos e pedidos de permissão para o front novo
	}
	// por último: o resultado de atualização que chegou durante a troca
	// (saída descartada) também vai
	w.mu.Lock()
	w.reattaching = false
	w.resendUpdate(out)
	w.mu.Unlock()
}

// reattachHook roda no fim do Reattach, com a saída ainda descartada (teste)
var reattachHook func()

// commandDone avisa (notificação + marca na aba) quando um comando longo
// termina num painel sem foco ou com a janela sem foco.
func (w *Workspace) commandDone(id layout.PaneID, exit int, d time.Duration) {
	w.mu.Lock()
	after := 0
	if w.cfg != nil {
		after = w.cfg.Config.NotifyAfter
	}
	_, alive := w.sess[id]
	hidden := id != w.lay.Focused() || !w.winFocus
	if !alive || after <= 0 || d < time.Duration(after)*time.Second || !hidden {
		w.mu.Unlock()
		return
	}
	if w.active == nil {
		w.active = map[layout.PaneID]bool{}
	}
	w.active[id] = true
	title := w.titles[id]
	if title == "" {
		title = fmt.Sprintf("Painel %d", id)
	}
	notify := w.o.Notify
	w.mu.Unlock()
	if notify != nil {
		body := fmt.Sprintf("%s — %s, saída %d", title, d.Round(time.Second), exit)
		if err := notify("Comando terminou", body); err != nil {
			w.mu.Lock()
			first := !w.nfail
			w.nfail = true
			w.mu.Unlock()
			if first {
				log.Printf("glazeminal: notificação: %v", err)
			}
		}
	}
	w.publish()
}

// shellDir instala os scripts da shell integration uma vez por processo
// (chamado com w.mu preso).
func (w *Workspace) shellDir() (string, error) {
	if w.shDir != "" {
		// a limpeza do /tmp pode ter apagado os scripts numa sessão longa
		if _, err := os.Stat(w.shDir); err == nil {
			return w.shDir, nil
		}
		w.shDir = ""
	}
	d, err := os.MkdirTemp("", "glazeminal-shell-*")
	if err != nil {
		return "", err
	}
	if err := shellint.Install(d); err != nil {
		os.RemoveAll(d)
		return "", err
	}
	w.shDir = d
	return d, nil
}

// Close encerra todas as sessões.
func (w *Workspace) Close() {
	w.mu.Lock()
	if w.saveT != nil {
		w.saveT.Stop()
	}
	w.mu.Unlock()
	w.saveNow() // antes de matar as sessões: o cwd vem do /proc dos shells
	w.mu.Lock()
	if w.shDir != "" {
		defer os.RemoveAll(w.shDir)
	}
	ss := w.sess
	w.sess = map[layout.PaneID]*session.Session{}
	w.quit = true
	w.mu.Unlock()
	for _, s := range ss {
		s.Close()
	}
}

// inlineTarget devolve o caminho ou link de uma posição de mídia da saída a
// partir da chave do front (media.Inline, yt:<id>:<s> ou url:<link>).
func (w *Workspace) inlineTarget(key string) (string, bool) {
	switch {
	case strings.HasPrefix(key, "yt:"):
		id, _, _ := strings.Cut(strings.TrimPrefix(key, "yt:"), ":")
		return "https://youtu.be/" + id, id != ""
	case strings.HasPrefix(key, "url:"):
		u := strings.TrimPrefix(key, "url:")
		return u, strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")
	case w.o.Inline != nil:
		k, _, _ := strings.Cut(key, "#") // <chave>#<nome>
		return w.o.Inline.Path(k)
	}
	return "", false
}

// inlineMsg: play num vídeo/áudio da saída (pausa o mini-player), ⇱ para a
// TV e Abrir no mpv.
func (w *Workspace) inlineMsg(m bridge.ClientMsg) {
	p := w.o.Player
	target, ok := w.inlineTarget(m.Text)
	if !ok { // a janela guarda as últimas 256: item velho do histórico
		w.send(bridge.EncodeControl(map[string]any{"t": "toast", "text": "Este item não está mais disponível (a janela guarda os 256 últimos)"}))
		return
	}
	if k, _, _ := strings.Cut(m.Text, "#"); m.T == "inline-tv" && w.o.Inline != nil {
		if kind, known := w.o.Inline.Kind(k); known && kind != "video" {
			return // só vídeo vai para a TV
		}
	}
	var err error
	switch {
	case m.T == "inline-tv" && p != nil:
		err = p.PlayVideoAt(target, min(max(m.At, 0), 7*24*3600))
	case m.T == "inline-mpv" && w.o.OpenMpv != nil:
		err = w.o.OpenMpv(target)
	}
	if err != nil {
		w.send(bridge.EncodeControl(map[string]any{"t": "toast", "text": "Não foi possível abrir: " + err.Error()}))
	}
}
