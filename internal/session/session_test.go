package session

import (
	"fmt"
	"github.com/creack/pty"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/input"
)

type sink struct {
	mu     sync.Mutex
	frames int
	ctl    []string
	notify chan struct{}
}

func newSink() *sink { return &sink{notify: make(chan struct{}, 1000)} }

func (k *sink) out(b []byte) {
	k.mu.Lock()
	switch b[0] {
	case 'F':
		k.frames++
	case 'C':
		k.ctl = append(k.ctl, string(b[1:]))
	}
	k.mu.Unlock()
	k.notify <- struct{}{}
}

func (k *sink) count() int { k.mu.Lock(); defer k.mu.Unlock(); return k.frames }

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout esperando %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func keyMsg(text string) bridge.ClientMsg {
	return bridge.ClientMsg{T: "key", Key: &input.Key{Code: "Key" + strings.ToUpper(text), Key: text, Text: text, Kind: input.Press}}
}

func TestEchoRoundTrip(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"cat"}, Cols: 40, Rows: 5, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.Handle(keyMsg("a"))
	waitFor(t, "eco do a", func() bool {
		s.Handle(bridge.ClientMsg{T: "ack", N: 2})
		return strings.HasPrefix(s.scr.Dump(), "a")
	})
	// o frame sai assíncrono, depois do eco já estar na tela
	waitFor(t, "frame emitido", func() bool { return k.count() > 0 })
}

func TestExitMessage(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sh", "-c", "exit 3"}, Cols: 80, Rows: 5, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	select {
	case code := <-s.Done():
		if code != 3 {
			t.Fatalf("código = %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("processo não terminou")
	}
	if d := s.scr.Dump(); !strings.Contains(d, "[processo terminou com código 3 — pressione uma tecla para fechar]") {
		t.Fatalf("tela:\n%s", d)
	}
}

func TestCloseAfterExit(t *testing.T) {
	closed := make(chan struct{})
	s, err := Start(Options{Cmd: []string{"true"}, Cols: 80, Rows: 5, Out: func([]byte) {},
		OnClose: func() { close(closed) }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	<-s.Done()
	s.Handle(keyMsg("x"))
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("tecla após o fim deveria fechar")
	}
}

func TestBackpressure(t *testing.T) {
	f := filepath.Join(t.TempDir(), "big.txt")
	os.WriteFile(f, []byte(strings.Repeat("linha de teste com algum texto\n", 5<<20/31)), 0o644)
	k := newSink()
	s, err := Start(Options{Cmd: []string{"cat", f}, Cols: 80, Rows: 24, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	time.Sleep(300 * time.Millisecond)
	if n := k.count(); n > 2 {
		t.Fatalf("sem ack saíram %d frames (máximo 2)", n)
	}
	done := false
	for i := 0; i < 2000 && !done; i++ {
		s.Handle(bridge.ClientMsg{T: "ack", N: 2})
		select {
		case <-s.Done():
			done = true
		case <-time.After(5 * time.Millisecond):
		}
	}
	if !done {
		t.Fatal("com acks o cat deveria terminar")
	}
}

func TestClipboardAndTitleEvents(t *testing.T) {
	k := newSink()
	var title string
	var mu sync.Mutex
	s, err := Start(Options{
		Cmd:  []string{"printf", `\033]0;meu título\007\033]52;c;b2zDoQ==\007`},
		Cols: 40, Rows: 5, Out: k.out,
		OnTitle: func(t string) { mu.Lock(); title = t; mu.Unlock() },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	<-s.Done()
	waitFor(t, "eventos", func() bool {
		k.mu.Lock()
		defer k.mu.Unlock()
		mu.Lock()
		defer mu.Unlock()
		return title == "meu título" && len(k.ctl) > 0
	})
	k.mu.Lock()
	ctl := append([]string(nil), k.ctl...)
	k.mu.Unlock()
	if !strings.Contains(ctl[0], `"t":"clipboard"`) || !strings.Contains(ctl[0], `b2zDoQ==`) {
		t.Fatalf("controle = %v", ctl)
	}
}

func TestModesControl(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sh", "-c", `printf '\033[?1000h'; sleep 2`}, Cols: 40, Rows: 5, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "controle modes", func() bool {
		s.Handle(bridge.ClientMsg{T: "ack", N: 2})
		k.mu.Lock()
		defer k.mu.Unlock()
		for _, c := range k.ctl {
			if strings.Contains(c, `"t":"modes"`) && strings.Contains(c, `"mouse":true`) {
				return true
			}
		}
		return false
	})
}

// a tela alternativa vai ao front (sem sublinhar nomes de mídia no vim)
func TestModesAltScreen(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sh", "-c", `printf '\033[?1049h'; sleep 0.5; printf '\033[?1049l'; sleep 2`}, Cols: 40, Rows: 5, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	// alt:v num controle modes depois do de alt:true (para v=false)
	seen := func(v string) func() bool {
		return func() bool {
			s.Handle(bridge.ClientMsg{T: "ack", N: 2})
			k.mu.Lock()
			defer k.mu.Unlock()
			on := v == "true"
			for _, c := range k.ctl {
				if !strings.Contains(c, `"t":"modes"`) {
					continue
				}
				if strings.Contains(c, `"alt":true`) {
					if on {
						return true
					}
					on = true
				} else if on && strings.Contains(c, `"alt":false`) {
					return true
				}
			}
			return false
		}
	}
	waitFor(t, "alt true", seen("true"))
	waitFor(t, "alt false", seen("false"))
}

func TestWheelOnAltScreenSendsArrows(t *testing.T) {
	k := newSink()
	// a tela alternativa entra, depois o cat devolve o que receber, legível via od
	s, err := Start(Options{Cmd: []string{"sh", "-c", `printf '\033[?1049h'; stty raw -echo; head -c 6 | od -An -c; sleep 2`},
		Cols: 80, Rows: 5, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "tela alternativa", func() bool { return s.scr.Modes().AltScreen })
	time.Sleep(100 * time.Millisecond)
	s.Handle(bridge.ClientMsg{T: "scroll", Delta: 2})
	waitFor(t, "setas para cima", func() bool {
		return strings.Count(s.scr.Dump(), "033   [   A") >= 2
	})
}

func TestRepliesNeverBlockScreen(t *testing.T) {
	f := filepath.Join(t.TempDir(), "da.txt")
	os.WriteFile(f, []byte(strings.Repeat("\x1b[c", 30000)+"FIM"), 0o644)
	k := newSink()
	// o filho não lê a entrada: as respostas DA enchem a fila do TTY
	s, err := Start(Options{Cmd: []string{"sh", "-c", "stty -echo -icanon; cat " + f + "; sleep 5"},
		Cols: 40, Rows: 5, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	done := make(chan string, 1)
	go func() {
		deadline := time.Now().Add(4 * time.Second)
		for time.Now().Before(deadline) {
			if d := s.scr.Dump(); strings.Contains(d, "FIM") {
				done <- d
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		done <- ""
	}()
	select {
	case d := <-done:
		if d == "" {
			t.Fatal("a saída não chegou ao fim (respostas travaram a leitura)")
		}
	case <-time.After(6 * time.Second):
		t.Fatal("tela travada: Dump bloqueou na trava")
	}
}

func TestExitWithBackgroundJobHoldingPTY(t *testing.T) {
	s, err := Start(Options{Cmd: []string{"sh", "-c", "setsid sleep 30 & exit 4"}, Cols: 80, Rows: 5, Out: func([]byte) {}})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	select {
	case code := <-s.Done():
		if code != 4 {
			t.Fatalf("código = %d", code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("o shell saiu mas a sessão não percebeu (job em segundo plano segura o PTY)")
	}
	if !strings.Contains(s.scr.Dump(), "código 4") {
		t.Fatalf("tela:\n%s", s.scr.Dump())
	}
}

func TestSearchSmartCase(t *testing.T) {
	re, _ := compileQuery("erro")
	if !re.MatchString("ERRO") {
		t.Fatal("minúscula deveria ignorar caixa")
	}
	re, _ = compileQuery("Erro")
	if re.MatchString("erro") {
		t.Fatal("com maiúscula diferencia caixa")
	}
}

func TestSearchMessages(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sh", "-c", "printf 'um alvo\\ndois alvo\\n'; sleep 30"}, Cols: 40, Rows: 5, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "saída", func() bool { return strings.Contains(s.scr.Dump(), "dois alvo") })
	s.Handle(bridge.ClientMsg{T: "search", Text: "alvo"})
	waitFor(t, "resposta", func() bool { return k.hasControl(`"t":"search"`, `"count":2`, `"index":2`) })
	s.Handle(bridge.ClientMsg{T: "search", Delta: 1})
	waitFor(t, "passo", func() bool { return k.hasControl(`"t":"search"`, `"count":2`, `"index":1`) })
	s.Handle(bridge.ClientMsg{T: "search", Text: "("})
	waitFor(t, "erro", func() bool { return k.hasControl(`"t":"search"`, "regex inválida") })
}

// hasControl: alguma mensagem de controle contém todos os trechos.
func (k *sink) hasControl(parts ...string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	for _, c := range k.ctl {
		ok := true
		for _, p := range parts {
			ok = ok && strings.Contains(c, p)
		}
		if ok {
			return true
		}
	}
	return false
}

func TestPromptJumpMessage(t *testing.T) {
	k := newSink()
	script := `for i in 1 2; do printf '\033]133;A\007$ x\n'; seq 40; done; sleep 30`
	s, err := Start(Options{Cmd: []string{"sh", "-c", script}, Cols: 40, Rows: 5, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "saída", func() bool { return s.scr.PromptCount() == 2 && s.scr.ScrollbackLen() > 70 })
	s.Handle(bridge.ClientMsg{T: "prompt", Delta: -1})
	if s.scr.Viewport() == 0 {
		t.Fatal("não rolou até o prompt")
	}
}

type opens struct {
	mu   sync.Mutex
	list []string
}

func (o *opens) open(t string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.list = append(o.list, t)
	return nil
}
func (o *opens) all() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string(nil), o.list...)
}

func TestHintsMessage(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sh", "-c", "printf 'ver https://a.b/c\\n'; sleep 30"}, Cols: 40, Rows: 5, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "saída", func() bool { return strings.Contains(s.scr.Dump(), "https://a.b/c") })
	s.Handle(bridge.ClientMsg{T: "hints"})
	waitFor(t, "hints", func() bool {
		return k.hasControl(`"t":"hints"`, `"text":"https://a.b/c"`, `"label":"a"`, `"col":4`)
	})
}

func TestOpenMessage(t *testing.T) {
	k := newSink()
	o := &opens{}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0o644)
	s, err := Start(Options{Cmd: []string{"sleep", "30"}, Dir: dir, Cols: 40, Rows: 5, Out: k.out, Open: o.open})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.Handle(bridge.ClientMsg{T: "open", Text: "https://a.b", Kind: "url"})
	s.Handle(bridge.ClientMsg{T: "open", Text: "a.txt", Kind: "path"})
	s.Handle(bridge.ClientMsg{T: "open", Text: "javascript:x", Kind: "url"})
	want := []string{"https://a.b", filepath.Join(dir, "a.txt")}
	if got := o.all(); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
	waitFor(t, "toast", func() bool { return k.hasControl(`"t":"toast"`, "javascript:x") })
}

func openAtSession(t *testing.T, printf string) (*Session, *sink, *opens) {
	t.Helper()
	k, o := newSink(), &opens{}
	s, err := Start(Options{Cmd: []string{"sh", "-c", "printf '" + printf + "'; sleep 30"}, Cols: 40, Rows: 5, Out: k.out, Open: o.open})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	waitFor(t, "saída", func() bool { return strings.Contains(s.scr.Dump(), "fim") })
	return s, k, o
}

func TestOpenAtUsesOSC8(t *testing.T) {
	s, _, o := openAtSession(t, `\033]8;;https://a.b\007link\033]8;;\007 fim`)
	s.Handle(bridge.ClientMsg{T: "open-at", Sel: &bridge.SelMsg{Col: 2, Row: 0}})
	if got := o.all(); !reflect.DeepEqual(got, []string{"https://a.b"}) {
		t.Fatalf("%v", got)
	}
}

func TestOpenAtPlainURL(t *testing.T) {
	s, _, o := openAtSession(t, `ver https://c.d/e fim`)
	s.Handle(bridge.ClientMsg{T: "open-at", Sel: &bridge.SelMsg{Col: 6, Row: 0}})
	s.Handle(bridge.ClientMsg{T: "open-at", Sel: &bridge.SelMsg{Col: 1, Row: 0}}) // "ver": nada
	if got := o.all(); !reflect.DeepEqual(got, []string{"https://c.d/e"}) {
		t.Fatalf("%v", got)
	}
}

func TestOpenAtRejectsUnsafeLink(t *testing.T) {
	s, k, o := openAtSession(t, `\033]8;;javascript:alert(1)\007clique\033]8;;\007 fim`)
	s.Handle(bridge.ClientMsg{T: "open-at", Sel: &bridge.SelMsg{Col: 1, Row: 0}})
	if len(o.all()) != 0 {
		t.Fatal("abriu link perigoso")
	}
	waitFor(t, "toast", func() bool { return k.hasControl(`"t":"toast"`, "javascript") })
}

// A busca roda fora de Handle: teclado e outros painéis não esperam.
func TestSearchHandleReturnsFast(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sleep", "30"}, Cols: 120, Rows: 5, Scrollback: 300_000, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for i := range 30_000 {
		fmt.Fprintf(s.scr, "linha %d com texto\r\n", i)
	}
	t0 := time.Now()
	s.Handle(bridge.ClientMsg{T: "search", Text: "nada-casa"})
	if d := time.Since(t0); d > 50*time.Millisecond {
		t.Fatalf("Handle levou %v", d)
	}
	waitFor(t, "resposta", func() bool { return k.hasControl(`"t":"search"`, `"count":0`) })
}

// Com Token, só C/D com o mesmo token contam (um cat de arquivo com
// OSC 133 não gera aviso falso).
func TestCommandTokenRequired(t *testing.T) {
	got := make(chan int, 4)
	script := `printf '\033]133;C\007'; sleep 0.2; printf '\033]133;D;7\007'; ` +
		`printf '\033]133;C;glz=k1\007'; sleep 0.2; printf '\033]133;D;5;glz=k1\007'; sleep 5`
	s, err := Start(Options{Cmd: []string{"sh", "-c", script}, Cols: 80, Rows: 5, Out: newSink().out, Token: "k1",
		OnCommand: func(exit int, d time.Duration) { got <- exit }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	select {
	case e := <-got:
		if e != 5 {
			t.Fatalf("contou o comando sem token (saída %d)", e)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("comando com token não contou")
	}
}

// O front manda a linha que está mostrando: vale ela, não a tela atual do
// servidor (que pode ter rolado com saída nova).
func TestOpenAtUsesClientRow(t *testing.T) {
	s, _, o := openAtSession(t, `ver https://c.d/e fim`)
	s.Handle(bridge.ClientMsg{T: "open-at", Sel: &bridge.SelMsg{Col: 6, Row: 0}, Text: "abc https://x.y/z"})
	if got := o.all(); !reflect.DeepEqual(got, []string{"https://x.y/z"}) {
		t.Fatalf("%v", got)
	}
}

// Idem para o id do link OSC 8 que o front viu na célula.
func TestOpenAtUsesClientLink(t *testing.T) {
	s, _, o := openAtSession(t, `\033]8;;https://a.b\007link\033]8;;\007 fim`)
	s.Handle(bridge.ClientMsg{T: "open-at", Sel: &bridge.SelMsg{Col: 20, Row: 3}, Link: 1})
	if got := o.all(); !reflect.DeepEqual(got, []string{"https://a.b"}) {
		t.Fatalf("%v", got)
	}
}

// Ctrl+clique em "and/or": parece caminho, não existe; nada de aviso.
func TestOpenAtMissingPathSilent(t *testing.T) {
	s, k, o := openAtSession(t, `veja and/or fim`)
	s.Handle(bridge.ClientMsg{T: "open-at", Sel: &bridge.SelMsg{Col: 6, Row: 0}})
	time.Sleep(100 * time.Millisecond)
	if len(o.all()) != 0 || k.hasControl(`"t":"toast"`) {
		t.Fatal("abriu ou avisou")
	}
}

// Na tela alternativa (vim, micro) não há prompts: Ctrl+Shift+↑ vai ao app.
func TestPromptKeyForwardedInAltScreen(t *testing.T) {
	k := newSink()
	script := `stty raw -echo; printf '\033[?1049hpronto'; head -c 6 | od -An -tx1; sleep 30`
	s, err := Start(Options{Cmd: []string{"sh", "-c", script}, Cols: 60, Rows: 5, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "alt", func() bool { return strings.Contains(s.scr.Dump(), "pronto") })
	s.Handle(bridge.ClientMsg{T: "prompt", Delta: -1, Key: &input.Key{Code: "ArrowUp", Key: "ArrowUp", Mods: 5, Kind: input.Press}})
	waitFor(t, "tecla no app", func() bool { return strings.Contains(s.scr.Dump(), "1b 5b 31 3b 36 41") })
}

func TestSyncTimeoutFlushesWhenQuiet(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sh", "-c", `printf '\033[?2026hX'; sleep 3`}, Cols: 20, Rows: 3, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "X na tela", func() bool { return strings.HasPrefix(s.scr.Dump(), "X") })
	c0 := k.count()
	deadline := time.Now().Add(time.Second)
	for k.count() == c0 {
		if time.Now().After(deadline) {
			t.Fatal("sync output expirou mas nenhum frame saiu com o app quieto")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// firstFrame guarda o primeiro frame binário que chegar.
type firstFrame struct {
	mu  sync.Mutex
	got []byte
}

func (f *firstFrame) out(b []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.got == nil && b[0] == 'F' {
		f.got = append([]byte(nil), b...)
	}
}

func (f *firstFrame) frame() []byte { f.mu.Lock(); defer f.mu.Unlock(); return f.got }

func TestReattachFirstFrameIsFull(t *testing.T) {
	k := newSink()
	const rows = 5
	s, err := Start(Options{Cmd: []string{"yes"}, Cols: 20, Rows: rows, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	stop := make(chan struct{})
	defer close(stop)
	go func() { // front que confirma tudo: mantém os frames saindo
		for {
			select {
			case <-stop:
				return
			default:
				s.Handle(bridge.ClientMsg{T: "ack", N: 2})
				time.Sleep(200 * time.Microsecond)
			}
		}
	}()
	waitFor(t, "saída do yes", func() bool { return k.count() > 3 })
	for i := range 50 {
		f := &firstFrame{}
		s.Reattach(f.out)
		waitFor(t, "frame no front novo", func() bool { return f.frame() != nil })
		b := f.frame()
		flags, n := b[19], int(b[28])|int(b[29])<<8
		if flags&1 == 0 || n != rows {
			t.Fatalf("rodada %d: primeiro frame é delta (paleta=%v, linhas=%d)", i, flags&1 != 0, n)
		}
	}
}

func TestResizeClampsPTY(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sh", "-c", "read x; stty size; sleep 2"}, Cols: 20, Rows: 3, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.Handle(bridge.ClientMsg{T: "resize", Cols: 70000, Rows: 70000})
	s.write([]byte("\n"))
	waitFor(t, "stty size", func() bool { return strings.Contains(s.scr.Dump(), "500 1000") })
}

func TestSelectAllMsg(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sh", "-c", "printf 'um\\r\\ndois'; sleep 3"}, Cols: 20, Rows: 3, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "saída", func() bool { return strings.Contains(s.scr.Dump(), "dois") })
	s.Handle(bridge.ClientMsg{T: "select", All: true})
	if got := s.scr.SelectionText(); got != "um\ndois" {
		t.Fatalf("seleção = %q", got)
	}
}

func TestCopyLinkMsg(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sh", "-c", `printf '\033]8;;https://x.test/a\033\\link\033]8;;\033\\ https://y.test/b'; sleep 3`}, Cols: 40, Rows: 3, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "saída", func() bool { return strings.Contains(s.scr.Dump(), "y.test") })
	copied := func() string {
		k.mu.Lock()
		defer k.mu.Unlock()
		for i := len(k.ctl) - 1; i >= 0; i-- {
			if strings.Contains(k.ctl[i], `"t":"copy"`) {
				return k.ctl[i]
			}
		}
		return ""
	}
	s.Handle(bridge.ClientMsg{T: "copy-link", Sel: &bridge.SelMsg{Op: "open", Col: 1, Row: 0}})
	waitFor(t, "link OSC 8 copiado", func() bool { return strings.Contains(copied(), "https://x.test/a") })
	s.Handle(bridge.ClientMsg{T: "copy-link", Sel: &bridge.SelMsg{Op: "open", Col: 10, Row: 0}})
	waitFor(t, "URL solta copiada", func() bool { return strings.Contains(copied(), "https://y.test/b") })
}

func TestCopyOutput(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sh", "-c", `printf '\033]133;A\007$ ls\r\n\033]133;C\007a\r\nb\r\n\033]133;D;2\007\033]133;A\007$ '; sleep 3`}, Cols: 40, Rows: 6, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "saída", func() bool { return strings.Contains(s.scr.Dump(), "b") })
	s.Handle(bridge.ClientMsg{T: "copy-output", Sel: &bridge.SelMsg{Op: "open", Row: 1}})
	waitFor(t, "saída copiada", func() bool { return k.hasControl(`"t":"copy"`, `"text":"a\nb"`) })
	s.Handle(bridge.ClientMsg{T: "copy-output"})
	waitFor(t, "último comando", func() bool { return k.hasControl(`"t":"copy"`, `"text":"a\nb"`) })

	n := newSink()
	p, err := Start(Options{Cmd: []string{"sh", "-c", `printf 'oi'; sleep 3`}, Cols: 40, Rows: 3, Out: n.out})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	waitFor(t, "oi", func() bool { return strings.Contains(p.scr.Dump(), "oi") })
	p.Handle(bridge.ClientMsg{T: "copy-output", Sel: &bridge.SelMsg{Op: "open", Row: 0}})
	waitFor(t, "aviso", func() bool { return n.hasControl(`"t":"toast"`, "Nenhum comando aqui") })
}

func TestFoldMsg(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sh", "-c", `printf '\033]133;A\007$ ls\r\n\033]133;C\007aa\r\nbb\r\ncc\r\n\033]133;D;0\007\033]133;A\007$ '; sleep 3`}, Cols: 40, Rows: 6, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitFor(t, "saída", func() bool { return strings.Contains(s.scr.Dump(), "cc") })
	s.Handle(bridge.ClientMsg{T: "fold", Sel: &bridge.SelMsg{Row: 0}})
	waitFor(t, "recolhido", func() bool { return !strings.Contains(s.scr.Dump(), "bb") })
	s.Handle(bridge.ClientMsg{T: "fold", Sel: &bridge.SelMsg{Row: 1}}) // prompt sem comando
	waitFor(t, "aviso", func() bool { return k.hasControl(`"t":"toast"`, "Nada para recolher aqui") })
}

func TestResizeCellPixels(t *testing.T) {
	k := newSink()
	s, err := Start(Options{Cmd: []string{"sh", "-c", "sleep 2"}, Cols: 20, Rows: 3, CellW: 7, CellH: 15, Out: k.out})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if w, h := s.scr.CellPx(); w != 7 || h != 15 {
		t.Fatalf("célula inicial %dx%d", w, h)
	}
	if ws, err := pty.GetsizeFull(s.ptmx); err != nil || ws.X != 140 || ws.Y != 45 {
		t.Fatalf("winsize inicial %+v %v", ws, err)
	}
	s.Handle(bridge.ClientMsg{T: "resize", Cols: 30, Rows: 4, CW: 9, CH: 18})
	if w, h := s.scr.CellPx(); w != 9 || h != 18 {
		t.Fatalf("célula %dx%d", w, h)
	}
	ws, err := pty.GetsizeFull(s.ptmx)
	if err != nil || ws.X != 270 || ws.Y != 72 {
		t.Fatalf("winsize %+v %v", ws, err)
	}
}
