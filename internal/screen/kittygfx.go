package screen

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// Protocolo de imagens do kitty (APC G). Implementa transmitir (t, T),
// posicionar (p), apagar (d) e consultar (q); animação responde ENOTSUP.

type kCmd struct {
	a, t, o, d byte
	f          int
	s, v, S, O int
	i, I, p    uint32
	m, q       int
	x, y, w, h int
	X, Y, c, r int
	C, U       int
	z          int32
}

type kImage struct {
	key  string
	w, h int
	seq  uint64 // ordem de chegada (a mais antiga sai primeiro)
}

// maxKittyImages limita as imagens guardadas (o kitty também tem cota).
const maxKittyImages = 1024

// kittyState fica na tela; imagens valem nas duas telas (como no kitty).
type kittyState struct {
	images  map[uint32]*kImage
	place   map[[2]uint32]uint32 // (i, p) → id da posição
	defImg  map[uint32]uint32    // id da posição → i
	virtual map[uint32]uint32    // i → id da posição virtual (U=1)
	byNum   map[uint32]uint32    // número I → i da imagem mais recente
	seq     uint64
	pend    *kCmd // transmissão em pedaços
	pendB64 []byte
	next    uint32 // ids escolhidos pelo terminal (I=)
}

const kMaxData = 64 << 20

type kErr struct{ code, msg string }

func (e *kErr) Error() string { return e.code + ":" + e.msg }

func kerr(code, msg string) *kErr { return &kErr{code, msg} }

func parseKCmd(ctrl []byte) kCmd {
	c := kCmd{a: 't', t: 'd', f: 32, d: 'a'}
	for _, kv := range bytes.Split(ctrl, []byte{','}) {
		k, v, ok := bytes.Cut(kv, []byte{'='})
		if !ok || len(k) != 1 {
			continue
		}
		n, _ := strconv.ParseInt(string(v), 10, 64)
		ch := byte(0)
		if len(v) > 0 {
			ch = v[0]
		}
		switch k[0] {
		case 'a':
			c.a = ch
		case 't':
			c.t = ch
		case 'o':
			c.o = ch
		case 'd':
			c.d = ch
		case 'f':
			c.f = int(n)
		case 's':
			c.s = int(n)
		case 'v':
			c.v = int(n)
		case 'S':
			c.S = int(n)
		case 'O':
			c.O = int(n)
		case 'i':
			c.i = uint32(n)
		case 'I':
			c.I = uint32(n)
		case 'p':
			c.p = uint32(n)
		case 'm':
			c.m = int(n)
		case 'q':
			c.q = int(n)
		case 'x':
			c.x = int(n)
		case 'y':
			c.y = int(n)
		case 'w':
			c.w = int(n)
		case 'h':
			c.h = int(n)
		case 'X':
			c.X = int(n)
		case 'Y':
			c.Y = int(n)
		case 'c':
			c.c = int(n)
		case 'r':
			c.r = int(n)
		case 'C':
			c.C = int(n)
		case 'U':
			c.U = int(n)
		case 'z':
			c.z = int32(n)
		}
	}
	return c
}

// kittyGfx trata uma APC (sem o ESC _ e o ST).
func (s *Screen) kittyGfx(data []byte) {
	if len(data) == 0 || data[0] != 'G' || s.o.Gfx == nil {
		return
	}
	ctrl, payload, _ := bytes.Cut(data[1:], []byte{';'})
	cmd := parseKCmd(ctrl)
	k := &s.kgfx
	if k.pend != nil { // pedaço seguinte: só m e q valem
		if len(k.pendB64)+len(payload) > MaxBigString {
			k.pend, k.pendB64 = nil, nil
			return
		}
		k.pendB64 = append(k.pendB64, payload...)
		if cmd.m == 1 {
			return
		}
		first := *k.pend
		if bytes.Contains(ctrl, []byte("q=")) {
			first.q = cmd.q
		}
		b64 := k.pendB64
		k.pend, k.pendB64 = nil, nil
		s.kittyRun(first, b64)
		return
	}
	if cmd.m == 1 && (cmd.a == 't' || cmd.a == 'T' || cmd.a == 'q') {
		k.pend = &cmd
		k.pendB64 = append([]byte(nil), payload...)
		return
	}
	s.kittyRun(cmd, payload)
}

func (s *Screen) kittyRun(cmd kCmd, b64 []byte) {
	k := &s.kgfx
	if k.images == nil {
		k.images, k.place, k.defImg, k.virtual = map[uint32]*kImage{}, map[[2]uint32]uint32{}, map[uint32]uint32{}, map[uint32]uint32{}
		k.byNum = map[uint32]uint32{}
	}
	if cmd.i == 0 && cmd.I != 0 && (cmd.a == 'p' || cmd.a == 'd') {
		cmd.i = k.byNum[cmd.I]
	}
	if cmd.I > 0 && cmd.i == 0 && (cmd.a == 't' || cmd.a == 'T') {
		cmd.i = s.kittyFreeID()
	}
	switch cmd.a {
	case 't', 'T', 'q':
		img, err := s.kittyLoad(cmd, b64)
		if err != nil {
			s.kittyReply(cmd, err)
			return
		}
		if cmd.a == 'q' {
			s.o.Gfx.Drop(img.key)
			s.kittyReply(cmd, nil)
			return
		}
		if cmd.i != 0 {
			if old := k.images[cmd.i]; old != nil && old.key != img.key {
				s.o.Gfx.Drop(old.key)
			}
		} else {
			cmd.i = s.kittyFreeID() // sem id: ninguém pede de volta, sem resposta
			defer func() { delete(k.images, cmd.i) }()
			cmd.q = 2
		}
		if k.images[cmd.i] == nil && len(k.images) >= maxKittyImages {
			s.kittyEvict()
		}
		k.seq++
		img.seq = k.seq
		k.images[cmd.i] = img
		if cmd.I != 0 {
			k.byNum[cmd.I] = cmd.i
		}
		if cmd.a == 'T' {
			s.kittyPut(cmd, img)
		}
		s.kittyReply(cmd, nil)
	case 'p':
		img := k.images[cmd.i]
		if img == nil || cmd.i == 0 {
			s.kittyReply(cmd, kerr("ENOENT", "imagem não encontrada"))
			return
		}
		s.kittyPut(cmd, img)
		s.kittyReply(cmd, nil)
	case 'd':
		s.kittyDelete(cmd)
	case 'f', 'a', 'c':
		s.kittyReply(cmd, kerr("ENOTSUP", "animação não suportada"))
	default:
		s.kittyReply(cmd, kerr("EINVAL", "ação desconhecida"))
	}
}

func (s *Screen) kittyFreeID() uint32 {
	k := &s.kgfx
	for {
		k.next++
		id := k.next | 1<<31 // fora da faixa que os programas costumam usar
		if k.images[id] == nil {
			return id
		}
	}
}

// kittyLoad lê os dados (direto, arquivo ou temporário), descomprime e
// guarda como PNG no store.
func (s *Screen) kittyLoad(cmd kCmd, b64 []byte) (*kImage, error) {
	payload, err := base64.StdEncoding.DecodeString(string(b64))
	if err != nil {
		if payload, err = base64.RawStdEncoding.DecodeString(string(b64)); err != nil {
			return nil, kerr("EINVAL", "base64 inválido")
		}
	}
	var raw []byte
	switch cmd.t {
	case 'd':
		raw = payload
	case 'f', 't':
		if raw, err = kittyReadFile(string(payload), cmd); err != nil {
			return nil, err
		}
	case 's':
		return nil, kerr("EBADF", "memória compartilhada não suportada")
	default:
		return nil, kerr("EINVAL", "meio de transmissão desconhecido")
	}
	if cmd.o == 'z' {
		zr, err := zlib.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, kerr("EINVAL", "zlib inválido")
		}
		raw, err = io.ReadAll(io.LimitReader(zr, kMaxData+1))
		if err != nil || len(raw) > kMaxData {
			return nil, kerr("EINVAL", "zlib inválido")
		}
	}
	var pngData []byte
	var w, h int
	switch cmd.f {
	case 24, 32:
		bpp := cmd.f / 8
		if cmd.s <= 0 || cmd.v <= 0 || cmd.s > maxGfxSide || cmd.v > maxGfxSide || cmd.s*cmd.v > maxGfxPixels {
			return nil, kerr("EINVAL", "tamanho inválido")
		}
		if len(raw) < cmd.s*cmd.v*bpp {
			return nil, kerr("EINVAL", "dados insuficientes")
		}
		m := image.NewNRGBA(image.Rect(0, 0, cmd.s, cmd.v))
		for p := 0; p < cmd.s*cmd.v; p++ {
			copy(m.Pix[p*4:p*4+3], raw[p*bpp:p*bpp+3])
			m.Pix[p*4+3] = 255
			if bpp == 4 {
				m.Pix[p*4+3] = raw[p*4+3]
			}
		}
		var b bytes.Buffer
		if png.Encode(&b, m) != nil {
			return nil, kerr("EINVAL", "imagem inválida")
		}
		pngData, w, h = b.Bytes(), cmd.s, cmd.v
	case 100:
		mime, iw, ih, err := gfxConfig(raw)
		if err != nil || mime != "image/png" {
			if err != nil && err.Error() == "imagem grande demais" {
				return nil, kerr("EFBIG", "imagem grande demais")
			}
			return nil, kerr("EINVAL", "PNG inválido")
		}
		pngData, w, h = raw, iw, ih
	default:
		return nil, kerr("EINVAL", "formato desconhecido")
	}
	return &kImage{key: s.o.Gfx.Put(pngData, "image/png"), w: w, h: h}, nil
}

// kittyReadFile lê t=f e t=t: arquivo regular, até 64 MiB, a partir de O e
// com S bytes se vierem. t=t apaga o arquivo se for um temporário do
// protocolo (pasta temporária e nome com tty-graphics-protocol).
func kittyReadFile(path string, cmd kCmd) ([]byte, error) {
	if !filepath.IsAbs(path) {
		return nil, kerr("EBADF", "caminho inválido")
	}
	// antes de abrir: FIFO ou dispositivo travariam o open com a tela presa;
	// /proc, /sys e /dev não são imagens (e /proc/… finge ser arquivo comum)
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, kerr("EBADF", "arquivo não encontrado")
	}
	for _, d := range []string{"/proc", "/sys", "/dev"} {
		if real == d || strings.HasPrefix(real, d+"/") {
			return nil, kerr("EBADF", "arquivo inválido")
		}
	}
	if fi, err := os.Stat(real); err != nil || !fi.Mode().IsRegular() || fi.Size() > kMaxData {
		return nil, kerr("EBADF", "arquivo inválido")
	}
	f, err := os.OpenFile(real, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, kerr("EBADF", "arquivo não encontrado")
	}
	defer f.Close()
	fi, err := f.Stat() // trocado entre o Stat e o open
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > kMaxData {
		return nil, kerr("EBADF", "arquivo inválido")
	}
	if cmd.O > 0 {
		if _, err := f.Seek(int64(cmd.O), io.SeekStart); err != nil {
			return nil, kerr("EBADF", "deslocamento inválido")
		}
	}
	var r io.Reader = f
	if cmd.S > 0 {
		r = io.LimitReader(f, int64(cmd.S))
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, kerr("EBADF", "erro de leitura")
	}
	if cmd.t == 't' && kittyTempFile(path) {
		os.Remove(path)
	}
	return raw, nil
}

func kittyTempFile(path string) bool {
	if !strings.Contains(filepath.Base(path), "tty-graphics-protocol") {
		return false
	}
	dir := filepath.Dir(path)
	for _, t := range []string{os.TempDir(), "/tmp", "/dev/shm"} {
		if rel, err := filepath.Rel(t, dir); err == nil && !strings.HasPrefix(rel, "..") {
			return true
		}
	}
	return false
}

// kittyPut posiciona a imagem no cursor (recorte, deslocamento, z, C).
func (s *Screen) kittyPut(cmd kCmd, img *kImage) {
	k := &s.kgfx
	key, w, h := img.key, img.w, img.h
	if cmd.x > 0 || cmd.y > 0 || cmd.w > 0 || cmd.h > 0 {
		if ck, cw, chh, ok := s.kittyCrop(img, cmd); ok {
			key, w, h = ck, cw, chh
		}
	}
	cw, ch := s.cellPx()
	cols, rows := cmd.c, cmd.r
	if cols <= 0 {
		cols = ceilDiv(w+cmd.X, cw)
	}
	if rows <= 0 {
		rows = ceilDiv(h+cmd.Y, ch)
	}
	offX, offY := uint8(min(max(cmd.X, 0), 255)), uint8(min(max(cmd.Y, 0), 255))
	if old, ok := k.place[[2]uint32{cmd.i, cmd.p}]; ok && cmd.p != 0 {
		s.dropGfx(func(r GfxRef) bool { return r.ID == old })
		delete(k.defImg, old)
	}
	if cmd.U == 1 { // posição virtual: aparece nas células placeholder
		id := s.virtualGfx(key, cols, rows, cmd.z)
		if cmd.c > 0 && cmd.r > 0 {
			s.stretchGfx(id)
		}
		k.virtual[cmd.i] = id
		k.defImg[id] = cmd.i
		return
	}
	mode := gfxCursorRight
	if cmd.C == 1 {
		mode = gfxCursorNone
	}
	id := s.placeGfx(key, cols, rows, cmd.z, offX, offY, mode)
	if cmd.c > 0 && cmd.r > 0 { // c e r juntos: o kitty estica até a caixa
		s.stretchGfx(id)
	}
	k.defImg[id] = cmd.i
	if cmd.p != 0 {
		k.place[[2]uint32{cmd.i, cmd.p}] = id
	}
}

// virtualGfx registra uma posição sem fatias (placeholders Unicode, kittyph.go).
func (s *Screen) virtualGfx(key string, cols, rows int, z int32) uint32 {
	s.gfxNext++
	id := s.gfxNext
	if s.gfxDefs == nil {
		s.gfxDefs = map[uint32]GfxDef{}
	}
	s.gfxDefs[id] = GfxDef{ID: id, Key: key, Cols: uint16(min(max(cols, 1), 0xffff)), Rows: uint16(min(max(rows, 1), 0xffff)), Z: z}
	return id
}

// kittyCrop recorta x,y,w,h (px) da imagem num PNG novo.
func (s *Screen) kittyCrop(img *kImage, cmd kCmd) (string, int, int, bool) {
	data := s.o.Gfx.Get(img.key)
	if data == nil {
		return "", 0, 0, false
	}
	m, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", 0, 0, false
	}
	w, h := cmd.w, cmd.h
	if w <= 0 {
		w = img.w - cmd.x
	}
	if h <= 0 {
		h = img.h - cmd.y
	}
	r := image.Rect(cmd.x, cmd.y, cmd.x+w, cmd.y+h).Intersect(m.Bounds())
	if r.Empty() {
		return "", 0, 0, false
	}
	out := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Bounds(), m, r.Min, draw.Src)
	var b bytes.Buffer
	if png.Encode(&b, out) != nil {
		return "", 0, 0, false
	}
	return s.o.Gfx.Put(b.Bytes(), "image/png"), r.Dx(), r.Dy(), true
}

// kittyDelete trata a=d. Minúscula tira as posições; maiúscula também
// libera os dados das imagens que ficaram sem posição.
func (s *Screen) kittyDelete(cmd kCmd) {
	k := &s.kgfx
	isK := func(r GfxRef) bool { _, ok := k.defImg[r.ID]; return ok }
	var match func(y int, r GfxRef) bool
	all := false // procura também no histórico e na outra tela
	switch cmd.d | 0x20 {
	case 'n': // por número: já virou i acima
		if cmd.i == 0 {
			return
		}
		cmd.d = map[byte]byte{'n': 'i', 'N': 'I'}[cmd.d]
		s.kittyDelete(cmd)
		return
	case 'a':
		match = func(int, GfxRef) bool { return true }
	case 'i':
		all = true
		match = func(_ int, r GfxRef) bool {
			if k.defImg[r.ID] != cmd.i {
				return false
			}
			return cmd.p == 0 || k.place[[2]uint32{cmd.i, cmd.p}] == r.ID
		}
		if cmd.p == 0 {
			delete(k.virtual, cmd.i)
		}
	case 'c':
		match = func(y int, r GfxRef) bool { return y == s.cur.y && cellIn(s.cur.x, r) }
	case 'p':
		match = func(y int, r GfxRef) bool { return y == cmd.y-1 && cellIn(cmd.x-1, r) }
	case 'x':
		match = func(_ int, r GfxRef) bool { return cellIn(cmd.x-1, r) }
	case 'y':
		match = func(y int, _ GfxRef) bool { return y == cmd.y-1 }
	case 'z':
		match = func(_ int, r GfxRef) bool { return s.gfxDefs[r.ID].Z == cmd.z }
	default:
		return
	}
	hit := map[uint32]bool{} // ids de posição tirados
	if all {
		s.dropGfx(func(r GfxRef) bool {
			if isK(r) && match(0, r) {
				hit[r.ID] = true
				return true
			}
			return false
		})
	} else {
		// posições que tocam a área: saem inteiras
		for y, l := range s.lines {
			for _, r := range l.Gfx {
				if isK(r) && match(y, r) {
					hit[r.ID] = true
				}
			}
		}
		s.dropGfx(func(r GfxRef) bool { return hit[r.ID] })
	}
	imgs := map[uint32]bool{}
	for id := range hit {
		imgs[k.defImg[id]] = true
		delete(k.defImg, id)
	}
	for pk, id := range k.place {
		if hit[id] {
			delete(k.place, pk)
		}
	}
	if cmd.d >= 'A' && cmd.d <= 'Z' {
		if cmd.d == 'I' {
			imgs[cmd.i] = true
		}
		used := s.kittyLive()
		for i := range imgs {
			if img := k.images[i]; img != nil && !used[i] {
				s.o.Gfx.Drop(img.key)
				delete(k.images, i)
				delete(k.virtual, i)
				for id, ii := range k.defImg { // posições que já saíram da tela
					if ii == i {
						delete(k.defImg, id)
					}
				}
			}
		}
	}
}

func cellIn(x int, r GfxRef) bool { return x >= int(r.X) && x < int(r.X)+int(r.N) }

// kittyReply responde OK ou o erro, respeitando q; sem i nem I, nada.
func (s *Screen) kittyReply(cmd kCmd, err error) {
	if cmd.i == 0 && cmd.I == 0 {
		return
	}
	if (err == nil && cmd.q >= 1) || (err != nil && cmd.q >= 2) {
		return
	}
	id := fmt.Sprintf("i=%d", cmd.i)
	if cmd.I != 0 {
		id += fmt.Sprintf(",I=%d", cmd.I)
	}
	if cmd.p != 0 {
		id += fmt.Sprintf(",p=%d", cmd.p)
	}
	msg := "OK"
	if err != nil {
		msg = err.Error()
	}
	s.reply([]byte("\x1b_G" + id + ";" + msg + "\x1b\\"))
}

// kittyLive devolve as imagens que ainda têm posição em alguma linha (ou
// posição virtual).
func (s *Screen) kittyLive() map[uint32]bool {
	k := &s.kgfx
	used := map[uint32]bool{}
	s.eachLine(func(l *Line) {
		for _, r := range l.Gfx {
			if i, ok := k.defImg[r.ID]; ok {
				used[i] = true
			}
		}
	})
	for i := range k.virtual {
		used[i] = true
	}
	return used
}

// kittyEvict tira a imagem mais antiga, de preferência uma sem posição.
func (s *Screen) kittyEvict() {
	k := &s.kgfx
	used := s.kittyLive()
	var victim uint32
	var best uint64
	pick := func(onlyUnused bool) {
		for i, img := range k.images {
			if onlyUnused && used[i] {
				continue
			}
			if victim == 0 || img.seq < best {
				victim, best = i, img.seq
			}
		}
	}
	pick(true)
	if victim == 0 {
		pick(false)
	}
	if img := k.images[victim]; img != nil {
		s.o.Gfx.Drop(img.key)
		delete(k.images, victim)
		delete(k.virtual, victim)
	}
}
