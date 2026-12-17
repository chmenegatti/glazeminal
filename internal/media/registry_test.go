package media

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistryServes(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "a.svg"), []byte("<svg/>"), 0o644)
	os.WriteFile(filepath.Join(d, "b.png"), []byte("png"), 0o644)
	var r Registry
	id := r.Set(View{Items: []Item{{Path: filepath.Join(d, "a.svg"), Name: "a.svg"}, {Path: filepath.Join(d, "b.png"), Name: "b.png"}}})
	srv := httptest.NewServer(&r)
	defer srv.Close()
	res, _ := http.Get(srv.URL + "/" + id + "/0")
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/svg+xml" ||
		res.Header.Get("X-Content-Type-Options") != "nosniff" || res.Header.Get("Cache-Control") != "no-store" ||
		!strings.Contains(res.Header.Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatalf("%d %v", res.StatusCode, res.Header)
	}
	res, _ = http.Get(srv.URL + "/" + id + "/1")
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("%v", res.Header)
	}
}

func TestRegistryRejects(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "a.png")
	os.WriteFile(p, []byte("x"), 0o644)
	var r Registry
	id := r.Set(View{Items: []Item{{Path: p, Name: "a.png"}}})
	srv := httptest.NewServer(&r)
	defer srv.Close()
	for _, path := range []string{"/" + id + "/1", "/" + id + "/-1", "/" + id + "/x", "/outro/0", "/" + id + "/0/..", "/" + id, "/", "/" + id + "/00"} {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != 404 {
			t.Fatalf("%s → %d", path, res.StatusCode)
		}
	}
	os.Remove(p) // apagado depois de listar
	if res, _ := http.Get(srv.URL + "/" + id + "/0"); res.StatusCode != 404 {
		t.Fatal("apagado")
	}
	id2 := r.Set(View{Items: []Item{{Path: p, Name: "a.png"}}})
	if id2 == id {
		t.Fatal("id repetido")
	}
	if _, ok := r.Item(id, 0); ok {
		t.Fatal("antiga continua")
	}
	r.Clear(id)
	if _, ok := r.Item(id2, 0); !ok {
		t.Fatal("Clear de id antigo apagou a atual")
	}
	r.Clear(id2)
	if _, ok := r.Item(id2, 0); ok {
		t.Fatal("Clear")
	}
}

func TestRegistryBMPType(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "a.bmp")
	os.WriteFile(p, []byte("BM"), 0o644)
	var r Registry
	id := r.Set(View{Items: []Item{{Path: p, Name: "a.bmp"}}})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/"+id+"/0", nil))
	if ct := rec.Header().Get("Content-Type"); ct != "image/bmp" {
		t.Fatalf("Content-Type %q", ct)
	}
}

func TestRegistryVideoTypesAndRange(t *testing.T) {
	d := t.TempDir()
	names := []string{"filme com espaço.mkv", "b.mov", "c.m4v", "d.ogv"}
	var items []Item
	for _, n := range names {
		os.WriteFile(filepath.Join(d, n), []byte("0123456789"), 0o644)
		items = append(items, Item{Path: filepath.Join(d, n), Name: n})
	}
	var r Registry
	id := r.Set(View{Items: items})
	srv := httptest.NewServer(&r)
	defer srv.Close()
	for i, want := range []string{"video/x-matroska", "video/quicktime", "video/x-m4v", "video/ogg"} {
		res, _ := http.Get(srv.URL + "/" + id + "/" + string(rune('0'+i)))
		if res.Header.Get("Content-Type") != want {
			t.Errorf("%s: %q", names[i], res.Header.Get("Content-Type"))
		}
	}
	req, _ := http.NewRequest("GET", srv.URL+"/"+id+"/0", nil)
	req.Header.Set("Range", "bytes=0-3")
	res, _ := http.DefaultClient.Do(req)
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != 206 || string(b) != "0123" {
		t.Fatal(res.StatusCode, string(b))
	}
}
