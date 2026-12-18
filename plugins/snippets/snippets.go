// Plugin snippets: comandos salvos num painel; um clique cola no prompt.
// O WASM só abre o painel; a lista e os dados ficam no JS (glz.storage).
package main

import (
	"errors"
	"fmt"
	"strings"
)

type panel struct {
	Mode string `json:"mode"`
	Cmd  string `json:"cmd,omitempty"`
}

// Command responde ao comando da paleta save: abre o formulário com a
// seleção. Abrir a lista é o item do painel ("Snippets — snippets").
func Command(id, sel string) (any, error) {
	switch id {
	case "save":
		sel = strings.TrimSpace(sel)
		if sel == "" {
			return nil, errors.New("selecione um texto antes")
		}
		return map[string]panel{"panel": {Mode: "new", Cmd: sel}}, nil
	}
	return nil, fmt.Errorf("comando desconhecido: %s", id)
}
