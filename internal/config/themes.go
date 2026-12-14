package config

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/chmenegatti/glazeminal/internal/screen"
)

//go:embed themes/*.toml
var builtin embed.FS

// Theme são as cores de um tema, em 0xRRGGBB.
type Theme struct {
	Name                  string
	FG, BG, Cursor, SelBG uint32
	ANSI                  [16]uint32
}

type themeFile struct {
	Name       string   `toml:"name"`
	Foreground string   `toml:"foreground"`
	Background string   `toml:"background"`
	Cursor     string   `toml:"cursor"`
	Selection  string   `toml:"selection"`
	ANSI       []string `toml:"ansi"`
}

// Themes devolve os temas embutidos mais os de userDir (*.toml), que
// sobrescrevem um embutido de mesmo nome. A chave é o nome do arquivo em
// minúsculas, sem .toml. Arquivo com erro vira aviso e fica de fora.
func Themes(userDir string) (map[string]Theme, []string) {
	out := map[string]Theme{}
	var warn []string
	ents, _ := builtin.ReadDir("themes")
	for _, e := range ents {
		data, _ := builtin.ReadFile("themes/" + e.Name())
		th, err := parseTheme(data, e.Name())
		if err != nil { // embutido quebrado é bug: aparece no teste
			warn = append(warn, err.Error())
			continue
		}
		out[themeKey(e.Name())] = th
	}
	if userDir == "" {
		return out, warn
	}
	files, _ := filepath.Glob(filepath.Join(userDir, "*.toml"))
	for _, f := range files {
		if filepath.Base(f) == "config.toml" {
			warn = append(warn, "config.toml está em themes/; mova para ~/.config/glazeminal/")
			continue
		}
		data, err := os.ReadFile(f)
		if err == nil {
			var th Theme
			if th, err = parseTheme(data, filepath.Base(f)); err == nil {
				out[themeKey(f)] = th
				continue
			}
		}
		warn = append(warn, fmt.Sprintf("tema %s: %s", filepath.Base(f), tomlError(data, err)))
	}
	return out, warn
}

func themeKey(file string) string {
	return strings.ToLower(strings.TrimSuffix(filepath.Base(file), ".toml"))
}

func parseTheme(data []byte, file string) (Theme, error) {
	var f themeFile
	if _, err := toml.Decode(string(data), &f); err != nil {
		return Theme{}, err
	}
	var t Theme
	var err error
	color := func(field, s string, dst *uint32) {
		if err != nil {
			return
		}
		v, e := parseColor(s)
		if e != nil {
			err = fmt.Errorf("%s: %v", field, e)
		}
		*dst = v
	}
	color("foreground", f.Foreground, &t.FG)
	color("background", f.Background, &t.BG)
	if len(f.ANSI) != 16 && err == nil {
		err = fmt.Errorf("ansi precisa de 16 cores, tem %d", len(f.ANSI))
	}
	for i := 0; i < len(f.ANSI) && i < 16; i++ {
		color(fmt.Sprintf("ansi[%d]", i), f.ANSI[i], &t.ANSI[i])
	}
	t.Cursor, t.SelBG = t.FG, mix(t.BG, t.FG, 0.25)
	if f.Cursor != "" {
		color("cursor", f.Cursor, &t.Cursor)
	}
	if f.Selection != "" {
		color("selection", f.Selection, &t.SelBG)
	}
	if err != nil {
		return Theme{}, err
	}
	t.Name = f.Name
	if t.Name == "" {
		t.Name = strings.TrimSuffix(file, ".toml")
	}
	return t, nil
}

func parseColor(s string) (uint32, error) {
	h := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(h) != 6 {
		return 0, fmt.Errorf("cor %q: use #rrggbb", s)
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 0, fmt.Errorf("cor %q: use #rrggbb", s)
	}
	return uint32(v), nil
}

func mix(a, b uint32, t float64) uint32 {
	var out uint32
	for sh := 0; sh <= 16; sh += 8 {
		x, y := float64(a>>sh&0xff), float64(b>>sh&0xff)
		out |= uint32(x+(y-x)*t+0.5) << sh
	}
	return out
}

// Palette é a paleta de 256 cores do tema: as 16 do tema, o cubo 6×6×6 e
// os cinzas iguais aos de DefaultPalette.
func (t Theme) Palette() screen.Palette {
	p := screen.DefaultPalette()
	copy(p.Colors[:16], t.ANSI[:])
	p.FG, p.BG, p.Cursor = t.FG, t.BG, t.Cursor
	return p
}
