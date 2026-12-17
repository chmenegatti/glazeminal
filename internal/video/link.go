// Package video reconhece os links que o player toca: vídeos do YouTube
// (pelo player oficial de incorporação) e links diretos de vídeo.
package video

import (
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// Link é um link de vídeo reconhecido.
type Link struct {
	Kind  string // "youtube" | "direct"
	URL   string // como digitado (o original, para "Abrir no navegador")
	ID    string // youtube
	Start int    // segundos, youtube
	Title string // direct: nome do arquivo no caminho, sem extensão
}

var (
	ytID     = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	ytHosts  = map[string]bool{"youtube.com": true, "www.youtube.com": true, "m.youtube.com": true, "music.youtube.com": true, "www.youtube-nocookie.com": true, "youtube-nocookie.com": true}
	ytPaths  = []string{"/shorts/", "/live/", "/embed/"}
	directEx = map[string]bool{".mp4": true, ".webm": true, ".m3u8": true, ".mkv": true, ".mov": true}
	hms      = regexp.MustCompile(`^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s)?$`)
)

// ParseLink diz se raw é um vídeo do YouTube ou um link direto de vídeo
// (http/https). Qualquer outra coisa não é.
func ParseLink(raw string) (Link, bool) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Link{}, false
	}
	host := strings.ToLower(u.Hostname())
	q := u.Query()
	id := ""
	switch {
	case host == "youtu.be":
		id = strings.Trim(u.Path, "/")
	case ytHosts[host]:
		if u.Path == "/watch" {
			id = q.Get("v")
		}
		for _, p := range ytPaths {
			if rest, ok := strings.CutPrefix(u.Path, p); ok {
				id = strings.Trim(rest, "/")
			}
		}
	}
	if id != "" || host == "youtu.be" || ytHosts[host] {
		if !ytID.MatchString(id) {
			return Link{}, false
		}
		start := seconds(q.Get("t"))
		if start == 0 {
			start = seconds(q.Get("start"))
		}
		return Link{Kind: "youtube", URL: raw, ID: id, Start: start}, true
	}
	ext := strings.ToLower(path.Ext(u.Path))
	if !directEx[ext] {
		return Link{}, false
	}
	return Link{Kind: "direct", URL: raw, Title: strings.TrimSuffix(path.Base(u.Path), path.Ext(u.Path))}, true
}

// seconds lê "90", "90s", "1m30s" ou "1h2m3s"; o que não entender vale 0.
func seconds(s string) int {
	if n, err := strconv.Atoi(s); err == nil && n > 0 {
		return n
	}
	m := hms.FindStringSubmatch(s)
	if m == nil || s == "" {
		return 0
	}
	total := 0
	for i, mul := range []int{3600, 60, 1} {
		if m[i+1] != "" {
			n, _ := strconv.Atoi(m[i+1])
			total += n * mul
		}
	}
	return total
}
