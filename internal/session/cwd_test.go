package session

import (
	"os"
	"testing"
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
