package video

import "testing"

func TestParseLink(t *testing.T) {
	const id = "aqz-KE-bpKQ"
	yt := []struct {
		raw   string
		start int
	}{
		{"https://www.youtube.com/watch?v=" + id + "&t=90", 90},
		{"https://youtu.be/" + id + "?t=1m30s", 90},
		{"https://youtu.be/" + id + "?t=1h2m3s", 3723},
		{"https://m.youtube.com/shorts/" + id, 0},
		{"https://music.youtube.com/watch?v=" + id, 0},
		{"https://youtube.com/live/" + id, 0},
		{"https://www.youtube.com/embed/" + id + "?start=5", 5},
		{"https://www.youtube-nocookie.com/embed/" + id, 0},
	}
	for _, c := range yt {
		l, ok := ParseLink(c.raw)
		if !ok || l.Kind != "youtube" || l.ID != id || l.Start != c.start || l.URL != c.raw {
			t.Errorf("%s: %+v %v", c.raw, l, ok)
		}
	}
	direct := map[string]string{
		"https://cdn.x.com/v/Meu%20Filme.mp4?sig=1": "Meu Filme",
		"http://192.168.0.5/live/canal.m3u8":        "canal",
		"https://x.com/a.webm":                      "a",
		"https://x.com/b.mkv":                       "b",
		"https://x.com/c.MOV":                       "c",
	}
	for raw, title := range direct {
		l, ok := ParseLink(raw)
		if !ok || l.Kind != "direct" || l.Title != title || l.URL != raw {
			t.Errorf("%s: %+v %v", raw, l, ok)
		}
	}
	for _, raw := range []string{
		"https://www.youtube.com/watch?v=curto",
		"https://evil.com/watch?v=" + id,
		"https://youtube.com.evil.com/watch?v=" + id,
		"https://x.com/pagina.html",
		"ftp://x/a.mp4",
		"file:///a.mp4",
		"javascript:alert(1)",
		"",
	} {
		if l, ok := ParseLink(raw); ok {
			t.Errorf("%s aceito: %+v", raw, l)
		}
	}
}
