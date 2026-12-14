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
// shell de cmd (pelo nome do executável). Outros shells voltam iguais.
// dir é onde Install gravou os scripts.
func Inject(cmd, env []string, dir string) ([]string, []string) {
	if len(cmd) == 0 {
		return cmd, env
	}
	switch filepath.Base(cmd[0]) {
	case "bash":
		// argumentos próprios (-c, --norc, -il…): roda como veio
		for _, a := range cmd[1:] {
			if a != "-l" && a != "--login" {
				return cmd, env
			}
		}
		out := slices.Clone(env)
		if len(cmd) > 1 {
			out = setEnv(out, "GLAZEMINAL_BASH_LOGIN", "1")
		}
		return []string{cmd[0], "--rcfile", filepath.Join(dir, "bash", "glazeminal.bash"), "-i"}, out
	case "zsh":
		orig, ok := getEnv(env, "ZDOTDIR")
		if !ok || orig == "" {
			orig, _ = getEnv(env, "HOME")
		}
		out := setEnv(slices.Clone(env), "ZDOTDIR", filepath.Join(dir, "zsh"))
		return cmd, setEnv(out, "GLAZEMINAL_ZDOTDIR", orig)
	case "fish":
		prev, ok := getEnv(env, "XDG_DATA_DIRS")
		if !ok || prev == "" {
			prev = "/usr/local/share:/usr/share"
		}
		return cmd, setEnv(slices.Clone(env), "XDG_DATA_DIRS", filepath.Join(dir, "fish")+":"+prev)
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
