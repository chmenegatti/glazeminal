// Package player é o estado do mini-player de rádio e música de uma janela:
// fonte atual (rádio ou pasta), fila, favoritas e o anúncio no MPRIS. O som
// toca na tela; o Player manda a ela um retrato completo a cada mudança
// ({t:"player"}) e recebe dela os comandos e o estado real do áudio.
package player

import (
	"cmp"
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/media"
	"github.com/chmenegatti/glazeminal/internal/mpris"
	"github.com/chmenegatti/glazeminal/internal/radio"
	"github.com/chmenegatti/glazeminal/internal/video"
)

const (
	errRadio = "Rádio fora do ar"
	errVideo = "Não foi possível tocar este vídeo."

	minVideoW = 240 // menor player com vídeo (px)
	minVideoH = 135 // menor tela de vídeo (px)
	errEmbed  = "Este vídeo não toca aqui."
	errFile   = "Não foi possível tocar este arquivo."
	errSearch = "Sem conexão com o catálogo de rádios."
)

// MPRISServer é o que o player usa do anúncio no D-Bus.
type MPRISServer interface {
	Update(mpris.State) error
	Close()
}

// Options liga o Player ao resto (tudo opcional menos Send).
type Options struct {
	Send   func(v any)
	Search func(ctx context.Context, q string) ([]radio.Station, error)
	Click  func(uuid string)
	Relay  interface {
		Set(radio.Station) string
		Clear()
	}
	Music  *media.Registry
	Videos *media.Registry // arquivos de vídeo, rota video
	Store  Store
	MPRIS  func(c mpris.Controller) (MPRISServer, error) // nil = sem MPRIS
	// CheckURL confere o endereço de uma rádio HLS, que a página busca
	// direto (sem o repasse); nil = não confere
	CheckURL func(ctx context.Context, rawURL string) error
}

// StationView é a rádio como a tela a vê (com a marca de favorita).
type StationView struct {
	radio.Station
	Fav bool `json:"fav"`
}

// TrackView é uma faixa da pasta na tela.
type TrackView struct {
	Name string `json:"name"`
}

// Player é o player de uma janela. Os métodos são seguros entre goroutines
// (tela, MPRIS, repasse).
type Player struct {
	o  Options
	mu sync.Mutex

	saved       Saved
	visible     bool
	focusSearch bool
	query       string

	source  string // radio | folder | video | ""
	status  string // stopped | loading | playing | paused | error
	errText string
	play    int
	url     string
	analyse bool
	title   string
	sub     string

	station  *radio.Station
	queue    []radio.Station // fila de ⏮ ⏭ da rádio
	tracks   []media.Item
	index    int
	musicID  string
	failures int // erros seguidos na pasta

	vlink   video.Link // fonte vídeo: Kind "file" (pasta, em tracks) | "direct" | "youtube"
	videoID string
	ytTitle string // título que o player do YouTube informou

	results   []radio.Station
	searching bool
	searchErr string
	searchSeq int

	mp       MPRISServer
	track    int
	duration float64
}

// New cria o player com o estado guardado.
func New(o Options) *Player {
	return &Player{o: o, saved: o.Store.Load(), status: "stopped"}
}

// ---- comandos da tela ----

// Handle trata as mensagens player-* da tela.
func (p *Player) Handle(m bridge.ClientMsg) {
	p.mu.Lock()
	defer p.mu.Unlock()
	switch m.T {
	case "player-toggle":
		p.visible = !p.visible
		if p.visible {
			p.prepareShow(true)
		}
	case "player-close":
		p.visible = false
		p.stopLocked()
		if p.mp != nil {
			p.mp.Close()
			p.mp = nil
		}
	case "player-search":
		p.query = m.Text
		p.startSearch(m.Text)
	case "player-play":
		st, list, ok := p.findStation(m.Text)
		if !ok {
			return
		}
		p.playStation(st, list)
	case "player-title":
		if p.source != "video" || p.vlink.Kind != "youtube" || m.Text == "" {
			return
		}
		p.ytTitle, p.title = m.Text, m.Text
	case "player-track":
		if p.source == "video" && !p.listLocked() && m.N == 0 {
			p.startLocked() // link de vídeo: ▶ depois de parar recomeça
			break
		}
		if !p.listLocked() || m.N < 0 || m.N >= len(p.tracks) {
			return
		}
		p.index = m.N
		p.failures = 0
		p.startLocked()
	case "player-fav":
		p.toggleFav(m.Text)
	case "player-next":
		p.step(1)
	case "player-prev":
		p.step(-1)
	case "player-stop":
		p.stopLocked()
	case "player-status":
		if m.Player != nil && m.Player.Duration != nil {
			p.duration = *m.Player.Duration
		}
		p.statusLocked(m.Text)
	case "player-ui":
		p.uiLocked(m.Player)
	default:
		return
	}
	p.sendLocked()
}

// prepareShow: ao mostrar sem nada carregado, a última rádio (parada); sem
// favoritas, a gaveta abre na busca.
func (p *Player) prepareShow(search bool) {
	if p.source == "" && p.saved.Last != nil {
		st := *p.saved.Last
		p.source, p.station, p.title, p.sub = "radio", &st, st.Name, ""
		p.queue = p.queueFor(st)
	}
	if search && len(p.saved.Favorites) == 0 && p.results == nil && !p.searching {
		p.saved.Drawer = true
		p.startSearch("")
	}
}

func (p *Player) findStation(uuid string) (radio.Station, []radio.Station, bool) {
	for _, s := range p.saved.Favorites {
		if s.UUID == uuid {
			return s, p.saved.Favorites, true
		}
	}
	for _, s := range p.results {
		if s.UUID == uuid {
			return s, p.results, true
		}
	}
	if p.station != nil && p.station.UUID == uuid {
		return *p.station, p.queue, true
	}
	return radio.Station{}, nil, false
}

func (p *Player) isFav(uuid string) bool {
	return slices.ContainsFunc(p.saved.Favorites, func(s radio.Station) bool { return s.UUID == uuid })
}

func (p *Player) queueFor(st radio.Station) []radio.Station {
	if p.isFav(st.UUID) {
		return p.saved.Favorites
	}
	if slices.ContainsFunc(p.results, func(s radio.Station) bool { return s.UUID == st.UUID }) {
		return p.results
	}
	return []radio.Station{st}
}

func (p *Player) playStation(st radio.Station, list []radio.Station) {
	p.clearFolder()
	p.source = "radio"
	p.station = &st
	p.queue = slices.Clone(list)
	p.startLocked()
	if p.o.Click != nil {
		go p.o.Click(st.UUID)
	}
	last := st
	p.saved.Last = &last
	p.o.Store.Update(func(v *Saved) { v.Last = &last })
}

// clearFolder esquece a lista da fonte anterior (pasta de música ou de
// vídeo) e o link de vídeo.
func (p *Player) clearFolder() {
	if p.o.Music != nil && p.musicID != "" {
		p.o.Music.Clear(p.musicID)
	}
	if p.o.Videos != nil && p.videoID != "" {
		p.o.Videos.Clear(p.videoID)
	}
	p.tracks, p.musicID, p.videoID, p.index = nil, "", "", 0
	p.vlink, p.ytTitle = video.Link{}, ""
}

// listLocked: a fonte é uma lista de arquivos (pasta de música ou de vídeo).
func (p *Player) listLocked() bool {
	return p.source == "folder" || (p.source == "video" && p.vlink.Kind == "file")
}

// startLocked (re)começa o item atual: a tela carrega url e toca.
func (p *Player) startLocked() {
	p.play++
	p.track++
	p.status, p.errText, p.duration = "loading", "", 0
	switch p.source {
	case "radio":
		st := *p.station
		if st.HLS {
			if p.o.Relay != nil {
				p.o.Relay.Clear()
			}
			p.url, p.analyse = st.URL, false
			if p.o.CheckURL != nil {
				p.url = "" // só depois da guarda
				go p.checkHLS(p.play, st.URL)
			}
		} else {
			id := ""
			if p.o.Relay != nil {
				id = p.o.Relay.Set(st)
			}
			p.url, p.analyse = "radio/"+id, true
		}
		p.title, p.sub = st.Name, ""
	case "folder":
		p.url = fmt.Sprintf("music/%s/%d", p.musicID, p.index)
		p.analyse = true
		p.title = trackName(p.tracks[p.index].Name)
		p.sub = ""
	case "video":
		p.analyse, p.sub = false, ""
		switch p.vlink.Kind {
		case "file":
			p.url = fmt.Sprintf("video/%s/%d", p.videoID, p.index)
			p.title = trackName(p.tracks[p.index].Name)
		case "direct":
			p.url, p.title = p.vlink.URL, p.vlink.Title
		case "youtube":
			p.url, p.title = "", cmp.Or(p.ytTitle, "YouTube")
		}
	}
	p.ensureMPRIS()
}

// checkHLS libera o endereço HLS para a página se a guarda aceitar; play
// identifica o pedido (outro item escolhido no meio descarta a resposta).
func (p *Player) checkHLS(play int, u string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := p.o.CheckURL(ctx, u)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.play != play || p.status != "loading" {
		return
	}
	if err != nil {
		p.status, p.errText = "error", errRadio
	} else {
		p.play++ // a página toca quando play muda com url
		p.url = u
	}
	p.updateMPRIS()
	p.sendLocked()
}

func trackName(n string) string { return strings.TrimSuffix(n, filepath.Ext(n)) }

func (p *Player) stopLocked() {
	p.status = "stopped"
	if p.source == "radio" && p.o.Relay != nil {
		p.o.Relay.Clear()
	}
}

func (p *Player) step(d int) {
	switch p.source {
	case "radio":
		if p.station == nil || len(p.queue) == 0 {
			return
		}
		i := slices.IndexFunc(p.queue, func(s radio.Station) bool { return s.UUID == p.station.UUID })
		n := len(p.queue)
		st := p.queue[((i+d)%n+n)%n]
		p.playStation(st, p.queue)
	case "folder", "video":
		if !p.listLocked() {
			return // link de vídeo: item único
		}
		n := len(p.tracks)
		next := p.index + d
		if p.saved.Shuffle && d > 0 && n > 1 {
			next = rand.IntN(n - 1)
			if next >= p.index {
				next++
			}
		}
		if next < 0 || next >= n {
			if p.saved.Repeat != "all" {
				return
			}
			next = (next%n + n) % n
		}
		p.index = next
		p.failures = 0
		p.startLocked()
	}
}

// statusLocked aplica o que a tela informa do áudio.
func (p *Player) statusLocked(s string) {
	switch s {
	case "playing", "paused":
		if p.status == "stopped" || p.status == "error" {
			return // resposta atrasada de algo já parado
		}
		p.status = s
		p.failures = 0
	case "ended":
		if p.source == "video" && !p.listLocked() {
			p.status = "stopped"
			return
		}
		if !p.listLocked() {
			// rádio ao vivo não termina: o fluxo caiu
			p.stopLocked()
			p.status, p.errText = "error", errRadio
			return
		}
		switch {
		case p.saved.Repeat == "one":
			p.startLocked()
		case p.saved.Shuffle && len(p.tracks) > 1, p.index+1 < len(p.tracks), p.saved.Repeat == "all":
			p.step(1)
		default:
			p.status = "stopped"
		}
	case "blocked": // o dono do vídeo do YouTube não deixa incorporar
		if p.source == "video" && p.vlink.Kind == "youtube" {
			p.status, p.errText = "error", errEmbed
		}
	case "error":
		if p.source == "video" && !p.listLocked() {
			p.status, p.errText = "error", errVideo
			return
		}
		if p.listLocked() {
			p.failures++
			if p.failures < len(p.tracks) && (p.index+1 < len(p.tracks) || p.saved.Repeat == "all") {
				f := p.failures
				p.step(1)
				p.failures = f
				return
			}
			p.status, p.errText = "error", errFile
			if p.source == "video" {
				p.errText = errVideo
			}
			return
		}
		p.stopLocked()
		p.status, p.errText = "error", errRadio
	}
}

func (p *Player) uiLocked(m *bridge.PlayerMsg) {
	if m == nil {
		return
	}
	apply := func(v *Saved) {
		if m.Volume != nil {
			v.Volume = min(max(*m.Volume, 0), 1)
		}
		if m.X != nil {
			v.X = m.X
		}
		if m.Y != nil {
			v.Y = m.Y
		}
		if m.Collapsed != nil {
			v.Collapsed = *m.Collapsed
		}
		if m.Drawer != nil {
			v.Drawer = *m.Drawer
		}
		if m.Shuffle != nil {
			v.Shuffle = *m.Shuffle
		}
		if m.Repeat != nil && (*m.Repeat == "off" || *m.Repeat == "all" || *m.Repeat == "one") {
			v.Repeat = *m.Repeat
		}
		if m.VideoSize != nil && (*m.VideoSize == "1x" || *m.VideoSize == "2x" || *m.VideoSize == "fill") {
			v.VideoSize = *m.VideoSize
		}
		// custom: arrastado pela alça; só com medidas de verdade
		if m.VideoSize != nil && *m.VideoSize == "custom" && m.VideoW != nil && m.VideoH != nil &&
			*m.VideoW >= minVideoW && *m.VideoH >= minVideoH {
			v.VideoSize, v.VideoW, v.VideoH = "custom", *m.VideoW, *m.VideoH
		}
	}
	apply(&p.saved)
	p.o.Store.Update(apply)
}

func (p *Player) toggleFav(uuid string) {
	st, _, ok := p.findStation(uuid)
	if !ok {
		return
	}
	add := !p.isFav(uuid)
	edit := func(v *Saved) {
		v.Favorites = slices.DeleteFunc(v.Favorites, func(s radio.Station) bool { return s.UUID == uuid })
		if add {
			v.Favorites = append(v.Favorites, st)
		}
	}
	p.o.Store.Update(edit)
	p.saved.Favorites = p.o.Store.Load().Favorites // inclui as de outras janelas
	if p.o.Store.Path == "" {
		edit(&p.saved)
	}
}

// ---- busca ----

func (p *Player) startSearch(q string) {
	p.searchSeq++
	seq := p.searchSeq
	p.searching, p.searchErr = true, ""
	if p.o.Search == nil {
		p.searching, p.searchErr = false, errSearch
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := p.o.Search(ctx, q)
		p.mu.Lock()
		defer p.mu.Unlock()
		if seq != p.searchSeq {
			return // chegou outra busca depois
		}
		p.searching = false
		if err != nil {
			p.searchErr, p.results = errSearch, []radio.Station{}
		} else {
			p.searchErr, p.results = "", res
			if p.results == nil {
				p.results = []radio.Station{}
			}
		}
		p.sendLocked()
	}()
}

// ---- entradas do Go ----

// PlayFolder toca a pasta de abs (música já validada), começando nela.
func (p *Player) PlayFolder(abs string) error {
	v, err := media.ListAudio(abs)
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.o.Music == nil {
		return fmt.Errorf("player indisponível")
	}
	if p.source == "radio" && p.o.Relay != nil {
		p.o.Relay.Clear()
	}
	p.clearFolder()
	p.station, p.queue = nil, nil
	p.source = "folder"
	p.musicID = p.o.Music.Set(v)
	p.tracks, p.index, p.failures = v.Items, v.Index, 0
	p.visible = true
	p.startLocked()
	p.sendLocked()
	return nil
}

// PlayVideo toca no player um vídeo: target é um caminho absoluto (arquivo
// ou pasta, de glz video ou do Ctrl+clique) ou um link (YouTube ou link
// direto de vídeo).
func (p *Player) PlayVideo(target string) error { return p.playVideo(target, -1) }

// playVideo: at < 0 = o início do link (t= do YouTube) ou 0.
func (p *Player) playVideo(target string, at float64) error {
	var l video.Link
	var v media.View
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		var ok bool
		if l, ok = video.ParseLink(target); !ok {
			return fmt.Errorf("link não suportado: %s (só YouTube e links diretos de vídeo)", target)
		}
	} else {
		abs := target
		if fi, err := os.Stat(abs); err == nil && fi.IsDir() {
			f, ok := media.FirstVideo(abs)
			if !ok {
				return fmt.Errorf("nenhum vídeo em %s", abs)
			}
			abs = f
		}
		var err error
		if v, err = media.ListVideo(abs); err != nil {
			return err
		}
		l = video.Link{Kind: "file"}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if l.Kind == "file" && p.o.Videos == nil {
		return fmt.Errorf("player indisponível")
	}
	if p.source == "radio" && p.o.Relay != nil {
		p.o.Relay.Clear()
	}
	p.clearFolder()
	p.station, p.queue = nil, nil
	if at >= 0 {
		l.Start = int(at)
	}
	p.source, p.vlink = "video", l
	if l.Kind == "file" {
		p.videoID = p.o.Videos.Set(v)
		p.tracks, p.index = v.Items, v.Index
	}
	p.failures = 0
	p.visible = true
	p.startLocked()
	p.sendLocked()
	return nil
}

// PlayVideoAt é PlayVideo começando em at segundos (⇱ de um vídeo da saída).
func (p *Player) PlayVideoAt(target string, at float64) error { return p.playVideo(target, at) }

// PauseForInline: um vídeo ou áudio da saída começou a tocar. Música e
// vídeo da TV pausam; rádio para (ao vivo não tem pausa). Não retoma sozinho.
func (p *Player) PauseForInline() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.status != "playing" && p.status != "loading" {
		return
	}
	if p.source == "radio" {
		p.stopLocked()
		p.sendLocked()
		return
	}
	p.cmdLocked("pause", nil)
}

// OpenSearch mostra o player com a gaveta aberta na busca de q.
func (p *Player) OpenSearch(q string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.visible = true
	if p.source == "" {
		p.prepareShow(false) // a busca é a de q
	}
	p.focusSearch, p.query = true, q
	p.saved.Drawer, p.saved.Collapsed = true, false // a busca precisa aparecer
	p.o.Store.Update(func(v *Saved) { v.Drawer, v.Collapsed = true, false })
	p.startSearch(q)
	p.sendLocked()
}

// Title é o "tocando agora" vindo do repasse da rádio.
func (p *Player) Title(t string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.source != "radio" || p.station == nil || t == "" {
		return
	}
	p.title, p.sub = t, p.station.Name
	p.sendLocked()
}

// Reattach: a página recarregou e o <audio> novo nasce mudo; o player para
// (nada volta a tocar sozinho) e mantém o item no visor.
func (p *Player) Reattach() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.status != "stopped" {
		p.stopLocked()
		if p.source != "radio" {
			p.status = "stopped"
		}
	}
	p.sendLocked()
}

// ---- mpris.Controller ----

func (p *Player) Play() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.status == "stopped" || p.status == "error" {
		p.resumeLocked()
		return
	}
	p.cmdLocked("play", nil)
}

func (p *Player) Pause() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.cmdLocked("pause", nil)
}

func (p *Player) PlayPause() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.status == "stopped" || p.status == "error" {
		p.resumeLocked()
		return
	}
	p.cmdLocked("toggle", nil)
}

func (p *Player) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stopLocked()
	p.sendLocked()
}

func (p *Player) Next() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.step(1)
	p.sendLocked()
}

func (p *Player) Previous() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.step(-1)
	p.sendLocked()
}

func (p *Player) SetVolume(v float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	v = min(max(v, 0), 1)
	p.saved.Volume = v
	p.o.Store.Update(func(s *Saved) { s.Volume = v })
	p.cmdLocked("volume", v)
}

// resumeLocked toca de novo o item carregado (parado ou com erro).
func (p *Player) resumeLocked() {
	if (p.source == "radio" && p.station != nil) || (p.source == "folder" && len(p.tracks) > 0) {
		p.startLocked()
		p.sendLocked()
	}
}

func (p *Player) cmdLocked(cmd string, v any) {
	m := map[string]any{"t": "player-cmd", "cmd": cmd}
	if v != nil {
		m["value"] = v
	}
	p.o.Send(m)
	p.updateMPRIS()
}

// ---- retrato ----

func (p *Player) ensureMPRIS() {
	if p.mp != nil || p.o.MPRIS == nil {
		return
	}
	if s, err := p.o.MPRIS(p); err == nil {
		p.mp = s
	}
}

func (p *Player) updateMPRIS() {
	if p.mp == nil {
		return
	}
	status := "Stopped"
	switch p.status {
	case "playing", "loading":
		status = "Playing"
	case "paused":
		status = "Paused"
	}
	st := mpris.State{Status: status, Title: p.title, Artist: p.sub, Track: p.track, Volume: p.saved.Volume}
	switch p.source {
	case "radio":
		if p.station != nil {
			st.ArtURL = p.station.Favicon
			if st.Artist == "" {
				st.Artist = p.station.Name
				if st.Title == st.Artist {
					st.Artist = ""
				}
			}
		}
		st.CanNext, st.CanPrev = len(p.queue) > 1, len(p.queue) > 1
	case "folder", "video":
		st.Length = time.Duration(p.duration * float64(time.Second))
		if !p.listLocked() {
			break
		}
		st.CanNext = p.index+1 < len(p.tracks) || p.saved.Repeat == "all" || (p.saved.Shuffle && len(p.tracks) > 1)
		st.CanPrev = p.index > 0 || p.saved.Repeat == "all"
		st.Length = time.Duration(p.duration * float64(time.Second))
	}
	if err := p.mp.Update(st); err != nil {
		p.mp.Close()
		p.mp = nil // o barramento caiu: registra de novo no próximo item
	}
}

func (p *Player) views(list []radio.Station) []StationView {
	out := make([]StationView, 0, len(list))
	for _, s := range list {
		out = append(out, StationView{Station: s, Fav: p.isFav(s.UUID)})
	}
	return out
}

func (p *Player) sendLocked() {
	var station *StationView
	if p.station != nil {
		station = &StationView{Station: *p.station, Fav: p.isFav(p.station.UUID)}
	}
	tracks := make([]TrackView, 0, len(p.tracks))
	for _, t := range p.tracks {
		tracks = append(tracks, TrackView{Name: trackName(t.Name)})
	}
	var results []StationView
	if p.results != nil {
		results = p.views(p.results)
	} else {
		results = []StationView{}
	}
	s := p.saved
	var x, y any
	if s.X != nil {
		x = *s.X
	}
	if s.Y != nil {
		y = *s.Y
	}
	var vid map[string]any
	if p.source == "video" {
		vid = map[string]any{"kind": p.vlink.Kind, "url": p.vlink.URL, "id": p.vlink.ID, "start": p.vlink.Start}
	}
	p.o.Send(map[string]any{
		"t": "player", "visible": p.visible, "focusSearch": p.focusSearch, "query": p.query,
		"source": p.source, "status": p.status, "error": p.errText, "play": p.play,
		"url": p.url, "analyse": p.analyse, "title": p.title, "sub": p.sub, "live": p.source == "radio",
		"station": station, "tracks": tracks, "index": p.index, "video": vid,
		"results": results, "searching": p.searching, "searchError": p.searchErr,
		"favorites": p.views(p.saved.Favorites),
		"ui": map[string]any{"volume": s.Volume, "x": x, "y": y, "collapsed": s.Collapsed,
			"drawer": s.Drawer, "shuffle": s.Shuffle, "repeat": s.Repeat, "videoSize": s.VideoSize,
			"videoW": s.VideoW, "videoH": s.VideoH},
	})
	p.focusSearch = false
	p.updateMPRIS()
}
