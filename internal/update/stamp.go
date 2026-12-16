package update

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const stampFile = "update.json"

type stamp struct {
	CheckedAt time.Time `json:"checked_at"`
}

// LastCheck é o horário da última consulta bem-sucedida guardado em dir;
// ok falso se o arquivo falta ou não se lê.
func LastCheck(dir string) (time.Time, bool) {
	b, err := os.ReadFile(filepath.Join(dir, stampFile))
	if err != nil {
		return time.Time{}, false
	}
	var s stamp
	if json.Unmarshal(b, &s) != nil || s.CheckedAt.IsZero() {
		return time.Time{}, false
	}
	return s.CheckedAt, true
}

// SaveCheck grava t em dir/update.json de forma atômica (temporário +
// rename), para outra janela nunca ler o arquivo pela metade.
func SaveCheck(dir string, t time.Time) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(stamp{CheckedAt: t.UTC()})
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, stampFile+".tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, stampFile))
}

// Due diz se já é hora de consultar de novo: nunca consultou, ou faz 24 h.
func Due(last time.Time, ok bool, now time.Time) bool {
	return !ok || now.Sub(last) >= 24*time.Hour
}
