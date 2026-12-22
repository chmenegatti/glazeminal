package screen

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strconv"
	"strings"
	"testing"
)

func testImage(w, h int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range m.Pix {
		m.Pix[i] = 0xff
	}
	return m
}

func pngBytes(w, h int) []byte {
	var b bytes.Buffer
	png.Encode(&b, testImage(w, h))
	return b.Bytes()
}

func itermSeq(args string, data []byte) string {
	return "\x1b]1337;File=" + args + ":" + base64.StdEncoding.EncodeToString(data) + "\a"
}

// onlyDef devolve a única definição de imagem da tela.
func onlyDef(t *testing.T, s *Screen) GfxDef {
	t.Helper()
	s.Invalidate()
	f := s.TakeFrame()
	if len(f.GfxDefs) != 1 {
		t.Fatalf("defs: %+v", f.GfxDefs)
	}
	return f.GfxDefs[0]
}

func TestITermInlinePNG(t *testing.T) {
	s, st := gfxScreen(20, 6)
	img := pngBytes(16, 32)
	s.Write([]byte(itermSeq("inline=1", img)))
	d := onlyDef(t, s)
	if d.Cols != 2 || d.Rows != 2 {
		t.Fatalf("tamanho %dx%d", d.Cols, d.Rows)
	}
	if !bytes.Equal(st.data[d.Key], img) || st.mime[d.Key] != "image/png" {
		t.Fatalf("store: %q", st.mime[d.Key])
	}
	if x, y := s.Cursor(); x != 2 || y != 1 {
		t.Fatalf("cursor %d,%d", x, y)
	}
}

func TestITermFormats(t *testing.T) {
	var j, g bytes.Buffer
	jpeg.Encode(&j, testImage(8, 16), nil)
	gif.Encode(&g, image.NewPaletted(image.Rect(0, 0, 8, 16), color.Palette{color.White}), nil)
	for mime, b := range map[string][]byte{"image/jpeg": j.Bytes(), "image/gif": g.Bytes()} {
		s, st := gfxScreen(20, 6)
		s.Write([]byte(itermSeq("inline=1", b)))
		if d := onlyDef(t, s); st.mime[d.Key] != mime || d.Cols != 1 || d.Rows != 1 {
			t.Fatalf("%s: %+v %q", mime, d, st.mime[d.Key])
		}
	}
}

func TestITermWidthCells(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte(itermSeq("inline=1;width=10", pngBytes(16, 32))))
	if d := onlyDef(t, s); d.Cols != 10 || d.Rows != 10 {
		t.Fatalf("%+v", d)
	}
}

func TestITermWidthPercent(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte(itermSeq("inline=1;width=50%", pngBytes(16, 16))))
	if d := onlyDef(t, s); d.Cols != 10 || d.Rows != 5 {
		t.Fatalf("%+v", d)
	}
}

func TestITermPx(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte(itermSeq("inline=1;height=64px", pngBytes(16, 32))))
	if d := onlyDef(t, s); d.Rows != 4 || d.Cols != 4 {
		t.Fatalf("%+v", d)
	}
}

func TestITermNoAspect(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte(itermSeq("inline=1;preserveAspectRatio=0;width=4;height=4", pngBytes(16, 32))))
	if d := onlyDef(t, s); d.Cols != 4 || d.Rows != 4 {
		t.Fatalf("%+v", d)
	}
}

func TestITermFitsScreenWidth(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte(itermSeq("inline=1", pngBytes(320, 32)))) // 40 colunas naturais
	if d := onlyDef(t, s); d.Cols != 20 || d.Rows != 1 {
		t.Fatalf("%+v", d)
	}
}

func TestITermNotInlineIgnored(t *testing.T) {
	s, st := gfxScreen(20, 6)
	s.Write([]byte(itermSeq("name=eA==", pngBytes(8, 8))))
	if len(st.data) != 0 || len(gfxRows(s)) != 0 {
		t.Fatal("arquivo não inline foi mostrado")
	}
}

func TestITermMultipart(t *testing.T) {
	s, st := gfxScreen(20, 6)
	img := pngBytes(16, 32)
	b64 := base64.StdEncoding.EncodeToString(img)
	half := len(b64) / 2 / 4 * 4
	s.Write([]byte("\x1b]1337;MultipartFile=inline=1;size=" + itoa(len(img)) + "\a"))
	s.Write([]byte("\x1b]1337;FilePart=" + b64[:half] + "\a"))
	s.Write([]byte("\x1b]1337;FilePart=" + b64[half:] + "\a"))
	s.Write([]byte("\x1b]1337;FileEnd\a"))
	if d := onlyDef(t, s); !bytes.Equal(st.data[d.Key], img) || d.Cols != 2 {
		t.Fatalf("%+v", d)
	}
}

func TestITermBadBase64(t *testing.T) {
	s, st := gfxScreen(20, 6)
	s.Write([]byte("\x1b]1337;File=inline=1:!!!não é base64\a"))
	if len(st.data) != 0 || len(gfxRows(s)) != 0 {
		t.Fatal("colocou algo")
	}
}

func TestITermTruncatedPNG(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte(itermSeq("inline=1", pngBytes(16, 32)[:20])))
	assertPlaceholder(t, s, "formato não suportado")
}

func TestITermUnknownFormat(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	s.Write([]byte(itermSeq("inline=1", bytes.Repeat([]byte{7}, 100))))
	assertPlaceholder(t, s, "formato não suportado")
}

func TestITermTooBig(t *testing.T) {
	s, _ := gfxScreen(20, 6)
	b := pngBytes(1, 1)
	// IHDR: largura e altura em 16..24
	copy(b[16:], []byte{0, 0, 0x4e, 0x20, 0, 0, 0x4e, 0x20})
	binary.BigEndian.PutUint32(b[29:], crc32.ChecksumIEEE(b[12:29])) // CRC do IHDR
	s.Write([]byte(itermSeq("inline=1", b)))
	assertPlaceholder(t, s, "imagem grande demais")
}

func assertPlaceholder(t *testing.T, s *Screen, text string) {
	t.Helper()
	st := s.o.Gfx.(*fakeStore)
	d := onlyDef(t, s)
	if st.mime[d.Key] != "image/svg+xml" || !strings.Contains(string(st.data[d.Key]), text) {
		t.Fatalf("placeholder: %q %q", st.mime[d.Key], st.data[d.Key])
	}
}

func itoa(n int) string { return strconv.Itoa(n) }
