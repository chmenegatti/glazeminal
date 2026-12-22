package screen

// Color: 0 = padrão; ColorIndexed|i = paleta; ColorRGB|0xRRGGBB = truecolor.
type Color uint32

const (
	ColorIndexed Color = 0x01000000
	ColorRGB     Color = 0x02000000
	colorKind    Color = 0xff000000
)

func Indexed(i uint8) Color          { return ColorIndexed | Color(i) }
func RGB(r, g, b uint8) Color        { return ColorRGB | Color(r)<<16 | Color(g)<<8 | Color(b) }
func (c Color) IsDefault() bool      { return c == 0 }
func (c Color) Kind() Color          { return c & colorKind }
func (c Color) Index() uint8         { return uint8(c) }
func (c Color) RGB() (r, g, b uint8) { return uint8(c >> 16), uint8(c >> 8), uint8(c) }

type Attr uint16

const (
	Bold Attr = 1 << iota
	Dim
	Italic
	Blink
	Inverse
	Invisible
	Strike
	Overline
	WideHead
	WideTail
	ulShift = 10
)

// Sublinhado ocupa 3 bits a partir de ulShift.
const (
	UnderlineMask Attr = 7 << ulShift
	ULNone        Attr = 0
	ULSingle      Attr = 1 << ulShift
	ULDouble      Attr = 2 << ulShift
	ULCurly       Attr = 3 << ulShift
	ULDotted      Attr = 4 << ulShift
	ULDashed      Attr = 5 << ulShift
)

func (a Attr) Underline() Attr { return a & UnderlineMask }

// Cell é uma posição da grade. Ch guarda o primeiro rune; Cluster > 0
// aponta para a string completa de um grapheme de vários runes.
type Cell struct {
	Ch      rune
	Cluster uint32
	FG, BG  Color
	UL      Color
	Attr    Attr
	Link    uint16
}

type Line struct {
	Cells   []Cell
	Wrapped bool // a linha continua na seguinte (auto-wrap)
	Prompt  bool // aqui começou um prompt (OSC 133;A)
	// Bloco do comando (shell integration): Cmd e Exit valem na linha do
	// prompt; Output marca a linha onde a saída começou (OSC 133;C).
	Cmd    uint8
	Exit   uint8
	Output bool
	// WidePad: a última célula é enchimento (um largo não coube e foi para
	// a linha seguinte); o reflow a descarta ao juntar as linhas
	WidePad bool
	// Gfx: fatias de imagem desta linha (gfx.go)
	Gfx []GfxRef
}

// Estado do comando na linha do prompt.
const (
	CmdNone    uint8 = iota // sem prompt
	CmdIdle                 // prompt sem comando (ainda)
	CmdRunning              // OSC 133;C chegou
	CmdDone                 // OSC 133;D chegou; Exit vale
)

// resetMarks apaga as marcas da shell integration (linha reaproveitada).
func (l *Line) resetMarks() {
	l.Prompt, l.Cmd, l.Exit, l.Output = false, CmdNone, 0, false
	l.Gfx = nil // linha reciclada ou apagada (ED 2, RIS) leva as imagens
}

func newLine(cols int, bg Color) *Line {
	l := &Line{Cells: make([]Cell, cols)}
	l.clear(0, cols, bg)
	return l
}

// blankRow é uma linha de células vazias para copiar (memmove é mais
// rápido que atribuir célula a célula).
var blankRow = func() []Cell {
	r := make([]Cell, 1024)
	for i := range r {
		r[i] = Cell{Ch: ' '}
	}
	return r
}()

func (l *Line) clear(x0, x1 int, bg Color) {
	if x1 > len(l.Cells) {
		x1 = len(l.Cells)
	}
	if bg == 0 {
		for x := x0; x < x1; {
			x += copy(l.Cells[x:x1], blankRow)
		}
		return
	}
	for x := x0; x < x1; x++ {
		l.Cells[x] = Cell{Ch: ' ', BG: bg}
	}
}
