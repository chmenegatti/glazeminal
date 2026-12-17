// Package mpris anuncia o player do Glazeminal no D-Bus de sessão (MPRIS
// 2.2): teclas de mídia e o controle de mídia do GNOME passam a mandar nele.
package mpris

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	path      = "/org/mpris/MediaPlayer2"
	ifaceRoot = "org.mpris.MediaPlayer2"
	ifacePl   = "org.mpris.MediaPlayer2.Player"
)

// Controller recebe os comandos vindos do sistema.
type Controller interface {
	Play()
	Pause()
	PlayPause()
	Stop()
	Next()
	Previous()
	SetVolume(v float64)
}

// State é o que o sistema mostra do player.
type State struct {
	Status           string // Playing | Paused | Stopped
	Title, Artist    string
	ArtURL           string
	Track            int
	Volume           float64
	CanNext, CanPrev bool
	Length           time.Duration // 0 = ao vivo
}

// Server é o player exportado no barramento.
type Server struct {
	conn  *dbus.Conn
	props *prop.Properties
	name  string
	mu    sync.Mutex
	last  State
	first bool
}

type root struct{}

func (root) Raise() *dbus.Error { return nil }
func (root) Quit() *dbus.Error  { return nil }

// player despacha os métodos numa goroutine: o controlador pode demorar
// (fala com a tela) e não deve segurar o barramento.
type player struct{ c Controller }

func (p player) Next() *dbus.Error            { go p.c.Next(); return nil }
func (p player) Previous() *dbus.Error        { go p.c.Previous(); return nil }
func (p player) Pause() *dbus.Error           { go p.c.Pause(); return nil }
func (p player) PlayPause() *dbus.Error       { go p.c.PlayPause(); return nil }
func (p player) Stop() *dbus.Error            { go p.c.Stop(); return nil }
func (p player) Play() *dbus.Error            { go p.c.Play(); return nil }
func (p player) SeekOffset(int64) *dbus.Error { return nil } // Seek no D-Bus
func (p player) SetPosition(dbus.ObjectPath, int64) *dbus.Error {
	return nil
}
func (p player) OpenUri(string) *dbus.Error { return nil }

// Start conecta em addr, exporta o player e pede o nome
// org.mpris.MediaPlayer2.glazeminal.instance<pid>.
func Start(addr string, c Controller) (*Server, error) {
	conn, err := dbus.Connect(addr)
	if err != nil {
		return nil, err
	}
	s := &Server{conn: conn, name: fmt.Sprintf("org.mpris.MediaPlayer2.glazeminal.instance%d", os.Getpid()), first: true}
	if err := conn.Export(root{}, path, ifaceRoot); err != nil {
		conn.Close()
		return nil, err
	}
	if err := conn.ExportWithMap(player{c}, map[string]string{"SeekOffset": "Seek"}, path, ifacePl); err != nil {
		conn.Close()
		return nil, err
	}
	ro := func(v any) *prop.Prop { return &prop.Prop{Value: v, Emit: prop.EmitTrue} }
	props := prop.Map{
		ifaceRoot: {
			"CanQuit":             ro(false),
			"CanRaise":            ro(false),
			"HasTrackList":        ro(false),
			"Identity":            ro("Glazeminal"),
			"DesktopEntry":        ro("glazeminal"),
			"SupportedUriSchemes": ro([]string{}),
			"SupportedMimeTypes":  ro([]string{}),
		},
		ifacePl: {
			"PlaybackStatus": ro("Stopped"),
			"LoopStatus":     ro("None"),
			"Rate":           ro(1.0),
			"Shuffle":        ro(false),
			"Metadata":       ro(map[string]dbus.Variant{"mpris:trackid": dbus.MakeVariant(dbus.ObjectPath("/org/mpris/MediaPlayer2/TrackList/NoTrack"))}),
			"Volume": {Value: 1.0, Writable: true, Emit: prop.EmitTrue, Callback: func(ch *prop.Change) *dbus.Error {
				if v, ok := ch.Value.(float64); ok {
					go c.SetVolume(min(max(v, 0), 1))
				}
				return nil
			}},
			"Position":      {Value: int64(0), Emit: prop.EmitFalse},
			"MinimumRate":   ro(1.0),
			"MaximumRate":   ro(1.0),
			"CanGoNext":     ro(false),
			"CanGoPrevious": ro(false),
			"CanPlay":       ro(true),
			"CanPause":      ro(true),
			"CanSeek":       ro(false),
			"CanControl":    {Value: true, Emit: prop.EmitConst},
		},
	}
	s.props, err = prop.Export(conn, path, props)
	if err != nil {
		conn.Close()
		return nil, err
	}
	node := &introspect.Node{Name: path, Interfaces: []introspect.Interface{
		introspect.IntrospectData, prop.IntrospectData,
		{Name: ifaceRoot, Methods: introspect.Methods(root{}), Properties: s.props.Introspection(ifaceRoot)},
		{Name: ifacePl, Methods: playerMethods(), Properties: s.props.Introspection(ifacePl)},
	}}
	if err := conn.Export(introspect.NewIntrospectable(node), path, "org.freedesktop.DBus.Introspectable"); err != nil {
		conn.Close()
		return nil, err
	}
	reply, err := conn.RequestName(s.name, dbus.NameFlagDoNotQueue)
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		conn.Close()
		if err == nil {
			err = fmt.Errorf("nome %s ocupado", s.name)
		}
		return nil, err
	}
	return s, nil
}

// Name é o nome do player no barramento.
func (s *Server) Name() string { return s.name }

// Update publica o estado; só as propriedades que mudaram emitem
// PropertiesChanged. Erro = a conexão caiu (o barramento reiniciou): quem
// chama larga este servidor e registra outro depois.
func (s *Server) Update(st State) (err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer func() {
		// o prop só tem SetMust, que entra em pânico se a emissão falha
		if r := recover(); r != nil {
			err = fmt.Errorf("mpris: %v", r)
		}
	}()
	old, first := s.last, s.first
	s.last, s.first = st, false
	set := func(name string, v any) { s.props.SetMust(ifacePl, name, v) }
	if first || st.Status != old.Status {
		status := st.Status
		if status == "" {
			status = "Stopped"
		}
		set("PlaybackStatus", status)
	}
	if first || st.Title != old.Title || st.Artist != old.Artist || st.ArtURL != old.ArtURL || st.Track != old.Track || st.Length != old.Length {
		// todas as chaves sempre: o prop mescla o mapa novo no antigo, e
		// uma chave omitida ficaria com o valor do item anterior
		artist := []string{}
		if st.Artist != "" {
			artist = []string{st.Artist}
		}
		md := map[string]dbus.Variant{
			"mpris:trackid": dbus.MakeVariant(dbus.ObjectPath(fmt.Sprintf("/org/glazeminal/track/%d", st.Track))),
			"xesam:title":   dbus.MakeVariant(st.Title),
			"xesam:artist":  dbus.MakeVariant(artist),
			"mpris:artUrl":  dbus.MakeVariant(st.ArtURL),
			"mpris:length":  dbus.MakeVariant(st.Length.Microseconds()),
		}
		set("Metadata", md)
	}
	if first || st.Volume != old.Volume {
		set("Volume", st.Volume)
	}
	if first || st.CanNext != old.CanNext {
		set("CanGoNext", st.CanNext)
	}
	if first || st.CanPrev != old.CanPrev {
		set("CanGoPrevious", st.CanPrev)
	}
	return nil
}

// Close tira o player do barramento.
func (s *Server) Close() {
	s.conn.ReleaseName(s.name)
	s.conn.Close()
}

func playerMethods() []introspect.Method {
	ms := introspect.Methods(player{})
	for i := range ms {
		if ms[i].Name == "SeekOffset" {
			ms[i].Name = "Seek"
		}
	}
	return ms
}
