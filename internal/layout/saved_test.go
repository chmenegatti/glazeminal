package layout

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

// savedShape tira os IDs do snapshot para comparar só a forma.
func savedShape(s Snapshot) any {
	var node func(n NodeSnap, ids map[PaneID]int) any
	node = func(n NodeSnap, ids map[PaneID]int) any {
		if n.A == nil {
			ids[n.Pane] = len(ids)
			return "leaf"
		}
		return []any{n.Dir, n.Ratio, node(*n.A, ids), node(*n.B, ids)}
	}
	var out []any
	for _, t := range s.Tabs {
		ids := map[PaneID]int{}
		out = append(out, []any{node(t.Root, ids), ids[t.Focus], t.Zoomed, t.Sync})
	}
	return []any{out, s.Active}
}

func starter(cwds *[]string) func(string) (PaneID, error) {
	next := PaneID(100)
	return func(cwd string) (PaneID, error) {
		*cwds = append(*cwds, cwd)
		next++
		return next, nil
	}
}

func TestSaveRestoreRoundTrip(t *testing.T) {
	l := New()
	l.NewTab(1)
	l.NewTab(2)
	l.Split(2, Vertical, 3)
	l.Split(3, Horizontal, 4)
	l.SetRatio(2, Vertical, 0.3)
	l.Focus(4)
	l.ToggleZoom()
	l.ToggleSync()
	cwd := map[PaneID]string{1: "/a", 2: "/b", 3: "/c", 4: "/d"}
	saved := l.Save(func(p PaneID) string { return cwd[p] })
	b, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	var back Saved
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	var cwds []string
	r, err := Restore(back, starter(&cwds))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cwds, []string{"/a", "/b", "/c", "/d"}) {
		t.Fatalf("cwds = %v", cwds)
	}
	if got, want := savedShape(r.Snapshot()), savedShape(l.Snapshot()); !reflect.DeepEqual(got, want) {
		t.Fatalf("forma:\n%v\nwant\n%v", got, want)
	}
	if back.Version != SavedVersion {
		t.Fatalf("versão = %d", back.Version)
	}
}

func leaves(n int) SavedNode {
	if n == 1 {
		return SavedNode{Cwd: "/"}
	}
	a, b := leaves(n/2), leaves(n-n/2)
	return SavedNode{Dir: Vertical, Ratio: 0.5, A: &a, B: &b}
}

func TestRestoreRejects(t *testing.T) {
	one := SavedTab{Root: SavedNode{Cwd: "/"}}
	half := SavedNode{Dir: Horizontal, Ratio: 0.5, A: &SavedNode{Cwd: "/"}}
	many := []SavedTab{{Root: leaves(20)}, {Root: leaves(13)}}
	cases := map[string]Saved{
		"versão 2":    {Version: 2, Tabs: []SavedTab{one}},
		"sem abas":    {Version: 1},
		"split sem B": {Version: 1, Tabs: []SavedTab{{Root: half}}},
		"33 folhas":   {Version: 1, Tabs: many},
	}
	for name, s := range cases {
		called := false
		_, err := Restore(s, func(string) (PaneID, error) { called = true; return 1, nil })
		if !errors.Is(err, ErrBadSaved) || called {
			t.Errorf("%s: err=%v, start chamado=%v", name, err, called)
		}
	}
	if _, err := Restore(Saved{Version: 1, Tabs: []SavedTab{{Root: leaves(32)}}}, starter(new([]string))); err != nil {
		t.Fatalf("32 folhas deveria passar: %v", err)
	}
}

func TestRestoreClamps(t *testing.T) {
	a, b := SavedNode{Cwd: "/a"}, SavedNode{Cwd: "/b"}
	s := Saved{Version: 1, Active: 7, Tabs: []SavedTab{{Root: SavedNode{Dir: Horizontal, Ratio: 5, A: &a, B: &b}, Focus: 99}}}
	r, err := Restore(s, starter(new([]string)))
	if err != nil {
		t.Fatal(err)
	}
	snap := r.Snapshot()
	if snap.Active != 0 || snap.Tabs[0].Root.Ratio != 0.9 || snap.Tabs[0].Focus != snap.Tabs[0].Root.A.Pane {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestRestoreStartError(t *testing.T) {
	boom := errors.New("pty")
	n := 0
	_, err := Restore(Saved{Version: 1, Tabs: []SavedTab{{Root: leaves(3)}}}, func(string) (PaneID, error) {
		n++
		if n == 2 {
			return 0, boom
		}
		return PaneID(n), nil
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
}
