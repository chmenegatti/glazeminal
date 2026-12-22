package workspace

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/config"
	"github.com/chmenegatti/glazeminal/internal/input"
	"github.com/chmenegatti/glazeminal/internal/layout"
	"github.com/chmenegatti/glazeminal/internal/shellint"
)

type sink struct {
	mu      sync.Mutex
	layouts []layoutMsg
	panes   map[uint32]int
}

func (k *sink) out(b []byte) {
	k.mu.Lock()
	defer k.mu.Unlock()
	switch b[0] {
	case 'F':
		k.panes[binary.LittleEndian.Uint32(b[2:])]++
	case 'C':
		var m layoutMsg
		if json.Unmarshal(b[1:], &m) == nil && m.T == "layout" {
			k.layouts = append(k.layouts, m)
		}
	}
}

func (k *sink) last() layoutMsg {
	k.mu.Lock()
	defer k.mu.Unlock()
	if len(k.layouts) == 0 {
		return layoutMsg{}
	}
	return k.layouts[len(k.layouts)-1]
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout esperando %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func newWS(t *testing.T, cmd ...string) (*Workspace, *sink, *int) {
	t.Helper()
	k := &sink{panes: map[uint32]int{}}
	quits := new(int)
	var mu sync.Mutex
	w := New(Options{Cmd: cmd, Dir: "/", Out: k.out, OnQuit: func() { mu.Lock(); *quits++; mu.Unlock() }})
	t.Cleanup(w.Close)
	// acks contínuos para os frames não travarem
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	go func() {
		for {
			select {
			case <-stop:
				return
			case <-time.After(20 * time.Millisecond):
				for _, p := range w.paneIDs() {
					w.Handle(bridge.ClientMsg{T: "ack", Pane: uint32(p), N: 2})
				}
			}
		}
	}()
	return w, k, quits
}

func act(w *Workspace, a string, pane uint32, f func(*bridge.ClientMsg)) {
	m := bridge.ClientMsg{T: "action", Action: a, Pane: pane}
	if f != nil {
		f(&m)
	}
	w.Handle(m)
}

func TestFirstResizeCreatesTab(t *testing.T) {
	w, k, _ := newWS(t, "sh")
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "layout", func() bool { return len(k.last().Layout.Tabs) == 1 })
	if got := k.last().Layout.Tabs[0].Root.Pane; got != 1 {
		t.Fatalf("primeiro painel = %d", got)
	}
}

func TestSplitInheritsCwd(t *testing.T) {
	w, k, _ := newWS(t, "sh")
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	w.Handle(bridge.ClientMsg{T: "text", Pane: 1, Text: "cd /usr\r"})
	waitFor(t, "cd", func() bool { return w.session(1).Cwd() == "/usr" })
	act(w, "split", 1, func(m *bridge.ClientMsg) { m.Dir = uint8(layout.Horizontal) })
	waitFor(t, "painel 2", func() bool { return w.session(2) != nil })
	if got := w.session(2).Cwd(); got != "/usr" {
		t.Fatalf("cwd do novo painel = %q", got)
	}
	if l := k.last().Layout; l.Tabs[0].Focus != 2 || l.Tabs[0].Root.A == nil {
		t.Fatalf("layout = %+v", l)
	}
}

func TestExitInBackgroundPane(t *testing.T) {
	w, k, quits := newWS(t, "sh")
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "split", 1, nil)
	waitFor(t, "painel 2", func() bool { return w.session(2) != nil })
	w.Handle(bridge.ClientMsg{T: "text", Pane: 2, Text: "exit 3\r"}) // foco no 2
	act(w, "focus", 1, nil)
	waitFor(t, "fim do 2", func() bool { return strings.Contains(w.session(2).Dump(), "código 3") })
	if strings.Contains(w.session(1).Dump(), "código") {
		t.Fatal("o painel 1 não terminou")
	}
	w.Handle(bridge.ClientMsg{T: "text", Pane: 1, Text: "x"}) // tecla no 1 não fecha nada
	act(w, "focus", 2, nil)
	w.Handle(bridge.ClientMsg{T: "key", Pane: 2, Key: &input.Key{Code: "KeyA", Key: "a", Text: "a", Kind: input.Press}})
	waitFor(t, "layout só com o 1", func() bool {
		l := k.last().Layout
		return len(l.Tabs) == 1 && l.Tabs[0].Root.Pane == 1
	})
	if *quits != 0 {
		t.Fatal("não deveria sair")
	}
}

func TestSyncInputGoesToTabOnly(t *testing.T) {
	w, _, _ := newWS(t, "cat")
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "split", 1, nil) // painel 2, mesma aba
	act(w, "new-tab", 0, nil)
	waitFor(t, "painel 3", func() bool { return w.session(3) != nil })
	act(w, "tab", 0, func(m *bridge.ClientMsg) { m.Tab = 0 })
	act(w, "sync", 0, nil)
	w.Handle(bridge.ClientMsg{T: "paste", Pane: 1, Text: "echo x"})
	for _, p := range []uint32{1, 2} {
		waitFor(t, "paste no painel", func() bool { return strings.Contains(w.session(layout.PaneID(p)).Dump(), "echo x") })
	}
	w.Handle(bridge.ClientMsg{T: "key", Pane: 1, Key: &input.Key{Code: "KeyC", Key: "c", Mods: input.Ctrl, Kind: input.Press}})
	for _, p := range []uint32{1, 2} {
		waitFor(t, "Ctrl+C no painel", func() bool { return strings.Contains(w.session(layout.PaneID(p)).Dump(), "código") })
	}
	if d := w.session(3).Dump(); strings.Contains(d, "echo x") || strings.Contains(d, "código") {
		t.Fatalf("a outra aba recebeu input:\n%s", d)
	}
	// painéis mortos: o sync pula; só a tecla no próprio painel (em foco) o fecha
	act(w, "focus", 1, nil)
	w.Handle(bridge.ClientMsg{T: "paste", Pane: 1, Text: "de novo"})
	waitFor(t, "painel 1 fechado", func() bool { return w.session(1) == nil })
	if w.session(2) == nil {
		t.Fatal("o sync não deveria fechar o painel 2")
	}
}

func TestCloseLastQuits(t *testing.T) {
	w, _, quits := newWS(t, "sh")
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "close", 1, nil)
	waitFor(t, "OnQuit", func() bool { return *quits == 1 })
	act(w, "close", 1, nil)
	time.Sleep(50 * time.Millisecond)
	if *quits != 1 {
		t.Fatalf("OnQuit chamado %d vezes", *quits)
	}
}

func TestFramesCarryPane(t *testing.T) {
	w, k, _ := newWS(t, "sh")
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "split", 1, nil)
	waitFor(t, "frames dos dois", func() bool {
		k.mu.Lock()
		defer k.mu.Unlock()
		return k.panes[1] > 0 && k.panes[2] > 0
	})
}

// O front pode mandar uma tecla com o pane antigo logo depois de uma ação de
// foco (o layout novo ainda não chegou). O Go é a fonte do foco.
func TestKeysFollowGoFocus(t *testing.T) {
	w, _, _ := newWS(t, "cat")
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "split", 1, nil) // foco no 2
	waitFor(t, "painel 2", func() bool { return w.session(2) != nil })
	act(w, "neighbor", 2, func(m *bridge.ClientMsg) { m.Side = uint8(layout.Left) })
	w.Handle(bridge.ClientMsg{T: "text", Pane: 2, Text: "para-o-um"})
	waitFor(t, "texto no 1", func() bool { return strings.Contains(w.session(1).Dump(), "para-o-um") })
	if strings.Contains(w.session(2).Dump(), "para-o-um") {
		t.Fatal("texto foi para o painel antigo")
	}
}

// Recarga da página: o front novo só desenha painéis que conhece, então o
// layout tem que chegar antes dos frames completos de cada painel.
func TestReattachSendsLayoutFirst(t *testing.T) {
	w, _, _ := newWS(t, "sh")
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	for p := uint32(1); p < 6; p++ {
		act(w, "split", p, nil)
	}
	waitFor(t, "painel 6", func() bool { return w.session(6) != nil })
	time.Sleep(200 * time.Millisecond)
	for range 200 {
		var mu sync.Mutex
		var kinds []byte
		w.Reattach(func(b []byte) { mu.Lock(); kinds = append(kinds, b[0]); mu.Unlock() })
		for _, p := range w.paneIDs() {
			w.Handle(bridge.ClientMsg{T: "ack", Pane: uint32(p), N: 2})
		}
		time.Sleep(5 * time.Millisecond)
		mu.Lock()
		if len(kinds) == 0 || kinds[0] != 'C' {
			mu.Unlock()
			t.Fatalf("primeira mensagem depois do Reattach: %q", kinds)
		}
		mu.Unlock()
	}
}

// Com sync, a tecla que fecha o painel em foco (processo encerrado) não pode
// ir para os outros painéis: um Enter ali executaria o que está digitado.
func TestSyncCloseKeyNotFannedOut(t *testing.T) {
	w, _, _ := newWS(t, "cat")
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "split", 1, nil)
	waitFor(t, "painel 2", func() bool { return w.session(2) != nil })
	act(w, "focus", 1, nil)
	w.Handle(bridge.ClientMsg{T: "key", Pane: 1, Key: &input.Key{Code: "KeyC", Key: "c", Mods: input.Ctrl, Kind: input.Press}})
	waitFor(t, "fim do 1", func() bool { return strings.Contains(w.session(1).Dump(), "código") })
	act(w, "sync", 0, nil)
	w.Handle(bridge.ClientMsg{T: "text", Pane: 1, Text: "vazou"})
	waitFor(t, "painel 1 fechado", func() bool { return w.session(1) == nil })
	time.Sleep(100 * time.Millisecond)
	if strings.Contains(w.session(2).Dump(), "vazou") {
		t.Fatal("a tecla de fechar foi para o painel 2")
	}
}

// Trocar o painel em foco avisa as aplicações com focus reporting (DECSET
// 1004): FocusOut no que perdeu, FocusIn no que ganhou.
func TestPaneFocusChangeReportsFocus(t *testing.T) {
	w, _, _ := newWS(t, "sh", "-c", `printf '\033[?1004h'; exec cat -v`)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	time.Sleep(200 * time.Millisecond)
	act(w, "split", 1, nil) // foco vai para o 2
	waitFor(t, "FocusOut no 1", func() bool { return strings.Contains(w.session(1).Dump(), "^[[O") })
	time.Sleep(200 * time.Millisecond)
	act(w, "focus", 1, nil)
	waitFor(t, "FocusIn no 1", func() bool { return strings.Contains(w.session(1).Dump(), "^[[I") })
	waitFor(t, "FocusOut no 2", func() bool { return strings.Contains(w.session(2).Dump(), "^[[O") })
	// janela sem foco: troca de painel não manda FocusIn (conta só os que
	// chegam depois; o painel 2 pode ter recebido um no split, se já tinha
	// ligado o modo 1004 a tempo)
	w.Handle(bridge.ClientMsg{T: "focus", In: false})
	time.Sleep(100 * time.Millisecond)
	before := strings.Count(w.session(2).Dump(), "^[[I")
	act(w, "focus", 2, nil)
	time.Sleep(200 * time.Millisecond)
	if strings.Count(w.session(2).Dump(), "^[[I") != before {
		t.Fatal("FocusIn com a janela sem foco")
	}
}

func dracula(t *testing.T) config.Loaded {
	t.Helper()
	th, _ := config.Themes("")
	c := config.Default()
	c.Theme.Name = "dracula"
	return config.Loaded{Config: c, Theme: th["dracula"]}
}

// frameBG lê o BG da paleta de um frame v2 que traz paleta (0 se não traz).
func frameBG(b []byte) (uint32, bool) {
	if b[0] != 'F' || b[19]&1 == 0 {
		return 0, false
	}
	return binary.LittleEndian.Uint32(b[30+257*4:]), true
}

func TestApplyReachesPanesAndFront(t *testing.T) {
	var mu sync.Mutex
	bg := map[uint32]uint32{}
	configs := 0
	w := New(Options{Cmd: []string{"sh"}, Dir: "/", Out: func(b []byte) {
		mu.Lock()
		defer mu.Unlock()
		if v, ok := frameBG(b); ok {
			bg[binary.LittleEndian.Uint32(b[2:])] = v
		}
		if b[0] == 'C' && strings.Contains(string(b), `"t":"config"`) {
			configs++
		}
	}})
	t.Cleanup(w.Close)
	go func() {
		for range 200 {
			for _, p := range w.paneIDs() {
				w.Handle(bridge.ClientMsg{T: "ack", Pane: uint32(p), N: 2})
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "split", 1, nil)
	waitFor(t, "painel 2", func() bool { return w.session(2) != nil })
	w.Apply(dracula(t))
	waitFor(t, "BG do Dracula nos dois", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return bg[1] == 0x282a36 && bg[2] == 0x282a36 && configs > 0
	})
}

func TestNewPaneUsesConfigShell(t *testing.T) {
	w, _, _ := newWS(t) // sem -- cmd: vale o shell da config
	l := dracula(t)
	l.Config.Shell = []string{"sh", "-c", "echo shell-da-config; exec cat"}
	w.Apply(l)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	waitFor(t, "shell da config", func() bool { return strings.Contains(w.session(1).Dump(), "shell-da-config") })
	if bg := w.session(1).Palette().BG; bg != 0x282a36 {
		t.Fatalf("painel novo nasceu sem o tema: %06x", bg)
	}
}

// Um aviso de config ainda em vigor reaparece se a página recarregar.
func TestNoticeResentOnReattach(t *testing.T) {
	w, _, _ := newWS(t, "sh")
	w.Notice("config.toml, linha 2: erro")
	var mu sync.Mutex
	var got []string
	w.Reattach(func(b []byte) {
		if b[0] == 'C' {
			mu.Lock()
			got = append(got, string(b[1:]))
			mu.Unlock()
		}
	})
	mu.Lock()
	defer mu.Unlock()
	if !strings.Contains(strings.Join(got, " "), `"t":"notice","text":"config.toml, linha 2: erro"`) {
		t.Fatalf("controles: %v", got)
	}
}

// -- cmd explícito roda como veio; o shell da config ganha a integração.
func TestExplicitCmdNotInjected(t *testing.T) {
	w, _, _ := newWS(t, "bash")
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	if got := w.session(1).Cmd(); !reflect.DeepEqual(got, []string{"bash"}) {
		t.Fatalf("cmd = %v", got)
	}
}

func TestConfigShellInjected(t *testing.T) {
	w, _, _ := newWS(t)
	l := config.Fallback()
	l.Config.Shell = []string{"bash"}
	w.Apply(l)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	got := w.session(1).Cmd()
	if len(got) != 4 || got[1] != "--rcfile" || !strings.HasSuffix(got[2], "/bash/glazeminal.bash") {
		t.Fatalf("cmd = %v", got)
	}
	if _, err := os.Stat(got[2]); err != nil {
		t.Fatalf("script não instalado: %v", err)
	}
	l.Config.ShellIntegration = false
	w.Apply(l)
	act(w, "split", 1, nil)
	waitFor(t, "painel 2", func() bool { return w.session(2) != nil })
	if got := w.session(2).Cmd(); !reflect.DeepEqual(got, []string{"bash"}) {
		t.Fatalf("desligado: cmd = %v", got)
	}
}

// comando simulado: marca início, dorme e marca fim com o código dado
func longCmd(sleep string, code int) []string {
	return []string{"sh", "-c", fmt.Sprintf(`printf '\033]133;C\007'; sleep %s; printf '\033]133;D;%d\007'; sleep 30`, sleep, code)}
}

type notes struct {
	mu   sync.Mutex
	list []string
	err  error
}

func (n *notes) send(title, body string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.list = append(n.list, title+"|"+body)
	return n.err
}

func (n *notes) count() int { n.mu.Lock(); defer n.mu.Unlock(); return len(n.list) }

func notifyWS(t *testing.T, n *notes, cmd []string) (*Workspace, *sink) {
	t.Helper()
	w, k, _ := newWS(t, cmd...)
	w.o.Notify = n.send
	l := config.Fallback()
	l.Config.NotifyAfter = 1
	w.Apply(l)
	return w, k
}

func TestLongCommandInBackgroundNotifies(t *testing.T) {
	n := &notes{}
	w, k := notifyWS(t, n, longCmd("1.3", 4))
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "split", 1, nil) // foco vai ao painel 2
	waitFor(t, "notificação", func() bool { return n.count() == 1 })
	if !strings.Contains(n.list[0], "saída 4") {
		t.Fatalf("corpo: %q", n.list[0])
	}
	waitFor(t, "activity no layout", func() bool { return reflect.DeepEqual(k.last().Activity, []layout.PaneID{1}) })
	time.Sleep(500 * time.Millisecond)
	if n.count() != 1 {
		t.Fatalf("%d notificações (o painel 2 tem foco)", n.count())
	}
}

func TestShortCommandDoesNotNotify(t *testing.T) {
	n := &notes{}
	w, _ := notifyWS(t, n, longCmd("0.1", 0))
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "split", 1, nil)
	time.Sleep(1500 * time.Millisecond)
	if n.count() != 0 {
		t.Fatalf("%v", n.list)
	}
}

func TestFocusedCommandDoesNotNotify(t *testing.T) {
	n := &notes{}
	w, _ := notifyWS(t, n, longCmd("1.2", 0))
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	time.Sleep(1800 * time.Millisecond)
	if n.count() != 0 {
		t.Fatalf("%v", n.list)
	}
}

func TestUnfocusedWindowNotifies(t *testing.T) {
	n := &notes{}
	w, _ := notifyWS(t, n, longCmd("1.2", 0))
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	w.Handle(bridge.ClientMsg{T: "focus", In: false})
	waitFor(t, "notificação", func() bool { return n.count() == 1 })
}

func TestActivityClearedOnFocus(t *testing.T) {
	n := &notes{}
	w, k := notifyWS(t, n, longCmd("1.2", 0))
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "split", 1, nil)
	waitFor(t, "activity", func() bool { return len(k.last().Activity) == 1 })
	act(w, "focus", 1, nil)
	waitFor(t, "activity limpa", func() bool { return len(k.last().Activity) == 0 })
}

func TestNotifyErrorIgnored(t *testing.T) {
	n := &notes{err: errors.New("sem barramento")}
	w, _ := notifyWS(t, n, longCmd("1.2", 0))
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	w.Handle(bridge.ClientMsg{T: "focus", In: false})
	waitFor(t, "notificação", func() bool { return n.count() == 1 })
	w.Handle(bridge.ClientMsg{T: "text", Pane: 1, Text: "x"}) // não trava
}

// limpeza do /tmp apagou os scripts: painel novo reinstala.
func TestShellDirReinstalled(t *testing.T) {
	w, _, _ := newWS(t)
	l := config.Fallback()
	l.Config.Shell = []string{"bash"}
	w.Apply(l)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	script := w.session(1).Cmd()[2]
	os.RemoveAll(filepath.Dir(filepath.Dir(script)))
	act(w, "split", 1, nil)
	waitFor(t, "painel 2", func() bool { return w.session(2) != nil })
	if _, err := os.Stat(w.session(2).Cmd()[2]); err != nil {
		t.Fatalf("script não reinstalado: %v", err)
	}
}

func TestStartPaneProfileEnvKeepsIntegration(t *testing.T) {
	// o env do perfil chega ao shell e o token do painel vence o do perfil
	p := config.ProfileInfo{Name: "p", Env: []string{"FOO=perfil", "GLAZEMINAL_TOKEN=x"}}
	_, env := shellint.Inject([]string{"bash"}, profileEnv(p), t.TempDir(), "TOK")
	var foo, tok []string
	for _, e := range env {
		if strings.HasPrefix(e, "FOO=") {
			foo = append(foo, e)
		}
		if strings.HasPrefix(e, "GLAZEMINAL_TOKEN=") {
			tok = append(tok, e)
		}
	}
	if !reflect.DeepEqual(foo, []string{"FOO=perfil"}) || !reflect.DeepEqual(tok, []string{"GLAZEMINAL_TOKEN=TOK"}) {
		t.Fatalf("FOO %q token %q", foo, tok)
	}
}

func TestNewTabUsesProfileCwd(t *testing.T) {
	dir := t.TempDir()
	w, _, _ := newWS(t, "sh")
	l := config.Fallback()
	l.Profile = config.ProfileInfo{Name: "p", Cwd: dir}
	w.Apply(l)
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	act(w, "new-tab", 1, nil)
	waitFor(t, "painel 2", func() bool { return w.session(2) != nil })
	waitFor(t, "cwd da aba", func() bool { return w.session(2).Cwd() == dir })
	act(w, "split", 1, func(m *bridge.ClientMsg) { m.Dir = uint8(layout.Horizontal) })
	waitFor(t, "painel 3", func() bool { return w.session(3) != nil })
	if got := w.session(3).Cwd(); got != "/" {
		t.Fatalf("split foi para %q", got)
	}
}

func TestProfileEnvReplacesProcessVar(t *testing.T) {
	t.Setenv("XDG_DATA_DIRS", "/sessao")
	env := profileEnv(config.ProfileInfo{Env: []string{"XDG_DATA_DIRS=/opt/x"}})
	n := 0
	for _, e := range env {
		if strings.HasPrefix(e, "XDG_DATA_DIRS=") {
			n++
			if e != "XDG_DATA_DIRS=/opt/x" {
				t.Fatalf("ficou %q", e)
			}
		}
	}
	if n != 1 {
		t.Fatalf("%d cópias", n)
	}
}
