package main

import (
	"encoding/json"
	"testing"
)

func TestCommand(t *testing.T) {
	out := func(id, sel string) string {
		t.Helper()
		v, err := Command(id, sel)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		b, _ := json.Marshal(v)
		return string(b)
	}
	if got := out("save", "  kubectl get pods -n prod\n\n"); got != `{"panel":{"mode":"new","cmd":"kubectl get pods -n prod"}}` {
		t.Fatal(got)
	}
	if _, err := Command("save", " \n "); err == nil || err.Error() != "selecione um texto antes" {
		t.Fatal(err)
	}
	if _, err := Command("open", "a"); err == nil { // abrir é o item de painel da paleta
		t.Fatal("comando desconhecido aceito")
	}
	if _, err := Command("x", "a"); err == nil {
		t.Fatal("comando desconhecido aceito")
	}
}
