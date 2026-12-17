package media

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestIsImage(t *testing.T) {
	for _, n := range []string{"a.png", "B.JPG", "c.jpeg", "d.gif", "e.webp", "f.svg", "g.bmp", "h.ico", "i.avif"} {
		if !IsImage(n) {
			t.Fatalf("%s", n)
		}
	}
	for _, n := range []string{"a.txt", "png", "a.png.bak", "a.tiff", "a.heic", ""} {
		if IsImage(n) {
			t.Fatalf("%s", n)
		}
	}
}

func TestList(t *testing.T) {
	d := t.TempDir()
	for _, n := range []string{"b.png", "a.jpg", "c.txt", ".oculta.png", "z ç;%#😀.gif"} {
		os.WriteFile(filepath.Join(d, n), []byte("12345"), 0o644)
	}
	os.Mkdir(filepath.Join(d, "sub.png"), 0o755) // pasta com cara de imagem não entra
	v, err := List(filepath.Join(d, "b.png"))
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, it := range v.Items {
		names = append(names, it.Name)
	}
	if strings.Join(names, "|") != "a.jpg|b.png|z ç;%#😀.gif" || v.Index != 1 || v.Items[0].Size != 5 {
		t.Fatalf("%v %d", names, v.Index)
	}
	if v.Items[1].Path != filepath.Join(d, "b.png") {
		t.Fatal(v.Items[1].Path)
	}
	v, _ = List(filepath.Join(d, ".oculta.png")) // aberta oculta: ocultos entram
	if len(v.Items) != 4 || v.Items[v.Index].Name != ".oculta.png" {
		t.Fatalf("%+v", v)
	}
	if _, err := List(filepath.Join(d, "c.txt")); err == nil {
		t.Fatal("txt")
	}
	if _, err := List(filepath.Join(d, "nao.png")); err == nil {
		t.Fatal("inexistente")
	}
	if _, err := List(filepath.Join(d, "sub.png")); err == nil {
		t.Fatal("pasta")
	}
}

func TestListCap(t *testing.T) {
	d := t.TempDir()
	for i := 0; i < MaxItems+5; i++ {
		os.WriteFile(filepath.Join(d, fmt.Sprintf("%05d.png", i)), nil, 0o644)
	}
	v, _ := List(filepath.Join(d, fmt.Sprintf("%05d.png", MaxItems+3)))
	if len(v.Items) != MaxItems || v.Items[v.Index].Name != fmt.Sprintf("%05d.png", MaxItems+3) {
		t.Fatalf("len %d idx %d", len(v.Items), v.Index)
	}
}

func TestFirstImage(t *testing.T) {
	d := t.TempDir()
	if _, ok := FirstImage(d); ok {
		t.Fatal("vazia")
	}
	os.WriteFile(filepath.Join(d, "b.png"), nil, 0o644)
	os.WriteFile(filepath.Join(d, ".a.png"), nil, 0o644)
	if p, ok := FirstImage(d); !ok || p != filepath.Join(d, "b.png") {
		t.Fatal(p)
	}
}

func TestLocalFilePath(t *testing.T) {
	host, _ := os.Hostname()
	cases := map[string]string{
		"file:///home/x/a%20b.png":      "/home/x/a b.png",
		"file://localhost/tmp/c%23.png": "/tmp/c#.png",
		"file://" + host + "/tmp/d.png": "/tmp/d.png",
	}
	for in, want := range cases {
		if got, ok := LocalFilePath(in); !ok || got != want {
			t.Fatalf("%s → %q %v", in, got, ok)
		}
	}
	for _, in := range []string{"file://outra-maquina/tmp/a.png", "https://x/a.png", "file:relativo.png"} {
		if _, ok := LocalFilePath(in); ok {
			t.Fatalf("%s aceito", in)
		}
	}
}

func TestIsAudioAndListAudio(t *testing.T) {
	for _, n := range []string{"a.mp3", "B.OGG", "c.oga", "d.opus", "e.flac", "f.m4a", "g.aac", "h.wav"} {
		if !IsAudio(n) {
			t.Fatal(n)
		}
	}
	if IsAudio("x.png") || IsAudio("x.mp4") || IsAudio("mp3") {
		t.Fatal("não é música")
	}
	d := t.TempDir()
	for _, n := range []string{"b.mp3", "a.flac", "capa.jpg", "c.ogg", ".oculta.mp3"} {
		os.WriteFile(filepath.Join(d, n), []byte("x"), 0o644)
	}
	os.Mkdir(filepath.Join(d, "sub.mp3"), 0o755)
	v, err := ListAudio(filepath.Join(d, "b.mp3"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, it := range v.Items {
		names = append(names, it.Name)
	}
	if !slices.Equal(names, []string{"a.flac", "b.mp3", "c.ogg"}) || v.Index != 1 {
		t.Fatal(names, v.Index)
	}
	if _, err := ListAudio(filepath.Join(d, "capa.jpg")); err == nil || !strings.Contains(err.Error(), "não é uma música") {
		t.Fatal(err)
	}
	if p, ok := FirstAudio(d); !ok || p != filepath.Join(d, "a.flac") {
		t.Fatal(p, ok)
	}
	if _, ok := FirstAudio(t.TempDir()); ok {
		t.Fatal("pasta vazia")
	}
}

func TestIsVideoAndListVideo(t *testing.T) {
	for n, want := range map[string]bool{"a.mp4": true, "B.WEBM": true, "c.mkv": true, "d.mov": true, "e.m4v": true, "f.ogv": true, "g.mp3": false, "h.png": false, "sem": false} {
		if IsVideo(n) != want {
			t.Errorf("%s: %v", n, !want)
		}
	}
	d := t.TempDir()
	for _, n := range []string{"b.mp4", "a.mkv", "x.mp3"} {
		os.WriteFile(filepath.Join(d, n), []byte("x"), 0o644)
	}
	v, err := ListVideo(filepath.Join(d, "b.mp4"))
	if err != nil || len(v.Items) != 2 || v.Items[0].Name != "a.mkv" || v.Items[1].Name != "b.mp4" || v.Index != 1 {
		t.Fatal(v, err)
	}
	if _, err := ListVideo(filepath.Join(d, "x.mp3")); err == nil || !strings.Contains(err.Error(), "não é um vídeo") {
		t.Fatal(err)
	}
	if p, ok := FirstVideo(d); !ok || filepath.Base(p) != "a.mkv" {
		t.Fatal(p, ok)
	}
}
