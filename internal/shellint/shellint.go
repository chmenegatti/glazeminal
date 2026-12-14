// Package shellint injeta a shell integration (OSC 133 e OSC 7) em bash,
// zsh e fish sem mexer nos arquivos do usuário.
package shellint

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

//go:embed all:scripts
var scripts embed.FS

// Install grava os scripts embutidos em dir (bash/, zsh/, fish/).
func Install(dir string) error {
	return fs.WalkDir(scripts, "scripts", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dst := filepath.Join(dir, strings.TrimPrefix(p, "scripts"))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := scripts.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
}

// Inject devolve o comando e o ambiente com a integração ligada para o
// shell de cmd (pelo nome do executável). Outros shells, e shells com
// argumentos além de -l/--login/-i (-c, -f, --norc…), voltam iguais.
// dir é onde Install gravou os scripts; token vai nas marcas de comando
// (GLAZEMINAL_TOKEN, que os scripts tiram do ambiente).
func Inject(cmd, env []string, dir, token string) ([]string, []string) {
	if len(cmd) == 0 {
		return cmd, env
	}
	login := false
	for _, a := range cmd[1:] {
		switch a {
		case "-l", "--login":
			login = true
		case "-i":
		default:
			return cmd, env
		}
	}
	name := filepath.Base(cmd[0])
	if name != "bash" && name != "zsh" && name != "fish" {
		return cmd, env
	}
	env = setEnv(slices.Clone(env), "GLAZEMINAL_TOKEN", token)
	switch name {
	case "bash":
		script := filepath.Join(dir, "bash", "glazeminal.bash")
		if !login {
			return []string{cmd[0], "--rcfile", script, "-i"}, env
		}
		// login de verdade: no modo POSIX o bash lê só o $ENV; o script sai
		// do modo POSIX e carrega profile/bash_profile
		if orig, ok := getEnv(env, "ENV"); ok {
			env = setEnv(env, "GLAZEMINAL_BASH_ENV", orig)
		}
		return []string{cmd[0], "--posix", "--login", "-i"}, setEnv(env, "ENV", script)
	case "zsh":
		orig, ok := getEnv(env, "ZDOTDIR")
		if !ok || orig == "" {
			orig, _ = getEnv(env, "HOME")
		}
		out := setEnv(env, "ZDOTDIR", filepath.Join(dir, "zsh"))
		return cmd, setEnv(out, "GLAZEMINAL_ZDOTDIR", orig)
	case "fish":
		prev, ok := getEnv(env, "XDG_DATA_DIRS")
		if !ok || prev == "" {
			prev = "/usr/local/share:/usr/share"
		}
		return cmd, setEnv(env, "XDG_DATA_DIRS", filepath.Join(dir, "fish")+":"+prev)
	}
	return cmd, env
}

func getEnv(env []string, k string) (string, bool) {
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, k+"="); ok {
			return v, true
		}
	}
	return "", false
}

func setEnv(env []string, k, v string) []string {
	env = slices.DeleteFunc(env, func(e string) bool { return strings.HasPrefix(e, k+"=") })
	return append(env, k+"="+v)
}
