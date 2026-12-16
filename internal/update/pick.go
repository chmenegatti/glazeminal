package update

import "strings"

// Estados de um Result.
const (
	StateLatest    = "latest"    // está na mais recente
	StateAvailable = "available" // há versão nova
	StateError     = "error"     // não deu para consultar
	StateDev       = "dev"       // versão de desenvolvimento: não consulta
	StateChecking  = "checking"  // consulta em andamento (só na tela)
)

// ErrText é o que a tela mostra quando a consulta falha.
const ErrText = "Não foi possível verificar agora."

// maxNotes é o tamanho máximo, em runas, das notas da release.
const maxNotes = 600

// Release é o que interessa de uma release da API do GitHub.
type Release struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	HTMLURL    string `json:"html_url"`
	Body       string `json:"body"`
}

// Result é o resultado de uma verificação.
type Result struct {
	State   string `json:"state"`
	Version string `json:"version,omitempty"`
	URL     string `json:"url,omitempty"`
	Notes   string `json:"notes,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Pick escolhe, entre rels, a maior versão acima de current. Pré-releases
// só contam se current também for pré-release; drafts e tags que não são
// semver são ignorados.
func Pick(current string, rels []Release) Result {
	cur, ok := ParseVersion(current)
	if !ok {
		return Result{State: StateDev}
	}
	var best *Release
	var bestV Version
	for i := range rels {
		r := &rels[i]
		v, ok := ParseVersion(r.Tag)
		if !ok || r.Draft || (!cur.IsPre() && (r.Prerelease || v.IsPre())) {
			continue
		}
		if best == nil || v.Compare(bestV) > 0 {
			best, bestV = r, v
		}
	}
	if best == nil || bestV.Compare(cur) <= 0 {
		return Result{State: StateLatest}
	}
	return Result{
		State: StateAvailable, Version: strings.TrimPrefix(best.Tag, "v"),
		URL: best.HTMLURL, Notes: notesText(best.Body),
	}
}

// notesText é o corpo da release em texto, até maxNotes runas.
func notesText(body string) string {
	s := strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
	r := []rune(s)
	if len(r) > maxNotes {
		return string(r[:maxNotes]) + "…"
	}
	return s
}
