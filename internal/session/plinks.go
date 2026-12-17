package session

import (
	"sort"
	"time"

	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/hints"
	"github.com/chmenegatti/glazeminal/internal/media"
	"github.com/chmenegatti/glazeminal/internal/opener"
	"github.com/chmenegatti/glazeminal/internal/screen"
)

// linksDelay: os plugins de links olham a tela depois que a saída sossega.
const linksDelay = 150 * time.Millisecond

// plinkMsg é um trecho de plugin para o front desenhar (a URL fica no Go).
type plinkMsg struct {
	Row int `json:"row"`
	Col int `json:"col"`
	Len int `json:"len"`
}

// linksKick: chegou frame com linhas novas. Os trechos velhos deixam de
// valer na hora e a consulta aos plugins é remarcada.
func (s *Session) linksKick() {
	if s.o.Links == nil {
		return
	}
	s.plMu.Lock()
	defer s.plMu.Unlock()
	s.plinks = nil
	s.plGen++ // consulta em andamento ficou velha
	if s.plTimer == nil {
		s.plTimer = time.AfterFunc(linksDelay, s.linksRun)
	} else {
		s.plTimer.Reset(linksDelay)
	}
}

// RefreshLinks consulta os plugins de novo sem saída nova (plugins
// carregados ou recarregados).
func (s *Session) RefreshLinks() { s.linksKick() }

// linksRun pergunta aos plugins pelos trechos da tela, descarta os que
// caem sobre URL, nome de mídia ou caminho existente e manda ao front.
func (s *Session) linksRun() {
	s.plMu.Lock()
	gen := s.plGen
	s.plMu.Unlock()
	runes := s.scr.VisibleRunes()
	rows := make([]string, len(runes))
	for y, r := range runes {
		b := make([]rune, len(r))
		for x, c := range r {
			if c == 0 { // metade direita de um caractere largo
				c = ' '
			}
			b[x] = c
		}
		rows[y] = string(b)
	}
	found := s.o.Links(rows)
	base := hints.Find(runes)
	var keep []hints.Hint
	for _, f := range found {
		if !s.coveredByBase(f, base) {
			keep = append(keep, f)
		}
	}
	msg := make([]plinkMsg, 0, len(keep))
	for _, h := range keep {
		msg = append(msg, plinkMsg{h.Row, h.Col, h.Len})
	}
	s.plMu.Lock()
	if gen != s.plGen { // a tela mudou durante a consulta: vale a próxima
		s.plMu.Unlock()
		return
	}
	s.plinks = keep
	s.plMu.Unlock()
	s.send(bridge.EncodeControl(map[string]any{"t": "plinks", "pane": s.o.Pane, "links": msg}))
}

// coveredByBase: f se sobrepõe a uma URL, a um nome de mídia ou a um
// caminho que existe — esses ganham dos plugins.
func (s *Session) coveredByBase(f hints.Hint, base []hints.Hint) bool {
	for _, b := range base {
		if b.Row != f.Row || f.Col >= b.Col+b.Len || b.Col >= f.Col+f.Len {
			continue
		}
		switch b.Kind {
		case "url":
			return true
		case "path":
			if media.IsImage(b.Text) || media.IsVideo(b.Text) {
				return true
			}
			if _, err := opener.Target(b.Text, "path", s.Cwd()); err == nil {
				return true
			}
		}
	}
	return false
}

// plinkAt é o trecho de plugin sob p, se houver.
func (s *Session) plinkAt(p screen.Point) (hints.Hint, bool) {
	s.plMu.Lock()
	defer s.plMu.Unlock()
	for _, h := range s.plinks {
		if h.Row == p.Row && p.Col >= h.Col && p.Col < h.Col+h.Len {
			return h, true
		}
	}
	return hints.Hint{}, false
}

// withPlinks junta os trechos de plugin aos hints da tela (sem sobrepor) e
// rotula de novo, na mesma ordem do hints.Find.
func (s *Session) withPlinks(hs []hints.Hint) []hints.Hint {
	s.plMu.Lock()
	extra := append([]hints.Hint(nil), s.plinks...)
	s.plMu.Unlock()
	if len(extra) == 0 {
		return hs
	}
	out := append([]hints.Hint(nil), hs...)
	for _, e := range extra {
		over := false
		for _, h := range hs {
			if h.Row == e.Row && e.Col < h.Col+h.Len && h.Col < e.Col+e.Len {
				over = true
				break
			}
		}
		if !over {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Row != out[j].Row {
			return out[i].Row > out[j].Row
		}
		return out[i].Col < out[j].Col
	})
	labels := hints.Labels(len(out))
	out = out[:len(labels)]
	for i := range out {
		out[i].Label = labels[i]
	}
	return out
}
