package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// DefaultAPI lista as releases do Glazeminal (repo público, sem token).
const DefaultAPI = "https://api.github.com/repos/chmenegatti/glazeminal/releases?per_page=20"

// Checker consulta as releases. API vazia = DefaultAPI; Client nil = um
// cliente com timeout de 10 s. Current é a versão em uso.
type Checker struct {
	API     string
	Current string
	Client  *http.Client
}

// Check consulta o GitHub e compara com a versão em uso. Versão de
// desenvolvimento não consulta; qualquer falha vira StateError (o motivo
// vai para o log).
func (c Checker) Check(ctx context.Context) Result {
	if _, ok := ParseVersion(c.Current); !ok {
		return Result{State: StateDev}
	}
	rels, err := c.fetch(ctx)
	if err != nil {
		log.Printf("glazeminal: verificar atualizações: %v", err)
		return Result{State: StateError, Error: ErrText}
	}
	return Pick(c.Current, rels)
}

func (c Checker) fetch(ctx context.Context) ([]Release, error) {
	api, client := c.API, c.Client
	if api == "" {
		api = DefaultAPI
	}
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "glazeminal/"+c.Current)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %s", resp.Status)
	}
	var rels []Release
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&rels); err != nil {
		return nil, err
	}
	return rels, nil
}

// OK diz se a consulta deu resposta (latest ou available).
func (r Result) OK() bool { return r.State == StateLatest || r.State == StateAvailable }
