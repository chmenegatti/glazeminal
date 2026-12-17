//go:build wasip1

package main

import (
	"encoding/json"

	"github.com/extism/go-pdk"
)

//go:wasmexport links
func links() int32 {
	var in struct {
		Rows []string `json:"rows"`
	}
	if err := json.Unmarshal(pdk.Input(), &in); err != nil {
		pdk.SetError(err)
		return 1
	}
	var rules []Rule
	if s, ok := pdk.GetConfig("rules"); ok {
		if err := json.Unmarshal([]byte(s), &rules); err != nil {
			pdk.SetErrorString("rules: " + err.Error())
			return 1
		}
	}
	out, _ := json.Marshal(map[string]any{"links": Find(rules, in.Rows)})
	pdk.Output(out)
	return 0
}

func main() {}
