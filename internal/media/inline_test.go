package media

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func iget(in *Inline, path string, hdr ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	in.ServeHTTP(w, r)
	return w
}

func write(t *testing.T, p string, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInlineVideoRange(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "v ídeo.mp4")
	b := make([]byte, 1000)
	for i := range b {
		b[i] = byte(i)
	}
	write(t, p, string(b))
	var in Inline
	k, err := in.Add("video", p)
	if err != nil {
		t.Fatal(err)
	}
	w := iget(&in, in.URL(k), "Range", "bytes=10-19")
	if w.Code != http.StatusPartialContent || w.Body.String() != string(b[10:20]) {
		t.Fatalf("%d %q", w.Code, w.Body.String())
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("headers %v", w.Header())
	}
	if got, ok := in.Path(k); !ok || got != p {
		t.Fatalf("Path %q %v", got, ok)
	}
}

func TestInlineHTMLRelative(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "site", "index.html"), "<p>oi</p>")
	write(t, filepath.Join(d, "site", "css", "a.css"), "p{}")
	var in Inline
	k, err := in.Add("html", filepath.Join(d, "site", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	w := iget(&in, in.URL(k))
	if w.Code != 200 || w.Body.String() != "<p>oi</p>" || w.Header().Get("Content-Security-Policy") != InlineCSP {
		t.Fatalf("%d %q %q", w.Code, w.Body.String(), w.Header().Get("Content-Security-Policy"))
	}
	if w := iget(&in, "/inline/"+k+"/css/a.css"); w.Code != 200 || w.Body.String() != "p{}" {
		t.Fatalf("css %d", w.Code)
	}
}

func TestInlineHTMLEscapes(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "site", "index.html"), "x")
	write(t, filepath.Join(d, "fora.txt"), "segredo")
	write(t, filepath.Join(d, "site2", "y.txt"), "segredo")
	os.MkdirAll(filepath.Join(d, "site", "dentro"), 0o755)
	os.Symlink(filepath.Join(d, "fora.txt"), filepath.Join(d, "site", "dentro", "x"))
	var in Inline
	k, _ := in.Add("html", filepath.Join(d, "site", "index.html"))
	for _, p := range []string{"../fora.txt", "%2e%2e/fora.txt", "dentro/x", "../site2/y.txt", "..%2fsite2%2fy.txt", "dentro"} {
		if w := iget(&in, "/inline/"+k+"/"+p); w.Code != http.StatusNotFound || strings.Contains(w.Body.String(), "segredo") {
			t.Fatalf("%s: %d %q", p, w.Code, w.Body.String())
		}
	}
}

func TestInlineHTMLTooBig(t *testing.T) {
	p := filepath.Join(t.TempDir(), "g.html")
	f, _ := os.Create(p)
	f.Truncate(16<<20 + 1)
	f.Close()
	var in Inline
	k, err := in.Add("html", p) // Add não olha o disco (roda com a tela travada)
	if err != nil {
		t.Fatal(err)
	}
	if w := iget(&in, in.URL(k)); w.Code != http.StatusNotFound {
		t.Fatalf("página grande servida: %d", w.Code)
	}
}

func TestInlineUnknownKey(t *testing.T) {
	var in Inline
	if w := iget(&in, "/inline/inventada/x.mp4"); w.Code != http.StatusNotFound {
		t.Fatal(w.Code)
	}
	if _, ok := in.Path("inventada"); ok {
		t.Fatal("Path")
	}
	k, err := in.Add("video", "/nao/existe.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if w := iget(&in, in.URL(k)); w.Code != http.StatusNotFound {
		t.Fatal("inexistente servido")
	}
	if _, err := in.Add("exe", "/bin/sh"); err == nil {
		t.Fatal("tipo inválido aceito")
	}
}

func TestInlineCap(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.mp3")
	write(t, p, "x")
	var in Inline
	var keys []string
	for range maxInline + 1 {
		k, _ := in.Add("audio", p)
		keys = append(keys, k)
	}
	if w := iget(&in, in.URL(keys[0])); w.Code != http.StatusNotFound {
		t.Fatal("a mais antiga ainda serve")
	}
	if w := iget(&in, in.URL(keys[len(keys)-1])); w.Code != 200 {
		t.Fatal("a mais nova não serve")
	}
}

func TestInlineHTMLRootIsPage(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "pagina.html"), "<p>raiz</p>")
	var in Inline
	k, _ := in.Add("html", filepath.Join(d, "pagina.html"))
	if w := iget(&in, "/inline/"+k+"/"); w.Code != 200 || w.Body.String() != "<p>raiz</p>" {
		t.Fatalf("%d %q", w.Code, w.Body.String())
	}
	v := filepath.Join(d, "v.mp4")
	write(t, v, "vid")
	kv, _ := in.Add("video", v)
	if w := iget(&in, "/inline/"+kv+"/"); w.Code != 200 || w.Body.String() != "vid" {
		t.Fatalf("vídeo: %d", w.Code)
	}
}

func TestInlineHTMLBigSiblingServed(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "index.html"), "<video src=demo.mp4>")
	f, _ := os.Create(filepath.Join(d, "demo.mp4"))
	f.Truncate(16<<20 + 10)
	f.Close()
	var in Inline
	k, _ := in.Add("html", filepath.Join(d, "index.html"))
	if w := iget(&in, "/inline/"+k+"/demo.mp4", "Range", "bytes=0-9"); w.Code != http.StatusPartialContent {
		t.Fatalf("vídeo grande ao lado do HTML: %d", w.Code)
	}
}

func TestInlineCSPEverywhere(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "index.html"), "x")
	write(t, filepath.Join(d, "x.xhtml"), "<html xmlns='http://www.w3.org/1999/xhtml'/>")
	write(t, filepath.Join(d, "a.css"), "p{}")
	var in Inline
	k, _ := in.Add("html", filepath.Join(d, "index.html"))
	for _, p := range []string{"x.xhtml", "a.css"} {
		if w := iget(&in, "/inline/"+k+"/"+p); w.Code != 200 || w.Header().Get("Content-Security-Policy") != InlineCSP {
			t.Fatalf("%s: %d %q", p, w.Code, w.Header().Get("Content-Security-Policy"))
		}
	}
}

func TestInlineAddKind(t *testing.T) {
	var in Inline
	k, _ := in.Add("audio", "/a.mp3")
	if kind, ok := in.Kind(k); !ok || kind != "audio" {
		t.Fatal(kind, ok)
	}
	if _, ok := in.Kind("x"); ok {
		t.Fatal("chave inventada")
	}
}

func TestInsideRoot(t *testing.T) {
	if p, err := inside("/", "tmp"); err != nil || p != "/tmp" {
		t.Fatalf("%q %v", p, err)
	}
}
