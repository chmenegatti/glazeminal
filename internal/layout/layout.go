// Package layout é a árvore de abas e splits da janela: abas → splits
// horizontais/verticais aninhados → painéis. Não sabe nada de PTY nem de
// pixels: o front calcula os retângulos a partir do Snapshot.
package layout

import (
	"errors"
	"math"
)

type PaneID uint32

// Dir de um split: Horizontal põe A à esquerda e B à direita; Vertical
// põe A em cima e B embaixo.
type Dir uint8

const (
	Horizontal Dir = iota
	Vertical
)

type Side uint8

const (
	Left Side = iota
	Right
	Top
	Bottom
)

// Node é uma folha (A == nil, Pane válido) ou um split.
type Node struct {
	Pane  PaneID
	Dir   Dir
	Ratio float64 // fração de A
	A, B  *Node
}

func (n *Node) leaf() bool { return n.A == nil }

type Tab struct {
	ID     uint32
	Root   *Node
	Focus  PaneID
	Zoomed bool
	Sync   bool
}

type Layout struct {
	Tabs   []*Tab
	Active int
	nextID uint32
}

var ErrNoPane = errors.New("layout: painel não existe")

const minRatio, maxRatio = 0.1, 0.9

func New() *Layout { return &Layout{} }

func (l *Layout) NewTab(p PaneID) *Tab {
	l.nextID++
	t := &Tab{ID: l.nextID, Root: &Node{Pane: p}, Focus: p}
	l.Tabs = append(l.Tabs, t)
	l.Active = len(l.Tabs) - 1
	return t
}

// find devolve a aba, o nó folha e o pai (nil na raiz).
func (l *Layout) find(p PaneID) (ti int, leaf, parent *Node) {
	for i, t := range l.Tabs {
		if lf, par := findIn(t.Root, nil, p); lf != nil {
			return i, lf, par
		}
	}
	return -1, nil, nil
}

func findIn(n, parent *Node, p PaneID) (*Node, *Node) {
	if n.leaf() {
		if n.Pane == p {
			return n, parent
		}
		return nil, nil
	}
	if lf, par := findIn(n.A, n, p); lf != nil {
		return lf, par
	}
	return findIn(n.B, n, p)
}

func firstLeaf(n *Node) PaneID {
	for !n.leaf() {
		n = n.A
	}
	return n.Pane
}

func (l *Layout) Split(target PaneID, d Dir, p PaneID) error {
	ti, lf, _ := l.find(target)
	if lf == nil {
		return ErrNoPane
	}
	*lf = Node{Dir: d, Ratio: 0.5, A: &Node{Pane: target}, B: &Node{Pane: p}}
	l.Tabs[ti].Focus = p
	l.Tabs[ti].Zoomed = false
	return nil
}

// remove tira p da árvore. Devolve a aba e se ela ficou vazia (e foi removida).
func (l *Layout) remove(p PaneID) (ti int, tabClosed bool, err error) {
	ti, lf, parent := l.find(p)
	if lf == nil {
		return -1, false, ErrNoPane
	}
	t := l.Tabs[ti]
	t.Zoomed = false
	if parent == nil { // único painel da aba
		l.Tabs = append(l.Tabs[:ti], l.Tabs[ti+1:]...)
		if l.Active > ti || l.Active >= len(l.Tabs) {
			l.Active = max(l.Active-1, 0)
		}
		return ti, true, nil
	}
	sib := parent.A
	if sib == lf {
		sib = parent.B
	}
	*parent = *sib
	if t.Focus == p {
		t.Focus = firstLeaf(parent)
	}
	return ti, false, nil
}

func (l *Layout) Close(p PaneID) (bool, error) {
	_, closed, err := l.remove(p)
	return closed, err
}

func (l *Layout) SetRatio(p PaneID, d Dir, ratio float64) error {
	ti, lf, _ := l.find(p)
	if lf == nil {
		return ErrNoPane
	}
	// o split mais próximo de p (de baixo para cima) na direção d
	var best *Node
	var walk func(n *Node) bool
	walk = func(n *Node) bool {
		if n == lf {
			return true
		}
		if n.leaf() {
			return false
		}
		if walk(n.A) || walk(n.B) {
			if best == nil && n.Dir == d {
				best = n
			}
			return true
		}
		return false
	}
	walk(l.Tabs[ti].Root)
	if best == nil {
		return errors.New("layout: não há split nessa direção")
	}
	best.Ratio = math.Min(math.Max(ratio, minRatio), maxRatio)
	return nil
}

// SetRatioBetween ajusta o split que separa a e b (o ancestral comum mais
// baixo dos dois): é como o front identifica um divisor sem ambiguidade.
func (l *Layout) SetRatioBetween(a, b PaneID, ratio float64) error {
	ta, la, _ := l.find(a)
	tb, lb, _ := l.find(b)
	if la == nil || lb == nil || ta != tb {
		return ErrNoPane
	}
	var lca *Node
	var walk func(n *Node) int // quantos de {a, b} estão sob n
	walk = func(n *Node) int {
		if n.leaf() {
			if n == la || n == lb {
				return 1
			}
			return 0
		}
		c := walk(n.A) + walk(n.B)
		if c == 2 && lca == nil {
			lca = n
		}
		return c
	}
	walk(l.Tabs[ta].Root)
	if lca == nil {
		return ErrNoPane
	}
	lca.Ratio = math.Min(math.Max(ratio, minRatio), maxRatio)
	return nil
}

// Move tira p e o reinsere ao lado s de target.
func (l *Layout) Move(p, target PaneID, s Side) error {
	if p == target {
		return nil
	}
	if _, lf, _ := l.find(target); lf == nil {
		return ErrNoPane
	}
	if _, _, err := l.remove(p); err != nil {
		return err
	}
	ti, lf, _ := l.find(target)
	moved, tgt := &Node{Pane: p}, &Node{Pane: target}
	switch s {
	case Left:
		*lf = Node{Dir: Horizontal, Ratio: 0.5, A: moved, B: tgt}
	case Right:
		*lf = Node{Dir: Horizontal, Ratio: 0.5, A: tgt, B: moved}
	case Top:
		*lf = Node{Dir: Vertical, Ratio: 0.5, A: moved, B: tgt}
	default:
		*lf = Node{Dir: Vertical, Ratio: 0.5, A: tgt, B: moved}
	}
	l.Tabs[ti].Focus = p
	l.Active = ti
	return nil
}

func (l *Layout) Focus(p PaneID) error {
	ti, lf, _ := l.find(p)
	if lf == nil {
		return ErrNoPane
	}
	l.Tabs[ti].Focus = p
	l.Active = ti
	return nil
}

type rect struct{ x0, y0, x1, y1 float64 }

func rects(n *Node, r rect, out map[PaneID]rect) {
	if n.leaf() {
		out[n.Pane] = r
		return
	}
	a, b := r, r
	if n.Dir == Horizontal {
		m := r.x0 + (r.x1-r.x0)*n.Ratio
		a.x1, b.x0 = m, m
	} else {
		m := r.y0 + (r.y1-r.y0)*n.Ratio
		a.y1, b.y0 = m, m
	}
	rects(n.A, a, out)
	rects(n.B, b, out)
}

// Neighbor acha o painel encostado no lado s de p, na mesma aba. Empate:
// maior sobreposição, depois o mais acima/à esquerda.
func (l *Layout) Neighbor(p PaneID, s Side) (PaneID, bool) {
	ti, lf, _ := l.find(p)
	if lf == nil {
		return 0, false
	}
	rs := map[PaneID]rect{}
	rects(l.Tabs[ti].Root, rect{0, 0, 1, 1}, rs)
	me := rs[p]
	const eps = 1e-9
	var best PaneID
	bestOv, bestPos := -1.0, 2.0
	for id, r := range rs {
		if id == p {
			continue
		}
		var touch bool
		var ov, pos float64
		switch s {
		case Left, Right:
			touch = (s == Right && math.Abs(r.x0-me.x1) < eps) || (s == Left && math.Abs(r.x1-me.x0) < eps)
			ov, pos = math.Min(r.y1, me.y1)-math.Max(r.y0, me.y0), r.y0
		default:
			touch = (s == Bottom && math.Abs(r.y0-me.y1) < eps) || (s == Top && math.Abs(r.y1-me.y0) < eps)
			ov, pos = math.Min(r.x1, me.x1)-math.Max(r.x0, me.x0), r.x0
		}
		if !touch || ov <= eps {
			continue
		}
		if ov > bestOv+eps || (math.Abs(ov-bestOv) <= eps && pos < bestPos) {
			best, bestOv, bestPos = id, ov, pos
		}
	}
	return best, bestOv > 0
}

func (l *Layout) tab() *Tab {
	if len(l.Tabs) == 0 {
		return nil
	}
	return l.Tabs[l.Active]
}

func (l *Layout) ToggleZoom() {
	if t := l.tab(); t != nil {
		t.Zoomed = !t.Zoomed
	}
}

func (l *Layout) ToggleSync() {
	if t := l.tab(); t != nil {
		t.Sync = !t.Sync
	}
}

func (l *Layout) SelectTab(i int) {
	if i >= 0 && i < len(l.Tabs) {
		l.Active = i
	}
}

func (l *Layout) Focused() PaneID {
	if t := l.tab(); t != nil {
		return t.Focus
	}
	return 0
}

// Panes devolve as folhas da aba, da esquerda/cima para a direita/baixo.
func (l *Layout) Panes(tab int) []PaneID {
	if tab < 0 || tab >= len(l.Tabs) {
		return nil
	}
	var out []PaneID
	var walk func(n *Node)
	walk = func(n *Node) {
		if n.leaf() {
			out = append(out, n.Pane)
			return
		}
		walk(n.A)
		walk(n.B)
	}
	walk(l.Tabs[tab].Root)
	return out
}

// TabOf devolve o índice da aba de p, ou -1.
func (l *Layout) TabOf(p PaneID) int {
	ti, _, _ := l.find(p)
	return ti
}

type Snapshot struct {
	Tabs   []TabSnap `json:"tabs"`
	Active int       `json:"active"`
}

type TabSnap struct {
	ID     uint32   `json:"id"`
	Root   NodeSnap `json:"root"`
	Focus  PaneID   `json:"focus"`
	Zoomed bool     `json:"zoomed"`
	Sync   bool     `json:"sync"`
}

type NodeSnap struct {
	Pane  PaneID    `json:"pane,omitempty"`
	Dir   Dir       `json:"dir"`
	Ratio float64   `json:"ratio,omitempty"`
	A     *NodeSnap `json:"a,omitempty"`
	B     *NodeSnap `json:"b,omitempty"`
}

func snap(n *Node) NodeSnap {
	if n.leaf() {
		return NodeSnap{Pane: n.Pane}
	}
	a, b := snap(n.A), snap(n.B)
	return NodeSnap{Dir: n.Dir, Ratio: n.Ratio, A: &a, B: &b}
}

func (l *Layout) Snapshot() Snapshot {
	s := Snapshot{Tabs: []TabSnap{}, Active: l.Active}
	for _, t := range l.Tabs {
		s.Tabs = append(s.Tabs, TabSnap{ID: t.ID, Root: snap(t.Root), Focus: t.Focus, Zoomed: t.Zoomed, Sync: t.Sync})
	}
	return s
}
