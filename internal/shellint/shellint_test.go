package shellint

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chmenegatti/glazeminal/internal/screen"
	"github.com/creack/pty"
)

func TestInjectUnknownShellUnchanged(t *testing.T) {
	for _, c := range [][]string{{"/bin/sh", "-l"}, {"dash"}, {"nu"}, {}} {
		got, env := Inject(c, []string{"A=1"}, "/x")
		if !reflect.DeepEqual(got, c) || !reflect.DeepEqual(env, []string{"A=1"}) {
			t.Fatal(c, got, env)
		}
	}
}

func TestInjectBashLogin(t *testing.T) {
	got, env := Inject([]string{"/bin/bash", "-l"}, nil, "/x")
	if !reflect.DeepEqual(got, []string{"/bin/bash", "--rcfile", "/x/bash/glazeminal.bash", "-i"}) ||
		!slices.Contains(env, "GLAZEMINAL_BASH_LOGIN=1") {
		t.Fatal(got, env)
	}
	_, env = Inject([]string{"bash"}, nil, "/x")
	if slices.Contains(env, "GLAZEMINAL_BASH_LOGIN=1") {
		t.Fatal("sem -l não é login")
	}
}

func TestZshKeepsUserZdotdir(t *testing.T) {
	got, env := Inject([]string{"zsh", "-l"}, []string{"ZDOTDIR=/home/u/.zsh", "HOME=/home/u"}, "/x")
	if !reflect.DeepEqual(got, []string{"zsh", "-l"}) || !slices.Contains(env, "ZDOTDIR=/x/zsh") ||
		!slices.Contains(env, "GLAZEMINAL_ZDOTDIR=/home/u/.zsh") || slices.Contains(env, "ZDOTDIR=/home/u/.zsh") {
		t.Fatal(got, env)
	}
	_, env = Inject([]string{"zsh"}, []string{"HOME=/home/u"}, "/x")
	if !slices.Contains(env, "GLAZEMINAL_ZDOTDIR=/home/u") {
		t.Fatal(env)
	}
}

func TestInjectFishEnv(t *testing.T) {
	_, env := Inject([]string{"fish"}, []string{"XDG_DATA_DIRS=/a:/b"}, "/x")
	if !slices.Contains(env, "XDG_DATA_DIRS=/x/fish:/a:/b") {
		t.Fatal(env)
	}
	_, env = Inject([]string{"fish"}, nil, "/x")
	if !slices.Contains(env, "XDG_DATA_DIRS=/x/fish:/usr/local/share:/usr/share") {
		t.Fatal(env)
	}
}

// runShell sobe o shell injetado num PTY com HOME próprio, digita input e
// devolve a tela e os eventos até o shell sair.
func runShell(t *testing.T, cmd []string, home, input string) (*screen.Screen, []screen.Event) {
	t.Helper()
	path, err := exec.LookPath(cmd[0])
	if err != nil {
		t.Skipf("%s não instalado", cmd[0])
	}
	cmd[0] = path
	dir := t.TempDir()
	if err := Install(dir); err != nil {
		t.Fatal(err)
	}
	env := []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "TERM=xterm-256color", "HOSTNAME=maquina", "LANG=C.UTF-8"}
	c, env := Inject(cmd, env, dir)
	var mu sync.Mutex
	var ev []screen.Event
	scr := screen.New(80, 24, screen.Options{Scrollback: 1000, Event: func(e screen.Event) {
		mu.Lock()
		ev = append(ev, e)
		mu.Unlock()
	}})
	p := exec.Command(c[0], c[1:]...)
	p.Env, p.Dir = env, home
	f, err := pty.StartWithSize(p, &pty.Winsize{Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	done := make(chan struct{})
	go func() { io.Copy(scr, f); close(done) }()
	time.Sleep(300 * time.Millisecond) // primeiro prompt
	for _, line := range strings.SplitAfter(input, "\n") {
		f.Write([]byte(line))
		time.Sleep(150 * time.Millisecond)
	}
	exited := make(chan struct{})
	go func() { p.Wait(); close(exited) }()
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		p.Process.Kill()
		t.Fatalf("shell não saiu; tela:\n%s", scr.Dump())
	}
	f.Close()
	<-done
	mu.Lock()
	defer mu.Unlock()
	return scr, append([]screen.Event(nil), ev...)
}

func checkMarks(t *testing.T, scr *screen.Screen, ev []screen.Event) {
	t.Helper()
	var starts int
	var exits []int
	for _, e := range ev {
		switch e := e.(type) {
		case screen.EvCommandStart:
			starts++
		case screen.EvCommandEnd:
			exits = append(exits, e.Exit)
		}
	}
	if starts < 2 || !slices.Contains(exits, 0) || !slices.Contains(exits, 1) {
		t.Fatalf("starts=%d exits=%v\n%s", starts, exits, scr.Dump())
	}
	if n := scr.PromptCount(); n < 2 {
		t.Fatalf("%d prompts marcados\n%s", n, scr.Dump())
	}
	cwd := false
	for _, e := range ev {
		if c, ok := e.(screen.EvCwd); ok && c.Path != "" {
			cwd = true
		}
	}
	if !cwd {
		t.Fatal("sem OSC 7")
	}
}

func TestBashEmitsMarks(t *testing.T) {
	home := t.TempDir()
	scr, ev := runShell(t, []string{"bash", "-l"}, home, "true\nfalse\nexit\n")
	checkMarks(t, scr, ev)
}

func TestBashKeepsUserPromptCommand(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, ".bashrc"), []byte("PROMPT_COMMAND='echo MEU-PROMPT;'\n"), 0o644)
	scr, ev := runShell(t, []string{"bash"}, home, "true\nfalse\nexit\n")
	checkMarks(t, scr, ev)
	if !strings.Contains(scr.Dump(), "MEU-PROMPT") {
		t.Fatalf("PROMPT_COMMAND do usuário sumiu\n%s", scr.Dump())
	}
}

func TestZshEmitsMarks(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, ".zshrc"), []byte("echo ZSHRC-LIDO\nprecmd() { print -n '' }\n"), 0o644)
	scr, ev := runShell(t, []string{"zsh", "-l"}, home, "true\nfalse\nexit\n")
	checkMarks(t, scr, ev)
	if !strings.Contains(scr.Dump(), "ZSHRC-LIDO") {
		t.Fatalf(".zshrc do usuário não foi lido\n%s", scr.Dump())
	}
}

func TestZshUserZdotdirFromZshenv(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, ".config/zsh"), 0o755)
	os.WriteFile(filepath.Join(home, ".zshenv"), []byte("ZDOTDIR=$HOME/.config/zsh\n"), 0o644)
	os.WriteFile(filepath.Join(home, ".config/zsh/.zshrc"), []byte("echo ZDOT-LIDO\n"), 0o644)
	scr, ev := runShell(t, []string{"zsh"}, home, "true\nfalse\nexit\n")
	checkMarks(t, scr, ev)
	if !strings.Contains(scr.Dump(), "ZDOT-LIDO") {
		t.Fatalf(".zshrc do ZDOTDIR do usuário não foi lido\n%s", scr.Dump())
	}
}

func TestFishEmitsMarks(t *testing.T) {
	home := t.TempDir()
	scr, ev := runShell(t, []string{"fish"}, home, "true\nfalse\nexit\n")
	checkMarks(t, scr, ev)
}

// bash com argumentos próprios (-c, --norc, -il…) roda como veio.
func TestInjectBashWithArgsUnchanged(t *testing.T) {
	for _, c := range [][]string{{"bash", "-c", "tmux new -A"}, {"bash", "--norc"}, {"bash", "-il"}} {
		got, _ := Inject(c, nil, "/x")
		if !reflect.DeepEqual(got, c) {
			t.Fatalf("%v → %v", c, got)
		}
	}
}

// PROMPT_COMMAND do usuário terminando em comentário ou & não quebra.
func TestBashPromptCommandOddEndings(t *testing.T) {
	for _, pc := range []string{"echo MEU-PROMPT # comentário", "echo MEU-PROMPT; true &"} {
		home := t.TempDir()
		os.WriteFile(filepath.Join(home, ".bashrc"), []byte("PROMPT_COMMAND='"+pc+"'\n"), 0o644)
		scr, ev := runShell(t, []string{"bash"}, home, "true\nfalse\nexit\n")
		checkMarks(t, scr, ev)
		if d := scr.Dump(); !strings.Contains(d, "MEU-PROMPT") || strings.Contains(d, "syntax error") || strings.Contains(d, "erro de sintaxe") {
			t.Fatalf("%q:\n%s", pc, d)
		}
	}
}

// OSC 7 com caracteres especiais no caminho chega intacto.
func TestOSC7SpecialPath(t *testing.T) {
	for _, sh := range []string{"bash", "zsh"} {
		home := t.TempDir()
		odd := filepath.Join(home, "a#b%41 c ç")
		os.Mkdir(odd, 0o755)
		scr, ev := runShell(t, []string{sh}, home, "cd '"+odd+"'\ntrue\nfalse\nexit\n")
		found := false
		for _, e := range ev {
			if c, ok := e.(screen.EvCwd); ok && c.Path == odd {
				found = true
			}
		}
		if !found {
			var got []string
			for _, e := range ev {
				if c, ok := e.(screen.EvCwd); ok {
					got = append(got, c.Path)
				}
			}
			t.Fatalf("%s: cwd %q não chegou; veio %q\n%s", sh, odd, got, scr.Dump())
		}
	}
}
