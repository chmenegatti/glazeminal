package screen

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/chmenegatti/glazeminal/internal/video"
)

// Tipos de posição (GfxDef.Kind): imagem dos protocolos ou mídia posta pelo
// glz (vídeo, barra de áudio, página HTML).
const (
	GfxImage uint8 = iota
	GfxVideo
	GfxAudio
	GfxHTML
)

// InlineStore registra o arquivo de uma mídia na saída e devolve a chave
// que a tela usa para pedi-lo (media.Inline).
type InlineStore interface {
	Add(kind, path string) (string, error)
}

// EvMpv (verbo mpv) pede para abrir Target (caminho absoluto ou link) no mpv.
type EvMpv struct{ Target string }

// EvInlineError: a mídia pedida pelo glz não pôde ser posta na saída.
type EvInlineError struct{ Text string }

func (EvMpv) isEvent()         {}
func (EvInlineError) isEvent() {}

var inlineVerbs = map[string]struct {
	kind  string
	gfx   uint8
	rows  int
	links bool
}{
	"inline-video": {"video", GfxVideo, 12, true},
	"inline-audio": {"audio", GfxAudio, 1, true},
	"html":         {"html", GfxHTML, 20, false},
}

// inlineGlz põe na saída a mídia de um verbo inline do glz (payload JSON
// {"target","rows"}); a posição ocupa a largura da tela a partir da coluna 0.
func (s *Screen) inlineGlz(verb string, payload []byte) {
	v := inlineVerbs[verb]
	var p struct {
		Target string `json:"target"`
		Rows   int    `json:"rows"`
	}
	if json.Unmarshal(payload, &p) != nil || s.o.Gfx == nil {
		return
	}
	rows := v.rows
	if p.Rows > 0 {
		rows = min(p.Rows, 200)
	}
	var key string
	switch {
	case strings.HasPrefix(p.Target, "/"):
		if s.o.Inline == nil {
			return
		}
		k, err := s.o.Inline.Add(v.kind, p.Target)
		if err != nil {
			s.emit(EvInlineError{Text: err.Error()})
			return
		}
		key = k + "#" + filepath.Base(p.Target) // o nome vai para a barra de áudio
	case v.links && (strings.HasPrefix(p.Target, "http://") || strings.HasPrefix(p.Target, "https://")):
		if v.gfx == GfxAudio { // link de áudio: o <audio> toca direto
			key = "url:" + p.Target
			break
		}
		l, ok := video.ParseLink(p.Target)
		if !ok {
			return
		}
		if l.Kind == "youtube" {
			key = "yt:" + l.ID + ":" + strconv.Itoa(l.Start)
		} else {
			key = "url:" + l.URL
		}
	default:
		return
	}
	s.cur.x, s.cur.wrapNext = 0, false
	id := s.placeGfx(key, s.cols, rows, 0, 0, 0, gfxCursorBelow)
	if d, ok := s.gfxDefs[id]; ok {
		d.Kind = v.gfx
		s.gfxDefs[id] = d
	}
}
