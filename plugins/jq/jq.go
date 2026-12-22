// Plugin jq: filtros jq (gojq) sobre o JSON da seleção. Run é a lógica
// (testada fora do WASM); main.go exporta run para o painel.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/itchyny/gojq"
)

// Request é a entrada do export run (do painel).
type Request struct {
	Filter  string `json:"filter"`
	Input   string `json:"input"`
	Slurp   bool   `json:"slurp"`
	Raw     bool   `json:"raw"`
	Compact bool   `json:"compact"`
}

// Response é a saída: o texto como o jq imprimiria, ou o erro.
type Response struct {
	OK        bool   `json:"ok"`
	Out       string `json:"out,omitempty"`
	Error     string `json:"error,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

// Limites: a saída vai ao painel numa mensagem (até 1 MiB); o prazo do
// guest fica abaixo do prazo do terminal (2 s), que desligaria o plugin.
const (
	MaxOut     = 1 << 20
	MaxResults = 10000
	Deadline   = 1500 * time.Millisecond
)

// Run aplica o filtro às entradas (vários JSON seguidos, como no jq; com
// Slurp, viram uma lista). Saída: 2 espaços de indentação (ou compacta),
// texto cru com Raw, números inteiros sem perder dígitos.
func Run(ctx context.Context, r Request) Response {
	f := strings.TrimSpace(r.Filter)
	if f == "" {
		f = "."
	}
	q, err := gojq.Parse(f)
	if err != nil {
		return Response{Error: "filtro: " + err.Error()}
	}
	code, err := gojq.Compile(q)
	if err != nil {
		return Response{Error: "filtro: " + err.Error()}
	}
	inputs, err := decode(r.Input)
	if err != nil {
		return Response{Error: "entrada: " + err.Error()}
	}
	if r.Slurp {
		inputs = []any{inputs}
	}
	var out bytes.Buffer
	n := 0
	for _, in := range inputs {
		it := code.RunWithContext(ctx, in)
		for {
			if ctx.Err() != nil {
				return Response{Error: "filtro: passou do tempo (1,5 s)"}
			}
			v, ok := it.Next()
			if !ok {
				break
			}
			if e, ok := v.(error); ok {
				var halt *gojq.HaltError
				if errors.As(e, &halt) && halt.Value() == nil {
					break
				}
				if ctx.Err() != nil {
					return Response{Error: "filtro: passou do tempo (1,5 s)"}
				}
				return Response{Error: "erro: " + e.Error()}
			}
			if n++; n > MaxResults {
				return Response{OK: true, Out: out.String(), Truncated: true}
			}
			if err := write(&out, v, r); err != nil {
				return Response{Error: "erro: " + err.Error()}
			}
			if out.Len() > MaxOut {
				return Response{OK: true, Out: cut(out.String()), Truncated: true}
			}
		}
	}
	return Response{OK: true, Out: out.String()}
}

// decode lê vários JSON seguidos (números como json.Number: o gojq os
// guarda inteiros, sem passar por float64).
func decode(s string) ([]any, error) {
	d := json.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	var out []any
	for {
		var v any
		err := d.Decode(&v)
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
}

func write(w *bytes.Buffer, v any, r Request) error {
	if s, ok := v.(string); ok && r.Raw {
		w.WriteString(s)
		w.WriteByte('\n')
		return nil
	}
	b, err := gojq.Marshal(v) // compacto, sem escapar HTML, como o jq
	if err != nil {
		return err
	}
	if r.Compact {
		w.Write(b)
	} else if err := json.Indent(w, b, "", "  "); err != nil {
		return fmt.Errorf("saída: %v", err)
	}
	w.WriteByte('\n')
	return nil
}

// cut corta em MaxOut sem partir um caractere UTF-8.
func cut(s string) string {
	if len(s) <= MaxOut {
		return s
	}
	s = s[:MaxOut]
	for len(s) > 0 && s[len(s)-1]&0xC0 == 0x80 {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] >= 0xC0 {
		s = s[:len(s)-1]
	}
	return s
}
