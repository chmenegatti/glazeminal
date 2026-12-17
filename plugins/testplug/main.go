//go:build wasip1

// Plugin de teste (não vai para o usuário): trava, dá erro e ecoa.
package main

import (
	"encoding/json"

	"github.com/extism/go-pdk"
)

//go:wasmexport command
func command() int32 {
	var in struct {
		ID        string `json:"id"`
		Selection string `json:"selection"`
	}
	json.Unmarshal(pdk.Input(), &in)
	switch in.ID {
	case "loop":
		n := 0
		for {
			n++
		}
	case "boom":
		pdk.SetErrorString("deu ruim")
		return 1
	}
	out, _ := json.Marshal(map[string]string{"copy": in.Selection})
	pdk.Output(out)
	return 0
}

//go:wasmexport links
func links() int32 {
	pdk.OutputString(`{"links":[{"row":0,"col":0,"len":3,"url":"javascript:x"},{"row":0,"col":4,"len":2,"url":"https://ok"}]}`)
	return 0
}

func main() {}
