package radio

import (
	"bytes"
	"io"
	"testing"
	"testing/iotest"
)

// icyStream monta um fluxo com metaint bytes de áudio entre blocos de
// metadados (cada bloco: 1 byte de tamanho/16 + texto completado com zeros).
func icyStream(audio []byte, metaint int, metas ...string) []byte {
	var b bytes.Buffer
	for i := 0; i < len(audio); i += metaint {
		end := min(i+metaint, len(audio))
		b.Write(audio[i:end])
		if end-i < metaint {
			break
		}
		m := ""
		if k := i / metaint; k < len(metas) {
			m = metas[k]
		}
		n := (len(m) + 15) / 16
		b.WriteByte(byte(n))
		b.WriteString(m)
		b.Write(make([]byte, n*16-len(m)))
	}
	return b.Bytes()
}

func TestICYStripsMetadata(t *testing.T) {
	audio := make([]byte, 48)
	for i := range audio {
		audio[i] = byte(i)
	}
	meta := "StreamTitle='Artista - Música';"
	src := icyStream(audio, 16, meta, meta, "")
	var titles []string
	r := NewICYReader(iotest.OneByteReader(bytes.NewReader(src)), 16, func(s string) { titles = append(titles, s) })
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, audio) {
		t.Fatalf("áudio %v", got)
	}
	if len(titles) != 1 || titles[0] != "Artista - Música" {
		t.Fatalf("títulos %q", titles)
	}
}

func TestICYTitleWithQuoteAndLatin1(t *testing.T) {
	audio := make([]byte, 32)
	latin1 := "StreamTitle='Can\xe7\xe3o';"
	src := icyStream(audio, 16, "StreamTitle='Rock 'n' Roll';StreamUrl='';", latin1)
	var titles []string
	io.ReadAll(NewICYReader(bytes.NewReader(src), 16, func(s string) { titles = append(titles, s) }))
	if len(titles) != 2 || titles[0] != "Rock 'n' Roll" || titles[1] != "Canção" {
		t.Fatalf("%q", titles)
	}
}
