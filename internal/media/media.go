// Package media cuida das imagens da visualização rápida: o que é imagem,
// as imagens da pasta e o que o servidor local pode entregar à tela.
package media

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// MaxItems limita quantas imagens da pasta entram numa visualização.
const MaxItems = 10000

var exts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
	".svg": true, ".bmp": true, ".ico": true, ".avif": true,
}

// IsImage diz se o nome tem extensão de imagem que a tela desenha.
func IsImage(name string) bool { return exts[strings.ToLower(filepath.Ext(name))] }

// Item é uma imagem da pasta.
type Item struct {
	Path, Name string
	Size       int64
}

// View é a lista de imagens de uma visualização e a que está aberta.
type View struct {
	Items []Item
	Index int
}

// List devolve as imagens da pasta de abs (arquivo de imagem existente), em
// ordem de nome, com o índice de abs. Ocultos só entram se abs for oculto.
func List(abs string) (View, error) { return list(abs, IsImage, "não é uma imagem") }

var audioExts = map[string]bool{".mp3": true, ".ogg": true, ".oga": true, ".opus": true, ".flac": true, ".m4a": true, ".aac": true, ".wav": true}

// IsAudio diz se o nome tem extensão de música (sem diferenciar maiúsculas).
func IsAudio(name string) bool { return audioExts[strings.ToLower(filepath.Ext(name))] }

// ListAudio é List para música: as faixas da pasta de abs, com abs atual.
func ListAudio(abs string) (View, error) { return list(abs, IsAudio, "não é uma música") }

// FirstAudio é a primeira música da pasta em ordem de nome (sem ocultos).
func FirstAudio(dir string) (string, bool) { return first(dir, IsAudio) }

var videoExts = map[string]bool{".mp4": true, ".webm": true, ".mkv": true, ".mov": true, ".m4v": true, ".ogv": true}

// IsVideo diz se o nome tem extensão de vídeo (sem diferenciar maiúsculas).
func IsVideo(name string) bool { return videoExts[strings.ToLower(filepath.Ext(name))] }

// ListVideo é List para vídeo: os vídeos da pasta de abs, com abs atual.
func ListVideo(abs string) (View, error) { return list(abs, IsVideo, "não é um vídeo") }

// FirstVideo é o primeiro vídeo da pasta em ordem de nome (sem ocultos).
func FirstVideo(dir string) (string, bool) { return first(dir, IsVideo) }

func list(abs string, is func(string) bool, notKind string) (View, error) {
	fi, err := os.Stat(abs)
	if err != nil {
		return View{}, fmt.Errorf("%s: arquivo não encontrado", abs)
	}
	if !fi.Mode().IsRegular() || !is(abs) {
		return View{}, fmt.Errorf("%s: "+notKind, abs)
	}
	dir, base := filepath.Split(abs)
	dir = filepath.Clean(dir)
	hidden := strings.HasPrefix(base, ".")
	ents, err := os.ReadDir(dir)
	if err != nil {
		return View{}, err
	}
	var items []Item
	for _, e := range ents {
		n := e.Name()
		if !is(n) || (!hidden && strings.HasPrefix(n, ".")) {
			continue
		}
		info, err := e.Info() // segue o tipo da entrada; link para imagem entra
		if err != nil {
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			if info, err = os.Stat(filepath.Join(dir, n)); err != nil {
				continue
			}
		}
		if !info.Mode().IsRegular() {
			continue
		}
		items = append(items, Item{Path: filepath.Join(dir, n), Name: n, Size: info.Size()})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	idx := sort.Search(len(items), func(i int) bool { return items[i].Name >= base })
	if idx == len(items) || items[idx].Name != base {
		return View{}, fmt.Errorf("%s: "+notKind, abs)
	}
	if len(items) > MaxItems {
		start := max(0, idx-MaxItems/2)
		start = min(start, len(items)-MaxItems)
		items = items[start : start+MaxItems]
		idx -= start
	}
	return View{Items: items, Index: idx}, nil
}

// FirstImage é a primeira imagem da pasta em ordem de nome (sem ocultos).
func FirstImage(dir string) (string, bool) { return first(dir, IsImage) }

func first(dir string, is func(string) bool) (string, bool) {
	ents, err := os.ReadDir(dir) // já vem em ordem de nome
	if err != nil {
		return "", false
	}
	for _, e := range ents {
		n := e.Name()
		if strings.HasPrefix(n, ".") || !is(n) {
			continue
		}
		p := filepath.Join(dir, n)
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() {
			return p, true
		}
	}
	return "", false
}

// LocalFilePath devolve o caminho de um link file:// desta máquina (host
// vazio, localhost ou o nome da máquina), com o % decodificado.
func LocalFilePath(uri string) (string, bool) {
	u, err := url.Parse(uri)
	if err != nil || !strings.EqualFold(u.Scheme, "file") || !filepath.IsAbs(u.Path) {
		return "", false
	}
	host, _ := os.Hostname()
	if u.Host != "" && !strings.EqualFold(u.Host, "localhost") && !strings.EqualFold(u.Host, host) {
		return "", false
	}
	return u.Path, true
}
