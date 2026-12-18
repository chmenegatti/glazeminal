//go:build wasip1

// Plugin de teste (não vai para o usuário): trava, dá erro e ecoa.
package main

import (
	"encoding/json"
	"strconv"
	"strings"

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
	case "panel":
		pdk.OutputString(`{"panel":{"kind":"json","sel":` + strconv.Quote(in.Selection) + `},"toast":"abriu"}`)
		return 0
	}
	out, _ := json.Marshal(map[string]string{"copy": in.Selection})
	pdk.Output(out)
	return 0
}

//go:wasmexport links
func links() int32 {
	// config n: n links de 1 coluna na linha 0 (teste de limites)
	if v, ok := pdk.GetConfig("n"); ok {
		n, _ := strconv.Atoi(v)
		var b strings.Builder
		b.WriteString(`{"links":[`)
		for i := range n {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(`{"row":0,"col":` + strconv.Itoa(i) + `,"len":1,"url":"https://x"}`)
		}
		b.WriteString(`]}`)
		pdk.OutputString(b.String())
		return 0
	}
	pdk.OutputString(`{"links":[{"row":0,"col":0,"len":3,"url":"javascript:x"},{"row":0,"col":4,"len":2,"url":"https://ok"}]}`)
	return 0
}

// echo2 devolve a entrada (glz.call); "loop" trava
//
//go:wasmexport echo2
func echo2() int32 {
	in := pdk.Input()
	if string(in) == "loop" {
		for {
		}
	}
	pdk.Output(in)
	return 0
}

func main() {}
