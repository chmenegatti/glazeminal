package screen

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	_ "image/gif" // DecodeConfig
	_ "image/jpeg"
	_ "image/png"
	"math"
	"strconv"
	"strings"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

// Limites das imagens da saída (iTerm2, Kitty).
const (
	maxGfxSide   = 10_000
	maxGfxPixels = 64 << 20 / 4 // 64 MiB em RGBA
)

var gfxMimes = map[string]string{"png": "image/png", "jpeg": "image/jpeg", "gif": "image/gif", "bmp": "image/bmp", "webp": "image/webp"}

// itermFile são os argumentos de OSC 1337;File=… (e MultipartFile).
type itermFile struct {
	inline   bool
	width    string
	height   string
	preserve bool
	size     int
	name     string
}

// iterm guarda a transferência em partes (MultipartFile/FilePart/FileEnd).
type itermState struct {
	active bool
	args   itermFile
	b64    []byte
}

func parseITermFile(args string) (itermFile, error) {
	f := itermFile{preserve: true}
	for _, kv := range strings.Split(args, ";") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		switch k {
		case "inline":
			f.inline = v == "1"
		case "width":
			f.width = v
		case "height":
			f.height = v
		case "preserveAspectRatio":
			f.preserve = v != "0"
		case "size":
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return f, errors.New("size inválido")
			}
			f.size = n
		case "name":
			if b, err := base64.StdEncoding.DecodeString(v); err == nil {
				f.name = string(b)
			}
		}
	}
	return f, nil
}

// cellsFor converte uma medida do iTerm2 (N células, Npx, N%, auto) em
// células; ok = false para auto ou medida inválida.
func cellsFor(spec string, cellPx, avail int) (int, bool) {
	switch {
	case spec == "" || spec == "auto":
		return 0, false
	case strings.HasSuffix(spec, "px"):
		n, err := strconv.Atoi(strings.TrimSuffix(spec, "px"))
		if err != nil || n <= 0 {
			return 0, false
		}
		return ceilDiv(n, cellPx), true
	case strings.HasSuffix(spec, "%"):
		n, err := strconv.Atoi(strings.TrimSuffix(spec, "%"))
		if err != nil || n <= 0 {
			return 0, false
		}
		return max(1, avail*n/100), true
	}
	n, err := strconv.Atoi(spec)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

func ceilDiv(a, b int) int { return (a + b - 1) / b }

// osc1337 trata File=, MultipartFile=, FilePart= e FileEnd.
func (s *Screen) osc1337(rest []byte) {
	if s.o.Gfx == nil {
		return
	}
	key, val, _ := bytes.Cut(rest, []byte{'='})
	switch string(key) {
	case "File":
		args, data, ok := bytes.Cut(val, []byte{':'})
		if !ok {
			return
		}
		f, err := parseITermFile(string(args))
		if err != nil || !f.inline {
			return
		}
		raw, err := base64.StdEncoding.DecodeString(string(data))
		if err != nil {
			return
		}
		s.itermShow(f, raw)
	case "MultipartFile":
		f, err := parseITermFile(string(val))
		s.iterm = itermState{active: err == nil && f.inline, args: f}
	case "FilePart":
		if s.iterm.active {
			if len(s.iterm.b64)+len(val) > MaxBigString {
				s.iterm = itermState{}
				return
			}
			s.iterm.b64 = append(s.iterm.b64, val...)
		}
	case "FileEnd":
		st := s.iterm
		s.iterm = itermState{}
		if !st.active {
			return
		}
		if raw, err := base64.StdEncoding.DecodeString(string(st.b64)); err == nil {
			s.itermShow(st.args, raw)
		}
	}
}

// MaxBigString limita o base64 juntado de um MultipartFile.
const MaxBigString = 32 << 20

// gfxConfig lê o formato e o tamanho; err com o texto do quadro de aviso.
func gfxConfig(raw []byte) (mime string, w, h int, err error) {
	cfg, format, e := image.DecodeConfig(bytes.NewReader(raw))
	if e != nil || gfxMimes[format] == "" {
		return "", 0, 0, errors.New("formato não suportado")
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxGfxSide || cfg.Height > maxGfxSide || cfg.Width*cfg.Height > maxGfxPixels {
		return "", 0, 0, errors.New("imagem grande demais")
	}
	if format == "png" { // DecodeConfig só lê o cabeçalho: confere o arquivo
		if _, _, e := image.Decode(bytes.NewReader(raw)); e != nil {
			return "", 0, 0, errors.New("formato não suportado")
		}
	}
	return gfxMimes[format], cfg.Width, cfg.Height, nil
}

func (s *Screen) itermShow(f itermFile, raw []byte) {
	mime, iw, ih, err := gfxConfig(raw)
	if err != nil {
		s.placeholderGfx(err.Error())
		return
	}
	cw, ch := s.cellPx()
	cols, okW := cellsFor(f.width, cw, s.cols)
	rows, okH := cellsFor(f.height, ch, s.rows)
	switch {
	case okW && okH:
		if f.preserve { // cabe na caixa mantendo a proporção
			k := math.Min(float64(cols*cw)/float64(iw), float64(rows*ch)/float64(ih))
			cols, rows = max(1, int(math.Ceil(float64(iw)*k/float64(cw)-1e-9))), max(1, int(math.Ceil(float64(ih)*k/float64(ch)-1e-9)))
		}
	case okW:
		rows = max(1, int(math.Ceil(float64(cols*cw)*float64(ih)/float64(iw)/float64(ch)-1e-9)))
	case okH:
		cols = max(1, int(math.Ceil(float64(rows*ch)*float64(iw)/float64(ih)/float64(cw)-1e-9)))
	default:
		cols, rows = ceilDiv(iw, cw), ceilDiv(ih, ch)
		if cols > s.cols { // maior que a tela: encolhe para a largura
			cols = s.cols
			rows = max(1, int(math.Ceil(float64(cols*cw)*float64(ih)/float64(iw)/float64(ch)-1e-9)))
		}
	}
	key := s.o.Gfx.Put(raw, mime)
	id := s.placeGfx(key, cols, rows, 0, 0, 0, gfxCursorRight)
	if okW && okH && !f.preserve {
		s.stretchGfx(id)
	}
}
