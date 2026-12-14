// Package fonts lista as famílias de fonte do sistema pelo fc-list.
package fonts

import (
	"context"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// List devolve as famílias monoespaçadas e todas, ordenadas. ok = false
// quando o fc-list falta ou falha (a tela usa texto livre).
func List(ctx context.Context) (mono, all []string, ok bool) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	m, err := exec.CommandContext(ctx, "fc-list", ":spacing=mono", "family").Output()
	if err != nil {
		return nil, nil, false
	}
	a, err := exec.CommandContext(ctx, "fc-list", ":", "family").Output()
	if err != nil {
		return nil, nil, false
	}
	return parse(string(m)), parse(string(a)), true
}

// parse lê a saída do fc-list: uma família por linha, com aliases
// localizados separados por vírgula (vale o primeiro); sem vazios nem
// duplicatas (sem diferenciar caixa), em ordem alfabética.
func parse(out string) []string {
	seen := map[string]bool{}
	fams := []string{}
	for _, line := range strings.Split(out, "\n") {
		name, _, _ := strings.Cut(line, ",")
		name = strings.TrimSpace(strings.ReplaceAll(name, `\-`, "-"))
		k := strings.ToLower(name)
		if name == "" || seen[k] {
			continue
		}
		seen[k] = true
		fams = append(fams, name)
	}
	sort.Slice(fams, func(i, j int) bool { return strings.ToLower(fams[i]) < strings.ToLower(fams[j]) })
	return fams
}
