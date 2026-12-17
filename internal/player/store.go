package player

import (
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"

	"github.com/chmenegatti/glazeminal/internal/radio"
)

// Saved é o que o player guarda entre aberturas (dados, não preferências
// escritas à mão: por isso fora do config.toml).
type Saved struct {
	Favorites []radio.Station `json:"favorites"`
	Last      *radio.Station  `json:"last,omitempty"`
	Volume    float64         `json:"volume"`
	X         *float64        `json:"x,omitempty"`
	Y         *float64        `json:"y,omitempty"`
	Collapsed bool            `json:"collapsed"`
	Drawer    bool            `json:"drawer"`
	Shuffle   bool            `json:"shuffle"`
	Repeat    string          `json:"repeat"`
	VideoSize string          `json:"videoSize"` // 1x | 2x | fill | custom
	VideoW    float64         `json:"videoW,omitempty"`
	VideoH    float64         `json:"videoH,omitempty"`
}

func defaults() Saved { return Saved{Volume: 0.8, Repeat: "off", VideoSize: "1x"} }

// Store é o player.json. Cada janela é um processo: Update relê o arquivo
// sob trava e aplica só a mudança, para uma janela não apagar as favoritas
// da outra.
type Store struct{ Path string }

// Load lê o estado; arquivo ausente ou quebrado dá o padrão.
func (s Store) Load() Saved {
	v := defaults()
	if s.Path == "" {
		return v
	}
	b, err := os.ReadFile(s.Path)
	if err != nil {
		return v
	}
	if json.Unmarshal(b, &v) != nil {
		return defaults()
	}
	if v.Repeat != "all" && v.Repeat != "one" {
		v.Repeat = "off"
	}
	v.Volume = min(max(v.Volume, 0), 1)
	return v
}

// Update relê, aplica fn e grava (arquivo temporário + rename), com trava
// exclusiva em player.json.lock entre processos.
func (s Store) Update(fn func(*Saved)) error {
	if s.Path == "" {
		v := defaults()
		fn(&v)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	lf, err := os.OpenFile(s.Path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lf.Close()
	if err := syscall.Flock(int(lf.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(lf.Fd()), syscall.LOCK_UN)
	v := s.Load()
	fn(&v)
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.Path), ".player-*.json")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), s.Path)
}
