// Package update descobre se há versão nova do Glazeminal nas releases do
// GitHub. Só avisa: nunca baixa nem instala nada.
package update

import (
	"strconv"
	"strings"
)

// Version é uma versão semver sem build metadata: MAJOR.MINOR.PATCH[-pre].
type Version struct {
	Major, Minor, Patch int
	Pre                 []string
}

// ParseVersion lê "v1.2.3" ou "1.2.3-rc.1"; ok falso se não for semver.
func ParseVersion(s string) (Version, bool) {
	s = strings.TrimPrefix(s, "v")
	core, pre, hasPre := strings.Cut(s, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Version{}, false
	}
	var n [3]int
	for i, p := range parts {
		v, err := strconv.Atoi(p)
		if err != nil || v < 0 || p == "" || strings.HasPrefix(p, "+") {
			return Version{}, false
		}
		n[i] = v
	}
	v := Version{Major: n[0], Minor: n[1], Patch: n[2]}
	if hasPre {
		v.Pre = strings.Split(pre, ".")
		for _, f := range v.Pre {
			if f == "" {
				return Version{}, false
			}
		}
	}
	return v, true
}

// IsPre diz se é pré-release (tem -pre).
func (v Version) IsPre() bool { return len(v.Pre) > 0 }

// Compare devolve -1, 0 ou 1, na ordem do semver.
func (a Version) Compare(b Version) int {
	for _, d := range [3]int{a.Major - b.Major, a.Minor - b.Minor, a.Patch - b.Patch} {
		if d != 0 {
			return sign(d)
		}
	}
	switch {
	case !a.IsPre() && !b.IsPre():
		return 0
	case !a.IsPre():
		return 1
	case !b.IsPre():
		return -1
	}
	for i := 0; i < len(a.Pre) && i < len(b.Pre); i++ {
		if c := comparePre(a.Pre[i], b.Pre[i]); c != 0 {
			return c
		}
	}
	return sign(len(a.Pre) - len(b.Pre))
}

// comparePre compara um campo de pré-release: número com número pelo
// valor; número vem antes de texto; texto com texto em ordem ASCII.
func comparePre(x, y string) int {
	nx, ex := strconv.Atoi(x)
	ny, ey := strconv.Atoi(y)
	switch {
	case ex == nil && ey == nil:
		return sign(nx - ny)
	case ex == nil:
		return -1
	case ey == nil:
		return 1
	}
	return strings.Compare(x, y)
}

func sign(d int) int {
	switch {
	case d < 0:
		return -1
	case d > 0:
		return 1
	}
	return 0
}
