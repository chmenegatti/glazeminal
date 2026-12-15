package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "import", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestImportFormats(t *testing.T) {
	for file, want := range map[string]string{
		"dracula.itermcolors":      "dracula",
		"dracula-wt.json":          "Dracula",
		"dracula-wt-settings.json": "Dracula",
		"dracula-gogh.json":        "Dracula",
		"dracula-alacritty.toml":   "dracula-alacritty",
		"dracula.toml":             "Dracula",
		"dracula.ghostty":          "dracula",
		"dracula-base16.yaml":      "Dracula",
		"dracula-gogh.yml":         "Dracula",
		"dracula-gogh.sh":          "Dracula",
	} {
		t.Run(file, func(t *testing.T) {
			name, th, err := ImportTheme(readFixture(t, file), "/baixados/"+file)
			if err != nil {
				t.Fatal(err)
			}
			if name != want {
				t.Errorf("nome %q, quer %q", name, want)
			}
			if th.BG != 0x282a36 || th.FG != 0xf8f8f2 || th.ANSI[1] != 0xff5555 {
				t.Errorf("cores: bg %#x fg %#x ansi1 %#x", th.BG, th.FG, th.ANSI[1])
			}
			if !strings.Contains(file, "base16") && (th.ANSI[15] != 0xffffff || th.ANSI[8] != 0x6272a4) {
				t.Errorf("ansi: %x", th.ANSI)
			}
			if file != "dracula-base16.yaml" && !strings.HasPrefix(file, "dracula-gogh") && th.SelBG != 0x44475a {
				t.Errorf("seleção %#x", th.SelBG)
			}
		})
	}
}

func TestImportBase16Mapping(t *testing.T) {
	_, th, err := ImportTheme(readFixture(t, "dracula-base16.yaml"), "")
	if err != nil {
		t.Fatal(err)
	}
	want := [16]uint32{0x282a36, 0xff5555, 0x50fa7b, 0xf1fa8c, 0x80bfff, 0xff79c6, 0x8be9fd, 0xf8f8f2,
		0x6272a4, 0xff5555, 0x50fa7b, 0xf1fa8c, 0x80bfff, 0xff79c6, 0x8be9fd, 0xffffff}
	if th.ANSI != want || th.Cursor != 0xf8f8f2 || th.SelBG != 0x44475a {
		t.Fatalf("ansi %x cursor %#x sel %#x", th.ANSI, th.Cursor, th.SelBG)
	}
}

func TestImportDefaultsCursorSelection(t *testing.T) {
	src := "background = #101010\nforeground = #f0f0f0\n"
	for i := 0; i < 16; i++ {
		src += "palette = " + strconv.Itoa(i) + "=#000000\n"
	}
	_, th, err := ImportTheme([]byte(src), "")
	if err != nil {
		t.Fatal(err)
	}
	if th.Cursor != 0xf0f0f0 || th.SelBG != mix(0x101010, 0xf0f0f0, 0.25) {
		t.Fatalf("cursor %#x sel %#x", th.Cursor, th.SelBG)
	}
}

func iterm(comps map[string]string) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0"?><plist version="1.0"><dict>`)
	for i := 0; i < 16; i++ {
		b.WriteString("<key>Ansi " + strconv.Itoa(i) + " Color</key><dict><key>Red Component</key><real>0</real><key>Green Component</key><real>0</real><key>Blue Component</key><real>0</real></dict>")
	}
	for k, rgb := range comps {
		p := strings.Split(rgb, ",")
		b.WriteString("<key>" + k + "</key><dict><key>Red Component</key><real>" + p[0] + "</real><key>Green Component</key><real>" + p[1] + "</real><key>Blue Component</key><real>" + p[2] + "</real></dict>")
	}
	b.WriteString("</dict></plist>")
	return []byte(b.String())
}

func TestImportITermComponents(t *testing.T) {
	_, th, err := ImportTheme(iterm(map[string]string{"Background Color": "1.0,0.5,0", "Foreground Color": "1.2,-0.1,1"}), "x.itermcolors")
	if err != nil {
		t.Fatal(err)
	}
	if th.BG != 0xff8000 || th.FG != 0xff00ff {
		t.Fatalf("bg %#x fg %#x", th.BG, th.FG)
	}
	if th.Cursor != th.FG {
		t.Fatalf("cursor padrão %#x", th.Cursor)
	}
}

func TestImportName(t *testing.T) {
	data := iterm(map[string]string{"Background Color": "0,0,0", "Foreground Color": "1,1,1"})
	if n, _, _ := ImportTheme(data, "/x/Meu Tema.itermcolors"); n != "Meu Tema" {
		t.Errorf("nome %q", n)
	}
	if n, _, _ := ImportTheme(data, ""); n != "Importado" {
		t.Errorf("nome %q", n)
	}
}

func TestImportErrors(t *testing.T) {
	half := "background = #101010\nforeground = #f0f0f0\n"
	for i := 0; i <= 8; i++ {
		half += "palette = " + strconv.Itoa(i) + "=#000000\n"
	}
	wt := strings.Replace(string(readFixture(t, "dracula-wt.json")), `"background"`, `"bg"`, 1)
	for name, c := range map[string]struct{ in, want string }{
		"lixo":      {"oi, tudo bem?", "formato não reconhecido"},
		"metade":    {half, "faltam as cores: ansi 9–15"},
		"sem fundo": {wt, "falta o fundo"},
		"grande":    {strings.Repeat("a", 1<<20+1), "arquivo maior que 1 MiB"},
	} {
		if _, _, err := ImportTheme([]byte(c.in), ""); err == nil || err.Error() != c.want {
			t.Errorf("%s: err=%v, quer %q", name, err, c.want)
		}
	}
}

func TestImportBOM(t *testing.T) {
	data := append([]byte("\xef\xbb\xbf"), readFixture(t, "dracula-wt.json")...)
	if _, th, err := ImportTheme(data, ""); err != nil || th.BG != 0x282a36 {
		t.Fatalf("err=%v bg=%#x", err, th.BG)
	}
}

// settings.json do Windows Terminal é JSONC: comentários e vírgula no fim
func TestImportWTJSONC(t *testing.T) {
	src := `// Este arquivo foi gerado
{
    "$schema": "https://aka.ms/terminal-profiles-schema", // esquema
    /* perfis */
    "schemes": [
        {
            "name": "Dracula", "background": "#282a36", "foreground": "#f8f8f2",
            "black": "#21222c", "red": "#ff5555", "green": "#50fa7b", "yellow": "#f1fa8c",
            "blue": "#bd93f9", "purple": "#ff79c6", "cyan": "#8be9fd", "white": "#f8f8f2",
            "brightBlack": "#6272a4", "brightRed": "#ff6e6e", "brightGreen": "#69ff94",
            "brightYellow": "#ffffa5", "brightBlue": "#d6acff", "brightPurple": "#ff92df",
            "brightCyan": "#a4ffff", "brightWhite": "#ffffff", // fim
        },
    ],
    "url": "http://exemplo/a//b"
}`
	name, th, err := ImportTheme([]byte(src), "")
	if err != nil || name != "Dracula" || th.BG != 0x282a36 || th.ANSI[15] != 0xffffff {
		t.Fatalf("name=%q err=%v bg=%#x", name, err, th.BG)
	}
}
