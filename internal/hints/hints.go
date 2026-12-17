// Package hints acha URLs, caminhos, hashes git e IPs no texto visível de
// um painel e dá a cada um um rótulo de teclado.
package hints

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Hint é um alvo na tela: linha, coluna inicial e largura em células.
type Hint struct {
	Row   int    `json:"row"`
	Col   int    `json:"col"`
	Len   int    `json:"len"`
	Text  string `json:"text"`
	Kind  string `json:"kind"` // url, path, ip, hash
	Label string `json:"label"`
}

const alphabet = "asdfghjklqwertyuiopzxcvbnm"

var kinds = []struct {
	kind string
	re   *regexp.Regexp
}{ // em ordem de prioridade: sobreposição fica com o primeiro
	{"url", regexp.MustCompile(`(?:https?|file)://[^\s<>"'` + "`" + `]+|mailto:[^\s<>"'@]+@[^\s<>"']+`)},
	{"path", regexp.MustCompile(`(?:~|\.{1,2})?/[\p{L}\p{N}_.\-/~+@%]*[\p{L}\p{N}_\-~+@%]|[\p{L}\p{N}_.\-]+/[\p{L}\p{N}_.\-/+@%]*[\p{L}\p{N}_\-+@%]`)},
	// nome solto de imagem ou vídeo (como o ls mostra): só com essas extensões
	{"path", regexp.MustCompile(`[\p{L}\p{N}_\-+@%][\p{L}\p{N}_.\-+@%]*\.(?i:png|jpe?g|gif|webp|svg|bmp|ico|avif|mp4|webm|mkv|mov|m4v|ogv)`)},
	{"ip", regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}(?::\d{1,5})?\b|\[[0-9a-fA-F:]+\](?::\d{1,5})?`)},
	{"hash", regexp.MustCompile(`\b[0-9a-f]{7,40}\b`)},
}

// Find devolve os alvos de rows (uma runa por coluna; 0 = metade direita
// de um caractere largo), sem sobreposição, rotulados de baixo para cima.
func Find(rows [][]rune) []Hint {
	var out []Hint
	for y, r := range rows {
		var b strings.Builder
		var cols []int // coluna de cada byte de b
		for x, ch := range r {
			if ch == 0 {
				continue
			}
			n := b.Len()
			b.WriteRune(ch)
			for range b.Len() - n {
				cols = append(cols, x)
			}
		}
		line := b.String()
		endCol := func(byteEnd int) int { // coluna depois do último caractere
			x := cols[byteEnd-1] + 1
			if x < len(r) && r[x] == 0 {
				x++
			}
			return x
		}
		var taken [][2]int
		for _, k := range kinds {
			for _, m := range k.re.FindAllStringIndex(line, -1) {
				a, e := m[0], trimEnd(line, m[0], m[1], k.kind)
				if e <= a || overlaps(taken, a, e) || !valid(k.kind, line, a, e) {
					continue
				}
				taken = append(taken, [2]int{a, e})
				out = append(out, Hint{Row: y, Col: cols[a], Len: endCol(e) - cols[a], Text: line[a:e], Kind: k.kind})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Row != out[j].Row {
			return out[i].Row > out[j].Row
		}
		return out[i].Col < out[j].Col
	})
	labels := Labels(len(out))
	out = out[:len(labels)]
	for i := range out {
		out[i].Label = labels[i]
	}
	return out
}

// trimEnd tira pontuação final e parênteses/colchetes sem par.
func trimEnd(s string, a, e int, kind string) int {
	if kind != "url" && kind != "path" {
		return e
	}
	for e > a {
		c := s[e-1]
		switch {
		case strings.IndexByte(".,;:!?'\"", c) >= 0:
			e--
		case c == ')' && strings.Count(s[a:e], "(") < strings.Count(s[a:e], ")"):
			e--
		case c == ']' && strings.Count(s[a:e], "[") < strings.Count(s[a:e], "]"):
			e--
		default:
			return e
		}
	}
	return e
}

func overlaps(taken [][2]int, a, e int) bool {
	for _, t := range taken {
		if a < t[1] && t[0] < e {
			return true
		}
	}
	return false
}

func valid(kind, line string, a, e int) bool {
	s := line[a:e]
	switch kind {
	case "path":
		// nome solto (sem /): inteiro — nem pedaço do fim de outro nome
		// (foto😀.png) nem começo de um maior (x.png.bak)
		if !strings.Contains(s, "/") {
			if e < len(line) && (line[e] == '.' || isWord(line[e])) {
				return false
			}
			if r, _ := utf8.DecodeLastRuneInString(line[:a]); a > 0 && (r == '.' || r >= utf8.RuneSelf || unicode.IsLetter(r) || unicode.IsDigit(r)) {
				return false
			}
		}
	case "hash":
		return strings.ContainsAny(s, "0123456789") && strings.ContainsAny(s, "abcdef")
	case "ip":
		if s[0] == '[' {
			return true
		}
		// cara de versão: v1.2.3.4, lib-1.2.3.4, 1.2.3.4.5, 1.2.3.4-rc1
		if a > 0 && strings.IndexByte(".-_v", line[a-1]) >= 0 {
			return false
		}
		if e < len(line) && strings.IndexByte(".-_", line[e]) >= 0 {
			return false
		}
		host, _, _ := strings.Cut(s, ":")
		for _, o := range strings.Split(host, ".") {
			if n, _ := strconv.Atoi(o); n > 255 {
				return false
			}
		}
	}
	return true
}

// Labels devolve n rótulos sem um ser prefixo de outro: uma letra até 26,
// senão duas letras para todos (no máximo 26×26).
func Labels(n int) []string {
	var out []string
	if n <= len(alphabet) {
		for i := range n {
			out = append(out, alphabet[i:i+1])
		}
		return out
	}
	for i := 0; i < len(alphabet) && len(out) < n; i++ {
		for j := 0; j < len(alphabet) && len(out) < n; j++ {
			out = append(out, string([]byte{alphabet[i], alphabet[j]}))
		}
	}
	return out
}

func isWord(c byte) bool {
	return c == '_' || c == '-' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}
