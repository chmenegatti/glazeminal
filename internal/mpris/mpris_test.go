package mpris

import (
	"bufio"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// privateBus sobe um dbus-daemon de sessão só para o teste.
func privateBus(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("dbus-daemon"); err != nil {
		t.Skip("sem dbus-daemon")
	}
	cmd := exec.Command("dbus-daemon", "--session", "--nofork", "--print-address=1")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Skip("dbus-daemon não subiu:", err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	addr, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(addr)
}

type fakeCtl struct {
	mu    sync.Mutex
	calls []string
	vol   float64
}

func (f *fakeCtl) add(s string) { f.mu.Lock(); f.calls = append(f.calls, s); f.mu.Unlock() }
func (f *fakeCtl) Play()        { f.add("play") }
func (f *fakeCtl) Pause()       { f.add("pause") }
func (f *fakeCtl) PlayPause()   { f.add("playpause") }
func (f *fakeCtl) Stop()        { f.add("stop") }
func (f *fakeCtl) Next()        { f.add("next") }
func (f *fakeCtl) Previous()    { f.add("previous") }
func (f *fakeCtl) SetVolume(v float64) {
	f.mu.Lock()
	f.vol = v
	f.mu.Unlock()
	f.add("volume")
}
func (f *fakeCtl) snapshot() ([]string, float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls), f.vol
}

func client(t *testing.T, addr string) *dbus.Conn {
	t.Helper()
	c, err := dbus.Connect(addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func waitUntil(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 200 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("esperando", what)
}

func TestMPRISCallsController(t *testing.T) {
	addr := privateBus(t)
	ctl := &fakeCtl{}
	s, err := Start(addr, ctl)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	obj := client(t, addr).Object(s.Name(), "/org/mpris/MediaPlayer2")
	for _, m := range []string{"PlayPause", "Next", "Previous", "Stop", "Play", "Pause"} {
		if err := obj.Call("org.mpris.MediaPlayer2.Player."+m, 0).Err; err != nil {
			t.Fatal(m, err)
		}
	}
	if err := obj.SetProperty("org.mpris.MediaPlayer2.Player.Volume", dbus.MakeVariant(0.5)); err != nil {
		t.Fatal(err)
	}
	want := []string{"playpause", "next", "previous", "stop", "play", "pause", "volume"}
	waitUntil(t, "chamadas", func() bool { c, _ := ctl.snapshot(); return len(c) == len(want) })
	calls, vol := ctl.snapshot()
	if !slices.Equal(calls, want) || vol != 0.5 {
		t.Fatal(calls, vol)
	}
}

func TestMPRISMetadataAndSignal(t *testing.T) {
	addr := privateBus(t)
	s, err := Start(addr, &fakeCtl{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c := client(t, addr)
	if err := c.AddMatchSignal(dbus.WithMatchInterface("org.freedesktop.DBus.Properties"), dbus.WithMatchMember("PropertiesChanged")); err != nil {
		t.Fatal(err)
	}
	sig := make(chan *dbus.Signal, 10)
	c.Signal(sig)
	s.Update(State{Status: "Playing", Title: "Música", Artist: "Rádio X", Track: 3, CanNext: true, Volume: 0.8})
	obj := c.Object(s.Name(), "/org/mpris/MediaPlayer2")
	get := func(p string) any {
		v, err := obj.GetProperty("org.mpris.MediaPlayer2.Player." + p)
		if err != nil {
			t.Fatal(p, err)
		}
		return v.Value()
	}
	if get("PlaybackStatus") != "Playing" || get("CanGoNext") != true || get("CanGoPrevious") != false {
		t.Fatal(get("PlaybackStatus"), get("CanGoNext"))
	}
	md := get("Metadata").(map[string]dbus.Variant)
	if md["xesam:title"].Value() != "Música" || !slices.Equal(md["xesam:artist"].Value().([]string), []string{"Rádio X"}) ||
		md["mpris:trackid"].Value() != dbus.ObjectPath("/org/glazeminal/track/3") {
		t.Fatal(md)
	}
	root := func(p string) any {
		v, err := obj.GetProperty("org.mpris.MediaPlayer2." + p)
		if err != nil {
			t.Fatal(p, err)
		}
		return v.Value()
	}
	if root("Identity") != "Glazeminal" || root("DesktopEntry") != "glazeminal" || root("CanQuit") != false || root("CanRaise") != false {
		t.Fatal("raiz")
	}
	select {
	case <-sig:
	case <-time.After(2 * time.Second):
		t.Fatal("sem PropertiesChanged")
	}
}

func TestMPRISCloseReleasesName(t *testing.T) {
	addr := privateBus(t)
	s, err := Start(addr, &fakeCtl{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(s.Name(), "org.mpris.MediaPlayer2.glazeminal.instance") {
		t.Fatal(s.Name())
	}
	c := client(t, addr)
	has := func() bool {
		var ok bool
		c.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, s.Name()).Store(&ok)
		return ok
	}
	if !has() {
		t.Fatal("nome não registrado")
	}
	s.Close()
	waitUntil(t, "nome liberado", func() bool { return !has() })
}

// trocar de item não deixa sobrar artista, capa ou duração do anterior
func TestMPRISMetadataReplaced(t *testing.T) {
	addr := privateBus(t)
	s, err := Start(addr, &fakeCtl{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.Update(State{Status: "Playing", Title: "A", Artist: "Rádio A", ArtURL: "http://a/x.png", Track: 1, Length: time.Minute})
	s.Update(State{Status: "Playing", Title: "B", Track: 2})
	v, err := client(t, addr).Object(s.Name(), "/org/mpris/MediaPlayer2").GetProperty("org.mpris.MediaPlayer2.Player.Metadata")
	if err != nil {
		t.Fatal(err)
	}
	md := v.Value().(map[string]dbus.Variant)
	if a, ok := md["xesam:artist"]; ok && len(a.Value().([]string)) != 0 {
		t.Fatalf("artista velho: %v", md)
	}
	if u, ok := md["mpris:artUrl"]; ok && u.Value() != "" {
		t.Fatalf("capa velha: %v", md)
	}
	if l, ok := md["mpris:length"]; ok && l.Value() != int64(0) {
		t.Fatalf("duração velha: %v", md)
	}
}

// conexão caída não derruba o processo: Update devolve o erro
func TestMPRISUpdateAfterBusGone(t *testing.T) {
	addr := privateBus(t)
	s, err := Start(addr, &fakeCtl{})
	if err != nil {
		t.Fatal(err)
	}
	s.conn.Close()
	if err := s.Update(State{Status: "Playing", Title: "X", Track: 1}); err == nil {
		t.Fatal("sem erro")
	}
	s.Close()
}
