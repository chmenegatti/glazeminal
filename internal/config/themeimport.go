package config

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

// maxImport limita o tamanho de um tema importado.
const maxImport = 1 << 20

var (
	reOurANSI   = regexp.MustCompile(`(?m)^\s*ansi\s*=\s*\[`)
	reOurFG     = regexp.MustCompile(`(?m)^\s*foreground\s*=`)
	reGhostty   = regexp.MustCompile(`(?m)^\s*palette\s*=`)
	reAlacritty = regexp.MustCompile(`(?m)^\s*\[colors\.`)
)

// partial são as cores lidas de um formato externo; nil = ausente.
type partial struct {
	name                string
	fg, bg, cursor, sel *uint32
	ansi                [16]*uint32
}

// ImportTheme converte um tema de outro terminal (iTerm2, Windows Terminal,
// Gogh, Alacritty, Ghostty, base16 ou o nosso .toml), reconhecido pelo
// conteúdo. filename (pode ser "") dá o nome quando o conteúdo não tem.
func ImportTheme(data []byte, filename string) (string, Theme, error) {
	if len(data) > maxImport {
		return "", Theme{}, errors.New("arquivo maior que 1 MiB")
	}
	s := strings.ReplaceAll(strings.TrimPrefix(string(data), "\xef\xbb\xbf"), "\r\n", "\n")
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[") || strings.HasPrefix(t, "//") || strings.HasPrefix(t, "/*") {
		if j := strings.TrimSpace(stripJSONC(t)); !reAlacritty.MatchString(t) && (strings.HasPrefix(j, "{") || strings.HasPrefix(j, "[")) {
			t = j // settings.json do Windows Terminal é JSONC
		}
	}
	var p partial
	var err error
	switch {
	case strings.Contains(t[:min(len(t), 512)], "<plist"):
		p, err = importITerm(t)
	case reAlacritty.MatchString(t): // antes do JSON: também começa com "["
		p, err = importAlacritty(t)
	case strings.HasPrefix(t, "{") || strings.HasPrefix(t, "["):
		p, err = importJSON(t)
	case reOurANSI.MatchString(t) && reOurFG.MatchString(t):
		th, e := parseTheme([]byte(t), "")
		if e != nil {
			return "", Theme{}, e
		}
		return importName(th.Name, filename), th, nil
	case reGhostty.MatchString(t):
		p = importGhostty(t)
	default:
		kv := keyValues(t)
		switch {
		case kv["base00"] != "":
			p = importBase16(kv)
		case kv["color_01"] != "":
			p = importGogh(kv)
		default:
			err = errors.New("formato não reconhecido")
		}
	}
	if err != nil {
		return "", Theme{}, err
	}
	th, err := p.theme()
	if err != nil {
		return "", Theme{}, err
	}
	name := importName(p.name, filename)
	th.Name = name
	return name, th, nil
}

func importName(name, filename string) string {
	if name = strings.TrimSpace(name); name != "" {
		return name
	}
	if b := filepath.Base(filename); filename != "" && b != "." && b != "/" {
		if n := strings.TrimSuffix(b, filepath.Ext(b)); n != "" {
			return n
		}
	}
	return "Importado"
}

// theme completa os padrões (cursor = texto, seleção misturada) e diz o
// que falta.
func (p partial) theme() (Theme, error) {
	if p.bg == nil {
		return Theme{}, errors.New("falta o fundo")
	}
	if p.fg == nil {
		return Theme{}, errors.New("falta o texto")
	}
	var missing []string
	for i := 0; i < 16; i++ {
		if p.ansi[i] != nil {
			continue
		}
		j := i
		for j+1 < 16 && p.ansi[j+1] == nil {
			j++
		}
		if j > i {
			missing = append(missing, fmt.Sprintf("ansi %d–%d", i, j))
		} else {
			missing = append(missing, fmt.Sprintf("ansi %d", i))
		}
		i = j
	}
	if len(missing) > 0 {
		return Theme{}, errors.New("faltam as cores: " + strings.Join(missing, ", "))
	}
	t := Theme{FG: *p.fg, BG: *p.bg}
	for i, c := range p.ansi {
		t.ANSI[i] = *c
	}
	t.Cursor, t.SelBG = t.FG, mix(t.BG, t.FG, 0.25)
	if p.cursor != nil {
		t.Cursor = *p.cursor
	}
	if p.sel != nil {
		t.SelBG = *p.sel
	}
	return t, nil
}

// anyColor lê #rrggbb, rrggbb ou 0xrrggbb, com aspas e espaços; nil se não.
func anyColor(s string) *uint32 {
	s = strings.Trim(strings.TrimSpace(s), `"'`)
	s = strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(s, "#"), "0x"), "0X")
	if len(s) != 6 {
		return nil
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return nil
	}
	c := uint32(v)
	return &c
}

// --- iTerm2 (.itermcolors, plist XML)

type plistNode struct {
	XMLName xml.Name
	Content string      `xml:",chardata"`
	Nodes   []plistNode `xml:",any"`
}

func importITerm(s string) (partial, error) {
	var root plistNode
	if err := xml.Unmarshal([]byte(s), &root); err != nil {
		return partial{}, fmt.Errorf("itermcolors: %v", err)
	}
	var p partial
	if len(root.Nodes) == 0 {
		return p, nil
	}
	top := root.Nodes[0].Nodes
	for i := 0; i+1 < len(top); i += 2 {
		if top[i].XMLName.Local != "key" || top[i+1].XMLName.Local != "dict" {
			continue
		}
		c := itermColor(top[i+1].Nodes)
		switch k := strings.TrimSpace(top[i].Content); {
		case k == "Background Color":
			p.bg = c
		case k == "Foreground Color":
			p.fg = c
		case k == "Cursor Color":
			p.cursor = c
		case k == "Selection Color":
			p.sel = c
		case strings.HasPrefix(k, "Ansi ") && strings.HasSuffix(k, " Color"):
			if n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(k, "Ansi "), " Color")); err == nil && n >= 0 && n < 16 {
				p.ansi[n] = c
			}
		}
	}
	return p, nil
}

func itermColor(nodes []plistNode) *uint32 {
	var rgb [3]float64
	var seen int
	for i := 0; i+1 < len(nodes); i += 2 {
		idx := map[string]int{"Red Component": 0, "Green Component": 1, "Blue Component": 2}
		n, ok := idx[strings.TrimSpace(nodes[i].Content)]
		if !ok {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(nodes[i+1].Content), 64)
		if err != nil {
			return nil
		}
		rgb[n] = v
		seen++
	}
	if seen != 3 {
		return nil
	}
	var c uint32
	for _, v := range rgb {
		c = c<<8 | uint32(math.Round(math.Max(0, math.Min(1, v))*255))
	}
	return &c
}

// --- JSON: Windows Terminal (objeto ou settings.json com "schemes") e Gogh

func importJSON(s string) (partial, error) {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return partial{}, fmt.Errorf("json: %v", err)
	}
	if a, ok := v.([]any); ok && len(a) > 0 {
		v = a[0]
	}
	m, _ := v.(map[string]any)
	if sc, ok := m["schemes"].([]any); ok && len(sc) > 0 {
		m, _ = sc[0].(map[string]any)
	}
	str := func(k string) string { s, _ := m[k].(string); return s }
	if _, ok := m["black"]; ok {
		p := partial{name: str("name"), fg: anyColor(str("foreground")), bg: anyColor(str("background")),
			cursor: anyColor(str("cursorColor")), sel: anyColor(str("selectionBackground"))}
		for i, n := range []string{"black", "red", "green", "yellow", "blue", "purple", "cyan", "white"} {
			p.ansi[i] = anyColor(str(n))
			p.ansi[i+8] = anyColor(str("bright" + strings.ToUpper(n[:1]) + n[1:]))
		}
		return p, nil
	}
	kv := map[string]string{}
	for k, val := range m {
		if s, ok := val.(string); ok {
			kv[strings.ToLower(k)] = s
		}
	}
	if kv["color_01"] != "" {
		return importGogh(kv), nil
	}
	return partial{}, errors.New("formato não reconhecido")
}

// stripJSONC tira comentários (// e /* */) e vírgulas antes de } ou ]
// fora de strings, para o encoding/json aceitar JSONC. Duas passadas
// lineares: comentários, depois vírgulas.
func stripJSONC(s string) string {
	return dropTrailingCommas(dropJSONComments(s))
}

// dropJSONComments tira // e /* */ fora de strings.
func dropJSONComments(s string) string {
	var b strings.Builder
	inStr, esc := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			b.WriteByte(c)
			switch {
			case esc:
				esc = false
			case c == '\\':
				esc = true
			case c == '"':
				inStr = false
			}
			continue
		}
		switch {
		case c == '/' && i+1 < len(s) && s[i+1] == '/':
			for i+1 < len(s) && s[i+1] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			end := strings.Index(s[i+2:], "*/")
			if end < 0 {
				return b.String()
			}
			i += end + 3
		default:
			inStr = c == '"'
			b.WriteByte(c)
		}
	}
	return b.String()
}

func dropTrailingCommas(s string) string {
	var b strings.Builder
	inStr, esc := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			switch {
			case esc:
				esc = false
			case c == '\\':
				esc = true
			case c == '"':
				inStr = false
			}
			b.WriteByte(c)
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(s) && strings.IndexByte(" \t\r\n", s[j]) >= 0 {
				j++
			}
			if j < len(s) && (s[j] == '}' || s[j] == ']') {
				continue
			}
		}
		inStr = c == '"'
		b.WriteByte(c)
	}
	return b.String()
}

// --- Alacritty (TOML)

func importAlacritty(s string) (partial, error) {
	var f struct {
		Colors struct {
			Primary   struct{ Background, Foreground string }
			Cursor    struct{ Cursor string }
			Selection struct{ Background string }
			Normal    map[string]string
			Bright    map[string]string
		}
	}
	if _, err := toml.Decode(s, &f); err != nil {
		return partial{}, fmt.Errorf("alacritty: %v", err)
	}
	c := f.Colors
	p := partial{fg: anyColor(c.Primary.Foreground), bg: anyColor(c.Primary.Background),
		cursor: anyColor(c.Cursor.Cursor), sel: anyColor(c.Selection.Background)}
	for i, n := range []string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"} {
		p.ansi[i] = anyColor(c.Normal[n])
		p.ansi[i+8] = anyColor(c.Bright[n])
	}
	return p, nil
}

// --- Ghostty (key = value; palette = N=#rrggbb)

func importGhostty(s string) partial {
	var p partial
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "palette":
			ns, c, ok := strings.Cut(v, "=")
			if n, err := strconv.Atoi(strings.TrimSpace(ns)); ok && err == nil && n >= 0 && n < 16 {
				p.ansi[n] = anyColor(c)
			}
		case "background":
			p.bg = anyColor(v)
		case "foreground":
			p.fg = anyColor(v)
		case "cursor-color":
			p.cursor = anyColor(v)
		case "selection-background":
			p.sel = anyColor(v)
		}
	}
	return p
}

// keyValues lê linhas "chave: valor" ou "chave=valor" (YAML simples, .sh com
// export), chaves em minúsculas; aspas e comentários no fim saem.
func keyValues(s string) map[string]string {
	kv := map[string]string{}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		i := strings.IndexAny(line, ":=")
		if i <= 0 {
			continue
		}
		k, v := strings.ToLower(strings.TrimSpace(line[:i])), strings.TrimSpace(line[i+1:])
		if len(v) > 0 && (v[0] == '"' || v[0] == '\'') {
			if j := strings.IndexByte(v[1:], v[0]); j >= 0 {
				v = v[1 : j+1]
			}
		} else if j := strings.Index(v, " #"); j >= 0 {
			v = strings.TrimSpace(v[:j])
		}
		kv[k] = v
	}
	return kv
}

// base16: mapeamento do base16-shell
var base16ANSI = [16]string{"00", "08", "0b", "0a", "0d", "0e", "0c", "05", "03", "08", "0b", "0a", "0d", "0e", "0c", "07"}

func importBase16(kv map[string]string) partial {
	b := func(n string) *uint32 { return anyColor(kv["base"+n]) }
	p := partial{name: kv["scheme"], fg: b("05"), bg: b("00"), cursor: b("05"), sel: b("02")}
	if p.name == "" {
		p.name = kv["name"]
	}
	for i, n := range base16ANSI {
		p.ansi[i] = b(n)
	}
	return p
}

func importGogh(kv map[string]string) partial {
	first := func(keys ...string) string {
		for _, k := range keys {
			if v := kv[k]; v != "" {
				return v
			}
		}
		return ""
	}
	p := partial{name: first("name", "profile_name"), fg: anyColor(first("foreground", "foreground_color")),
		bg: anyColor(first("background", "background_color")), cursor: anyColor(first("cursor", "cursor_color"))}
	for i := 0; i < 16; i++ {
		p.ansi[i] = anyColor(kv[fmt.Sprintf("color_%02d", i+1)])
	}
	return p
}
