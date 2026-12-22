package screen

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func kseq(ctrl string, payload []byte) string {
	s := "\x1b_G" + ctrl
	if payload != nil {
		s += ";" + base64.StdEncoding.EncodeToString(payload)
	}
	return s + "\x1b\\"
}

func kittyScreen(t *testing.T) (*Screen, *fakeStore, *[]string) {
	t.Helper()
	st := newFakeStore()
	var out []string
	s := New(20, 6, Options{Gfx: st, Reply: func(b []byte) { out = append(out, string(b)) }})
	return s, st, &out
}

func countGfx(s *Screen) int {
	n := 0
	for _, r := range gfxRows(s) {
		n += len(r)
	}
	return n
}

func TestKittyTransmitPNGDirect(t *testing.T) {
	s, st, out := kittyScreen(t)
	s.Write([]byte(kseq("a=T,f=100,i=1", pngBytes(16, 32))))
	if strings.Join(*out, "") != "\x1b_Gi=1;OK\x1b\\" {
		t.Fatalf("resposta %q", *out)
	}
	d := onlyDef(t, s)
	if d.Cols != 2 || d.Rows != 2 || st.mime[d.Key] != "image/png" {
		t.Fatalf("%+v", d)
	}
	if x, y := s.Cursor(); x != 2 || y != 1 {
		t.Fatalf("cursor %d,%d", x, y)
	}
}

func TestKittyChunked(t *testing.T) {
	s, st, out := kittyScreen(t)
	img := pngBytes(16, 32)
	b64 := base64.StdEncoding.EncodeToString(img)
	a, b := len(b64)/3/4*4, 2*len(b64)/3/4*4
	s.Write([]byte("\x1b_Ga=T,f=100,i=2,m=1;" + b64[:a] + "\x1b\\"))
	s.Write([]byte("\x1b_Gm=1;" + b64[a:b] + "\x1b\\"))
	s.Write([]byte("\x1b_Gm=0;" + b64[b:] + "\x1b\\"))
	if d := onlyDef(t, s); !bytes.Equal(pngSize(t, st.data[d.Key]), []byte{16, 32}) {
		t.Fatal("imagem errada")
	}
	if len(*out) != 1 {
		t.Fatalf("respostas %q", *out)
	}
}

func pngSize(t *testing.T, b []byte) []byte {
	t.Helper()
	c, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return []byte{byte(c.Width), byte(c.Height)}
}

func TestKittyRGBA(t *testing.T) {
	s, st, _ := kittyScreen(t)
	s.Write([]byte(kseq("a=T,f=32,s=2,v=2,i=3", bytes.Repeat([]byte{1, 2, 3, 255}, 4))))
	d := onlyDef(t, s)
	m, err := png.Decode(bytes.NewReader(st.data[d.Key]))
	if err != nil || m.Bounds() != image.Rect(0, 0, 2, 2) {
		t.Fatalf("%v %v", err, m.Bounds())
	}
}

func TestKittyRGBZlib(t *testing.T) {
	s, st, _ := kittyScreen(t)
	var z bytes.Buffer
	w := zlib.NewWriter(&z)
	w.Write(bytes.Repeat([]byte{9, 8, 7}, 6))
	w.Close()
	s.Write([]byte(kseq("a=T,f=24,o=z,s=3,v=2,i=4", z.Bytes())))
	d := onlyDef(t, s)
	if !bytes.Equal(pngSize(t, st.data[d.Key]), []byte{3, 2}) {
		t.Fatal("tamanho")
	}
}

func TestKittyFile(t *testing.T) {
	s, _, out := kittyScreen(t)
	p := filepath.Join(t.TempDir(), "x.png")
	os.WriteFile(p, pngBytes(8, 16), 0o600)
	s.Write([]byte(kseq("a=T,t=f,f=100,i=5", []byte(p))))
	if len(*out) != 1 || !strings.HasSuffix((*out)[0], ";OK\x1b\\") {
		t.Fatalf("%q", *out)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatal("t=f apagou o arquivo")
	}
}

func TestKittyTempFileDeleted(t *testing.T) {
	dir, err := os.MkdirTemp(os.TempDir(), "glz")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	s, _, _ := kittyScreen(t)
	yes := filepath.Join(dir, "tty-graphics-protocol-1.png")
	no := filepath.Join(dir, "outro.png")
	os.WriteFile(yes, pngBytes(8, 16), 0o600)
	os.WriteFile(no, pngBytes(8, 16), 0o600)
	s.Write([]byte(kseq("a=T,t=t,f=100,i=6", []byte(yes))))
	s.Write([]byte(kseq("a=T,t=t,f=100,i=7", []byte(no))))
	if _, err := os.Stat(yes); !os.IsNotExist(err) {
		t.Fatal("temporário do protocolo não apagado")
	}
	if _, err := os.Stat(no); err != nil {
		t.Fatal("apagou arquivo sem o nome do protocolo")
	}
}

func TestKittyShmRefused(t *testing.T) {
	s, _, out := kittyScreen(t)
	s.Write([]byte(kseq("a=T,t=s,f=100,i=8", []byte("/glz"))))
	if len(*out) != 1 || !strings.Contains((*out)[0], "i=8;EBADF") {
		t.Fatalf("%q", *out)
	}
}

func TestKittyAnimationNotSupported(t *testing.T) {
	s, _, out := kittyScreen(t)
	s.Write([]byte(kseq("a=f,i=8", []byte("x"))))
	if len(*out) != 1 || !strings.Contains((*out)[0], "i=8;ENOTSUP") {
		t.Fatalf("%q", *out)
	}
}

func TestKittyPutStored(t *testing.T) {
	s, _, out := kittyScreen(t)
	s.Write([]byte(kseq("a=t,f=100,i=5", pngBytes(16, 32))))
	if countGfx(s) != 0 {
		t.Fatal("a=t mostrou")
	}
	s.Write([]byte(kseq("a=p,i=5,c=4,r=2", nil)))
	if d := onlyDef(t, s); d.Cols != 4 || d.Rows != 2 {
		t.Fatalf("%+v", d)
	}
	if len(*out) != 2 {
		t.Fatalf("%q", *out)
	}
}

func TestKittyPutUnknown(t *testing.T) {
	s, _, out := kittyScreen(t)
	s.Write([]byte(kseq("a=p,i=9", nil)))
	if len(*out) != 1 || !strings.Contains((*out)[0], "i=9;ENOENT") {
		t.Fatalf("%q", *out)
	}
}

func TestKittyReplacePlacement(t *testing.T) {
	s, _, _ := kittyScreen(t)
	s.Write([]byte(kseq("a=t,f=100,i=5", pngBytes(8, 16))))
	s.Write([]byte(kseq("a=p,i=5,p=1", nil)))
	s.Write([]byte(kseq("a=p,i=5,p=1", nil)))
	if n := countGfx(s); n != 1 {
		t.Fatalf("%d fatias", n)
	}
	s.Write([]byte(kseq("a=p,i=5,p=2", nil)))
	if n := countGfx(s); n != 2 {
		t.Fatalf("%d fatias", n)
	}
}

func TestKittyCrop(t *testing.T) {
	s, st, _ := kittyScreen(t)
	s.Write([]byte(kseq("a=T,f=100,i=5,x=0,y=0,w=1,h=1", pngBytes(2, 2))))
	d := onlyDef(t, s)
	if !bytes.Equal(pngSize(t, st.data[d.Key]), []byte{1, 1}) {
		t.Fatal("não recortou")
	}
}

func TestKittyOffsetAndZ(t *testing.T) {
	s, _, _ := kittyScreen(t)
	s.Write([]byte(kseq("a=T,f=100,i=5,X=3,Y=4,z=-2", pngBytes(8, 16))))
	if d := onlyDef(t, s); d.OffX != 3 || d.OffY != 4 || d.Z != -2 {
		t.Fatalf("%+v", d)
	}
}

func TestKittyNoCursorMove(t *testing.T) {
	s, _, _ := kittyScreen(t)
	s.Write([]byte("ab" + kseq("a=T,f=100,i=5,C=1", pngBytes(16, 32))))
	if x, y := s.Cursor(); x != 2 || y != 0 {
		t.Fatalf("cursor %d,%d", x, y)
	}
}

func TestKittyDelete(t *testing.T) {
	s, _, out := kittyScreen(t)
	s.Write([]byte(kseq("a=t,f=100,i=5,q=1", pngBytes(8, 16))))
	s.Write([]byte(kseq("a=p,i=5,q=1", nil)))
	s.Write([]byte(kseq("a=d,d=i,i=5", nil)))
	if countGfx(s) != 0 {
		t.Fatal("d=i não tirou")
	}
	s.Write([]byte(kseq("a=p,i=5,q=1", nil)))
	if countGfx(s) != 1 {
		t.Fatal("d=i apagou os dados")
	}
	s.Write([]byte(kseq("a=d,d=I,i=5", nil)))
	s.Write([]byte(kseq("a=p,i=5", nil)))
	if countGfx(s) != 0 || len(*out) != 1 || !strings.Contains((*out)[0], "ENOENT") {
		t.Fatalf("d=I: %d %q", countGfx(s), *out)
	}

	s.Write([]byte(kseq("a=T,f=100,i=6,q=2", pngBytes(8, 16))))
	s.Write([]byte(kseq("a=d,d=a", nil)))
	if countGfx(s) != 0 {
		t.Fatal("d=a")
	}

	s.Write([]byte("\x1b[1;1H" + kseq("a=T,f=100,i=6,C=1,q=2", pngBytes(8, 16))))
	s.Write([]byte(kseq("a=d,d=c", nil)))
	if countGfx(s) != 0 {
		t.Fatal("d=c")
	}

	s.Write([]byte(kseq("a=T,f=100,i=6,z=-1,q=2", pngBytes(8, 16)) + kseq("a=T,f=100,i=6,z=3,q=2", pngBytes(8, 16))))
	s.Write([]byte(kseq("a=d,d=z,z=-1", nil)))
	if countGfx(s) != 1 {
		t.Fatalf("d=z: %d", countGfx(s))
	}
}

func TestKittyDeleteLeavesOtherProtocols(t *testing.T) {
	s, _, _ := kittyScreen(t)
	s.Write([]byte(sixel16x32))
	s.Write([]byte(kseq("a=d,d=a", nil)))
	if countGfx(s) == 0 {
		t.Fatal("d=a apagou sixel")
	}
}

func TestKittyQuery(t *testing.T) {
	s, st, out := kittyScreen(t)
	s.Write([]byte(kseq("a=q,i=31,s=1,v=1,f=24", []byte{1, 2, 3})))
	if strings.Join(*out, "") != "\x1b_Gi=31;OK\x1b\\" || len(st.data) != 0 || countGfx(s) != 0 {
		t.Fatalf("%q %d", *out, len(st.data))
	}
	s.Write([]byte(kseq("a=p,i=31", nil)))
	if !strings.Contains((*out)[1], "ENOENT") {
		t.Fatal("a=q guardou a imagem")
	}
}

func TestKittyQuiet(t *testing.T) {
	s, _, out := kittyScreen(t)
	s.Write([]byte(kseq("a=T,f=100,i=1,q=1", pngBytes(8, 16))))
	s.Write([]byte(kseq("a=p,i=99,q=1", nil)))
	if len(*out) != 1 || !strings.Contains((*out)[0], "ENOENT") {
		t.Fatalf("q=1: %q", *out)
	}
	s.Write([]byte(kseq("a=p,i=99,q=2", nil)))
	if len(*out) != 1 {
		t.Fatalf("q=2: %q", *out)
	}
}

func TestKittyNoIDNoReply(t *testing.T) {
	s, _, out := kittyScreen(t)
	s.Write([]byte(kseq("a=T,f=100", pngBytes(8, 16))))
	if len(*out) != 0 || countGfx(s) != 1 {
		t.Fatalf("%q", *out)
	}
}

func TestKittyImageNumber(t *testing.T) {
	s, _, out := kittyScreen(t)
	s.Write([]byte(kseq("a=T,f=100,I=7", pngBytes(8, 16))))
	if len(*out) != 1 || !strings.Contains((*out)[0], ",I=7;OK") || strings.Contains((*out)[0], "i=0,") {
		t.Fatalf("%q", *out)
	}
}

func TestKittyBadData(t *testing.T) {
	s, _, out := kittyScreen(t)
	s.Write([]byte(kseq("a=T,f=100,i=1", []byte("não é png"))))
	s.Write([]byte("\x1b_Ga=T,f=100,i=2;!!!\x1b\\"))
	s.Write([]byte(kseq("a=T,f=32,s=5,v=5,i=3", []byte{1, 2})))
	if len(*out) != 3 || countGfx(s) != 0 {
		t.Fatalf("%q", *out)
	}
	for _, r := range *out {
		if !strings.Contains(r, "EINVAL") {
			t.Fatalf("%q", r)
		}
	}
}

func TestKittyFIFORefused(t *testing.T) {
	p := filepath.Join(t.TempDir(), "fifo")
	if err := syscall.Mkfifo(p, 0o600); err != nil {
		t.Skip(err)
	}
	s, _, out := kittyScreen(t)
	done := make(chan struct{})
	go func() {
		s.Write([]byte(kseq("a=T,t=f,f=100,i=1", []byte(p))))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("travou abrindo a FIFO")
	}
	if len(*out) != 1 || !strings.Contains((*out)[0], "EBADF") {
		t.Fatalf("%q", *out)
	}
}

func TestKittySpecialFSRefused(t *testing.T) {
	for _, p := range []string{"/proc/self/environ", "/sys/kernel/mm/transparent_hugepage/enabled", "/dev/null"} {
		s, _, out := kittyScreen(t)
		s.Write([]byte(kseq("a=T,t=f,f=32,s=1,v=1,i=1", []byte(p))))
		if len(*out) != 1 || !strings.Contains((*out)[0], "EBADF") {
			t.Fatalf("%s: %q", p, *out)
		}
	}
}

func TestGfxRefsPerLineCapped(t *testing.T) {
	s, _, _ := kittyScreen(t)
	s.Write([]byte(kseq("a=t,f=100,i=1,q=2", pngBytes(8, 16))))
	for range 200 {
		s.Write([]byte(kseq("a=p,i=1,C=1,q=2", nil)))
	}
	g := gfxRows(s)
	if n := len(g[0]); n == 0 || n > maxGfxPerLine {
		t.Fatalf("%d fatias na linha", n)
	}
	if last := g[0][len(g[0])-1].ID; last != s.gfxNext {
		t.Fatalf("a mais nova saiu: %d != %d", last, s.gfxNext)
	}
}

func TestGfxPruneAmortized(t *testing.T) {
	s, _, _ := kittyScreen(t)
	s.Write([]byte(kseq("a=t,f=100,i=1,q=2", pngBytes(8, 16))))
	for range 3 * maxGfxDefs {
		s.Write([]byte(kseq("a=p,i=1,C=1,q=2", nil)))
	}
	if s.gfxPrunes > 3 {
		t.Fatalf("%d podas para %d posições", s.gfxPrunes, 3*maxGfxDefs)
	}
	if len(s.gfxDefs) > 2*maxGfxDefs {
		t.Fatalf("%d definições vivas", len(s.gfxDefs))
	}
}

func TestKittyUpperDeleteFreesAfterScrolledOut(t *testing.T) {
	st := newFakeStore()
	var out []string
	s := New(20, 4, Options{Gfx: st, Scrollback: 2, Reply: func(b []byte) { out = append(out, string(b)) }})
	s.Write([]byte(kseq("a=T,f=100,i=5,q=2", pngBytes(8, 16))))
	s.Write([]byte(strings.Repeat("\n", 20))) // a posição sai do histórico
	s.Write([]byte(kseq("a=d,d=I,i=5", nil)))
	s.Write([]byte(kseq("a=p,i=5", nil)))
	if len(out) != 1 || !strings.Contains(out[0], "ENOENT") {
		t.Fatalf("dados não liberados: %q", out)
	}
	if len(s.kgfx.defImg) != 0 || len(st.data) != 0 {
		t.Fatalf("sobrou: defImg %d store %d", len(s.kgfx.defImg), len(st.data))
	}
}

func TestKittyMapsPrunedWithDefs(t *testing.T) {
	s, _, _ := kittyScreen(t)
	s.Write([]byte(kseq("a=t,f=100,i=1,q=2", pngBytes(8, 16))))
	for i := range 3 * maxGfxDefs {
		s.Write([]byte(kseq(fmt.Sprintf("a=p,i=1,p=%d,C=1,q=2", i+1), nil)))
	}
	if len(s.kgfx.defImg) > 2*maxGfxDefs || len(s.kgfx.place) > 2*maxGfxDefs {
		t.Fatalf("defImg %d place %d", len(s.kgfx.defImg), len(s.kgfx.place))
	}
}

func TestKittyImagesCapped(t *testing.T) {
	s, _, _ := kittyScreen(t)
	img := pngBytes(1, 1)
	for i := range maxKittyImages + 100 {
		s.Write([]byte(kseq(fmt.Sprintf("a=t,f=100,i=%d,q=2", i+1), img)))
	}
	if len(s.kgfx.images) > maxKittyImages {
		t.Fatalf("%d imagens", len(s.kgfx.images))
	}
	if s.kgfx.images[uint32(maxKittyImages+100)] == nil {
		t.Fatal("a mais nova saiu")
	}
}

func TestKittyNumberPutAndDelete(t *testing.T) {
	s, _, out := kittyScreen(t)
	s.Write([]byte(kseq("a=t,f=100,I=9,q=1", pngBytes(8, 16))))
	s.Write([]byte(kseq("a=p,I=9", nil)))
	if countGfx(s) != 1 || len(*out) != 1 || !strings.Contains((*out)[0], "I=9;OK") {
		t.Fatalf("a=p,I: %d %q", countGfx(s), *out)
	}
	s.Write([]byte(kseq("a=d,d=N,I=9", nil)))
	s.Write([]byte(kseq("a=p,I=9", nil)))
	if countGfx(s) != 0 || !strings.Contains((*out)[1], "ENOENT") {
		t.Fatalf("d=N: %d %q", countGfx(s), *out)
	}
}

func TestRISClearsAllGfx(t *testing.T) {
	s, _, _ := kittyScreen(t)
	s.Write([]byte(kseq("a=T,f=100,i=1,q=2", pngBytes(8, 16)) + strings.Repeat("\n", 10)))
	s.Write([]byte("\x1b[?47h" + kseq("a=T,f=100,i=2,q=2", pngBytes(8, 16)) + "\x1b[?47l"))
	s.Write([]byte("\x1b]1337;MultipartFile=inline=1\a\x1bc"))
	s.ScrollViewport(100)
	if countGfx(s) != 0 {
		t.Fatal("histórico com imagem depois do RIS")
	}
	s.ScrollViewport(-100)
	s.Write([]byte("\x1b[?47h"))
	if countGfx(s) != 0 {
		t.Fatal("alternativa com imagem depois do RIS")
	}
	if s.iterm.active {
		t.Fatal("multipart do iTerm2 continuou")
	}
}

func TestKittyColsRowsStretch(t *testing.T) {
	s, _, _ := kittyScreen(t)
	s.Write([]byte(kseq("a=T,f=100,i=1,c=5,r=2,q=2", pngBytes(8, 16))))
	s.Write([]byte(kseq("a=T,f=100,i=2,c=5,q=2", pngBytes(8, 16))))
	n := 0
	for _, d := range s.gfxDefs {
		if d.Stretch {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d com Stretch (só c e r juntos esticam)", n)
	}
}
