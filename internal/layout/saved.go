package layout

import (
	"errors"
	"fmt"
)

// Forma persistível do layout (restauração de sessão): a árvore com o cwd
// de cada folha no lugar do PaneID, que é renumerado ao restaurar.

type SavedNode struct {
	Cwd   string     `json:"cwd,omitempty"` // folha
	Dir   Dir        `json:"dir,omitempty"` // split
	Ratio float64    `json:"ratio,omitempty"`
	A     *SavedNode `json:"a,omitempty"`
	B     *SavedNode `json:"b,omitempty"`
}

type SavedTab struct {
	Root   SavedNode `json:"root"`
	Focus  int       `json:"focus"` // índice da folha em ordem (A antes de B)
	Zoomed bool      `json:"zoomed,omitempty"`
	Sync   bool      `json:"sync,omitempty"`
}

type Saved struct {
	Version int        `json:"version"`
	Tabs    []SavedTab `json:"tabs"`
	Active  int        `json:"active"`
}

const (
	SavedVersion  = 1
	MaxSavedPanes = 32 // arquivo corrompido não abre centenas de shells
)

var ErrBadSaved = errors.New("layout: sessão salva inválida")

// Save devolve o layout com o cwd de cada painel (cwd decide o texto).
func (l *Layout) Save(cwd func(PaneID) string) Saved {
	s := Saved{Version: SavedVersion, Tabs: []SavedTab{}, Active: l.Active}
	for _, t := range l.Tabs {
		focus, i := 0, 0
		var walk func(n *Node) SavedNode
		walk = func(n *Node) SavedNode {
			if n.leaf() {
				if n.Pane == t.Focus {
					focus = i
				}
				i++
				return SavedNode{Cwd: cwd(n.Pane)}
			}
			a, b := walk(n.A), walk(n.B)
			return SavedNode{Dir: n.Dir, Ratio: n.Ratio, A: &a, B: &b}
		}
		root := walk(t.Root)
		s.Tabs = append(s.Tabs, SavedTab{Root: root, Focus: focus, Zoomed: t.Zoomed, Sync: t.Sync})
	}
	return s
}

// count valida a árvore e conta as folhas (-1 se inválida).
func (n *SavedNode) count() int {
	switch {
	case n.A == nil && n.B == nil:
		return 1
	case n.A == nil || n.B == nil:
		return -1
	}
	a, b := n.A.count(), n.B.count()
	if a < 0 || b < 0 {
		return -1
	}
	return a + b
}

// Restore valida s e recria o layout, chamando start para cada folha em
// ordem com o cwd salvo. Um erro de start volta como está: quem chama
// fecha os painéis que já abriu.
func Restore(s Saved, start func(cwd string) (PaneID, error)) (*Layout, error) {
	if s.Version != SavedVersion || len(s.Tabs) == 0 {
		return nil, fmt.Errorf("%w: versão %d, %d abas", ErrBadSaved, s.Version, len(s.Tabs))
	}
	total := 0
	for i := range s.Tabs {
		n := s.Tabs[i].Root.count()
		if n < 0 {
			return nil, fmt.Errorf("%w: split incompleto na aba %d", ErrBadSaved, i+1)
		}
		total += n
	}
	if total > MaxSavedPanes {
		return nil, fmt.Errorf("%w: %d painéis (máximo %d)", ErrBadSaved, total, MaxSavedPanes)
	}
	l := New()
	for _, st := range s.Tabs {
		var leaves []PaneID
		var build func(n *SavedNode) (*Node, error)
		build = func(n *SavedNode) (*Node, error) {
			if n.A == nil {
				p, err := start(n.Cwd)
				if err != nil {
					return nil, err
				}
				leaves = append(leaves, p)
				return &Node{Pane: p}, nil
			}
			a, err := build(n.A)
			if err != nil {
				return nil, err
			}
			b, err := build(n.B)
			if err != nil {
				return nil, err
			}
			return &Node{Dir: n.Dir, Ratio: min(max(n.Ratio, minRatio), maxRatio), A: a, B: b}, nil
		}
		root, err := build(&st.Root)
		if err != nil {
			return nil, err
		}
		focus := leaves[0]
		if st.Focus >= 0 && st.Focus < len(leaves) {
			focus = leaves[st.Focus]
		}
		l.nextID++
		l.Tabs = append(l.Tabs, &Tab{ID: l.nextID, Root: root, Focus: focus, Zoomed: st.Zoomed, Sync: st.Sync})
	}
	if s.Active >= 0 && s.Active < len(l.Tabs) {
		l.Active = s.Active
	}
	return l, nil
}
