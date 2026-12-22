package screen

import (
	"encoding/base64"
	"errors"
	"testing"
)

type fakeInline struct {
	calls [][2]string
	err   error
}

func (f *fakeInline) Add(kind, path string) (string, error) {
	f.calls = append(f.calls, [2]string{kind, path})
	if f.err != nil {
		return "", f.err
	}
	return "K" + kind, nil
}

func inlineScreen(cols, rows int) (*Screen, *fakeInline, *[]Event) {
	fi := &fakeInline{}
	var evs []Event
	s := New(cols, rows, Options{Gfx: newFakeStore(), Inline: fi, GlzToken: "t", Event: func(e Event) { evs = append(evs, e) }})
	return s, fi, &evs
}

func glzSeq(tok, verb, payload string) string {
	return "\x1b]7777;glz=" + tok + ";" + verb + ";" + base64.StdEncoding.EncodeToString([]byte(payload)) + "\x1b\\"
}

func defOf(s *Screen) (GfxDef, bool) {
	for _, d := range s.gfxDefs {
		return d, true
	}
	return GfxDef{}, false
}

func TestInlineVideoPlacement(t *testing.T) {
	s, fi, _ := inlineScreen(40, 20)
	s.Write([]byte("\x1b[3;6H" + glzSeq("t", "inline-video", `{"target":"/v.mp4"}`)))
	d, ok := defOf(s)
	if !ok || d.Kind != GfxVideo || d.Cols != 40 || d.Rows != 12 || d.Key != "Kvideo#v.mp4" {
		t.Fatalf("def %+v", d)
	}
	g := gfxRows(s)
	if len(g) != 12 || len(g[2]) != 1 || g[2][0].X != 0 || len(g[13]) != 1 || g[13][0].Row != 11 {
		t.Fatalf("fatias %v", g)
	}
	if s.cur.y != 14 || s.cur.x != 0 {
		t.Fatalf("cursor %d,%d", s.cur.x, s.cur.y)
	}
	if len(fi.calls) != 1 || fi.calls[0] != [2]string{"video", "/v.mp4"} {
		t.Fatalf("%v", fi.calls)
	}
}

func TestInlineRows(t *testing.T) {
	for _, c := range []struct {
		verb, payload string
		rows          uint16
		kind          uint8
	}{
		{"inline-video", `{"target":"/v.mp4","rows":3}`, 3, GfxVideo},
		{"inline-audio", `{"target":"/a.mp3","rows":0}`, 1, GfxAudio},
		{"html", `{"target":"/p.html"}`, 20, GfxHTML},
		{"inline-video", `{"target":"/v.mp4","rows":500}`, 200, GfxVideo},
	} {
		s, _, _ := inlineScreen(40, 10)
		s.Write([]byte(glzSeq("t", c.verb, c.payload)))
		d, _ := defOf(s)
		if d.Rows != c.rows || d.Kind != c.kind {
			t.Fatalf("%s %s: %+v", c.verb, c.payload, d)
		}
	}
}

func TestInlineYouTube(t *testing.T) {
	s, fi, _ := inlineScreen(40, 20)
	s.Write([]byte(glzSeq("t", "inline-video", `{"target":"https://youtu.be/dQw4w9WgXcQ?t=42"}`)))
	if d, _ := defOf(s); d.Key != "yt:dQw4w9WgXcQ:42" || len(fi.calls) != 0 {
		t.Fatalf("%+v %v", d, fi.calls)
	}
	s, _, _ = inlineScreen(40, 20)
	s.Write([]byte(glzSeq("t", "inline-video", `{"target":"https://ex.com/a.mp4"}`)))
	if d, _ := defOf(s); d.Key != "url:https://ex.com/a.mp4" {
		t.Fatalf("%+v", d)
	}
	s, _, _ = inlineScreen(40, 20)
	s.Write([]byte(glzSeq("t", "inline-video", `{"target":"https://ex.com/pagina"}`)))
	if _, ok := defOf(s); ok {
		t.Fatal("link não suportado virou posição")
	}
}

func TestInlineBadToken(t *testing.T) {
	for _, seq := range []string{
		glzSeq("errada", "inline-video", `{"target":"/v.mp4"}`),
		glzSeq("t", "inline-video", `{"target":`),
		glzSeq("t", "inline-video", `{"target":"v.mp4"}`),
		glzSeq("t", "html", `{"target":"https://ex.com/a.html"}`),
	} {
		s, fi, _ := inlineScreen(40, 20)
		s.Write([]byte(seq))
		if _, ok := defOf(s); ok || len(fi.calls) != 0 {
			t.Fatalf("%q: posição ou registro", seq)
		}
	}
}

func TestInlineAddError(t *testing.T) {
	s, fi, evs := inlineScreen(40, 20)
	fi.err = errors.New("arquivo grande demais")
	s.Write([]byte(glzSeq("t", "html", `{"target":"/p.html"}`)))
	if _, ok := defOf(s); ok {
		t.Fatal("posição com erro")
	}
	if len(*evs) != 1 || (*evs)[0] != (EvInlineError{Text: "arquivo grande demais"}) {
		t.Fatalf("%v", *evs)
	}
}

func TestInlineNotCutByText(t *testing.T) {
	s, _, _ := inlineScreen(40, 20)
	s.Write([]byte(glzSeq("t", "inline-video", `{"target":"/v.mp4","rows":2}`)))
	s.Write([]byte("\x1b[1;1Hxx\x1b[K\x1b[2;3H\x1b[5X"))
	g := gfxRows(s)
	if len(g[0]) != 1 || g[0][0].N != 40 || len(g[1]) != 1 || g[1][0].N != 40 {
		t.Fatalf("%v", g)
	}
}

func TestMpvVerb(t *testing.T) {
	s, _, evs := inlineScreen(40, 20)
	s.Write([]byte(glzSeq("t", "mpv", "/x.mkv") + glzSeq("t", "mpv", "x.mkv") + glzSeq("t", "mpv", "https://youtu.be/dQw4w9WgXcQ")))
	if len(*evs) != 2 || (*evs)[0] != (EvMpv{Target: "/x.mkv"}) || (*evs)[1] != (EvMpv{Target: "https://youtu.be/dQw4w9WgXcQ"}) {
		t.Fatalf("%v", *evs)
	}
}

func TestInlineAudioLink(t *testing.T) {
	s, fi, _ := inlineScreen(40, 20)
	s.Write([]byte(glzSeq("t", "inline-audio", `{"target":"https://ex.com/r.mp3"}`)))
	if d, _ := defOf(s); d.Key != "url:https://ex.com/r.mp3" || d.Kind != GfxAudio || len(fi.calls) != 0 {
		t.Fatalf("%+v", d)
	}
}
