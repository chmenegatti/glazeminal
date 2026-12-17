package radio

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"sync"
	"testing"
	"time"
)

type rbStation struct {
	UUID     string `json:"stationuuid"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Resolved string `json:"url_resolved"`
	CC       string `json:"countrycode"`
	Codec    string `json:"codec"`
	Bitrate  int    `json:"bitrate"`
	Favicon  string `json:"favicon"`
	Tags     string `json:"tags"`
	HLS      int    `json:"hls"`
	Clicks   int    `json:"clickcount"`
}

// fakeRB responde /json/stations/search conforme o parâmetro usado
type fakeRB struct {
	mu    sync.Mutex
	calls []url.Values
	ua    []string
	by    func(q url.Values) []rbStation
}

func (f *fakeRB) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.calls = append(f.calls, r.URL.Query())
	f.ua = append(f.ua, r.Header.Get("User-Agent"))
	f.mu.Unlock()
	if r.URL.Path != "/json/stations/search" {
		http.NotFound(w, r)
		return
	}
	json.NewEncoder(w).Encode(f.by(r.URL.Query()))
}

func TestSearchMergesNameAndTag(t *testing.T) {
	f := &fakeRB{by: func(q url.Values) []rbStation {
		if q.Get("name") == "notícias" {
			return []rbStation{
				{UUID: "a", Name: "Rádio A", URL: "http://a/", Resolved: "http://a/stream", CC: "BR", Codec: "MP3", Bitrate: 128, Tags: "news,talk", Clicks: 10},
				{UUID: "b", Name: "Rádio B", URL: "http://b/", CC: "PT", Clicks: 50},
			}
		}
		if q.Get("tag") == "news" {
			return []rbStation{
				{UUID: "b", Name: "Rádio B", URL: "http://b/", CC: "PT", Clicks: 50},
				{UUID: "c", Name: "Rádio C", URL: "http://c/x.m3u8", CC: "BR", HLS: 1, Clicks: 30},
			}
		}
		return nil
	}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	c := &Catalog{Base: srv.URL, UA: "Glazeminal/teste"}
	got, err := c.Search(context.Background(), "notícias")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 2 {
		t.Fatalf("chamadas %v", f.calls)
	}
	for _, q := range f.calls {
		if q.Get("limit") != "50" || q.Get("hidebroken") != "true" || q.Get("order") != "clickcount" || q.Get("reverse") != "true" {
			t.Fatalf("parâmetros %v", q)
		}
	}
	var ids []string
	for _, s := range got {
		ids = append(ids, s.UUID)
	}
	if !slices.Equal(ids, []string{"b", "c", "a"}) {
		t.Fatalf("ordem %v", ids)
	}
	a := got[2]
	if a.URL != "http://a/stream" || a.Country != "Brasil" || a.CountryCode != "BR" || a.Codec != "MP3" || a.Bitrate != 128 {
		t.Fatalf("%+v", a)
	}
	if !slices.Equal(a.Tags, []string{"notícias (news)", "falada (talk)"}) {
		t.Fatalf("tags %v", a.Tags)
	}
	if got[1].URL != "http://c/x.m3u8" || !got[1].HLS {
		t.Fatalf("%+v", got[1])
	}
	if got[0].URL != "http://b/" {
		t.Fatalf("sem url_resolved cai para url: %+v", got[0])
	}
}

func TestSearchCapsAt50(t *testing.T) {
	f := &fakeRB{by: func(q url.Values) []rbStation {
		var out []rbStation
		for i := range 50 {
			out = append(out, rbStation{UUID: q.Encode() + string(rune('A'+i%26)) + string(rune('a'+i/26)), Name: "x", URL: "http://x/"})
		}
		return out
	}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	got, err := (&Catalog{Base: srv.URL}).Search(context.Background(), "rock")
	if err != nil || len(got) != 50 {
		t.Fatal(len(got), err)
	}
}

func TestSearchEmptyIsPopularBrazil(t *testing.T) {
	f := &fakeRB{by: func(url.Values) []rbStation { return nil }}
	srv := httptest.NewServer(f)
	defer srv.Close()
	if _, err := (&Catalog{Base: srv.URL}).Search(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 1 || f.calls[0].Get("countrycode") != "BR" || f.calls[0].Get("name") != "" {
		t.Fatalf("%v", f.calls)
	}
}

func TestSearchSendsUserAgent(t *testing.T) {
	f := &fakeRB{by: func(url.Values) []rbStation { return nil }}
	srv := httptest.NewServer(f)
	defer srv.Close()
	(&Catalog{Base: srv.URL, UA: "Glazeminal/9.9"}).Search(context.Background(), "jazz")
	for _, ua := range f.ua {
		if ua != "Glazeminal/9.9" {
			t.Fatalf("UA %q", ua)
		}
	}
}

func TestSearchTimeout(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-block }))
	defer srv.Close()
	defer close(block)
	c := &Catalog{Base: srv.URL, Timeout: 200 * time.Millisecond}
	start := time.Now()
	if _, err := c.Search(context.Background(), "x"); err == nil {
		t.Fatal("esperava erro")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("demorou demais")
	}
	if (&Catalog{}).timeout() != 10*time.Second {
		t.Fatal("padrão deve ser 10 s")
	}
}

func TestClickCallsURL(t *testing.T) {
	got := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got <- r.URL.Path }))
	defer srv.Close()
	(&Catalog{Base: srv.URL}).Click(context.Background(), "abc")
	if p := <-got; p != "/json/url/abc" {
		t.Fatal(p)
	}
}

func TestCountryAndTags(t *testing.T) {
	if CountryName("PT") != "Portugal" || CountryName("BR") != "Brasil" || CountryName("us") != "Estados Unidos" || CountryName("XX") != "XX" {
		t.Fatal(CountryName("PT"), CountryName("BR"), CountryName("us"), CountryName("XX"))
	}
	if got := TagsPT([]string{"news", "rock", "weird"}); !slices.Equal(got, []string{"notícias (news)", "rock", "weird"}) {
		t.Fatal(got)
	}
	if tagEN("Notícias") != "news" || tagEN("anos 80") != "80s" || tagEN("jazz") != "jazz" || tagEN("xyz") != "" {
		t.Fatal(tagEN("Notícias"), tagEN("anos 80"))
	}
}

// servidor do catálogo fora do ar: tenta o próximo na mesma busca
func TestSearchFailsOverToAnotherServer(t *testing.T) {
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }))
	defer dead.Close()
	good := httptest.NewServer(&fakeRB{by: func(url.Values) []rbStation { return []rbStation{{UUID: "a", Name: "A", URL: "http://a/"}} }})
	defer good.Close()
	c := &Catalog{servers: func(context.Context) []string { return []string{dead.URL, good.URL} }}
	got, err := c.Search(context.Background(), "rock")
	if err != nil || len(got) != 1 {
		t.Fatal(got, err)
	}
	if c.Base != good.URL {
		t.Fatal(c.Base)
	}
}
