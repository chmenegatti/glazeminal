package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/chmenegatti/glazeminal/internal/catalog"
	"github.com/chmenegatti/glazeminal/internal/hints"
	"github.com/fsnotify/fsnotify"
)

// Tempo máximo de cada chamada ao plugin.
const (
	LinksTimeout   = 100 * time.Millisecond
	CommandTimeout = 2 * time.Second
)

// Limites da resposta de links: resposta maior é descartada inteira; além
// de MaxLinks trechos, o resto é ignorado.
const (
	MaxLinksOutput = 256 << 10
	MaxLinks       = 512
)

// Options configura o Manager de uma janela.
type Options struct {
	Dir       string // pasta dos plugins (uma subpasta por plugin)
	StatePath string // plugins.json (permissões)
	CacheDir  string // cache de compilação do wazero
	Version   string // versão do Glazeminal (min_glazeminal)
	Send      func(any)
	Config    map[string]map[string]string // [plugin.<nome>]
	DataDir   string                       // dados dos plugins (storage)
	Catalog   fs.FS                        // plugins que vêm no Glazeminal (nil = nenhum)
	// OnLoad roda depois de cada carga (os painéis consultam os links de novo)
	OnLoad func()
}

// Pending é um plugin esperando o usuário permitir.
type Pending struct {
	Name    string   `json:"name"`
	Version string   `json:"version"`
	SHA     string   `json:"sha"`
	Perms   []string `json:"perms"`
}

// CommandRef é um comando de plugin para a paleta.
type CommandRef struct {
	Plugin string `json:"plugin"`
	ID     string `json:"id"`
	Title  string `json:"title"`
}

// Manager carrega os plugins permitidos e os chama.
type Manager struct {
	o       Options
	catalog []catalog.Entry
	catErr  string // catálogo embutido ilegível
	consent ConsentStore
	rt      *runtime
	loadMu  sync.Mutex // uma carga por vez: a última pedida lê a config mais nova
	uiMu    sync.Mutex // plugin-panels.json

	mu      sync.Mutex
	cfg     map[string]map[string]string
	ready   []*plugin // em ordem de nome: o primeiro ganha em sobreposição
	pending []Pending
	errs    []string
	denied  map[string]bool
	selfOp  time.Time // última instalação pela paleta: a vigia ignora o eco
	noPanel string    // painéis desligados (motivo): a janela não tem a guarda de navegação
	loaded  bool      // já houve um Load: config nova recarrega
}

// New cria o Manager; nada carrega até Load.
func New(o Options) *Manager {
	m := &Manager{o: o, consent: ConsentStore{Path: o.StatePath}, rt: newRuntime(o.CacheDir),
		cfg: o.Config, denied: map[string]bool{}}
	if es, err := catalog.List(o.Catalog); err != nil {
		m.catErr = err.Error()
	} else {
		m.catalog = es
	}
	return m
}

// Load (re)carrega todos os plugins da pasta e publica o estado. Recarregar
// limpa os "Agora não" e os plugins com erro.
func (m *Manager) Load() {
	m.mu.Lock()
	m.denied = map[string]bool{}
	m.mu.Unlock()
	m.load()
}

func (m *Manager) load() {
	m.loadMu.Lock()
	defer m.loadMu.Unlock()
	m.mu.Lock()
	m.loaded = true
	cfg, denied := m.cfg, maps(m.denied)
	m.mu.Unlock()

	grants := m.consent.Load()
	var ready []*plugin
	var pending []Pending
	var errs []string
	ents, _ := os.ReadDir(m.o.Dir)
	for _, e := range ents {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") { // .x.tmp, .x.old: instalação em curso
			continue
		}
		dir := filepath.Join(m.o.Dir, e.Name())
		man, err := ReadManifest(dir, m.o.Version)
		if err != nil {
			errs = append(errs, e.Name()+": "+err.Error())
			continue
		}
		code, panel, sha, err := ReadFiles(dir, man)
		if err != nil {
			errs = append(errs, man.Name+": "+err.Error())
			continue
		}
		g, ok := grants[man.Name]
		if !Granted(g, ok, sha, man.Permissions) {
			if !denied[man.Name] {
				pending = append(pending, Pending{Name: man.Name, Version: man.Version, SHA: sha, Perms: orEmpty(man.Permissions)})
			}
			continue
		}
		p := &plugin{man: man, noWasm: true}
		if code != nil {
			if p, err = m.rt.start(man, code, cfg[man.Name]); err != nil {
				errs = append(errs, man.Name+": "+err.Error())
				continue
			}
		}
		p.panel, p.token = panel, newToken()
		ready = append(ready, p)
	}
	sort.Slice(ready, func(i, j int) bool { return ready[i].man.Name < ready[j].man.Name })

	m.mu.Lock()
	old := m.ready
	m.ready, m.pending, m.errs = ready, pending, errs
	m.mu.Unlock()
	for _, p := range old {
		p.close()
	}
	m.Publish()
	if m.o.OnLoad != nil {
		m.o.OnLoad()
	}
}

func maps(in map[string]bool) map[string]bool {
	out := make(map[string]bool, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// SetConfig troca a config dos plugins; se mudou depois do primeiro Load,
// recarrega.
func (m *Manager) SetConfig(cfg map[string]map[string]string) {
	m.mu.Lock()
	same := equalCfg(m.cfg, cfg)
	m.cfg = cfg
	loaded := m.loaded
	m.mu.Unlock()
	if loaded && !same {
		m.load()
	}
}

func equalCfg(a, b map[string]map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		vb, ok := b[k]
		if !ok || len(va) != len(vb) {
			return false
		}
		for kk, v := range va {
			if w, ok := vb[kk]; !ok || w != v {
				return false
			}
		}
	}
	return true
}

// DisablePanels desliga os painéis de plugin (rota 404, fora da paleta):
// sem a guarda de navegação, um painel poderia mandar dados para fora.
func (m *Manager) DisablePanels(why string) {
	m.mu.Lock()
	m.noPanel = why
	m.mu.Unlock()
	m.Publish()
}

// Publish manda ao front a lista de comandos, os pendentes e os erros.
func (m *Manager) Publish() {
	ui := m.readPanelUI()
	acts := catalog.Actions(m.catalog, m.o.Dir) // lê a pasta: fora do lock
	m.mu.Lock()
	cmds := []CommandRef{}
	panels := []PanelRef{}
	for _, p := range m.ready {
		for _, c := range p.man.Commands {
			cmds = append(cmds, CommandRef{Plugin: p.man.Name, ID: c.ID, Title: c.Title})
		}
		if r := panelRef(p, ui); r != nil && m.noPanel == "" {
			panels = append(panels, *r)
		}
	}
	errs := append([]string{}, m.errs...)
	if m.catErr != "" {
		errs = append(errs, m.catErr)
	}
	if m.noPanel != "" {
		errs = append(errs, "painéis de plugin desligados: "+m.noPanel)
	}
	msg := map[string]any{"t": "plugins", "commands": cmds, "panels": panels,
		"pending": append([]Pending{}, m.pending...), "errors": errs, "catalog": acts}
	m.mu.Unlock()
	if m.o.Send != nil {
		m.o.Send(msg)
	}
}

// CatalogOp instala ("install"), atualiza ("update") ou desinstala
// ("remove") o plugin name do catálogo e recarrega; devolve o aviso.
// Desinstalar apaga a permissão, mas não os dados do plugin.
func (m *Manager) CatalogOp(kind, name string) (string, error) {
	var err error
	var done string
	switch kind {
	case "install", "update":
		err = catalog.Install(m.o.Catalog, m.o.Dir, name)
		done = map[string]string{"install": "instalado", "update": "atualizado"}[kind]
	case "remove":
		if err = catalog.Remove(m.o.Dir, name); err == nil {
			err = m.consent.Remove(name)
		}
		done = "desinstalado"
	default:
		return "", fmt.Errorf("operação de catálogo desconhecida: %q", kind)
	}
	if err != nil {
		return "", err
	}
	m.mu.Lock()
	m.selfOp = time.Now()
	m.mu.Unlock()
	m.load()
	return "Plugin " + name + " " + done, nil
}

// Allow grava a permissão do plugin pendente name (com o .wasm sha) e o
// carrega.
func (m *Manager) Allow(name, sha string) error {
	m.mu.Lock()
	i := slices.IndexFunc(m.pending, func(p Pending) bool { return p.Name == name && p.SHA == sha })
	var p Pending
	if i >= 0 {
		p = m.pending[i]
	}
	m.mu.Unlock()
	if i < 0 {
		return fmt.Errorf("%s: nada para permitir", name)
	}
	if err := m.consent.Allow(name, Grant{SHA: sha, Perms: p.Perms}); err != nil {
		return err
	}
	m.load()
	return nil
}

// Deny esconde o pedido de name até recarregar.
func (m *Manager) Deny(name string) {
	m.mu.Lock()
	m.denied[name] = true
	m.pending = slices.DeleteFunc(m.pending, func(p Pending) bool { return p.Name == name })
	m.mu.Unlock()
	m.Publish()
}

// Links pergunta aos plugins de links pelos trechos das linhas (uma runa
// por coluna). Só http, https e mailto; em sobreposição fica o primeiro.
func (m *Manager) Links(rows []string) []hints.Hint {
	m.mu.Lock()
	ps := slices.Clone(m.ready)
	m.mu.Unlock()
	var out []hints.Hint
	var in []byte
	width := make([]int, len(rows)) // colunas de cada linha
	for i, r := range rows {
		width[i] = utf8.RuneCountInString(r)
	}
	taken := map[int][]bool{} // colunas já com trecho, por linha
	for _, p := range ps {
		if !p.man.Links {
			continue
		}
		if in == nil {
			in, _ = json.Marshal(map[string][]string{"rows": rows})
		}
		b, err := p.call("links", in, LinksTimeout)
		if err != nil {
			m.failed(p, err, true)
			continue
		}
		if len(b) > MaxLinksOutput {
			continue
		}
		var res struct {
			Links []struct {
				Row, Col, Len int
				URL           string
			} `json:"links"`
		}
		if json.Unmarshal(b, &res) != nil {
			continue
		}
		for _, l := range res.Links {
			if len(out) >= MaxLinks {
				break
			}
			if l.Row < 0 || l.Row >= len(rows) || l.Col < 0 || l.Len <= 0 || l.Len > width[l.Row]-l.Col || !okScheme(l.URL) {
				continue
			}
			t := taken[l.Row]
			if t == nil {
				t = make([]bool, width[l.Row])
				taken[l.Row] = t
			}
			if slices.Contains(t[l.Col:l.Col+l.Len], true) {
				continue
			}
			for i := l.Col; i < l.Col+l.Len; i++ {
				t[i] = true
			}
			out = append(out, hints.Hint{Row: l.Row, Col: l.Col, Len: l.Len, Text: l.URL, Kind: "url"})
		}
	}
	return out
}

func okScheme(u string) bool {
	l := strings.ToLower(u)
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://") || strings.HasPrefix(l, "mailto:")
}

// RunResult é a resposta de um comando de plugin.
type RunResult struct {
	Copy, Toast string
	Panel       json.RawMessage // abre o painel com estes dados (só com [panel] e ui.panel)
}

// Run executa o comando id do plugin name. sel só é chamada se o plugin tem
// pane.read; o erro já vem como "<plugin>: <motivo>".
func (m *Manager) Run(name, id string, sel func() string) (RunResult, error) {
	m.mu.Lock()
	i := slices.IndexFunc(m.ready, func(p *plugin) bool { return p.man.Name == name })
	var p *plugin
	if i >= 0 {
		p = m.ready[i]
	}
	m.mu.Unlock()
	if p == nil || !slices.ContainsFunc(p.man.Commands, func(c Command) bool { return c.ID == id }) {
		return RunResult{}, fmt.Errorf("%s: comando %q não existe", name, id)
	}
	selection := ""
	if sel != nil && slices.Contains(p.man.Permissions, PermPaneRead) {
		selection = sel()
	}
	in, _ := json.Marshal(map[string]string{"id": id, "selection": selection})
	b, err := p.call("command", in, CommandTimeout)
	if err != nil {
		return RunResult{}, fmt.Errorf("%s: %v", name, m.recover(p, err))
	}
	var res struct {
		Copy  string          `json:"copy"`
		Toast string          `json:"toast"`
		Panel json.RawMessage `json:"panel"`
	}
	if err := json.Unmarshal(b, &res); err != nil {
		return RunResult{}, fmt.Errorf("%s: resposta inválida", name)
	}
	r := RunResult{Copy: clip(res.Copy, MaxCopyBytes), Toast: clipRunes(res.Toast, MaxToastRunes)}
	if p.man.Panel != nil && slices.Contains(p.man.Permissions, PermUIPanel) && len(res.Panel) > 0 &&
		string(res.Panel) != "null" && len(res.Panel) <= MaxAPIBytes {
		r.Panel = res.Panel
	}
	return r, nil
}

// recover: erro fatal numa chamada do usuário (comando, painel) reinicia o
// plugin em vez de desligá-lo; devolve o erro a mostrar.
func (m *Manager) recover(p *plugin, err error) error {
	var fe *fatalError
	if !errors.As(err, &fe) || p.noWasm {
		return err
	}
	if rerr := p.restart(); rerr != nil {
		m.failed(p, err, false)
		return err
	}
	return fmt.Errorf("%v (o plugin foi reiniciado)", err)
}

// failed: erro fatal (tempo, memória, módulo fechado) desliga o plugin até
// recarregar; com notify, avisa uma vez.
func (m *Manager) failed(p *plugin, err error, notify bool) {
	var fe *fatalError
	if !errors.As(err, &fe) {
		return
	}
	if p.markBroken() && notify && m.o.Send != nil {
		m.o.Send(map[string]any{"t": "toast", "text": p.man.Name + ": " + err.Error()})
	}
}

// Watch observa o plugins.json (permissão dada em outra janela carrega
// aqui) e a pasta dos plugins (instalado ou removido em outra janela ou à
// mão: recarrega, uma vez por rajada de mudanças).
func (m *Manager) Watch(ctx context.Context) {
	dir := filepath.Dir(m.o.StatePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return
	}
	defer w.Close()
	if err := w.Add(dir); err != nil {
		log.Printf("glazeminal: plugins: %v", err)
		return
	}
	plugDir := filepath.Clean(m.o.Dir)
	if m.o.Dir != "" && os.MkdirAll(plugDir, 0o755) == nil {
		if err := w.Add(plugDir); err != nil {
			log.Printf("glazeminal: plugins: %v", err)
		}
	}
	reload := time.NewTimer(time.Hour)
	reload.Stop()
	defer reload.Stop()
	base := filepath.Base(m.o.StatePath)
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-w.Events:
			if !ok {
				return
			}
			name := filepath.Base(ev.Name)
			switch {
			case filepath.Dir(ev.Name) == plugDir:
				// .x.tmp e .x.old: instalação em curso; o rename final avisa
				if !strings.HasPrefix(name, ".") && ev.Op&(fsnotify.Create|fsnotify.Remove|fsnotify.Rename) != 0 {
					reload.Reset(300 * time.Millisecond)
				}
			case name == base && ev.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Rename) != 0:
				m.grantedElsewhere()
			}
		case <-reload.C:
			// eco da própria instalação (CatalogOp já recarregou)
			m.mu.Lock()
			echo := time.Since(m.selfOp) < time.Second
			m.mu.Unlock()
			if !echo {
				m.load()
			}
		case <-w.Errors:
		}
	}
}

// grantedElsewhere recarrega se algum pendente foi permitido em outra janela.
func (m *Manager) grantedElsewhere() {
	grants := m.consent.Load()
	m.mu.Lock()
	hit := slices.ContainsFunc(m.pending, func(p Pending) bool {
		g, ok := grants[p.Name]
		return Granted(g, ok, p.SHA, p.Perms)
	})
	m.mu.Unlock()
	if hit {
		m.load()
	}
}

// Close fecha todas as instâncias.
func (m *Manager) Close() {
	m.mu.Lock()
	old := m.ready
	m.ready = nil
	m.mu.Unlock()
	for _, p := range old {
		p.close()
	}
}

// Dir é a pasta dos plugins: $XDG_DATA_HOME/glazeminal/plugins
// (~/.local/share/glazeminal/plugins).
func Dir() string { return xdg("XDG_DATA_HOME", ".local/share", "plugins") }

// CacheDir guarda o código compilado dos plugins:
// $XDG_CACHE_HOME/glazeminal/wasm (~/.cache/glazeminal/wasm).
func CacheDir() string { return xdg("XDG_CACHE_HOME", ".cache", "wasm") }

func xdg(env, fallback, sub string) string {
	base := os.Getenv(env)
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, fallback)
	}
	return filepath.Join(base, "glazeminal", sub)
}
