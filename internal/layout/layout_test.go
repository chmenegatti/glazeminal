package layout

import (
	"encoding/json"
	"strings"
	"testing"
)

// shape descreve a árvore: "1", "H(1,2)", "V(2,H(3,4))".
func shape(n *Node) string {
	if n.A == nil {
		return itoa(n.Pane)
	}
	d := "H"
	if n.Dir == Vertical {
		d = "V"
	}
	return d + "(" + shape(n.A) + "," + shape(n.B) + ")"
}

func itoa(p PaneID) string { b, _ := json.Marshal(p); return string(b) }

func mustNil(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestSplitAndClose(t *testing.T) {
	l := New()
	l.NewTab(1)
	mustNil(t, l.Split(1, Horizontal, 2))
	mustNil(t, l.Split(2, Vertical, 3))
	if got := shape(l.Tabs[0].Root); got != "H(1,V(2,3))" {
		t.Fatalf("árvore %s", got)
	}
	if l.Focused() != 3 {
		t.Fatalf("foco %d", l.Focused())
	}
	closed, err := l.Close(2)
	mustNil(t, err)
	if closed || shape(l.Tabs[0].Root) != "H(1,3)" || l.Focused() != 3 {
		t.Fatalf("depois de fechar: %s foco %d", shape(l.Tabs[0].Root), l.Focused())
	}
}

func TestCloseLastPaneClosesTab(t *testing.T) {
	l := New()
	l.NewTab(1)
	l.NewTab(2)
	if l.Active != 1 {
		t.Fatal("nova aba deveria ficar ativa")
	}
	closed, err := l.Close(2)
	mustNil(t, err)
	if !closed || len(l.Tabs) != 1 || l.Active != 0 || l.Focused() != 1 {
		t.Fatalf("closed=%v abas=%d ativa=%d foco=%d", closed, len(l.Tabs), l.Active, l.Focused())
	}
	if _, err := l.Close(42); err == nil {
		t.Fatal("painel inexistente deveria dar erro")
	}
}

func TestSetRatioClamps(t *testing.T) {
	l := New()
	l.NewTab(1)
	l.Split(1, Horizontal, 2)
	mustNil(t, l.SetRatio(2, Horizontal, 0.95))
	if r := l.Tabs[0].Root.Ratio; r != 0.9 {
		t.Fatalf("ratio %v", r)
	}
	l.SetRatio(1, Horizontal, 0.01)
	if r := l.Tabs[0].Root.Ratio; r != 0.1 {
		t.Fatalf("ratio %v", r)
	}
	if err := l.SetRatio(1, Vertical, 0.5); err == nil {
		t.Fatal("não há split vertical acima de 1")
	}
}

func TestMoveOntoSelfAndOnlySibling(t *testing.T) {
	l := New()
	l.NewTab(1)
	l.Split(1, Horizontal, 2)
	mustNil(t, l.Move(1, 1, Right))
	if got := shape(l.Tabs[0].Root); got != "H(1,2)" {
		t.Fatalf("mover sobre si mesmo mudou: %s", got)
	}
	mustNil(t, l.Move(1, 2, Bottom))
	if got := shape(l.Tabs[0].Root); got != "V(2,1)" {
		t.Fatalf("mover para baixo do irmão: %s", got)
	}
	if n := len(l.Panes(0)); n != 2 {
		t.Fatalf("%d painéis", n)
	}
	l.Split(2, Horizontal, 3)
	mustNil(t, l.Move(3, 1, Left))
	if got := shape(l.Tabs[0].Root); got != "V(2,H(3,1))" {
		t.Fatalf("mover para a esquerda: %s", got)
	}
}

func TestNeighbor(t *testing.T) {
	l := New()
	l.NewTab(1)
	l.Split(1, Horizontal, 2)
	l.Split(2, Vertical, 3)
	cases := []struct {
		from PaneID
		side Side
		want PaneID
		ok   bool
	}{{1, Right, 2, true}, {2, Bottom, 3, true}, {3, Left, 1, true}, {1, Top, 0, false}, {2, Right, 0, false}}
	for _, c := range cases {
		got, ok := l.Neighbor(c.from, c.side)
		if got != c.want || ok != c.ok {
			t.Errorf("Neighbor(%d,%d) = %d,%v; quero %d,%v", c.from, c.side, got, ok, c.want, c.ok)
		}
	}
}

func TestCloseFocusedNested(t *testing.T) {
	l := New()
	l.NewTab(1)
	l.Split(1, Horizontal, 2)
	l.Split(2, Vertical, 3)
	l.Split(3, Horizontal, 4)
	mustNil(t, l.Focus(3))
	if got := shape(l.Tabs[0].Root); got != "H(1,V(2,H(3,4)))" {
		t.Fatalf("árvore %s", got)
	}
	l.Close(3)
	if got := shape(l.Tabs[0].Root); got != "H(1,V(2,4))" || l.Focused() != 4 {
		t.Fatalf("depois: %s foco %d", got, l.Focused())
	}
	for _, p := range []PaneID{4, 2} {
		if closed, err := l.Close(p); err != nil || closed {
			t.Fatalf("fechar %d: %v %v", p, closed, err)
		}
	}
	if got := shape(l.Tabs[0].Root); got != "1" || l.Focused() != 1 {
		t.Fatalf("sobrou %s foco %d", got, l.Focused())
	}
}

func TestZoomSyncAndTabs(t *testing.T) {
	l := New()
	l.NewTab(1)
	l.Split(1, Horizontal, 2)
	l.ToggleZoom()
	l.ToggleSync()
	if !l.Tabs[0].Zoomed || !l.Tabs[0].Sync {
		t.Fatal("zoom/sync")
	}
	l.NewTab(3)
	l.SelectTab(0)
	if l.Focused() != 2 {
		t.Fatalf("foco ao voltar para a aba 0: %d", l.Focused())
	}
	mustNil(t, l.Focus(3))
	if l.Active != 1 {
		t.Fatal("focar painel de outra aba ativa a aba")
	}
	l.Close(2) // fechar painel com zoom desfaz o zoom
	if l.Tabs[0].Zoomed {
		t.Fatal("zoom deveria sair")
	}
}

func TestSnapshotJSON(t *testing.T) {
	l := New()
	l.NewTab(1)
	l.Split(1, Horizontal, 2)
	b, _ := json.Marshal(l.Snapshot())
	s := string(b)
	for _, want := range []string{`"dir":0`, `"ratio":0.5`, `"pane":1`, `"pane":2`, `"focus":2`, `"active":0`} {
		if !strings.Contains(s, want) {
			t.Fatalf("faltou %s em %s", want, s)
		}
	}
}

// O divisor externo de H(H(1,2),3) é o split entre 1 e 3; o interno, entre 1 e 2.
func TestSetRatioBetweenPicksCommonSplit(t *testing.T) {
	l := New()
	l.NewTab(1)
	l.Split(1, Horizontal, 3)
	l.Split(1, Horizontal, 2)
	if got := shape(l.Tabs[0].Root); got != "H(H(1,2),3)" {
		t.Fatalf("árvore %s", got)
	}
	mustNil(t, l.SetRatioBetween(1, 3, 0.7))
	if r := l.Tabs[0].Root.Ratio; r != 0.7 {
		t.Fatalf("split externo = %v", r)
	}
	if r := l.Tabs[0].Root.A.Ratio; r != 0.5 {
		t.Fatalf("split interno mudou: %v", r)
	}
	mustNil(t, l.SetRatioBetween(1, 2, 0.95))
	if r := l.Tabs[0].Root.A.Ratio; r != 0.9 {
		t.Fatalf("split interno = %v", r)
	}
	if err := l.SetRatioBetween(1, 99, 0.5); err == nil {
		t.Fatal("painel inexistente")
	}
}
