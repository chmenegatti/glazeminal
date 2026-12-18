//go:build wasip1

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
	if err := json.Unmarshal(pdk.Input(), &in); err != nil {
		pdk.SetError(err)
		return 1
	}
	v, err := Command(in.ID, in.Selection)
	if err != nil {
		pdk.SetError(err)
		return 1
	}
	out, _ := json.Marshal(v)
	pdk.Output(out)
	return 0
}

func main() {}
