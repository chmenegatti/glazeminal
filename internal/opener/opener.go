// Package opener decide o que pode ser aberto (link ou caminho) e abre com
// o programa padrão do desktop. Link de saída não confiável (OSC 8, hint)
// só abre com esquema da lista.
package opener

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var allowed = map[string]bool{"http": true, "https": true, "mailto": true, "file": true}

// Target devolve o que passar ao xdg-open para text (kind: url ou path;
// cwd resolve caminho relativo), ou erro se não deve abrir.
func Target(text, kind, cwd string) (string, error) {
	switch kind {
	case "url":
		u, err := url.Parse(text)
		if err == nil && allowed[strings.ToLower(u.Scheme)] {
			return text, nil
		}
	case "path":
		p := text
		if rest, ok := strings.CutPrefix(p, "~/"); ok || p == "~" {
			home, err := os.UserHomeDir()
			if err != nil {
				break
			}
			p = filepath.Join(home, rest)
		} else if !filepath.IsAbs(p) {
			p = filepath.Join(cwd, p)
		}
		if _, err := os.Stat(p); err == nil {
			// o caminho como está (absoluto, começa com /, não vira opção do
			// xdg-open); file:// cortaria no # e decodificaria o %
			return p, nil
		}
		return "", fmt.Errorf("%q não existe", text)
	}
	return "", fmt.Errorf("não dá para abrir %q", text)
}

// Open abre target com o xdg-open, sem esperar.
func Open(target string) error {
	cmd := exec.Command("xdg-open", target)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // colhe o processo (sem isso fica zumbi)
	return nil
}
