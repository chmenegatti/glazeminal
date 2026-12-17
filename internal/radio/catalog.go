// Package radio fala com o Radio Browser (catálogo aberto de rádios) e
// repassa o fluxo da rádio escolhida pela ponte local.
package radio

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// Station é uma rádio do catálogo (ou favorita guardada). URL vai no JSON
// para as favoritas tocarem sem o catálogo; a tela não usa.
type Station struct {
	UUID        string   `json:"uuid"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	Country     string   `json:"country"`
	CountryCode string   `json:"countryCode"`
	Codec       string   `json:"codec"`
	Favicon     string   `json:"favicon"`
	Bitrate     int      `json:"bitrate"`
	Tags        []string `json:"tags"`
	HLS         bool     `json:"hls"`
	Clicks      int      `json:"-"`
}

const fallbackServer = "https://de1.api.radio-browser.info"

// Catalog busca no Radio Browser. Base vazio = descobrir um servidor pelo
// DNS (all.api.radio-browser.info), como a API pede.
type Catalog struct {
	Base    string
	HTTP    *http.Client
	UA      string
	Timeout time.Duration // por busca; 0 = 10 s

	mu      sync.Mutex
	found   bool                               // Base veio da descoberta (pode trocar)
	bad     map[string]bool                    // servidores que falharam
	servers func(ctx context.Context) []string // descoberta; nil = DNS
}

func (c *Catalog) timeout() time.Duration {
	if c.Timeout > 0 {
		return c.Timeout
	}
	return 10 * time.Second
}

func (c *Catalog) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

// base devolve o servidor, descobrindo-o na primeira vez (e de novo
// depois que o escolhido falha), sem repetir um que já falhou.
func (c *Catalog) base(ctx context.Context) string {
	c.mu.Lock()
	if c.Base != "" {
		defer c.mu.Unlock()
		return c.Base
	}
	discover := c.servers
	c.mu.Unlock()
	if discover == nil {
		discover = dnsServers
	}
	list := discover(ctx) // fora da trava: DNS demora
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Base != "" {
		return c.Base
	}
	pick := ""
	for _, s := range list {
		if !c.bad[s] {
			pick = s
			break
		}
	}
	if pick == "" { // todos falharam: recomeça a volta
		c.bad = nil
		pick = fallbackServer
		if len(list) > 0 {
			pick = list[0]
		}
	}
	c.Base, c.found = pick, true
	return pick
}

// failed marca o servidor como fora do ar; a próxima chamada escolhe outro.
// Devolve se há outro para tentar (Base fixo pelo dono não troca).
func (c *Catalog) failed(srv string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.found || c.Base != srv {
		return false
	}
	if c.bad == nil {
		c.bad = map[string]bool{}
	}
	c.bad[srv] = true
	c.Base = ""
	return true
}

// dnsServers: os servidores por trás de all.api.radio-browser.info, em ordem
// sorteada, e o reserva no fim.
func dnsServers(ctx context.Context) []string {
	var out []string
	ips, _ := net.DefaultResolver.LookupIPAddr(ctx, "all.api.radio-browser.info")
	rand.Shuffle(len(ips), func(i, j int) { ips[i], ips[j] = ips[j], ips[i] })
	for _, ip := range ips {
		names, err := net.DefaultResolver.LookupAddr(ctx, ip.IP.String())
		if err != nil || len(names) == 0 {
			continue
		}
		if s := "https://" + strings.TrimSuffix(names[0], "."); !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	if !slices.Contains(out, fallbackServer) {
		out = append(out, fallbackServer)
	}
	return out
}

type rbJSON struct {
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

func (c *Catalog) get(ctx context.Context, path string, q url.Values) (*http.Response, error) {
	srv := c.base(ctx)
	resp, err := c.getFrom(ctx, srv, path, q)
	if err != nil && ctx.Err() == nil && c.failed(srv) {
		resp, err = c.getFrom(ctx, c.base(ctx), path, q) // mais uma vez, noutro servidor
	}
	return resp, err
}

func (c *Catalog) getFrom(ctx context.Context, srv, path string, q url.Values) (*http.Response, error) {
	u := srv + path
	if q != nil {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}
	if c.UA != "" {
		req.Header.Set("User-Agent", c.UA)
	}
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("radio-browser: %s", resp.Status)
	}
	return resp, nil
}

func (c *Catalog) search(ctx context.Context, key, val string) ([]rbJSON, error) {
	q := url.Values{"limit": {"50"}, "hidebroken": {"true"}, "order": {"clickcount"}, "reverse": {"true"}}
	q.Set(key, val)
	resp, err := c.get(ctx, "/json/stations/search", q)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out []rbJSON
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

// Search busca q por nome e por gênero (traduzido do português quando é um
// gênero conhecido), junta sem repetir e ordena por popularidade, até 50.
// q vazio: as mais ouvidas do Brasil.
func (c *Catalog) Search(ctx context.Context, q string) ([]Station, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout())
	defer cancel()
	q = strings.TrimSpace(q)
	var lists [][]rbJSON
	if q == "" {
		l, err := c.search(ctx, "countrycode", "BR")
		if err != nil {
			return nil, err
		}
		lists = append(lists, l)
	} else {
		tag := tagEN(q)
		if tag == "" {
			tag = strings.ToLower(q)
		}
		var (
			wg         sync.WaitGroup
			byName     []rbJSON
			byTag      []rbJSON
			errN, errT error
		)
		wg.Go(func() { byName, errN = c.search(ctx, "name", q) })
		wg.Go(func() { byTag, errT = c.search(ctx, "tag", tag) })
		wg.Wait()
		if errN != nil && errT != nil {
			return nil, errN
		}
		lists = append(lists, byName, byTag)
	}
	seen := map[string]bool{}
	var out []Station
	for _, l := range lists {
		for _, r := range l {
			if r.UUID == "" || seen[r.UUID] {
				continue
			}
			seen[r.UUID] = true
			out = append(out, toStation(r))
		}
	}
	slices.SortStableFunc(out, func(a, b Station) int { return cmp.Compare(b.Clicks, a.Clicks) })
	if len(out) > 50 {
		out = out[:50]
	}
	return out, nil
}

func toStation(r rbJSON) Station {
	u := r.Resolved
	if u == "" {
		u = r.URL
	}
	var tags []string
	for t := range strings.SplitSeq(r.Tags, ",") {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	cc := strings.ToUpper(r.CC)
	return Station{
		UUID: r.UUID, Name: strings.TrimSpace(r.Name), URL: u,
		Country: CountryName(cc), CountryCode: cc, Codec: r.Codec, Bitrate: r.Bitrate,
		Favicon: r.Favicon, Tags: TagsPT(tags), HLS: r.HLS == 1, Clicks: r.Clicks,
	}
}

// Click avisa o catálogo que a rádio foi tocada (pedido da API); erro é
// ignorado.
func (c *Catalog) Click(ctx context.Context, uuid string) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout())
	defer cancel()
	if resp, err := c.get(ctx, "/json/url/"+url.PathEscape(uuid), nil); err == nil {
		resp.Body.Close()
	}
}
