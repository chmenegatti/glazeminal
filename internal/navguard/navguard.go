// Package navguard recusa navegação para fora do terminal: um painel de
// plugin (iframe isolado) não pode levar dados para fora navegando a si
// mesmo para outro site. O WebKitGTK não diz qual iframe navega (o nome do
// frame chega vazio), então a regra vale para toda navegação.
package navguard

import (
	"net/url"
	"slices"
)

// Rule diz para onde a página e seus frames podem navegar.
type Rule struct {
	// Origin é o servidor do terminal, ex.: http://127.0.0.1:4321
	Origin string
	// Extra são hosts https liberados (o vídeo do YouTube no player).
	Extra []string
}

// Allowed diz se uma navegação para uri pode seguir.
func Allowed(r Rule, uri string) bool {
	if uri == "about:blank" || uri == "about:srcdoc" {
		return true
	}
	u, err := url.Parse(uri)
	if err != nil || u.Opaque != "" || u.Host == "" {
		return false
	}
	if (u.Scheme == "http" || u.Scheme == "https") && u.Scheme+"://"+u.Host == r.Origin {
		return true
	}
	return u.Scheme == "https" && u.Port() == "" && slices.Contains(r.Extra, u.Hostname())
}
