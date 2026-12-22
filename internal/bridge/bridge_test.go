package bridge

import (
	"bytes"
	"context"
	"encoding/binary"
	"flag"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/chmenegatti/glazeminal/internal/screen"
	"github.com/coder/websocket"
)

var update = flag.Bool("update", false, "regrava testdata/frame_v5.bin")

func sampleFrame() *screen.Frame {
	pal := screen.DefaultPalette()
	title := "título"
	cells := []screen.Cell{
		{Ch: 'a'},
		{Ch: 'e', Cluster: 1},
		{Ch: 'c', FG: screen.Indexed(1), BG: screen.RGB(1, 2, 3), UL: screen.Indexed(200),
			Attr: screen.Bold | screen.ULCurly, Link: 2},
	}
	return &screen.Frame{
		Cols: 3, Rows: 2, CursorX: 1, CursorY: 0,
		Cursor: screen.CursorBar, CursorVisible: true, CursorBlink: true,
		Viewport: 5, ScrollbackLen: 70000,
		Lines: []screen.FrameRow{{
			Y: 1, Cells: cells, Clusters: map[int]string{1: "é"},
			Selected: []bool{false, true, false}, Mark: 6 | 8, Exit: 2, Folded: 70000,
		}},
		Palette: &pal, Title: &title, Marks: true,
	}
}

func TestEncodeFrameLayout(t *testing.T) {
	b := EncodeFrame(9, 7, sampleFrame())
	le := binary.LittleEndian
	if b[0] != 'F' || b[1] != ProtocolVersion {
		t.Fatalf("cabeçalho: %q %d", b[0], b[1])
	}
	if b[1] != 5 || le.Uint32(b[2:]) != 9 {
		t.Fatal("versão 5 com pane 9 logo depois")
	}
	if le.Uint32(b[6:]) != 7 || le.Uint16(b[10:]) != 3 || le.Uint16(b[12:]) != 2 ||
		le.Uint16(b[14:]) != 1 || le.Uint16(b[16:]) != 0 {
		t.Fatal("seq/cols/rows/cursor")
	}
	if b[18] != 0b1011 { // visível, pisca, estilo 2 (barra)
		t.Fatalf("cursor byte = %08b", b[18])
	}
	if b[19] != 0b1011 { // paleta + título + marcas
		t.Fatalf("flags = %08b", b[19])
	}
	if le.Uint32(b[20:]) != 5 || le.Uint32(b[24:]) != 70000 || le.Uint16(b[28:]) != 1 {
		t.Fatal("viewport/sblen/nrows")
	}
	o := 30
	if le.Uint32(b[o+4*1:]) != 0xcd3131 || le.Uint32(b[o+256*4:]) != 0xd4d4d4 {
		t.Fatal("paleta")
	}
	o += 259 * 4
	tl := int(le.Uint16(b[o:]))
	if string(b[o+2:o+2+tl]) != "título" {
		t.Fatal("título")
	}
	o += 2 + tl
	if le.Uint16(b[o:]) != 1 || le.Uint16(b[o+2:]) != 1 || b[o+4] != 14 || b[o+5] != 2 ||
		le.Uint32(b[o+6:]) != 70000 {
		t.Fatal("y / nclusters / marca / código / recolhidas")
	}
	o += 10
	if le.Uint16(b[o:]) != 1 || string(b[o+4:o+4+int(le.Uint16(b[o+2:]))]) != "é" {
		t.Fatal("cluster")
	}
	o += 4 + len("é")
	cell1 := b[o+CellBytes:]
	if le.Uint32(cell1)&(1<<31) == 0 {
		t.Fatal("bit de seleção da célula 1")
	}
	cell2 := b[o+2*CellBytes:]
	if le.Uint32(cell2) != 'c' || le.Uint32(cell2[4:]) != uint32(screen.Indexed(1)) ||
		le.Uint32(cell2[8:]) != uint32(screen.RGB(1, 2, 3)) || le.Uint32(cell2[12:]) != uint32(screen.Indexed(200)) ||
		le.Uint16(cell2[16:]) != uint16(screen.Bold|screen.ULCurly) || le.Uint16(cell2[18:]) != 2 {
		t.Fatal("célula 2")
	}
	if len(b) != o+3*CellBytes {
		t.Fatalf("tamanho %d, esperado %d", len(b), o+3*CellBytes)
	}
}

func TestEncodeFrameGolden(t *testing.T) {
	b := EncodeFrame(9, 7, sampleFrame())
	if *update {
		os.WriteFile("testdata/frame_v5.bin", b, 0o644)
	}
	want, err := os.ReadFile("testdata/frame_v5.bin")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, want) {
		t.Fatal("frame v3 mudou: o formato é contrato com o front (rode -update só se for intencional)")
	}
}

func TestEncodeControl(t *testing.T) {
	if got := string(EncodeControl(map[string]string{"t": "bell"})); got != `C{"t":"bell"}` {
		t.Fatalf("got %q", got)
	}
}

var assets = fstest.MapFS{"index.html": {Data: []byte("<html>ok</html>")}}

func TestServerRejectsBadToken(t *testing.T) {
	srv, err := NewServer(assets, nil, func(*Conn) {}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	base := strings.TrimSuffix(srv.URL(), "/")
	host := base[:strings.LastIndex(base, "/")]
	for _, u := range []string{host + "/", host + "/errado/", host + "/errado/ws"} {
		res, err := http.Get(u)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusForbidden {
			t.Fatalf("%s: status %d", u, res.StatusCode)
		}
	}
	res, err := http.Get(srv.URL())
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("com token: %v %v", err, res)
	}
}

func dial(t *testing.T, srv *Server) (*websocket.Conn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ws := "ws" + strings.TrimPrefix(srv.URL(), "http") + "ws"
	c, res, err := websocket.Dial(ctx, ws, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": {srv.URL()}},
	})
	if res != nil && res.StatusCode == http.StatusConflict {
		return nil, errConflict
	}
	return c, err
}

var errConflict = os.ErrExist

func TestSecondConnReplacesFirst(t *testing.T) {
	var active, maxActive, calls atomic.Int32
	srv, _ := NewServer(assets, nil, func(c *Conn) {
		calls.Add(1)
		n := active.Add(1)
		for {
			m := maxActive.Load()
			if n <= m || maxActive.CompareAndSwap(m, n) {
				break
			}
		}
		defer active.Add(-1)
		for {
			if _, err := c.Recv(); err != nil {
				return
			}
		}
	}, nil)
	defer srv.Close()
	c1, err := dial(t, srv)
	if err != nil {
		t.Fatal(err)
	}
	defer c1.CloseNow()
	waitCond(t, func() bool { return calls.Load() == 1 })
	c2, err := dial(t, srv) // recarregar a página: não pode levar 409
	if err != nil {
		t.Fatalf("segunda conexão: %v", err)
	}
	defer c2.CloseNow()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, _, err := c1.Read(ctx); err == nil || ctx.Err() != nil {
		t.Fatalf("a primeira conexão deveria ser fechada: %v", err)
	}
	waitCond(t, func() bool { return calls.Load() == 2 })
	if m := maxActive.Load(); m != 1 {
		t.Fatalf("onConn rodou em paralelo (%d)", m)
	}
}

func waitCond(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("timeout")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestRoundTrip(t *testing.T) {
	got := make(chan ClientMsg, 1)
	srv, _ := NewServer(assets, nil, func(c *Conn) {
		m, err := c.Recv()
		if err != nil {
			return
		}
		got <- m
		c.Send(EncodeFrame(0, 1, sampleFrame()))
		c.Recv() // espera o cliente fechar
	}, nil)
	defer srv.Close()
	c, err := dial(t, srv)
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	ctx := context.Background()
	c.Write(ctx, websocket.MessageText, []byte(`{"t":"resize","cols":90,"rows":30}`))
	m := <-got
	if m.T != "resize" || m.Cols != 90 || m.Rows != 30 {
		t.Fatalf("mensagem = %+v", m)
	}
	typ, b, err := c.Read(ctx)
	if err != nil || typ != websocket.MessageBinary || b[0] != 'F' {
		t.Fatalf("frame: %v %v", typ, err)
	}
}

func TestClientMsgKey(t *testing.T) {
	m, err := ParseClientMsg([]byte(`{"t":"key","key":{"code":"KeyA","key":"a","text":"a","mods":4,"kind":1}}`))
	if err != nil || m.Key == nil || m.Key.Code != "KeyA" || m.Key.Mods != 4 {
		t.Fatalf("%+v %v", m, err)
	}
}

func TestEncodeFrameClampsLongStrings(t *testing.T) {
	f := sampleFrame()
	long := strings.Repeat("x", 70000)
	f.Title = &long
	b := EncodeFrame(0, 1, f)
	o := HeaderBytes + 259*4
	n := int(binary.LittleEndian.Uint16(b[o:]))
	if n != 65535 || string(b[o+2:o+2+n]) != long[:n] {
		t.Fatalf("comprimento declarado %d não bate com os bytes", n)
	}
	if b[o+2+n] != 0 || b[o+2+n+1] != 0 { // y da linha 0 é 1 → u16 LE 01 00; checa alinhamento
		if binary.LittleEndian.Uint16(b[o+2+n:]) != 1 {
			t.Fatal("linha seguinte desalinhada")
		}
	}
}

func TestMediaBehindToken(t *testing.T) {
	media := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(r.URL.Path)) })
	srv, err := NewServer(assets, map[string]http.Handler{"media": media}, func(*Conn) {}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	get := func(u string) (int, string) {
		res, err := http.Get(u)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	if code, body := get(srv.URL() + "media/abc/0"); code != 200 || body != "/abc/0" {
		t.Fatalf("%d %q", code, body)
	}
	base := strings.TrimSuffix(srv.URL(), "/")
	host := base[:strings.LastIndex(base, "/")]
	if code, _ := get(host + "/errado/media/abc/0"); code != http.StatusForbidden {
		t.Fatalf("token errado: %d", code)
	}
	none, _ := NewServer(assets, nil, func(*Conn) {}, nil)
	defer none.Close()
	if code, _ := get(none.URL() + "media/abc/0"); code != http.StatusNotFound {
		t.Fatalf("sem mídia: %d", code)
	}
}

func TestRoutesBehindToken(t *testing.T) {
	echo := func(tag string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(tag + r.URL.Path)) })
	}
	srv, err := NewServer(assets, map[string]http.Handler{"media": echo("m"), "music": echo("s"), "radio": echo("r"), "nil": nil}, func(*Conn) {}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	get := func(u string) (int, string) {
		res, err := http.Get(u)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	for path, want := range map[string]string{"music/x/1": "s/x/1", "radio/abc": "r/abc", "media/a/0": "m/a/0"} {
		if code, body := get(srv.URL() + path); code != 200 || body != want {
			t.Fatalf("%s: %d %q", path, code, body)
		}
	}
	if code, _ := get(srv.URL() + "nil/x"); code != http.StatusNotFound {
		t.Fatalf("handler nil: %d", code)
	}
	base := strings.TrimSuffix(srv.URL(), "/")
	host := base[:strings.LastIndex(base, "/")]
	if code, _ := get(host + "/errado/radio/abc"); code != http.StatusForbidden {
		t.Fatalf("token errado: %d", code)
	}
}

func TestServerOrigin(t *testing.T) {
	s, err := NewServer(fstest.MapFS{}, nil, func(*Conn) {}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if o := s.Origin(); !strings.HasPrefix(s.URL(), o+"/") || strings.Count(o, "/") != 2 {
		t.Fatalf("Origin %q, URL %q", o, s.URL())
	}
}

func TestServerOpenRoute(t *testing.T) {
	open := map[string]http.Handler{"p": http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("aberto " + r.URL.Path))
	})}
	srv, err := NewServer(assets, nil, func(*Conn) {}, open)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	for u, want := range map[string]string{
		srv.Origin() + "/p/tok/a.html": "aberto /p/tok/a.html",
		srv.Origin() + "/p":            "",
		srv.Origin() + "/px/a":         "",
		srv.URL() + "p/tok/a.html":     "", // dentro do token mestre não é a rota aberta
	} {
		res, err := http.Get(u)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if want != "" && string(b) != want || want == "" && strings.HasPrefix(string(b), "aberto") {
			t.Errorf("%s: %d %q", u, res.StatusCode, b)
		}
	}
}
