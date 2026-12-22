package screen

import (
	"bytes"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type EvTitle struct{ Title string }
type EvCwd struct{ Host, Path string }

// EvClipboard é uma escrita via OSC 52. A aplicação decide se permite.
type EvClipboard struct {
	Target string
	Data   []byte
}
type EvColorsChanged struct{}

// EvCommandStart (OSC 133;C) e EvCommandEnd (OSC 133;D[;código]) marcam o
// início da saída de um comando e o seu fim, vindos da shell integration.
// Token é a opção glz=… que os scripts do Glazeminal mandam junto.
type EvCommandStart struct{ Token string }

// EvShowImage (OSC 7777;glz=…;show;<base64>) pede a visualização rápida
// de uma imagem; só sai com a senha do glz do painel (Options.GlzToken).
type EvShowImage struct{ Path string }

// EvPlay (verbo play) pede o player com a pasta da música Path; EvRadio
// (verbo radio) pede o player com a busca de rádios em Query.
type EvPlay struct{ Path string }
type EvRadio struct{ Query string }

// EvVideo (verbo video) pede o player com o vídeo Target: caminho absoluto
// (arquivo ou pasta) ou link http(s).
type EvVideo struct{ Target string }

type EvCommandEnd struct {
	Exit  int
	Token string
}

func (EvCommandStart) isEvent() {}
func (EvCommandEnd) isEvent()   {}

func (EvTitle) isEvent()         {}
func (EvCwd) isEvent()           {}
func (EvClipboard) isEvent()     {}
func (EvColorsChanged) isEvent() {}
func (EvShowImage) isEvent()     {}
func (EvPlay) isEvent()          {}
func (EvRadio) isEvent()         {}
func (EvVideo) isEvent()         {}

// Palette tem as 256 cores indexadas e as cores padrão, em 0xRRGGBB.
type Palette struct {
	Colors         [256]uint32
	FG, BG, Cursor uint32
}

var base16 = [16]uint32{
	0x000000, 0xcd3131, 0x0dbc79, 0xe5e510, 0x2472c8, 0xbc3fbc, 0x11a8cd, 0xe5e5e5,
	0x666666, 0xf14c4c, 0x23d18b, 0xf5f543, 0x3b8eea, 0xd670d6, 0x29b8db, 0xffffff,
}

var colorNames = map[string]int{
	"black": 0, "red": 1, "green": 2, "yellow": 3, "blue": 4, "magenta": 5, "cyan": 6, "white": 7,
}

// DefaultPalette é a paleta inicial (a Fase 2 a substitui pelo tema).
func DefaultPalette() Palette {
	var p Palette
	copy(p.Colors[:], base16[:])
	lv := [6]uint32{0, 95, 135, 175, 215, 255}
	i := 16
	for r := range 6 {
		for g := range 6 {
			for b := range 6 {
				p.Colors[i] = lv[r]<<16 | lv[g]<<8 | lv[b]
				i++
			}
		}
	}
	for k := range 24 {
		v := uint32(8 + k*10)
		p.Colors[232+k] = v<<16 | v<<8 | v
	}
	p.FG, p.BG, p.Cursor = 0xd4d4d4, 0x1e1e1e, 0xd4d4d4
	return p
}

// SetBase troca o tema e o cursor da config. Cores e cursor que o app
// definiu continuam; o resto passa a ser o do tema, e os resets (OSC
// 104/110–112, DECSCUSR 0, RIS) voltam para esta base.
func (s *Screen) SetBase(p Palette, style CursorStyle, blink bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.base, s.baseCursor, s.baseBlink = p, style, blink
	for i := range 256 {
		if !s.appSet[i] {
			s.palette.Colors[i] = p.Colors[i]
		}
	}
	for k := 10; k <= 12; k++ {
		if !s.appSet[256+k-10] {
			*s.dynColor(k) = *p.dynColorOf(k)
		}
	}
	if !s.appCursor {
		s.modes.CursorStyle, s.modes.CursorBlink = style, blink
	}
	s.colorsChanged()
}

// Palette devolve a paleta atual.
func (s *Screen) Palette() Palette {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.palette
}

// Link devolve a URI de um id de hyperlink.
func (s *Screen) Link(id uint16) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == 0 || int(id) > len(s.links) {
		return "", false
	}
	return s.links[id-1], true
}

// LinkAt devolve a URI do hyperlink (OSC 8) da célula visível p.
func (s *Screen) LinkAt(p Point) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.Row < 0 || p.Row >= s.rows || p.Col < 0 || p.Col >= s.cols {
		return "", false
	}
	id := s.visibleLine(p.Row).Cells[p.Col].Link
	if id == 0 || int(id) > len(s.links) {
		return "", false
	}
	return s.links[id-1], true
}

// LinkByID devolve o URI do hyperlink id (os ids não são reaproveitados).
func (s *Screen) LinkByID(id int) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id <= 0 || id > len(s.links) {
		return "", false
	}
	return s.links[id-1], true
}

func parseColor(spec string) (uint32, bool) {
	switch {
	case strings.HasPrefix(spec, "rgb:"):
		parts := strings.Split(spec[4:], "/")
		if len(parts) != 3 {
			return 0, false
		}
		var c uint32
		for _, p := range parts {
			if len(p) < 1 || len(p) > 4 {
				return 0, false
			}
			v, err := strconv.ParseUint(p, 16, 16)
			if err != nil {
				return 0, false
			}
			maxV := uint64(1)<<(4*len(p)) - 1
			c = c<<8 | uint32(v*255/maxV)
		}
		return c, true
	case strings.HasPrefix(spec, "#") && (len(spec) == 7 || len(spec) == 4):
		h := spec[1:]
		if len(h) == 3 {
			h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
		}
		v, err := strconv.ParseUint(h, 16, 32)
		return uint32(v), err == nil
	}
	if i, ok := colorNames[strings.ToLower(spec)]; ok {
		return base16[i], true
	}
	return 0, false
}

func colorReply(c uint32) string {
	r, g, b := c>>16&0xff, c>>8&0xff, c&0xff
	return fmt.Sprintf("rgb:%04x/%04x/%04x", r*257, g*257, b*257)
}

func (s *Screen) colorsChanged() {
	s.paletteChanged = true
	s.markAll()
	s.emit(EvColorsChanged{})
}

// MaxTitleBytes limita o título (OSC 0/2), como o xterm.
const MaxTitleBytes = 4096

func (s *Screen) osc(data []byte) {
	ps, rest, _ := bytes.Cut(data, []byte{';'})
	n, err := strconv.Atoi(string(ps))
	if err != nil {
		return
	}
	if n == 1337 { // imagem: até 32 MiB, sem copiar para string
		s.osc1337(rest)
		return
	}
	arg := string(rest)
	switch n {
	case 7777:
		s.glzOSC(arg)
	case 0, 2:
		if len(arg) > MaxTitleBytes {
			arg = strings.ToValidUTF8(arg[:MaxTitleBytes], "")
		}
		s.title = arg
		s.titleChanged = true
		s.emit(EvTitle{Title: arg})
	case 4:
		parts := strings.Split(arg, ";")
		changed := false
		for i := 0; i+1 < len(parts); i += 2 {
			idx, err := strconv.Atoi(parts[i])
			if err == nil && idx >= 256 && idx < 256+len(s.special) {
				s.specialColor(4, idx, idx-256, parts[i+1])
				continue
			}
			if err != nil || idx < 0 || idx > 255 {
				continue
			}
			if parts[i+1] == "?" {
				s.reply(fmt.Appendf(nil, "\x1b]4;%d;%s\x1b\\", idx, colorReply(s.palette.Colors[idx])))
			} else if c, ok := parseColor(parts[i+1]); ok {
				s.palette.Colors[idx] = c
				s.appSet[idx] = true
				changed = true
			}
		}
		if changed {
			s.colorsChanged()
		}
	case 10, 11, 12:
		changed := false
		for i, spec := range strings.Split(arg, ";") {
			k := n + i
			if k > 12 {
				break
			}
			dst := s.dynColor(k)
			if spec == "?" {
				s.reply(fmt.Appendf(nil, "\x1b]%d;%s\x1b\\", k, colorReply(*dst)))
			} else if c, ok := parseColor(spec); ok {
				*dst = c
				s.appSet[256+k-10] = true
				changed = true
			}
		}
		if changed {
			s.colorsChanged()
		}
	case 104:
		if arg == "" {
			s.palette.Colors = s.base.Colors
			clear(s.appSet[:256])
		} else {
			for _, p := range strings.Split(arg, ";") {
				if i, err := strconv.Atoi(p); err == nil && i >= 256 && i < 256+len(s.special) {
					s.specialSet[i-256] = false
				} else if err == nil && i >= 0 && i < 256 {
					s.palette.Colors[i] = s.base.Colors[i]
					s.appSet[i] = false
				}
			}
		}
		s.colorsChanged()
	case 5: // cores especiais (0 negrito, 1 sublinhado, 2 piscar, 3 inverso, 4 itálico)
		parts := strings.Split(arg, ";")
		for i := 0; i+1 < len(parts); i += 2 {
			if c, err := strconv.Atoi(parts[i]); err == nil && c >= 0 && c < len(s.special) {
				s.specialColor(5, c, c, parts[i+1])
			}
		}
	case 105:
		if arg == "" {
			clear(s.specialSet[:])
		}
		for _, p := range strings.Split(arg, ";") {
			if c, err := strconv.Atoi(p); err == nil && c >= 0 && c < len(s.special) {
				s.specialSet[c] = false
			}
		}
	case 110, 111, 112:
		*s.dynColor(n - 100) = *s.base.dynColorOf(n - 100)
		s.appSet[256+n-110] = false
		s.colorsChanged()
	case 7:
		u, err := url.Parse(arg)
		switch {
		case err == nil && u.Scheme == "file":
			s.cwd = EvCwd{Host: u.Host, Path: u.Path}
		case strings.HasPrefix(arg, "file://"):
			// caminho sem percent-encoding que não é URL válida (ex.: "50%")
			host, path, ok := strings.Cut(arg[len("file://"):], "/")
			if !ok {
				return
			}
			s.cwd = EvCwd{Host: host, Path: "/" + path}
		default:
			return
		}
		s.emit(s.cwd)
	case 133:
		kind, param, _ := strings.Cut(arg, ";")
		switch kind {
		case "A":
			s.marks = true
			l := s.lines[s.cur.y]
			l.resetMarks()
			l.Prompt, l.Cmd = true, CmdIdle
			s.mark(s.cur.y)
		case "C":
			tok := markToken(param)
			if tok == s.o.MarkToken { // sem o token do painel (um cat de arquivo), não marca
				s.marks = true
				s.lines[s.cur.y].Output = true
				s.mark(s.cur.y)
				// só um prompt sem comando vira comando (não reabre um bloco antigo)
				if abs, l := s.promptAbove(s.pushed + int64(s.cur.y)); l != nil && l.Cmd == CmdIdle {
					l.Cmd, l.Exit = CmdRunning, 0
					s.markAbs(abs)
				}
			}
			s.emit(EvCommandStart{Token: tok})
		case "D":
			code, opts, _ := strings.Cut(param, ";")
			n, _ := strconv.Atoi(code)
			tok := markToken(opts)
			if tok == s.o.MarkToken {
				s.marks = true
				if abs, l := s.runningAbove(s.pushed + int64(s.cur.y)); l != nil {
					l.Cmd, l.Exit = CmdDone, exitByte(n)
					s.markAbs(abs)
				}
			}
			s.emit(EvCommandEnd{Exit: n, Token: tok})
		}
	case 8:
		params, uri, ok := strings.Cut(arg, ";")
		if !ok {
			return
		}
		s.cur.pen.Link = s.internLink(params, uri)
	case 52:
		target, payload, ok := strings.Cut(arg, ";")
		if !ok || payload == "?" {
			return // leitura do clipboard nunca é atendida
		}
		d, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return
		}
		if target == "" {
			target = "c"
		}
		s.emit(EvClipboard{Target: target, Data: d})
	}
}

// specialColor consulta ("?") ou troca a cor especial c, respondendo no
// OSC de origem com o índice usado (5;c ou 4;256+c). Sem efeito no desenho:
// só guardada para quem consulta.
func (s *Screen) specialColor(osc, idx, c int, spec string) {
	if spec == "?" {
		v := s.palette.FG
		if s.specialSet[c] {
			v = s.special[c]
		}
		s.reply(fmt.Appendf(nil, "\x1b]%d;%d;%s\x1b\\", osc, idx, colorReply(v)))
		return
	}
	if v, ok := parseColor(spec); ok {
		s.special[c], s.specialSet[c] = v, true
	}
}

func (s *Screen) dynColor(k int) *uint32 { return s.palette.dynColorOf(k) }

func (p *Palette) dynColorOf(k int) *uint32 {
	switch k {
	case 10:
		return &p.FG
	case 11:
		return &p.BG
	}
	return &p.Cursor
}

const maxLinks = 65535

// internLink devolve o id do hyperlink (0 = sem link). Links com o mesmo
// id= e a mesma URI são reaproveitados.
func (s *Screen) internLink(params, uri string) uint16 {
	if uri == "" {
		return 0
	}
	key := uri
	for _, kv := range strings.Split(params, ":") {
		if id, ok := strings.CutPrefix(kv, "id="); ok && id != "" {
			key = id + "\x00" + uri
		}
	}
	if id, ok := s.linkID[key]; ok {
		return id
	}
	if len(s.links) >= maxLinks {
		return 0
	}
	s.links = append(s.links, uri)
	id := uint16(len(s.links))
	s.linkID[key] = id
	return id
}

// markToken acha glz=… nas opções k=v (separadas por ;) de um OSC 133.
func markToken(opts string) string {
	for _, o := range strings.Split(opts, ";") {
		if v, ok := strings.CutPrefix(o, "glz="); ok {
			return v
		}
	}
	return ""
}

// glzOSC trata OSC 7777;glz=<senha>;<verbo>;<payload>, do comando glz. Sem
// a senha do painel (um cat de arquivo), não faz nada.
func (s *Screen) glzOSC(arg string) {
	parts := strings.SplitN(arg, ";", 3)
	if len(parts) != 3 || s.o.GlzToken == "" {
		return
	}
	tok, ok := strings.CutPrefix(parts[0], "glz=")
	if !ok || subtle.ConstantTimeCompare([]byte(tok), []byte(s.o.GlzToken)) != 1 {
		return
	}
	arg2, err := base64.StdEncoding.DecodeString(parts[2])
	if err != nil {
		return
	}
	switch parts[1] {
	case "show", "play":
		if len(arg2) == 0 || arg2[0] != '/' {
			return
		}
		if parts[1] == "show" {
			s.emit(EvShowImage{Path: string(arg2)})
		} else {
			s.emit(EvPlay{Path: string(arg2)})
		}
	case "radio":
		s.emit(EvRadio{Query: string(arg2)})
	case "inline-video", "inline-audio", "html":
		s.inlineGlz(parts[1], arg2)
	case "mpv":
		t := string(arg2)
		if strings.HasPrefix(t, "/") || strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://") {
			s.emit(EvMpv{Target: t})
		}
	case "video":
		t := string(arg2)
		if strings.HasPrefix(t, "/") || strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://") {
			s.emit(EvVideo{Target: t})
		}
	}
}
