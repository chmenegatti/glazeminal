package player

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/media"
	"github.com/chmenegatti/glazeminal/internal/mpris"
	"github.com/chmenegatti/glazeminal/internal/radio"
)

type fakeRelay struct {
	mu      sync.Mutex
	sets    []radio.Station
	clears  int
	current string
}

func (f *fakeRelay) Set(st radio.Station) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sets = append(f.sets, st)
	f.current = fmt.Sprintf("id%d", len(f.sets))
	return f.current
}
func (f *fakeRelay) Clear() { f.mu.Lock(); f.clears++; f.current = ""; f.mu.Unlock() }

type fakeMPRIS struct {
	mu     sync.Mutex
	states []mpris.State
	closed int
	fail   bool
}

func (f *fakeMPRIS) Update(s mpris.State) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		return errors.New("barramento fechado")
	}
	f.states = append(f.states, s)
	return nil
}
func (f *fakeMPRIS) Close() { f.mu.Lock(); f.closed++; f.mu.Unlock() }
func (f *fakeMPRIS) last() mpris.State {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.states) == 0 {
		return mpris.State{}
	}
	return f.states[len(f.states)-1]
}

type rig struct {
	p      *Player
	relay  *fakeRelay
	mp     *fakeMPRIS
	music  *media.Registry
	videos *media.Registry
	store  Store
	mu     sync.Mutex
	sent   []map[string]any
	clicks []string
	search func(q string) ([]radio.Station, error)
}

var (
	stA = radio.Station{UUID: "a", Name: "Rádio A", URL: "http://a/"}
	stB = radio.Station{UUID: "b", Name: "Rádio B", URL: "http://b/"}
	stC = radio.Station{UUID: "c", Name: "Rádio C", URL: "http://c/x.m3u8", HLS: true}
)

func newRig(t *testing.T) *rig {
	r := &rig{relay: &fakeRelay{}, mp: &fakeMPRIS{}, music: &media.Registry{}, videos: &media.Registry{},
		store: Store{Path: filepath.Join(t.TempDir(), "player.json")}}
	r.search = func(string) ([]radio.Station, error) { return []radio.Station{stA, stB, stC}, nil }
	r.p = New(Options{
		Send: func(v any) {
			r.mu.Lock()
			r.sent = append(r.sent, v.(map[string]any))
			r.mu.Unlock()
		},
		Search: func(ctx context.Context, q string) ([]radio.Station, error) { return r.search(q) },
		Click:  func(u string) { r.mu.Lock(); r.clicks = append(r.clicks, u); r.mu.Unlock() },
		Relay:  r.relay, Music: r.music, Videos: r.videos, Store: r.store,
		MPRIS: func(mpris.Controller) (MPRISServer, error) { return r.mp, nil },
	})
	return r
}

// snap é o último retrato {t:"player"}
func (r *rig) snap() map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := len(r.sent) - 1; i >= 0; i-- {
		if r.sent[i]["t"] == "player" {
			return r.sent[i]
		}
	}
	return nil
}

func (r *rig) cmds() []map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []map[string]any
	for _, m := range r.sent {
		if m["t"] == "player-cmd" {
			out = append(out, m)
		}
	}
	return out
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 300 {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("esperando", what)
}

func msg(t string, text string) bridge.ClientMsg { return bridge.ClientMsg{T: t, Text: text} }

func (r *rig) searchDone(t *testing.T) {
	t.Helper()
	waitFor(t, "busca", func() bool {
		s := r.snap()
		return s != nil && s["searching"] == false && len(s["results"].([]StationView)) > 0
	})
}

func TestPlayRadioSnapshot(t *testing.T) {
	r := newRig(t)
	r.p.Handle(msg("player-search", "jazz"))
	r.searchDone(t)
	play0 := r.snap()["play"].(int)
	r.p.Handle(msg("player-play", "a"))
	s := r.snap()
	if s["source"] != "radio" || s["status"] != "loading" || s["play"].(int) != play0+1 || s["url"] != "radio/id1" ||
		s["analyse"] != true || s["live"] != true || s["title"] != "Rádio A" {
		t.Fatalf("%v", s)
	}
	if st := s["station"].(*StationView); st.UUID != "a" {
		t.Fatal(st)
	}
	waitFor(t, "clique", func() bool { r.mu.Lock(); defer r.mu.Unlock(); return slices.Equal(r.clicks, []string{"a"}) })
	if l := r.store.Load().Last; l == nil || l.UUID != "a" {
		t.Fatal("Last não gravado")
	}
	if m := r.mp.last(); m.Title != "Rádio A" {
		t.Fatalf("%+v", m)
	}
}

func TestHLSPlaysDirect(t *testing.T) {
	r := newRig(t)
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "c"))
	s := r.snap()
	if s["url"] != "http://c/x.m3u8" || s["analyse"] != false || len(r.relay.sets) != 0 {
		t.Fatalf("%v %d", s, len(r.relay.sets))
	}
}

func TestSearchErrorKeepsFavorites(t *testing.T) {
	r := newRig(t)
	r.store.Update(func(v *Saved) { v.Favorites = []radio.Station{stB} })
	r.search = func(string) ([]radio.Station, error) { return nil, errors.New("sem rede") }
	r.p = New(r.p.o)
	r.p.Handle(msg("player-search", "x"))
	waitFor(t, "erro", func() bool {
		s := r.snap()
		return s != nil && s["searchError"] == "Sem conexão com o catálogo de rádios."
	})
	r.p.Handle(msg("player-play", "b"))
	if s := r.snap(); s["url"] != "radio/id1" || s["title"] != "Rádio B" {
		t.Fatal(s)
	}
}

func TestStreamTitleUpdates(t *testing.T) {
	r := newRig(t)
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "a"))
	r.p.Title("Artista - Música")
	s := r.snap()
	if s["title"] != "Artista - Música" || s["sub"] != "Rádio A" {
		t.Fatal(s)
	}
	if m := r.mp.last(); m.Title != "Artista - Música" || m.Artist != "Rádio A" {
		t.Fatalf("%+v", m)
	}
}

func musicDir(t *testing.T) string {
	d := t.TempDir()
	for _, n := range []string{"a.mp3", "b.mp3", "c.ogg", "capa.jpg"} {
		os.WriteFile(filepath.Join(d, n), []byte("x"), 0o644)
	}
	return d
}

func names(s map[string]any) []string {
	var out []string
	for _, tr := range s["tracks"].([]TrackView) {
		out = append(out, tr.Name)
	}
	return out
}

func TestFolderQueue(t *testing.T) {
	r := newRig(t)
	d := musicDir(t)
	if err := r.p.PlayFolder(filepath.Join(d, "b.mp3")); err != nil {
		t.Fatal(err)
	}
	s := r.snap()
	id := r.p.musicID
	if s["source"] != "folder" || !slices.Equal(names(s), []string{"a", "b", "c"}) || s["index"] != 1 ||
		s["url"] != "music/"+id+"/1" || s["visible"] != true || s["live"] != false || s["title"] != "b" {
		t.Fatal(s)
	}
	if _, ok := r.music.Item(id, 2); !ok {
		t.Fatal("registro sem a faixa")
	}
	ended := func() { r.p.Handle(msg("player-status", "ended")) }
	ended()
	if s := r.snap(); s["index"] != 2 {
		t.Fatal(s["index"])
	}
	ended()
	if s := r.snap(); s["status"] != "stopped" {
		t.Fatal("fim sem repetir deve parar", s["status"])
	}
	all := "all"
	r.p.Handle(bridge.ClientMsg{T: "player-ui", Player: &bridge.PlayerMsg{Repeat: &all}})
	r.p.Handle(msg("player-track", ""))
	r.p.Handle(bridge.ClientMsg{T: "player-track", N: 2})
	ended()
	if s := r.snap(); s["index"] != 0 || s["status"] != "loading" {
		t.Fatal("repetir tudo volta ao começo", s["index"], s["status"])
	}
	one := "one"
	r.p.Handle(bridge.ClientMsg{T: "player-ui", Player: &bridge.PlayerMsg{Repeat: &one}})
	before := r.snap()["play"].(int)
	ended()
	if s := r.snap(); s["index"] != 0 || s["play"].(int) != before+1 {
		t.Fatal("repetir uma", s["index"], s["play"])
	}
	off := "off"
	yes := true
	r.p.Handle(bridge.ClientMsg{T: "player-ui", Player: &bridge.PlayerMsg{Repeat: &off, Shuffle: &yes}})
	for range 30 {
		cur := r.snap()["index"]
		r.p.Handle(msg("player-next", ""))
		if r.snap()["index"] == cur {
			t.Fatal("embaralhar repetiu a atual")
		}
	}
}

func TestFolderErrorSkips(t *testing.T) {
	r := newRig(t)
	r.p.PlayFolder(filepath.Join(musicDir(t), "a.mp3"))
	r.p.Handle(msg("player-status", "error"))
	if s := r.snap(); s["index"] != 1 || s["status"] != "loading" {
		t.Fatal(s)
	}
	r.p.Handle(msg("player-status", "error"))
	r.p.Handle(msg("player-status", "error"))
	if s := r.snap(); s["status"] != "error" || s["error"] != "Não foi possível tocar este arquivo." {
		t.Fatal("todas falharam: para com erro", s["status"], s["error"])
	}
}

func TestRadioErrorStops(t *testing.T) {
	r := newRig(t)
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "a"))
	r.p.Handle(msg("player-status", "error"))
	s := r.snap()
	if s["status"] != "error" || s["error"] != "Rádio fora do ar" || r.relay.clears == 0 {
		t.Fatal(s)
	}
	if len(r.relay.sets) != 1 {
		t.Fatal("tocou outra sozinho")
	}
}

func TestOneSourceAtATime(t *testing.T) {
	r := newRig(t)
	r.p.PlayFolder(filepath.Join(musicDir(t), "a.mp3"))
	oldID := r.p.musicID
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "a"))
	if s := r.snap(); len(s["tracks"].([]TrackView)) != 0 || s["source"] != "radio" {
		t.Fatal(s)
	}
	rec := httptest.NewRecorder()
	r.music.ServeHTTP(rec, httptest.NewRequest("GET", "/"+oldID+"/0", nil))
	if rec.Code != 404 {
		t.Fatal("URL antiga ainda serve")
	}
	clears := r.relay.clears
	r.p.PlayFolder(filepath.Join(musicDir(t), "a.mp3"))
	if r.relay.clears == clears || r.snap()["station"] != (*StationView)(nil) {
		t.Fatal("pasta não limpou a rádio")
	}
}

func TestNextPrevRadio(t *testing.T) {
	r := newRig(t)
	r.store.Update(func(v *Saved) { v.Favorites = []radio.Station{stB, stA} })
	r.p = New(r.p.o)
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "b")) // favorita: anda nas favoritas
	r.p.Handle(msg("player-next", ""))
	if s := r.snap(); s["title"] != "Rádio A" {
		t.Fatal(s["title"])
	}
	r.p.Handle(msg("player-next", ""))
	if s := r.snap(); s["title"] != "Rádio B" {
		t.Fatal("dá a volta", s["title"])
	}
	r.p.Handle(msg("player-play", "c")) // da busca: anda nos resultados
	r.p.Handle(msg("player-prev", ""))
	if s := r.snap(); s["title"] != "Rádio B" {
		t.Fatal(s["title"])
	}
}

func TestReattachStops(t *testing.T) {
	r := newRig(t)
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "a"))
	r.p.Handle(msg("player-status", "playing"))
	r.p.Reattach()
	s := r.snap()
	if s["status"] != "stopped" || r.relay.clears == 0 || s["station"].(*StationView).UUID != "a" {
		t.Fatal(s)
	}
	if r.mp.last().Status != "Stopped" {
		t.Fatal(r.mp.last())
	}
}

func TestCloseUnregisters(t *testing.T) {
	r := newRig(t)
	r.p.Handle(msg("player-toggle", ""))
	if r.snap()["visible"] != true {
		t.Fatal("toggle não mostrou")
	}
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "a"))
	r.p.Handle(msg("player-status", "playing"))
	r.p.Handle(msg("player-toggle", ""))
	if s := r.snap(); s["visible"] != false || s["status"] != "playing" {
		t.Fatal("esconder não para o som", s)
	}
	r.p.Handle(msg("player-close", ""))
	if s := r.snap(); s["visible"] != false || s["status"] != "stopped" || r.mp.closed != 1 {
		t.Fatal(s, r.mp.closed)
	}
}

func TestReopenShowsLastStopped(t *testing.T) {
	r := newRig(t)
	r.store.Update(func(v *Saved) { v.Last = &stA; v.Favorites = []radio.Station{stA} })
	r.p = New(r.p.o)
	r.p.Handle(msg("player-toggle", ""))
	s := r.snap()
	if s["status"] != "stopped" || s["title"] != "Rádio A" || s["station"].(*StationView).UUID != "a" {
		t.Fatal(s)
	}
	r.p.PlayPause() // MPRIS com algo parado: toca
	if s := r.snap(); s["status"] != "loading" || s["url"] != "radio/id1" {
		t.Fatal(s)
	}
}

func TestMPRISCommands(t *testing.T) {
	r := newRig(t)
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "a"))
	r.p.Handle(msg("player-status", "playing"))
	r.p.PlayPause()
	r.p.SetVolume(0.3)
	c := r.cmds()
	if len(c) != 2 || c[0]["cmd"] != "toggle" || c[1]["cmd"] != "volume" || c[1]["value"] != 0.3 {
		t.Fatal(c)
	}
	if r.store.Load().Volume != 0.3 {
		t.Fatal("volume não gravado")
	}
	r.p.Stop()
	if r.snap()["status"] != "stopped" {
		t.Fatal("Stop")
	}
}

func TestOpenSearch(t *testing.T) {
	r := newRig(t)
	var qs []string
	var qmu sync.Mutex
	gate := make(chan struct{}) // a busca só termina depois do primeiro retrato
	r.search = func(q string) ([]radio.Station, error) {
		<-gate
		qmu.Lock()
		qs = append(qs, q)
		qmu.Unlock()
		return []radio.Station{stA}, nil
	}
	r.p.OpenSearch("rock")
	s := r.snap()
	if s["visible"] != true || s["focusSearch"] != true || s["query"] != "rock" || s["ui"].(map[string]any)["drawer"] != true {
		t.Fatal(s)
	}
	close(gate)
	r.searchDone(t)
	if s := r.snap(); s["focusSearch"] != false {
		t.Fatal("focusSearch vale uma vez só")
	}
	r.p.OpenSearch("")
	waitFor(t, "busca vazia", func() bool { qmu.Lock(); defer qmu.Unlock(); return slices.Equal(qs, []string{"rock", ""}) })
}

func TestUIPersists(t *testing.T) {
	r := newRig(t)
	v, x, y, yes := 0.4, 10.0, 20.0, true
	r.p.Handle(bridge.ClientMsg{T: "player-ui", Player: &bridge.PlayerMsg{Volume: &v, X: &x, Y: &y, Collapsed: &yes}})
	got := r.store.Load()
	if got.Volume != 0.4 || *got.X != 10 || *got.Y != 20 || !got.Collapsed {
		t.Fatalf("%+v", got)
	}
}

func TestFavToggle(t *testing.T) {
	r := newRig(t)
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-fav", "a"))
	if f := r.store.Load().Favorites; len(f) != 1 || f[0].UUID != "a" || f[0].URL != "http://a/" {
		t.Fatal(f)
	}
	s := r.snap()
	if fs := s["favorites"].([]StationView); len(fs) != 1 || !fs[0].Fav {
		t.Fatal(fs)
	}
	if rs := s["results"].([]StationView); !rs[0].Fav {
		t.Fatal("resultado não marcado")
	}
	r.p.Handle(msg("player-fav", "a"))
	if len(r.store.Load().Favorites) != 0 {
		t.Fatal("desmarcar")
	}
}

func TestOpenSearchExpandsCollapsed(t *testing.T) {
	r := newRig(t)
	yes := true
	r.p.Handle(bridge.ClientMsg{T: "player-ui", Player: &bridge.PlayerMsg{Collapsed: &yes}})
	r.p.OpenSearch("jazz")
	if ui := r.snap()["ui"].(map[string]any); ui["collapsed"] != false || ui["drawer"] != true {
		t.Fatal(ui)
	}
	if r.store.Load().Collapsed {
		t.Fatal("não gravou")
	}
}

// rádio ao vivo não termina: fim do fluxo é queda
func TestRadioEndedIsError(t *testing.T) {
	r := newRig(t)
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "a"))
	r.p.Handle(msg("player-status", "playing"))
	r.p.Handle(msg("player-status", "ended"))
	if s := r.snap(); s["status"] != "error" || s["error"] != "Rádio fora do ar" {
		t.Fatal(s)
	}
}

// HLS toca direto na página: o endereço passa pela mesma guarda do repasse
func TestHLSCheckedBeforePlaying(t *testing.T) {
	r := newRig(t)
	r.p.o.CheckURL = func(_ context.Context, u string) error { return errors.New("endereço recusado") }
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "c"))
	waitFor(t, "recusa", func() bool { s := r.snap(); return s["status"] == "error" })
	if s := r.snap(); s["error"] != "Rádio fora do ar" || s["url"] != "" {
		t.Fatal(s)
	}
	r.p.o.CheckURL = func(context.Context, string) error { return nil }
	r.p.Handle(msg("player-play", "c"))
	waitFor(t, "url", func() bool { s := r.snap(); return s["url"] == "http://c/x.m3u8" && s["status"] == "loading" })
}

// barramento caiu: o player larga o anúncio e registra de novo no próximo item
func TestMPRISDeadIsDropped(t *testing.T) {
	r := newRig(t)
	starts := 0
	r.p.o.MPRIS = func(mpris.Controller) (MPRISServer, error) { starts++; return r.mp, nil }
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "a"))
	r.mp.mu.Lock()
	r.mp.fail = true
	r.mp.mu.Unlock()
	r.p.Handle(msg("player-status", "playing"))
	r.mp.mu.Lock()
	r.mp.fail = false
	r.mp.mu.Unlock()
	r.p.Handle(msg("player-play", "b"))
	if starts != 2 {
		t.Fatalf("registros: %d", starts)
	}
}

func videoDir(t *testing.T) string {
	d := t.TempDir()
	for _, n := range []string{"a.mp4", "b.webm", "x.mp3"} {
		os.WriteFile(filepath.Join(d, n), []byte("x"), 0o644)
	}
	return d
}

func vid(s map[string]any) map[string]any {
	v, _ := s["video"].(map[string]any)
	return v
}

func TestPlayVideoFolder(t *testing.T) {
	r := newRig(t)
	if err := r.p.PlayVideo(videoDir(t)); err != nil {
		t.Fatal(err)
	}
	s := r.snap()
	id := r.p.videoID
	if s["source"] != "video" || vid(s)["kind"] != "file" || s["url"] != "video/"+id+"/0" ||
		!slices.Equal(names(s), []string{"a", "b"}) || s["analyse"] != false || s["title"] != "a" || s["visible"] != true {
		t.Fatal(s)
	}
	r.p.Handle(msg("player-next", ""))
	if s := r.snap(); s["url"] != "video/"+id+"/1" {
		t.Fatal(s)
	}
	if it, ok := r.videos.Item(id, 1); !ok || it.Name != "b.webm" {
		t.Fatal(it, ok)
	}
}

func TestPlayVideoYouTube(t *testing.T) {
	r := newRig(t)
	link := "https://youtu.be/aqz-KE-bpKQ?t=90"
	if err := r.p.PlayVideo(link); err != nil {
		t.Fatal(err)
	}
	s := r.snap()
	v := vid(s)
	if s["source"] != "video" || v["kind"] != "youtube" || v["id"] != "aqz-KE-bpKQ" || v["start"] != 90 || v["url"] != link ||
		s["title"] != "YouTube" || s["status"] != "loading" {
		t.Fatal(s)
	}
	r.p.Handle(msg("player-title", "Big Buck"))
	if s := r.snap(); s["title"] != "Big Buck" {
		t.Fatal(s)
	}
	r.p.Handle(msg("player-status", "blocked"))
	if s := r.snap(); s["status"] != "error" || s["error"] != "Este vídeo não toca aqui." {
		t.Fatal(s)
	}
}

func TestPlayVideoDirect(t *testing.T) {
	r := newRig(t)
	link := "https://x/Meu%20Filme.mp4"
	if err := r.p.PlayVideo(link); err != nil {
		t.Fatal(err)
	}
	s := r.snap()
	if vid(s)["kind"] != "direct" || s["url"] != link || s["title"] != "Meu Filme" {
		t.Fatal(s)
	}
	r.p.Handle(msg("player-status", "playing"))
	r.p.Handle(msg("player-status", "ended"))
	if s := r.snap(); s["status"] != "stopped" {
		t.Fatal(s)
	}
	r.p.Handle(msg("player-next", "")) // item único: nada
	r.p.Handle(msg("player-status", "error"))
	if s := r.snap(); s["error"] != "Não foi possível tocar este vídeo." {
		t.Fatal(s)
	}
}

func TestPlayVideoRejects(t *testing.T) {
	r := newRig(t)
	err := r.p.PlayVideo("https://x/pagina.html")
	if err == nil || err.Error() != "link não suportado: https://x/pagina.html (só YouTube e links diretos de vídeo)" {
		t.Fatal(err)
	}
	if s := r.snap(); s != nil {
		t.Fatal(s)
	}
}

func TestVideoReplacesRadioAndMusic(t *testing.T) {
	r := newRig(t)
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "a"))
	if err := r.p.PlayVideo("https://youtu.be/aqz-KE-bpKQ"); err != nil {
		t.Fatal(err)
	}
	if s := r.snap(); r.relay.clears == 0 || s["station"] != (*StationView)(nil) {
		t.Fatal(s, r.relay.clears)
	}
	r.p.PlayVideo(videoDir(t))
	id := r.p.videoID
	if err := r.p.PlayFolder(filepath.Join(musicDir(t), "a.mp3")); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.videos.Item(id, 0); ok {
		t.Fatal("registro de vídeo ainda serve")
	}
	if s := r.snap(); vid(s) != nil || s["source"] != "folder" {
		t.Fatal(s)
	}
	r.p.PlayVideo(videoDir(t))
	mid := r.p.musicID
	r.p.Handle(msg("player-play", "b"))
	if _, ok := r.videos.Item(r.p.videoID, 0); ok || mid != "" {
		t.Fatal("vídeo continua depois da rádio")
	}
}

func TestTitleIgnoredOutsideYouTube(t *testing.T) {
	r := newRig(t)
	r.p.PlayVideo(videoDir(t))
	r.p.Handle(msg("player-title", "Falso"))
	if s := r.snap(); s["title"] != "a" {
		t.Fatal(s)
	}
}

func TestVideoSizeSaved(t *testing.T) {
	r := newRig(t)
	if ui := func() map[string]any { r.p.Handle(msg("player-toggle", "")); return r.snap()["ui"].(map[string]any) }(); ui["videoSize"] != "1x" {
		t.Fatal(ui)
	}
	two, bad := "2x", "enorme"
	r.p.Handle(bridge.ClientMsg{T: "player-ui", Player: &bridge.PlayerMsg{VideoSize: &two}})
	r.p.Handle(bridge.ClientMsg{T: "player-ui", Player: &bridge.PlayerMsg{VideoSize: &bad}})
	if ui := r.snap()["ui"].(map[string]any); ui["videoSize"] != "2x" || r.store.Load().VideoSize != "2x" {
		t.Fatal(ui)
	}
}

func TestVideoLinkRestart(t *testing.T) {
	r := newRig(t)
	r.p.PlayVideo("https://x/a.mp4")
	r.p.Handle(msg("player-stop", ""))
	before := r.snap()["play"].(int)
	r.p.Handle(bridge.ClientMsg{T: "player-track", N: 0})
	if s := r.snap(); s["status"] != "loading" || s["play"].(int) != before+1 || s["url"] != "https://x/a.mp4" {
		t.Fatal(s)
	}
}

func TestVideoSizeCustom(t *testing.T) {
	r := newRig(t)
	r.p.Handle(msg("player-toggle", ""))
	c, w, h := "custom", 820.0, 400.0
	r.p.Handle(bridge.ClientMsg{T: "player-ui", Player: &bridge.PlayerMsg{VideoSize: &c, VideoW: &w, VideoH: &h}})
	ui := r.snap()["ui"].(map[string]any)
	if ui["videoSize"] != "custom" || ui["videoW"] != 820.0 || ui["videoH"] != 400.0 {
		t.Fatal(ui)
	}
	if s := r.store.Load(); s.VideoSize != "custom" || s.VideoW != 820 || s.VideoH != 400 {
		t.Fatal(s)
	}
	// sem medidas válidas, custom não vale
	r2 := newRig(t)
	r2.p.Handle(msg("player-toggle", ""))
	tiny := 10.0
	r2.p.Handle(bridge.ClientMsg{T: "player-ui", Player: &bridge.PlayerMsg{VideoSize: &c, VideoW: &tiny, VideoH: &tiny}})
	if ui := r2.snap()["ui"].(map[string]any); ui["videoSize"] != "1x" {
		t.Fatal(ui)
	}
}

func TestPauseForInlineRadio(t *testing.T) {
	r := newRig(t)
	r.p.Handle(msg("player-search", ""))
	r.searchDone(t)
	r.p.Handle(msg("player-play", "a"))
	r.p.Handle(msg("player-status", "playing"))
	r.p.PauseForInline()
	if s := r.snap(); s["status"] != "stopped" {
		t.Fatal(s["status"])
	}
}

func TestPauseForInlineMusic(t *testing.T) {
	r := newRig(t)
	r.p.PlayFolder(filepath.Join(musicDir(t), "a.mp3"))
	r.p.Handle(msg("player-status", "playing"))
	r.p.PauseForInline()
	if c := r.cmds(); len(c) != 1 || c[0]["cmd"] != "pause" {
		t.Fatal(c)
	}
}

func TestPauseForInlineStopped(t *testing.T) {
	r := newRig(t)
	r.p.PlayFolder(filepath.Join(musicDir(t), "a.mp3"))
	r.p.Handle(msg("player-status", "paused"))
	n := len(r.sent)
	r.p.PauseForInline()
	if len(r.sent) != n {
		t.Fatal("mandou algo com o player pausado")
	}
}

func TestPlayVideoAt(t *testing.T) {
	r := newRig(t)
	if err := r.p.PlayVideoAt(filepath.Join(videoDir(t), "a.mp4"), 75.4); err != nil {
		t.Fatal(err)
	}
	if v := vid(r.snap()); v["start"] != 75 {
		t.Fatal(v)
	}
	for _, m := range r.sent { // nenhum retrato com o início errado antes
		if v, ok := m["video"].(map[string]any); ok && m["t"] == "player" && v["start"] != 75 {
			t.Fatal("retrato com start", v["start"])
		}
	}
	r.p.PlayVideoAt("https://youtu.be/dQw4w9WgXcQ", 12)
	if v := vid(r.snap()); v["start"] != 12 || v["kind"] != "youtube" {
		t.Fatal(v)
	}
}
