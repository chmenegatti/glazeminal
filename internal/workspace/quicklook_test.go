package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/media"
)

type openLog struct {
	mu   sync.Mutex
	list []string
}

func (o *openLog) open(t string) error {
	o.mu.Lock()
	o.list = append(o.list, t)
	o.mu.Unlock()
	return nil
}

func (o *openLog) all() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string(nil), o.list...)
}

func newWSQuick(t *testing.T) (*Workspace, *ctrlLog, *media.Registry, *openLog, string) {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.png"), []byte("abc"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.png"), nil, 0o644)
	l, reg, o := &ctrlLog{}, &media.Registry{}, &openLog{}
	w := New(Options{Out: l.out, Media: reg, Open: o.open})
	t.Cleanup(w.Close)
	w.Reattach(l.out)
	return w, l, reg, o, dir
}

type quickMsg struct {
	T     string `json:"t"`
	ID    string `json:"id"`
	Index int    `json:"index"`
	Items []struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
	} `json:"items"`
}

func (l *ctrlLog) quicklooks() []quickMsg {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []quickMsg
	for _, s := range l.got {
		var m quickMsg
		if json.Unmarshal([]byte(s), &m) == nil && m.T == "quicklook" {
			out = append(out, m)
		}
	}
	return out
}

func TestShowImageSendsQuicklook(t *testing.T) {
	w, l, reg, _, dir := newWSQuick(t)
	if err := w.showImage(1, filepath.Join(dir, "b.png")); err != nil {
		t.Fatal(err)
	}
	q := l.quicklooks()
	if len(q) != 1 || q[0].Index != 1 || len(q[0].Items) != 2 || q[0].Items[0].Name != "a.png" || q[0].Items[0].Size != 3 {
		t.Fatalf("%+v", q)
	}
	if it, ok := reg.Item(q[0].ID, 1); !ok || it.Path != filepath.Join(dir, "b.png") {
		t.Fatalf("registro: %+v %v", it, ok)
	}
}

func TestShowImageReplacesPrevious(t *testing.T) {
	w, l, reg, _, dir := newWSQuick(t)
	w.showImage(1, filepath.Join(dir, "a.png"))
	w.showImage(1, filepath.Join(dir, "b.png"))
	q := l.quicklooks()
	if len(q) != 2 {
		t.Fatalf("%+v", q)
	}
	if _, ok := reg.Item(q[0].ID, 0); ok {
		t.Fatal("antiga continua servindo")
	}
	if _, ok := reg.Item(q[1].ID, 0); !ok {
		t.Fatal("nova não serve")
	}
}

func TestQuicklookCloseAndOpen(t *testing.T) {
	w, l, reg, o, dir := newWSQuick(t)
	w.showImage(1, filepath.Join(dir, "a.png"))
	old := l.quicklooks()[0].ID
	w.showImage(1, filepath.Join(dir, "a.png"))
	id := l.quicklooks()[1].ID
	w.Handle(bridge.ClientMsg{T: "quicklook-open", Text: id, N: 1})
	w.Handle(bridge.ClientMsg{T: "quicklook-open", Text: old, N: 0})
	w.Handle(bridge.ClientMsg{T: "quicklook-open", Text: id, N: 9})
	if got := o.all(); len(got) != 1 || got[0] != filepath.Join(dir, "b.png") {
		t.Fatalf("%v", got)
	}
	w.Handle(bridge.ClientMsg{T: "quicklook-close", Text: id})
	if _, ok := reg.Item(id, 0); ok {
		t.Fatal("close não esqueceu")
	}
}

func TestShowImageNoRegistry(t *testing.T) {
	w := New(Options{Out: func([]byte) {}})
	t.Cleanup(w.Close)
	if err := w.showImage(1, "/x.png"); err == nil || !strings.Contains(err.Error(), "visualização indisponível") {
		t.Fatalf("%v", err)
	}
}

func TestPaneEnvHasGlz(t *testing.T) {
	w, _, _ := newWS(t, "sh", "-c", "echo G=${GLAZEMINAL_GLZ}=; sleep 30")
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitFor(t, "painel 1", func() bool { return w.session(1) != nil })
	re := regexp.MustCompile(`G=[A-Za-z0-9]{10,}=`)
	waitFor(t, "senha no ambiente", func() bool { return re.MatchString(w.session(1).Dump()) })
}

// pedidos simultâneos: a última visualização mandada à tela é a do registro
func TestShowImageConcurrentConsistent(t *testing.T) {
	for range 30 {
		w, l, reg, _, dir := newWSQuick(t)
		var wg sync.WaitGroup
		for _, n := range []string{"a.png", "b.png", "a.png", "b.png"} {
			wg.Add(1)
			go func() { defer wg.Done(); w.showImage(1, filepath.Join(dir, n)) }()
		}
		wg.Wait()
		q := l.quicklooks()
		if _, ok := reg.Item(q[len(q)-1].ID, 0); !ok {
			t.Fatal("a tela ficou com uma visualização que o registro já esqueceu")
		}
	}
}
