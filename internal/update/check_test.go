package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckHeadersAndPick(t *testing.T) {
	var ua, accept string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua, accept = r.Header.Get("User-Agent"), r.Header.Get("Accept")
		w.Write([]byte(`[{"tag_name":"v0.2.0","html_url":"u","body":"b"}]`))
	}))
	defer srv.Close()
	r := Checker{API: srv.URL, Current: "0.1.0"}.Check(context.Background())
	if r.State != StateAvailable || r.Version != "0.2.0" || !r.OK() {
		t.Fatalf("%+v", r)
	}
	if ua != "glazeminal/0.1.0" || accept != "application/vnd.github+json" {
		t.Fatalf("ua=%q accept=%q", ua, accept)
	}
}

func TestCheckErrors(t *testing.T) {
	for _, h := range []http.HandlerFunc{
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(403)
			w.Write([]byte(`{"message":"rate limit"}`))
		},
		func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`[{"tag_name":`)) },
	} {
		srv := httptest.NewServer(h)
		r := Checker{API: srv.URL, Current: "0.1.0"}.Check(context.Background())
		srv.Close()
		if r.State != StateError || r.Error != ErrText || r.OK() {
			t.Fatalf("%+v", r)
		}
	}
	r := Checker{API: "http://127.0.0.1:1", Current: "0.1.0"}.Check(context.Background())
	if r.State != StateError {
		t.Fatalf("sem rede: %+v", r)
	}
}

func TestCheckDevNoRequest(t *testing.T) {
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit = true }))
	defer srv.Close()
	if r := (Checker{API: srv.URL, Current: "dev"}).Check(context.Background()); r.State != StateDev || hit {
		t.Fatalf("%+v hit=%v", r, hit)
	}
}
