package vt

// MaxParams é o total de posições (parâmetros + subparâmetros) guardadas
// por sequência. O excesso é ignorado.
const MaxParams = 32

const maxParamValue = 1 << 20

// Params guarda os parâmetros de uma CSI/DCS. Subparâmetros (separados
// por ':') pertencem ao parâmetro de nível superior anterior.
type Params struct {
	vals    [MaxParams]int32
	present [MaxParams]bool
	isSub   [MaxParams]bool
	slots   int

	top  [MaxParams]uint8 // índice da posição de cada parâmetro de nível superior
	ntop int

	subBuf [MaxParams]int

	// estado de acumulação
	cur      int32
	hasCur   bool
	nextSub  bool
	touched  bool
	overflow bool
}

func (p *Params) reset() {
	p.slots, p.ntop = 0, 0
	p.cur, p.hasCur, p.nextSub, p.touched, p.overflow = 0, false, false, false, false
}

func (p *Params) digit(d byte) {
	p.touched = true
	if p.cur < maxParamValue {
		p.cur = p.cur*10 + int32(d-'0')
	}
	p.hasCur = true
}

// sep fecha a posição atual; colon indica que a próxima é subparâmetro.
func (p *Params) sep(colon bool) {
	p.touched = true
	p.push()
	p.nextSub = colon
}

func (p *Params) push() {
	if p.slots >= MaxParams {
		p.overflow = true
		p.cur, p.hasCur = 0, false
		return
	}
	i := p.slots
	p.vals[i], p.present[i] = p.cur, p.hasCur
	p.isSub[i] = p.nextSub && p.ntop > 0
	if !p.isSub[i] {
		p.top[p.ntop] = uint8(i)
		p.ntop++
	}
	p.slots++
	p.cur, p.hasCur = 0, false
}

func (p *Params) finish() {
	if p.touched {
		p.push()
	}
}

// Len devolve o número de parâmetros de nível superior.
func (p *Params) Len() int { return p.ntop }

// Raw devolve o valor do parâmetro i e se ele estava presente.
func (p *Params) Raw(i int) (int, bool) {
	if i < 0 || i >= p.ntop {
		return 0, false
	}
	s := p.top[i]
	return int(p.vals[s]), p.present[s]
}

// Get devolve o parâmetro i, ou def se ausente ou zero.
func (p *Params) Get(i, def int) int {
	v, ok := p.Raw(i)
	if !ok || v == 0 {
		return def
	}
	return v
}

// Sub devolve os subparâmetros do parâmetro i (ausente = 0). O slice só
// vale até a próxima chamada.
func (p *Params) Sub(i int) []int {
	if i < 0 || i >= p.ntop {
		return nil
	}
	n := 0
	for s := int(p.top[i]) + 1; s < p.slots && p.isSub[s]; s++ {
		p.subBuf[n] = int(p.vals[s])
		n++
	}
	return p.subBuf[:n]
}
