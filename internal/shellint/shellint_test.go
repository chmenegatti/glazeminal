package shellint

import (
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
		got, env := Inject(c, []string{"A=1"}, "/x", "k")
		if !reflect.DeepEqual(got, c) || !reflect.DeepEqual(env, []string{"A=1"}) {
			t.Fatal(c, got, env)
		}
	}
}

func TestInjectBashLogin(t *testing.T) {
	// login de verdade: modo POSIX lê só o $ENV, o script volta ao normal
	got, env := Inject([]string{"/bin/bash", "-l"}, []string{"ENV=/meu/env"}, "/x", "k")
	if !reflect.DeepEqual(got, []string{"/bin/bash", "--posix", "--login", "-i"}) ||
		!slices.Contains(env, "ENV=/x/bash/glazeminal.bash") || !slices.Contains(env, "GLAZEMINAL_BASH_ENV=/meu/env") {
		t.Fatal(got, env)
	}
	got, _ = Inject([]string{"bash"}, nil, "/x", "k")
	if !reflect.DeepEqual(got, []string{"bash", "--rcfile", "/x/bash/glazeminal.bash", "-i"}) {
		t.Fatal(got)
	}
}

func TestZshKeepsUserZdotdir(t *testing.T) {
	got, env := Inject([]string{"zsh", "-l"}, []string{"ZDOTDIR=/home/u/.zsh", "HOME=/home/u"}, "/x", "k")
	if !reflect.DeepEqual(got, []string{"zsh", "-l"}) || !slices.Contains(env, "ZDOTDIR=/x/zsh") ||
		!slices.Contains(env, "GLAZEMINAL_ZDOTDIR=/home/u/.zsh") || slices.Contains(env, "ZDOTDIR=/home/u/.zsh") {
		t.Fatal(got, env)
	}
	_, env = Inject([]string{"zsh"}, []string{"HOME=/home/u"}, "/x", "k")
	if !slices.Contains(env, "GLAZEMINAL_ZDOTDIR=/home/u") {
		t.Fatal(env)
	}
}

func TestInjectFishEnv(t *testing.T) {
	_, env := Inject([]string{"fish"}, []string{"XDG_DATA_DIRS=/a:/b"}, "/x", "k")
	if !slices.Contains(env, "XDG_DATA_DIRS=/x/fish:/a:/b") {
		t.Fatal(env)
	}
	_, env = Inject([]string{"fish"}, nil, "/x", "k")
	if !slices.Contains(env, "XDG_DATA_DIRS=/x/fish:/usr/local/share:/usr/share") {
		t.Fatal(env)
	}
}

// runShell sobe o shell injetado num PTY com HOME próprio, digita input e
// devolve a tela e os eventos até o shell sair.
func runShell(t *testing.T, cmd []string, home, input string) (*screen.Screen, []screen.Event) {
	t.Helper()
	scr, ev, _ := runShellRaw(t, cmd, home, input)
	return scr, ev
}

const testToken = "tok123"

// runShellRaw é runShell devolvendo também os bytes que o shell escreveu.
func runShellRaw(t *testing.T, cmd []string, home, input string) (*screen.Screen, []screen.Event, []byte) {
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
	c, env := Inject(cmd, env, dir, testToken)
	var mu sync.Mutex
	var raw []byte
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
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := f.Read(buf)
			if n > 0 {
				mu.Lock()
				raw = append(raw, buf[:n]...)
				mu.Unlock()
				scr.Write(buf[:n])
			}
			if err != nil {
				break
			}
		}
		close(done)
	}()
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
	return scr, append([]screen.Event(nil), ev...), raw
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
		got, _ := Inject(c, nil, "/x", "k")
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

// zsh -f, zsh -c, fish -c…: argumentos próprios, sem injeção (senão o
// ZDOTDIR/XDG_DATA_DIRS temporário vaza para os filhos).
func TestInjectZshFishWithArgsUnchanged(t *testing.T) {
	for _, c := range [][]string{{"zsh", "-f"}, {"zsh", "-c", "x"}, {"fish", "-c", "x"}, {"fish", "--no-config"}} {
		got, env := Inject(c, []string{"A=1"}, "/x", "k")
		if !reflect.DeepEqual(got, c) || !reflect.DeepEqual(env, []string{"A=1"}) {
			t.Fatal(c, got, env)
		}
	}
	for _, c := range [][]string{{"zsh", "-i"}, {"bash", "-i"}, {"fish", "-l"}} {
		if _, env := Inject(c, nil, "/x", "k"); !slices.Contains(env, "GLAZEMINAL_TOKEN=k") {
			t.Fatal(c, env)
		}
	}
}

// bash -l é login de verdade: shopt login_shell e .bash_logout.
func TestBashLoginIsRealLogin(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, ".bash_profile"), []byte("echo PERFIL-OK\n"), 0o644)
	os.WriteFile(filepath.Join(home, ".bash_logout"), []byte("touch \"$HOME/saiu\"\n"), 0o644)
	scr, ev := runShell(t, []string{"bash", "-l"}, home, "shopt -q login_shell && echo LOGIN-SIM\nshopt -qo posix || echo SEM-POSIX\nfalse\nexit\n")
	checkMarks(t, scr, ev)
	d := scr.Dump()
	for _, w := range []string{"PERFIL-OK", "LOGIN-SIM", "SEM-POSIX"} {
		if !strings.Contains(d, w) {
			t.Fatalf("falta %s\n%s", w, d)
		}
	}
	if _, err := os.Stat(filepath.Join(home, "saiu")); err != nil {
		t.Fatal(".bash_logout não rodou")
	}
}

// PS0 sem \\[ \\]: o readline não processa PS0, os bytes iam para a tela.
func TestBashPS0Clean(t *testing.T) {
	_, _, raw := runShellRaw(t, []string{"bash"}, t.TempDir(), "true\nexit\n")
	if strings.ContainsAny(string(raw), "\x01\x02") {
		t.Fatalf("%q", raw)
	}
}

// Primeiro prompt: a marca fica depois da saída dos precmd do usuário.
func TestZshFirstPromptAfterUserPrecmd(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, ".zshrc"), []byte("u() { echo USERPRE }\nprecmd_functions+=(u)\n"), 0o644)
	scr, _ := runShell(t, []string{"zsh"}, home, "true\nexit\n")
	for _, l := range strings.Split(scr.DumpPrompts(), "\n") {
		if strings.HasPrefix(l, "> ") && strings.Contains(l, "USERPRE") {
			t.Fatalf("marca na linha do precmd:\n%s", scr.DumpPrompts())
		}
	}
}

// C e D levam o token da sessão; a variável não fica no ambiente.
func TestMarksCarryTokenNotExported(t *testing.T) {
	for _, sh := range []string{"bash", "zsh"} {
		scr, ev := runShell(t, []string{sh}, t.TempDir(), "echo \"T=${GLAZEMINAL_TOKEN}X\"; env | grep -c GLAZEMINAL_\nexit\n")
		var st, en int
		for _, e := range ev {
			switch e := e.(type) {
			case screen.EvCommandStart:
				if e.Token != testToken {
					t.Fatalf("%s: start token %q", sh, e.Token)
				}
				st++
			case screen.EvCommandEnd:
				if e.Token != testToken {
					t.Fatalf("%s: end token %q", sh, e.Token)
				}
				en++
			}
		}
		if st == 0 || en == 0 || !strings.Contains(scr.Dump(), "T=X\n0") {
			t.Fatalf("%s: st=%d en=%d\n%s", sh, st, en, scr.Dump())
		}
	}
}

// PS0 do usuário terminando em barra (o vte.sh do Ubuntu termina em ESC \):
// a marca colada depois saía crua na tela ("e]133;C;glz=…").
func TestBashPS0AfterBackslash(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, ".bashrc"), []byte("PS0=$'\\e]666;x\\e\\\\'\n"), 0o644)
	scr, ev := runShell(t, []string{"bash"}, home, "true\nfalse\nexit\n")
	checkMarks(t, scr, ev)
	if strings.Contains(scr.Dump(), "133;C") {
		t.Fatalf("marca crua na tela\n%s", scr.Dump())
	}
}
