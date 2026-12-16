package app

import (
	"context"
	"log"
	"time"

	"github.com/chmenegatti/glazeminal/internal/config"
	"github.com/chmenegatti/glazeminal/internal/update"
)

// checkFunc é a consulta do botão do Sobre e da automática: grava o horário
// quando dá certo, mas só na janela dona da sessão (as outras não gravam
// update.json).
func checkFunc(c update.Checker, stateDir string, owner bool, now func() time.Time) func(context.Context) update.Result {
	return func(ctx context.Context) update.Result {
		r := c.Check(ctx)
		if owner && r.OK() {
			if err := update.SaveCheck(stateDir, now()); err != nil {
				log.Printf("glazeminal: gravar horário da verificação: %v", err)
			}
		}
		return r
	}
}

// autoCheckOn diz se a verificação ao abrir roda com a config lida na
// partida. Config com erro não consulta: quem desligou check_updates e errou
// outra linha não pode acabar falando com o GitHub.
func autoCheckOn(l config.Loaded, err error) bool {
	return err == nil && l.Config.CheckUpdates
}

// autoCheck é a verificação ao abrir: com a opção ligada, só na janela dona
// da sessão e no máximo uma vez por dia. Versão nova vai à tela com aviso;
// erro fica só no log.
func autoCheck(ctx context.Context, on, owner bool, stateDir string, check func(context.Context) update.Result,
	now func() time.Time, publish func(update.Result, bool)) {
	if !on || !owner {
		return
	}
	last, ok := update.LastCheck(stateDir)
	if !update.Due(last, ok, now()) {
		return
	}
	r := check(ctx)
	switch r.State {
	case update.StateAvailable:
		publish(r, true)
	case update.StateLatest:
		publish(r, false)
	}
}
