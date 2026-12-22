// Package sixel decodifica imagens Sixel (DCS q … ST) para RGBA.
package sixel

import (
	"errors"
	"image"
	"image/color"
	"math"
)

// vt340 é a paleta inicial (registradores 0–15) do VT340, em % de RGB.
var vt340 = [16][3]int{
	{0, 0, 0}, {20, 20, 80}, {80, 13, 13}, {20, 80, 20}, {80, 20, 80}, {20, 80, 80}, {80, 80, 20}, {53, 53, 53},
	{26, 26, 26}, {33, 33, 60}, {60, 26, 26}, {33, 60, 33}, {60, 33, 60}, {33, 60, 60}, {60, 60, 33}, {80, 80, 80},
}

const registers = 256

func pct(v int) uint8 { return uint8(min(max(v, 0), 100) * 255 / 100) }

// hls converte o HLS da DEC (0° = azul, 120° = vermelho, 240° = verde;
// luz e saturação em %) para RGB.
func hls(h, l, s int) color.NRGBA {
	hh := math.Mod(float64(h+240), 360) / 360
	ll, ss := float64(min(max(l, 0), 100))/100, float64(min(max(s, 0), 100))/100
	if ss == 0 {
		v := uint8(math.Round(ll * 255))
		return color.NRGBA{v, v, v, 255}
	}
	q := ll * (1 + ss)
	if ll >= 0.5 {
		q = ll + ss - ll*ss
	}
	p := 2*ll - q
	f := func(t float64) uint8 {
		t = math.Mod(t+1, 1)
		var v float64
		switch {
		case t < 1.0/6:
			v = p + (q-p)*6*t
		case t < 0.5:
			v = q
		case t < 2.0/3:
			v = p + (q-p)*(2.0/3-t)*6
		default:
			v = p
		}
		return uint8(math.Round(v * 255))
	}
	return color.NRGBA{f(hh + 1.0/3), f(hh), f(hh - 1.0/3), 255}
}

// Decode lê os dados de uma DCS sixel (sem o "P…q" e o ST). p2 == 1:
// pixels não pintados ficam transparentes; senão, cor do registrador 0. O
// tamanho é o do raster ("), se veio, senão o maior pintado. Maior que
// maxW×maxH: erro.
func Decode(p2 int, data []byte, maxW, maxH int) (*image.NRGBA, error) {
	var pal [registers]color.NRGBA
	for i, c := range vt340 {
		pal[i] = color.NRGBA{pct(c[0]), pct(c[1]), pct(c[2]), 255}
	}
	for i := 16; i < registers; i++ {
		pal[i] = color.NRGBA{0, 0, 0, 255}
	}
	var rows [][]int16 // índice do registrador; -1 = não pintado
	rasterW, rasterH := 0, 0
	x, band, cur := 0, 0, 0
	maxX, maxY := 0, 0

	paint := func(bits byte, n int) error {
		if x+n > maxW {
			return errors.New("sixel: largura acima do limite")
		}
		for b := 0; b < 6; b++ {
			if bits&(1<<b) == 0 {
				continue
			}
			y := band*6 + b
			if y >= maxH {
				return errors.New("sixel: altura acima do limite")
			}
			for len(rows) <= y {
				rows = append(rows, nil)
			}
			r := rows[y]
			for len(r) < x+n {
				r = append(r, -1)
			}
			for k := 0; k < n; k++ {
				r[x+k] = int16(cur)
			}
			rows[y] = r
			maxY = max(maxY, y+1)
		}
		if bits != 0 {
			maxX = max(maxX, x+n)
		}
		x += n
		return nil
	}

	i := 0
	num := func() (int, bool) {
		if i >= len(data) || data[i] < '0' || data[i] > '9' {
			return 0, false
		}
		v := 0
		for i < len(data) && data[i] >= '0' && data[i] <= '9' {
			if v < 1<<24 {
				v = v*10 + int(data[i]-'0')
			}
			i++
		}
		return v, true
	}
	nums := func() []int {
		var out []int
		for {
			v, _ := num()
			out = append(out, v)
			if i < len(data) && data[i] == ';' {
				i++
				continue
			}
			return out
		}
	}

	for i < len(data) {
		c := data[i]
		switch {
		case c == '"':
			i++
			a := nums()
			if len(a) >= 4 {
				rasterW, rasterH = a[2], a[3]
				if rasterW > maxW || rasterH > maxH {
					return nil, errors.New("sixel: raster acima do limite")
				}
			}
		case c == '#':
			i++
			a := nums()
			reg := a[0] % registers
			if len(a) >= 5 {
				switch a[1] {
				case 1:
					pal[reg] = hls(a[2], a[3], a[4])
				case 2:
					pal[reg] = color.NRGBA{pct(a[2]), pct(a[3]), pct(a[4]), 255}
				}
			}
			cur = reg
		case c == '!':
			i++
			n, _ := num()
			n = max(n, 1)
			if i < len(data) && data[i] >= '?' && data[i] <= '~' {
				if err := paint(data[i]-'?', n); err != nil {
					return nil, err
				}
				i++
			}
		case c == '$':
			x = 0
			i++
		case c == '-':
			x = 0
			band++
			i++
		case c >= '?' && c <= '~':
			if err := paint(c-'?', 1); err != nil {
				return nil, err
			}
			i++
		default:
			i++
		}
	}
	w, h := maxX, maxY
	if rasterW > 0 && rasterH > 0 {
		w, h = rasterW, rasterH
	}
	if w <= 0 || h <= 0 {
		return nil, errors.New("sixel: imagem vazia")
	}
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	bg := pal[0]
	if p2 == 1 {
		bg = color.NRGBA{}
	}
	for y := 0; y < h; y++ {
		var r []int16
		if y < len(rows) {
			r = rows[y]
		}
		for x := 0; x < w; x++ {
			c := bg
			if x < len(r) && r[x] >= 0 {
				c = pal[r[x]]
			}
			m.SetNRGBA(x, y, c)
		}
	}
	return m, nil
}
