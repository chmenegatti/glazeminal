//go:build wasip1

package main

import (
	"context"
	"encoding/json"

	"github.com/extism/go-pdk"
)

// run: entrada Request em JSON, saída Response em JSON (o erro do filtro
// vai dentro da resposta, não como erro do plugin)
//
//go:wasmexport run
func run() int32 {
	var r Request
	if err := json.Unmarshal(pdk.Input(), &r); err != nil {
		pdk.SetError(err)
		return 1
	}
	out, _ := json.Marshal(Run(withClock(context.Background(), Deadline), r))
	pdk.Output(out)
	return 0
}

// command só existe para o terminal aquecer o runtime ao carregar o
// plugin (o jq não tem comandos na paleta)
//
//go:wasmexport command
func command() int32 {
	pdk.OutputString("{}")
	return 0
}

func main() {}
