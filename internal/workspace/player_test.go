package workspace

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/media"
	"github.com/chmenegatti/glazeminal/internal/player"
)

func (l *ctrlLog) players() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var u []string
	for _, s := range l.got {
		if strings.Contains(s, `"t":"player"`) {
			u = append(u, s)
		}
	}
	return u
}

func (l *ctrlLog) lastPlayer() string {
	p := l.players()
	if len(p) == 0 {
		return ""
	}
	return p[len(p)-1]
}

func newWSPlayer(t *testing.T) (*Workspace, *ctrlLog) {
	t.Helper()
	l := &ctrlLog{}
	var w *Workspace
	p := player.New(player.Options{Send: func(v any) { w.SendControl(v) }, Music: &media.Registry{},
		Store: player.Store{Path: filepath.Join(t.TempDir(), "player.json")}})
	w = New(Options{Out: l.out, Player: p})
	t.Cleanup(w.Close)
	w.Reattach(l.out)
	return w, l
}

func waitCtrl(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 400 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("esperando", what)
}

func TestWorkspaceRoutesPlayerMsgs(t *testing.T) {
	w, l := newWSPlayer(t)
	w.Handle(bridge.ClientMsg{T: "player-toggle"})
	waitCtrl(t, "retrato", func() bool { return strings.Contains(l.lastPlayer(), `"visible":true`) })
}

func TestReattachStopsPlayer(t *testing.T) {
	w, l := newWSPlayer(t)
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "a.mp3"), []byte("x"), 0o644)
	if err := w.o.Player.PlayFolder(filepath.Join(d, "a.mp3")); err != nil {
		t.Fatal(err)
	}
	w.Handle(bridge.ClientMsg{T: "player-status", Text: "playing"})
	waitCtrl(t, "tocando", func() bool { return strings.Contains(l.lastPlayer(), `"status":"playing"`) })
	l2 := &ctrlLog{}
	w.Reattach(l2.out)
	waitCtrl(t, "parado no front novo", func() bool { return strings.Contains(l2.lastPlayer(), `"status":"stopped"`) })
}

func TestPaneGlzPlay(t *testing.T) {
	w, l := newWSPlayer(t)
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "a.mp3"), []byte("x"), 0o644)
	w.o.Cmd = []string{"sh", "-c", `printf '\033]7777;glz=%s;play;%s\007' "$GLAZEMINAL_GLZ" "$(printf %s '` + filepath.Join(d, "a.mp3") + `' | base64 -w0)"; sleep 30`}
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitCtrl(t, "player pela pasta", func() bool {
		s := l.lastPlayer()
		return strings.Contains(s, `"source":"folder"`) && strings.Contains(s, `"visible":true`)
	})
}

func TestPaneGlzVideo(t *testing.T) {
	w, l := newWSPlayer(t)
	w.o.Cmd = []string{"sh", "-c", `printf '\033]7777;glz=%s;video;%s\007' "$GLAZEMINAL_GLZ" "$(printf %s 'https://youtu.be/aqz-KE-bpKQ' | base64 -w0)"; sleep 30`}
	w.Handle(bridge.ClientMsg{T: "resize", Cols: 80, Rows: 24})
	waitCtrl(t, "player com o vídeo", func() bool {
		s := l.lastPlayer()
		return strings.Contains(s, `"source":"video"`) && strings.Contains(s, `"id":"aqz-KE-bpKQ"`)
	})
}

func TestWorkspaceRoutesPlayerTitle(t *testing.T) {
	w, l := newWSPlayer(t)
	w.o.Player.PlayVideo("https://youtu.be/aqz-KE-bpKQ")
	w.Handle(bridge.ClientMsg{T: "player-title", Text: "Big Buck"})
	waitCtrl(t, "título do YouTube", func() bool { return strings.Contains(l.lastPlayer(), `"title":"Big Buck"`) })
}

func TestInlineMsgs(t *testing.T) {
	l := &ctrlLog{}
	var w *Workspace
	vids := &media.Registry{}
	p := player.New(player.Options{Send: func(v any) { w.SendControl(v) }, Music: &media.Registry{}, Videos: vids,
		Store: player.Store{Path: filepath.Join(t.TempDir(), "player.json")}})
	in := &media.Inline{}
	var mu sync.Mutex
	var mpvs []string
	got := func() []string { mu.Lock(); defer mu.Unlock(); return slices.Sorted(slices.Values(mpvs)) }
	w = New(Options{Out: l.out, Player: p, Inline: in, OpenMpv: func(s string) error { mu.Lock(); mpvs = append(mpvs, s); mu.Unlock(); return nil }})
	t.Cleanup(w.Close)
	w.Reattach(l.out)
	d := t.TempDir()
	v := filepath.Join(d, "a.mp4")
	os.WriteFile(v, []byte("x"), 0o644)
	key, _ := in.Add("video", v)

	w.Handle(bridge.ClientMsg{T: "inline-tv", Text: key, At: 30.5})
	waitCtrl(t, "TV", func() bool {
		s := l.lastPlayer()
		return strings.Contains(s, `"source":"video"`) && strings.Contains(s, `"start":30`)
	})
	w.Handle(bridge.ClientMsg{T: "inline-tv", Text: "yt:dQw4w9WgXcQ:0", At: 7})
	waitCtrl(t, "YouTube", func() bool {
		s := l.lastPlayer()
		return strings.Contains(s, `"id":"dQw4w9WgXcQ"`) && strings.Contains(s, `"start":7`)
	})
	n := len(l.players())
	w.Handle(bridge.ClientMsg{T: "inline-tv", Text: "inventada", At: 1})
	w.Handle(bridge.ClientMsg{T: "inline-mpv", Text: key})
	w.Handle(bridge.ClientMsg{T: "inline-mpv", Text: "url:https://ex.com/a.mp4"})
	waitCtrl(t, "mpv", func() bool { return len(got()) == 2 })
	if g := got(); !slices.Equal(g, slices.Sorted(slices.Values([]string{v, "https://ex.com/a.mp4"}))) || len(l.players()) != n {
		t.Fatal(g, len(l.players()), n)
	}
	w.Handle(bridge.ClientMsg{T: "player-status", Player: &bridge.PlayerMsg{}, Text: "playing"})
	w.Handle(bridge.ClientMsg{T: "inline-play"})
	waitCtrl(t, "pausa", func() bool {
		l.mu.Lock()
		defer l.mu.Unlock()
		for _, s := range l.got {
			if strings.Contains(s, `"cmd":"pause"`) {
				return true
			}
		}
		return false
	})
}

func TestInlineMsgsGuards(t *testing.T) {
	l := &ctrlLog{}
	var w *Workspace
	p := player.New(player.Options{Send: func(v any) { w.SendControl(v) }, Music: &media.Registry{}, Videos: &media.Registry{},
		Store: player.Store{Path: filepath.Join(t.TempDir(), "player.json")}})
	in := &media.Inline{}
	w = New(Options{Out: l.out, Player: p, Inline: in, OpenMpv: func(string) error { return nil }})
	t.Cleanup(w.Close)
	w.Reattach(l.out)
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "a.mp3"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(d, "v.mp4"), []byte("x"), 0o644)
	ka, _ := in.Add("audio", filepath.Join(d, "a.mp3"))
	kv, _ := in.Add("video", filepath.Join(d, "v.mp4"))

	// play na saída pausa o mini-player já na volta do Handle (sem goroutine)
	p.PlayFolder(filepath.Join(d, "a.mp3"))
	w.Handle(bridge.ClientMsg{T: "player-status", Text: "playing"})
	w.Handle(bridge.ClientMsg{T: "inline-play"})
	if !l.has(`"cmd":"pause"`) {
		t.Fatal("inline-play não foi síncrono")
	}

	n := len(l.players())
	w.Handle(bridge.ClientMsg{T: "inline-tv", Text: ka, At: 3})
	time.Sleep(50 * time.Millisecond)
	if len(l.players()) != n {
		t.Fatal("áudio foi para a TV")
	}
	w.Handle(bridge.ClientMsg{T: "inline-tv", Text: kv, At: -5})
	waitCtrl(t, "TV no 0", func() bool {
		return strings.Contains(l.lastPlayer(), `"start":0`) && strings.Contains(l.lastPlayer(), `"source":"video"`)
	})
	w.Handle(bridge.ClientMsg{T: "inline-tv", Text: kv, At: 1e12})
	waitCtrl(t, "TV limitada", func() bool { return strings.Contains(l.lastPlayer(), `"start":604800`) })

	w.Handle(bridge.ClientMsg{T: "inline-mpv", Text: "expirada"})
	waitCtrl(t, "aviso", func() bool { return l.has(`"t":"toast"`, "não está mais disponível") })
}
