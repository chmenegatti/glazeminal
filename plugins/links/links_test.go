package main

import (
	"reflect"
	"testing"
)

func TestFind(t *testing.T) {
	rules := []Rule{{Pattern: `PROJ-\d+`, URL: "https://j/browse/$0"}}
	got := Find(rules, []string{"veja PROJ-12 e PROJ-3"})
	want := []Link{{0, 5, 7, "https://j/browse/PROJ-12"}, {0, 15, 6, "https://j/browse/PROJ-3"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestFindColumnsInRunes(t *testing.T) {
	got := Find([]Rule{{Pattern: `PROJ-(\d+)`, URL: "https://j/$1"}}, []string{"x", "é PROJ-1"})
	if len(got) != 1 || got[0] != (Link{1, 2, 6, "https://j/1"}) {
		t.Fatalf("%v", got)
	}
}

func TestFindBadRuleAndNoRules(t *testing.T) {
	if got := Find([]Rule{{Pattern: `(`, URL: "x"}}, []string{"((("}); len(got) != 0 {
		t.Fatal(got)
	}
	if got := Find(nil, []string{"PROJ-1"}); len(got) != 0 {
		t.Fatal(got)
	}
}
