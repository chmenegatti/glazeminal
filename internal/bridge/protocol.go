// Package bridge é a ponte com o front: frame binário v1 (Go → JS),
// mensagens JSON (JS → Go) e o servidor HTTP/WebSocket em loopback.
package bridge

import (
	"encoding/binary"
	"encoding/json"

	"github.com/chmenegatti/glazeminal/internal/input"
	"github.com/chmenegatti/glazeminal/internal/screen"
)

const (
	ProtocolVersion = 5
	HeaderBytes     = 30
	CellBytes       = 20
	paletteEntries  = 259
)

// Frame binário v3, little endian (v2 = v1 com o pane depois da versão;
// v3 = v2 com marca e código de saída por linha e o bit de marcas):
//
//	'F' u8 | ver u8 | pane u32 | seq u32 | cols u16 | rows u16 | cx u16 | cy u16
//	cursor u8 (bit0 visível, bit1 pisca, bits2-3 estilo)
//	flags u8 (bit0 paleta, bit1 título, bit2 vídeo reverso, bit3 marcas de shell integration)
//	viewport u32 | sblen u32 | nrows u16
//	[paleta: 259 × u32 (256, fg, bg, cursor)] [título: u16 len + UTF-8]
//	nrows × ( y u16 | nclusters u16 | mark u8 (bits0-1 estado do comando, bit2 início da saída, bit3 recolhidas abaixo) | exit u8 | folded u32 | nclusters × (x u16 | len u16 | UTF-8) | cols × célula )
//	célula (20 bytes): ch u32 (bit31 = selecionada) | fg u32 | bg u32 | ul u32 | attr u16 | link u16
//
// v5: flags bit4 = seção gráfica depois das linhas:
//
//	ndefs u16 × ( id u32 | len u16 | chave | cols u16 | rows u16 | offx u8 | offy u8 | z i32 | flags u8 )  flags: bit 0 = esticar, bits 4–7 = tipo (0 imagem, 1 vídeo, 2 áudio, 3 HTML)
//	nrefs u16 × ( y u16 | id u32 | row u16 | x u16 | c0 u16 | n u16 )
//
// Linha enviada sem refs não tem imagem.
func EncodeFrame(pane, seq uint32, f *screen.Frame) []byte {
	size := HeaderBytes
	if f.Palette != nil {
		size += paletteEntries * 4
	}
	if f.Title != nil {
		size += 2 + len(*f.Title)
	}
	for _, l := range f.Lines {
		size += 10 + len(l.Cells)*CellBytes
		for _, c := range l.Clusters {
			size += 4 + len(c)
		}
	}
	b := make([]byte, 0, size)
	le := binary.LittleEndian
	b = append(b, 'F', ProtocolVersion)
	b = le.AppendUint32(b, pane)
	b = le.AppendUint32(b, seq)
	b = le.AppendUint16(b, uint16(f.Cols))
	b = le.AppendUint16(b, uint16(f.Rows))
	b = le.AppendUint16(b, uint16(f.CursorX))
	b = le.AppendUint16(b, uint16(f.CursorY))
	var cur byte
	if f.CursorVisible {
		cur |= 1
	}
	if f.CursorBlink {
		cur |= 2
	}
	cur |= byte(f.Cursor&3) << 2
	var flags byte
	if f.Palette != nil {
		flags |= 1
	}
	if f.Title != nil {
		flags |= 2
	}
	if f.ReverseVideo {
		flags |= 4
	}
	if f.Marks {
		flags |= 8
	}
	nrefs := 0
	for _, l := range f.Lines {
		nrefs += len(l.Gfx)
	}
	nrefs = min(nrefs, 0xffff) // contadores u16 (o screen já limita bem abaixo)
	gfx := nrefs > 0 || len(f.GfxDefs) > 0
	if gfx {
		flags |= 16
	}
	b = append(b, cur, flags)
	b = le.AppendUint32(b, uint32(f.Viewport))
	b = le.AppendUint32(b, uint32(f.ScrollbackLen))
	b = le.AppendUint16(b, uint16(len(f.Lines)))
	if p := f.Palette; p != nil {
		for _, c := range p.Colors {
			b = le.AppendUint32(b, c)
		}
		b = le.AppendUint32(b, p.FG)
		b = le.AppendUint32(b, p.BG)
		b = le.AppendUint32(b, p.Cursor)
	}
	if f.Title != nil {
		t := clamp16(*f.Title)
		b = le.AppendUint16(b, uint16(len(t)))
		b = append(b, t...)
	}
	for _, l := range f.Lines {
		b = le.AppendUint16(b, uint16(l.Y))
		b = le.AppendUint16(b, uint16(len(l.Clusters)))
		b = append(b, l.Mark, l.Exit)
		b = le.AppendUint32(b, l.Folded)
		for x := range l.Cells { // ordem estável por coluna
			if s, ok := l.Clusters[x]; ok {
				s = clamp16(s)
				b = le.AppendUint16(b, uint16(x))
				b = le.AppendUint16(b, uint16(len(s)))
				b = append(b, s...)
			}
		}
		for x, c := range l.Cells {
			ch := uint32(c.Ch)
			if l.Selected != nil && l.Selected[x] {
				ch |= 1 << 31
			}
			b = le.AppendUint32(b, ch)
			b = le.AppendUint32(b, uint32(c.FG))
			b = le.AppendUint32(b, uint32(c.BG))
			b = le.AppendUint32(b, uint32(c.UL))
			b = le.AppendUint16(b, uint16(c.Attr))
			b = le.AppendUint16(b, c.Link)
		}
	}
	if gfx {
		b = appendGfx(b, f, nrefs)
	}
	return b
}

func appendGfx(b []byte, f *screen.Frame, nrefs int) []byte {
	le := binary.LittleEndian
	defs := f.GfxDefs[:min(len(f.GfxDefs), 0xffff)]
	b = le.AppendUint16(b, uint16(len(defs)))
	for _, d := range defs {
		k := clamp16(d.Key)
		b = le.AppendUint32(b, d.ID)
		b = le.AppendUint16(b, uint16(len(k)))
		b = append(b, k...)
		b = le.AppendUint16(b, d.Cols)
		b = le.AppendUint16(b, d.Rows)
		b = append(b, d.OffX, d.OffY)
		b = le.AppendUint32(b, uint32(d.Z))
		fl := d.Kind << 4
		if d.Stretch {
			fl |= 1
		}
		b = append(b, fl)
	}
	b = le.AppendUint16(b, uint16(nrefs))
	for _, l := range f.Lines {
		for _, r := range l.Gfx {
			if nrefs == 0 {
				return b
			}
			nrefs--
			b = le.AppendUint16(b, uint16(l.Y))
			b = le.AppendUint32(b, r.ID)
			b = le.AppendUint16(b, r.Row)
			b = le.AppendUint16(b, r.X)
			b = le.AppendUint16(b, r.C0)
			b = le.AppendUint16(b, r.N)
		}
	}
	return b
}

// clamp16 corta a string para caber no comprimento u16 do frame.
func clamp16(s string) string {
	if len(s) > 0xffff {
		return s[:0xffff]
	}
	return s
}

// EncodeControl monta uma mensagem de controle: 'C' + JSON.
func EncodeControl(v any) []byte {
	j, _ := json.Marshal(v)
	return append([]byte{'C'}, j...)
}

// ClientMsg é uma mensagem do front. T: key|text|paste|mouse|resize|scroll|
// ack|select|copy|focus|action|perf. Pane diz a qual painel se refere.
type ClientMsg struct {
	T     string       `json:"t"`
	Pane  uint32       `json:"pane"`
	Key   *input.Key   `json:"key,omitempty"`
	Mouse *input.Mouse `json:"mouse,omitempty"`
	Text  string       `json:"text,omitempty"`
	Cols  int          `json:"cols,omitempty"`
	// CW, CH: tamanho da célula em px (resize), para imagens
	CW    float64 `json:"cw,omitempty"`
	CH    float64 `json:"ch,omitempty"`
	Rows  int     `json:"rows,omitempty"`
	Delta int     `json:"delta,omitempty"`
	N     int     `json:"n,omitempty"`
	Sel   *SelMsg `json:"sel,omitempty"`
	All   bool    `json:"all,omitempty"` // t:"select": selecionar tudo
	In    bool    `json:"in,omitempty"`
	Kind  string  `json:"kind,omitempty"` // t:"open": url ou path
	Link  int     `json:"link,omitempty"` // t:"open-at": id OSC 8 da célula no front
	// t:"player-ui" e "player-status": campos do mini-player (nil = não mudou)
	Player *PlayerMsg `json:"player,omitempty"`

	// t:"action"
	Action string  `json:"action,omitempty"`
	Dir    uint8   `json:"dir,omitempty"`
	Ratio  float64 `json:"ratio,omitempty"`
	// t:"inline-tv": segundo em que o vídeo da saída estava
	At     float64 `json:"at,omitempty"`
	Target uint32  `json:"target,omitempty"`
	Side   uint8   `json:"side,omitempty"`
	Tab    int     `json:"tab,omitempty"`

	// t:"prefs-set": chave TOML e valor JSON (null = voltar ao padrão);
	// com Profile, grava no arquivo do perfil
	Name    string          `json:"name,omitempty"`
	Value   json.RawMessage `json:"value,omitempty"`
	Profile string          `json:"profile,omitempty"`
	// t:"profile-op": new|dup|rename|delete sobre Profile (Text = nome novo)
	Op string `json:"op,omitempty"`
	// t:"theme-preview" e t:"theme-save": cores do editor de tema (no
	// theme-save, Name = nome do tema e Text = chave do tema próprio editado)
	Colors *ThemeColors `json:"colors,omitempty"`
	// t:"keys-set": atalhos por ação (null = voltar ao padrão)
	Keys map[string][]string `json:"keys,omitempty"`
	// t:"plugin-api": id da chamada do painel (Name = plugin, Op = operação)
	ID   int             `json:"id,omitempty"`
	Args json.RawMessage `json:"args,omitempty"`
}

// ThemeColors são as cores de um tema em edição, em 0xRRGGBB.
type ThemeColors struct {
	FG        uint32     `json:"fg"`
	BG        uint32     `json:"bg"`
	Cursor    uint32     `json:"cursor"`
	Selection uint32     `json:"selection"`
	ANSI      [16]uint32 `json:"ansi"`
}

// SelMsg: Op start|extend|clear; Mode = screen.SelMode.
type SelMsg struct {
	Op   string `json:"op"`
	Col  int    `json:"col"`
	Row  int    `json:"row"`
	Mode uint8  `json:"mode"`
}

func ParseClientMsg(b []byte) (ClientMsg, error) {
	var m ClientMsg
	err := json.Unmarshal(b, &m)
	return m, err
}

// PlayerMsg são os campos do mini-player que a tela manda (player-ui:
// preferências da tela; player-status: posição e duração da faixa).
type PlayerMsg struct {
	Volume    *float64 `json:"volume,omitempty"`
	X         *float64 `json:"x,omitempty"`
	Y         *float64 `json:"y,omitempty"`
	Position  *float64 `json:"position,omitempty"`
	Duration  *float64 `json:"duration,omitempty"`
	Collapsed *bool    `json:"collapsed,omitempty"`
	Drawer    *bool    `json:"drawer,omitempty"`
	Shuffle   *bool    `json:"shuffle,omitempty"`
	Repeat    *string  `json:"repeat,omitempty"`
	VideoSize *string  `json:"videoSize,omitempty"`
	VideoW    *float64 `json:"videoW,omitempty"` // tamanho custom: largura do player
	VideoH    *float64 `json:"videoH,omitempty"` // e altura da tela de vídeo
}
