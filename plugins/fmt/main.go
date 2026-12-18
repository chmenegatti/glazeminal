//go:build wasip1

package main

import (
	"encoding/json"
	"time"

	"github.com/extism/go-pdk"
)

//go:wasmexport command
func command() int32 {
	var in struct {
		ID        string `json:"id"`
		Selection string `json:"selection"`
	}
	if err := json.Unmarshal(pdk.Input(), &in); err != nil {
		pdk.SetError(err)
		return 1
	}
	if in.ID == "json-view" || in.ID == "jwt-view" { // abre o painel
		v, err := View(in.ID, in.Selection)
		if err != nil {
			pdk.SetError(err)
			return 1
		}
		out, _ := json.Marshal(map[string]any{"panel": v})
		pdk.Output(out)
		return 0
	}
	c, toast, err := Run(in.ID, in.Selection, time.Now(), time.Local)
	if err != nil {
		pdk.SetError(err)
		return 1
	}
	out, _ := json.Marshal(map[string]string{"copy": c, "toast": toast})
	pdk.Output(out)
	return 0
}

func main() {}
