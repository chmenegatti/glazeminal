// Plugin links: padrões configuráveis na saída viram links clicáveis.
package main

import (
	"regexp"
	"unicode/utf8"
)

// Rule é uma regra da config: regex Go e URL com $0, $1… do casamento.
type Rule struct {
	Pattern string `json:"pattern"`
	URL     string `json:"url"`
}

// Link é um trecho da tela, em colunas (runas) da linha row.
type Link struct {
	Row int    `json:"row"`
	Col int    `json:"col"`
	Len int    `json:"len"`
	URL string `json:"url"`
}

// Find acha os trechos das regras nas linhas; regra com regex inválida é
// ignorada.
func Find(rules []Rule, rows []string) []Link {
	var out []Link
	for _, r := range rules {
		re, err := regexp.Compile(r.Pattern)
		if err != nil || r.URL == "" {
			continue
		}
		for y, row := range rows {
			for _, m := range re.FindAllStringSubmatchIndex(row, -1) {
				if m[1] <= m[0] {
					continue
				}
				url := string(re.ExpandString(nil, r.URL, row, m))
				col := utf8.RuneCountInString(row[:m[0]])
				out = append(out, Link{Row: y, Col: col, Len: utf8.RuneCountInString(row[m[0]:m[1]]), URL: url})
			}
		}
	}
	return out
}
