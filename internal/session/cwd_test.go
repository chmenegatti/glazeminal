package session

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func startQuiet(t *testing.T, script string) *Session {
	t.Helper()
	s, err := Start(Options{Cmd: []string{"sh", "-c", script}, Cols: 40, Rows: 5, Dir: "/", Out: func([]byte) {}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func TestCwdFromOSC7(t *testing.T) {
	host, _ := os.Hostname()
	s := startQuiet(t, `printf '\033]7;file://`+host+`/tmp\033\\'; sleep 2`)
	waitFor(t, "OSC 7", func() bool { return s.Cwd() == "/tmp" })
}

func TestCwdFromForeground(t *testing.T) {
	s := startQuiet(t, "cd /usr && sleep 2")
	waitFor(t, "cwd do sleep", func() bool { return s.Cwd() == "/usr" })
}

func TestCwdRemoteHostIgnored(t *testing.T) {
	s := startQuiet(t, `cd /usr; printf '\033]7;file://outro-host/tmp\033\\'; sleep 2`)
	waitFor(t, "cwd local", func() bool { return s.Cwd() == "/usr" })
}

func TestCwdFallsBackToDir(t *testing.T) {
	s := startQuiet(t, "true")
	<-s.Done()
	if got := s.Cwd(); got != "/" {
		t.Fatalf("depois do fim: %q", got)
	}
}

func TestControlsCarryPane(t *testing.T) {
	var mu sync.Mutex
	var ctls []string
	s, err := Start(Options{Cmd: []string{"sh", "-c", `printf '\033[?1000h\a'; sleep 2`}, Cols: 40, Rows: 5, Pane: 7,
		Out: func(b []byte) {
			if b[0] == 'C' {
				mu.Lock()
				ctls = append(ctls, string(b[1:]))
				mu.Unlock()
			}
		}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	has := func(sub string) bool {
		mu.Lock()
		defer mu.Unlock()
		for _, c := range ctls {
			if strings.Contains(c, sub) && strings.Contains(c, `"pane":7`) {
				return true
			}
		}
		return false
	}
	waitFor(t, "bell com pane", func() bool { return has(`"t":"bell"`) })
	waitFor(t, "modes com pane", func() bool { return has(`"mouse":true`) })
}

// Quem vê a mensagem de fim na tela pode apertar a tecla que fecha: nessa
// hora a sessão já tem que estar marcada como encerrada.
func TestExitedBeforeMessageShows(t *testing.T) {
	for range 30 {
		s := startQuiet(t, "exit 4")
		deadline := time.Now().Add(5 * time.Second)
		for !strings.Contains(s.Dump(), "código 4") { // sem dormir: a janela é curta
			if time.Now().After(deadline) {
				t.Fatal("timeout esperando a mensagem")
			}
		}
		if !s.Exited() {
			t.Fatal("mensagem na tela antes de Exited()")
		}
	}
}
