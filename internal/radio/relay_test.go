package radio

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func icyServer(t *testing.T, audio []byte, meta string) (*httptest.Server, *atomic.Int32) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("Icy-MetaData") != "1" {
			t.Errorf("sem Icy-MetaData")
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		w.Header().Set("icy-metaint", "16")
		w.Write(icyStream(audio, 16, meta))
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestRelayServesAudioAndTitle(t *testing.T) {
	audio := []byte(strings.Repeat("A", 16) + strings.Repeat("B", 16))
	srv, _ := icyServer(t, audio, "StreamTitle='Agora';")
	var mu sync.Mutex
	var title string
	r := &Relay{AllowPrivate: true, OnTitle: func(s string) { mu.Lock(); title = s; mu.Unlock() }}
	id := r.Set(Station{UUID: "x", URL: srv.URL + "/stream"})
	rec := get(t, r, "/"+id)
	if rec.Code != 200 || rec.Body.String() != string(audio) {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "audio/mpeg" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(rec.Header())
	}
	mu.Lock()
	defer mu.Unlock()
	if title != "Agora" {
		t.Fatalf("título %q", title)
	}
}

func TestRelayResolvesPLSAndM3U(t *testing.T) {
	audio := []byte(strings.Repeat("Z", 16))
	stream, _ := icyServer(t, audio, "")
	lists := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/a.pls":
			io.WriteString(w, "[playlist]\nNumberOfEntries=1\nFile1="+stream.URL+"/s\nTitle1=x\n")
		case "/b.m3u":
			io.WriteString(w, "#EXTM3U\n#EXTINF:-1,x\n"+stream.URL+"/s\n")
		case "/loop.m3u":
			io.WriteString(w, "http://"+r.Host+"/loop.m3u\n")
		}
	}))
	defer lists.Close()
	r := &Relay{AllowPrivate: true}
	for _, p := range []string{"/a.pls", "/b.m3u"} {
		id := r.Set(Station{URL: lists.URL + p})
		if rec := get(t, r, "/"+id); rec.Code != 200 || rec.Body.String() != string(audio) {
			t.Fatalf("%s: %d %q", p, rec.Code, rec.Body.String())
		}
	}
	id := r.Set(Station{URL: lists.URL + "/loop.m3u"})
	if rec := get(t, r, "/"+id); rec.Code != http.StatusBadGateway {
		t.Fatalf("lista em laço: %d", rec.Code)
	}
}

func TestRelayUnknownIDAndSwitch(t *testing.T) {
	srv, _ := icyServer(t, []byte(strings.Repeat("A", 16)), "")
	r := &Relay{AllowPrivate: true}
	if rec := get(t, r, "/nada"); rec.Code != 404 {
		t.Fatal(rec.Code)
	}
	old := r.Set(Station{URL: srv.URL})
	r.Set(Station{URL: srv.URL})
	if rec := get(t, r, "/"+old); rec.Code != 404 {
		t.Fatal("id antigo ainda vale")
	}
	cur := r.Set(Station{URL: srv.URL})
	r.Clear()
	if rec := get(t, r, "/"+cur); rec.Code != 404 {
		t.Fatal("Clear não invalidou")
	}
}

func TestRelayRefusesPrivate(t *testing.T) {
	srv, hits := icyServer(t, []byte(strings.Repeat("A", 16)), "")
	r := &Relay{}
	id := r.Set(Station{URL: srv.URL})
	rec := get(t, r, "/"+id)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "Rádio fora do ar") {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	if hits.Load() != 0 {
		t.Fatal("conexão chegou ao servidor local")
	}
}

func TestGuardedDialer(t *testing.T) {
	d := guardedDialer(false)
	for _, a := range []string{"127.0.0.1:80", "10.0.0.1:80", "172.16.0.1:80", "192.168.1.1:80", "169.254.1.1:80", "[::1]:80", "[fc00::1]:80", "[fe80::1]:80", "0.0.0.0:80"} {
		if _, err := d.DialContext(context.Background(), "tcp", a); err == nil || !strings.Contains(err.Error(), "recusado") {
			t.Fatalf("%s: %v", a, err)
		}
	}
}

func TestRelaySwitchClosesOldStream(t *testing.T) {
	closed := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		w.Write([]byte("x"))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(closed)
	}))
	defer srv.Close()
	r := &Relay{AllowPrivate: true}
	id := r.Set(Station{URL: srv.URL})
	pr, pw := io.Pipe()
	go func() {
		rec := &pipeWriter{h: http.Header{}, w: pw}
		r.ServeHTTP(rec, httptest.NewRequest("GET", "/"+id, nil))
		pw.Close()
	}()
	buf := make([]byte, 1)
	if _, err := pr.Read(buf); err != nil {
		t.Fatal(err)
	}
	r.Set(Station{URL: srv.URL})
	<-closed
	go io.Copy(io.Discard, pr)
}

type pipeWriter struct {
	h http.Header
	w io.Writer
}

func (p *pipeWriter) Header() http.Header         { return p.h }
func (p *pipeWriter) Write(b []byte) (int, error) { return p.w.Write(b) }
func (p *pipeWriter) WriteHeader(int)             {}
func (p *pipeWriter) Flush()                      {}

func TestFirstEntry(t *testing.T) {
	for in, want := range map[string]string{
		"[playlist]\nfile1=http://a/s\n":                       "http://a/s",
		"#EXTM3U\nhttp://b/s?x=1&y=2\n":                        "http://b/s?x=1&y=2",
		"#EXTM3U\n\n  https://c/live  \n":                      "https://c/live",
		"[playlist]\nNumberOfEntries=1\nFile1=http://d/?k=v\n": "http://d/?k=v",
	} {
		if got, err := firstEntry(strings.NewReader(in)); err != nil || got != want {
			t.Fatalf("%q: %q %v", in, got, err)
		}
	}
	if _, err := firstEntry(strings.NewReader("#EXTM3U\n")); err == nil {
		t.Fatal("lista vazia")
	}
}

func TestCheckURL(t *testing.T) {
	ctx := context.Background()
	for _, u := range []string{"http://192.168.0.1/x.m3u8", "http://127.0.0.1:8080/a.m3u8", "http://[::1]/a", "ftp://1.1.1.1/a", "file:///etc/passwd", "http://localhost/a"} {
		if err := CheckURL(ctx, u); err == nil {
			t.Errorf("%s: aceito", u)
		}
	}
	if err := CheckURL(ctx, "https://1.1.1.1/live.m3u8"); err != nil {
		t.Fatal(err)
	}
}

// player e espectro pedem o mesmo id: uma conexão só com a rádio
func TestRelaySharesUpstream(t *testing.T) {
	var hits atomic.Int32
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "audio/aac")
		f := w.(http.Flusher)
		for {
			if _, err := w.Write([]byte("som!")); err != nil {
				return
			}
			f.Flush()
			select {
			case <-release:
				return
			case <-r.Context().Done():
				return
			case <-time.After(5 * time.Millisecond):
			}
		}
	}))
	defer srv.Close()
	r := &Relay{AllowPrivate: true}
	id := r.Set(Station{UUID: "x", URL: srv.URL})
	front := httptest.NewServer(r)
	defer front.Close()

	var both sync.WaitGroup // os dois ficam abertos até ambos lerem
	both.Add(2)
	read := func() (string, string) {
		resp, err := http.Get(front.URL + "/" + id)
		if err != nil {
			both.Done()
			t.Error(err)
			return "", ""
		}
		defer resp.Body.Close()
		buf := make([]byte, 8)
		n, _ := io.ReadFull(resp.Body, buf)
		both.Done()
		both.Wait()
		return resp.Header.Get("Content-Type"), string(buf[:n])
	}
	var wg sync.WaitGroup
	got := make([][2]string, 2)
	for i := range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); ct, b := read(); got[i] = [2]string{ct, b} }()
	}
	wg.Wait()
	close(release)
	for _, g := range got {
		if g[0] != "audio/aac" || !strings.Contains(g[1], "som!") {
			t.Fatal(got)
		}
	}
	if n := hits.Load(); n != 1 {
		t.Fatalf("conexões com a rádio: %d", n)
	}
}
