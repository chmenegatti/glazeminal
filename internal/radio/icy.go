package radio

import (
	"bytes"
	"io"
	"strings"
	"unicode/utf8"
)

// icyReader tira do fluxo os blocos de metadados ICY (a cada metaint bytes
// de áudio, 1 byte com o tamanho/16 e o texto) e avisa cada título novo.
type icyReader struct {
	r       io.Reader
	metaint int
	left    int // bytes de áudio até o próximo bloco
	last    string
	onTitle func(string)
}

// NewICYReader devolve só o áudio de r; onTitle recebe cada StreamTitle
// novo (não repete o mesmo título).
func NewICYReader(r io.Reader, metaint int, onTitle func(string)) io.Reader {
	return &icyReader{r: r, metaint: metaint, left: metaint, onTitle: onTitle}
}

func (i *icyReader) Read(p []byte) (int, error) {
	if i.left == 0 {
		var n [1]byte
		if _, err := io.ReadFull(i.r, n[:]); err != nil {
			return 0, err
		}
		meta := make([]byte, int(n[0])*16)
		if _, err := io.ReadFull(i.r, meta); err != nil {
			return 0, eofToUnexpected(err)
		}
		i.title(meta)
		i.left = i.metaint
	}
	if len(p) > i.left {
		p = p[:i.left]
	}
	n, err := i.r.Read(p)
	i.left -= n
	return n, err
}

func eofToUnexpected(err error) error {
	if err == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return err
}

func (i *icyReader) title(meta []byte) {
	meta = bytes.TrimRight(meta, "\x00")
	t, ok := streamTitle(meta)
	if !ok || t == "" || t == i.last {
		return
	}
	i.last = t
	if i.onTitle != nil {
		i.onTitle(t)
	}
}

// streamTitle acha StreamTitle='…'; (o título pode ter aspas simples
// dentro: termina no primeiro "';"). Bytes que não são UTF-8 válido são
// lidos como Latin-1, comum em rádios antigas.
func streamTitle(meta []byte) (string, bool) {
	const key = "StreamTitle='"
	i := bytes.Index(meta, []byte(key))
	if i < 0 {
		return "", false
	}
	rest := meta[i+len(key):]
	end := bytes.Index(rest, []byte("';"))
	if end < 0 {
		end = bytes.LastIndexByte(rest, '\'')
		if end < 0 {
			return "", false
		}
	}
	raw := rest[:end]
	if utf8.Valid(raw) {
		return strings.TrimSpace(string(raw)), true
	}
	r := make([]rune, len(raw))
	for k, b := range raw {
		r[k] = rune(b)
	}
	return strings.TrimSpace(string(r)), true
}
