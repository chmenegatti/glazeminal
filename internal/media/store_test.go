package media

import (
	"io"
	"net/http/httptest"
	"testing"
	"time"
)

func get(s *Store, key string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/"+key, nil))
	return w
}

func TestStorePutServe(t *testing.T) {
	var s Store
	k := s.Put([]byte("png!"), "image/png")
	w := get(&s, k)
	body, _ := io.ReadAll(w.Body)
	if w.Code != 200 || string(body) != "png!" {
		t.Fatalf("code %d body %q", w.Code, body)
	}
	h := w.Header()
	if h.Get("Content-Type") != "image/png" || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Cache-Control") != "no-store" {
		t.Fatalf("headers %v", h)
	}
	k2 := s.Put([]byte("<svg/>"), "image/svg+xml")
	if csp := get(&s, k2).Header().Get("Content-Security-Policy"); csp != "default-src 'none'; style-src 'unsafe-inline'" {
		t.Fatalf("csp %q", csp)
	}
}

func TestStoreUnknown404(t *testing.T) {
	var s Store
	if w := get(&s, "nada"); w.Code != 404 {
		t.Fatalf("code %d", w.Code)
	}
}

func TestStoreEvictsOldest(t *testing.T) {
	s := Store{Max: 10}
	a := s.Put([]byte("aaaa"), "image/png")
	b := s.Put([]byte("bbbb"), "image/png")
	c := s.Put([]byte("cccc"), "image/png")
	if s.Has(a) || !s.Has(b) || !s.Has(c) {
		t.Fatalf("has a=%v b=%v c=%v", s.Has(a), s.Has(b), s.Has(c))
	}
}

func TestStoreDrop(t *testing.T) {
	var s Store
	k := s.Put([]byte("x"), "image/png")
	s.Drop(k)
	if s.Has(k) || get(&s, k).Code != 404 {
		t.Fatal("drop não tirou")
	}
}

func TestStoreTooBigAlone(t *testing.T) {
	s := Store{Max: 3}
	k := s.Put([]byte("abcd"), "image/png")
	if s.Has(k) {
		t.Fatal("guardou maior que o limite")
	}
}

func TestStoreGet(t *testing.T) {
	var s Store
	k := s.Put([]byte("abc"), "image/png")
	if string(s.Get(k)) != "abc" || s.Get("nada") != nil {
		t.Fatal("get")
	}
}

func TestStoreEvictionIsCheap(t *testing.T) {
	s := &Store{Max: 100_000}
	start := time.Now()
	var last string
	for range 200_000 {
		last = s.Put([]byte{1}, "image/png")
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("200 mil Put levaram %v", d)
	}
	if !s.Has(last) || s.total != 100_000 {
		t.Fatalf("has %v total %d", s.Has(last), s.total)
	}
}
