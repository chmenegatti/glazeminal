package config

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// ErrUnsupported: a chave está escrita de um jeito que SetKey não reescreve
// sem risco (pontilhada, tabela inline, repetida, string multilinha).
var ErrUnsupported = errors.New("esta chave está escrita de um jeito que a tela não edita; ajuste no arquivo")

var (
	reHeader    = regexp.MustCompile(`^\s*\[\s*([A-Za-z0-9_-]+)\s*\]\s*(#.*)?$`)
	reArrHeader = regexp.MustCompile(`^\s*\[`) // qualquer outro cabeçalho: [[x]], [a.b], ["a"]
	reCHeader   = regexp.MustCompile(`^\s*# ?\[\s*([A-Za-z0-9_-]+)\s*\]\s*(#.*)?$`)
	reKey       = regexp.MustCompile(`^\s*([A-Za-z0-9_-]+(?:\s*\.\s*[A-Za-z0-9_-]+)*)\s*=`)
	reCKey      = regexp.MustCompile(`^(\s*)# ?([A-Za-z0-9_-]+)\s*=`)
)

// span é onde está o valor de uma chave numa linha: line[start:end].
type span struct{ line, start, end int }

// SetKey troca, insere ou (value nil) remove uma chave do config.toml
// mexendo só na linha dela: comentários, linhas em branco e a ordem do
// resto ficam. key é "chave" (topo) ou "tabela.chave"; value é string,
// bool, int ou float64. Linhas comentadas do template ("# chave = …" sob
// "# [tabela]") são descomentadas no lugar em vez de inserir uma nova.
func SetKey(src []byte, key string, value any) ([]byte, error) {
	table, name := "", key
	if i := strings.IndexByte(key, '.'); i >= 0 {
		table, name = key[:i], key[i+1:]
	}
	text := string(src)
	eol := "\n"
	if strings.Contains(text, "\r\n") {
		eol = "\r\n"
	}
	lines := strings.Split(text, "\n")
	trail := len(lines) > 0 && lines[len(lines)-1] == ""
	if trail {
		lines = lines[:len(lines)-1]
	}
	cr := func(i int) string { // o \r do fim da linha i, se houver
		if strings.HasSuffix(lines[i], "\r") {
			return "\r"
		}
		return ""
	}
	body := func(i int) string { return strings.TrimSuffix(lines[i], "\r") }

	var (
		active     []span
		candidates []struct {
			s      span
			ctable string
			header int
		}
		activeTable = -1 // linha do [tabela] ativo
		lastInTable = -1 // última linha de chave da tabela ativa
		firstHeader = -1
		curTable    = ""
		ctxTable    = "" // tabela da linha comentada: a do último cabeçalho, ativo ou comentado
		ctxHeader   = -1 // linha do "# [tabela]" em vigor, se ctxTable veio de um
		firstAny    = -1 // primeiro cabeçalho, ativo ou comentado
		// "# [tabela]" com chave ativa abaixo (antes do próximo cabeçalho
		// ativo): descomentá-lo levaria essas chaves para a tabela
		dirty = map[int]bool{}
		open  []int // "# [tabela]" vistos desde o último cabeçalho ativo
	)
	for i := 0; i < len(lines); i++ {
		l := body(i)
		if m := reHeader.FindStringSubmatch(l); m != nil {
			curTable, ctxTable, ctxHeader, open = m[1], m[1], -1, nil
			if firstHeader < 0 {
				firstHeader = i
			}
			if firstAny < 0 {
				firstAny = i
			}
			if m[1] == table && table != "" {
				if activeTable >= 0 {
					return nil, ErrUnsupported
				}
				activeTable, lastInTable = i, i
			}
			continue
		}
		if reArrHeader.MatchString(l) {
			curTable, ctxTable, ctxHeader, open = "\x00", "\x00", -1, nil
			if firstHeader < 0 {
				firstHeader = i
			}
			if firstAny < 0 {
				firstAny = i
			}
			continue
		}
		if m := reCHeader.FindStringSubmatch(l); m != nil {
			ctxTable, ctxHeader = m[1], i
			open = append(open, i)
			if firstAny < 0 {
				firstAny = i
			}
			continue
		}
		if m := reKey.FindStringSubmatchIndex(l); m != nil {
			k := strings.Join(strings.Fields(strings.ReplaceAll(l[m[2]:m[3]], ".", " . ")), "")
			full := k
			if curTable != "" {
				full = curTable + "." + k
			}
			vs, ve, endLine, multi := valueSpan(lines, i, m[1])
			switch {
			case strings.Contains(k, ".") && (full == key || strings.HasPrefix(key, full+".") || strings.HasPrefix(full, key+".")):
				return nil, ErrUnsupported // chave pontilhada
			case full == key:
				if multi {
					return nil, ErrUnsupported
				}
				active = append(active, span{i, vs, ve})
			case table != "" && curTable == "" && (k == table || strings.HasPrefix(k, table+".")):
				// font = {...} ou font.size = … no topo
				return nil, ErrUnsupported
			}
			if curTable == table && table != "" {
				lastInTable = endLine
			}
			for _, h := range open {
				dirty[h] = true
			}
			i = endLine
			continue
		}
		if m := reCKey.FindStringSubmatchIndex(l); m != nil && l[m[4]:m[5]] == name {
			vs, ve, _, multi := valueSpan(lines, i, m[1])
			if !multi {
				candidates = append(candidates, struct {
					s      span
					ctable string
					header int
				}{span{i, vs, ve}, ctxTable, ctxHeader})
			}
		}
	}

	if len(active) > 1 {
		return nil, ErrUnsupported
	}
	join := func(ls []string, trail bool) []byte {
		out := strings.Join(ls, "\n")
		if trail && len(ls) > 0 {
			out += "\n"
		}
		return []byte(out)
	}
	if value == nil {
		if len(active) == 0 {
			return src, nil
		}
		i := active[0].line
		return join(append(lines[:i:i], lines[i+1:]...), trail), nil
	}
	v := tomlValue(value)
	if len(active) == 1 {
		s := active[0]
		lines[s.line] = lines[s.line][:s.start] + v + lines[s.line][s.end:]
		return join(lines, trail), nil
	}
	for _, c := range candidates {
		ok := false
		switch {
		case table == "":
			ok = c.ctable == "" && (firstHeader < 0 || c.s.line < firstHeader)
		case c.ctable == table && c.header < 0:
			ok = activeTable >= 0 // sob o [tabela] ativo
		case c.ctable == table:
			ok = activeTable < 0 && !dirty[c.header] // sob "# [tabela]" livre e a tabela não existe ativa
		}
		if !ok {
			continue
		}
		l := body(c.s.line)
		hash := strings.IndexByte(l, '#')
		cut := 1
		if hash+1 < len(l) && l[hash+1] == ' ' {
			cut = 2
		}
		nl := l[:hash] + l[hash+cut:c.s.start] + v + l[c.s.end:]
		lines[c.s.line] = nl + cr(c.s.line)
		if table != "" && activeTable < 0 {
			h := c.header
			hl := body(h)
			hh := strings.IndexByte(hl, '#')
			hc := 1
			if hh+1 < len(hl) && hl[hh+1] == ' ' {
				hc = 2
			}
			lines[h] = hl[:hh] + hl[hh+hc:] + cr(h)
		}
		return join(lines, trail), nil
	}
	newLine := name + " = " + v
	lineEnd := strings.TrimSuffix(eol, "\n") // "\r" ou ""
	insert := func(at int, ls ...string) []string {
		for j := range ls {
			ls[j] += lineEnd
		}
		out := append([]string{}, lines[:at]...)
		out = append(out, ls...)
		return append(out, lines[at:]...)
	}
	switch {
	case table == "" && firstAny >= 0:
		// antes do primeiro cabeçalho, mesmo comentado: descomentá-lo depois
		// não pode puxar a chave para dentro da tabela
		return join(insert(firstAny, newLine), trail), nil
	case table == "":
		return join(insert(len(lines), newLine), trail), nil
	case activeTable >= 0:
		return join(insert(lastInTable+1, newLine), trail), nil
	}
	add := []string{"[" + table + "]", newLine}
	if len(lines) > 0 && strings.TrimSpace(body(len(lines)-1)) != "" {
		add = append([]string{""}, add...)
	}
	return join(insert(len(lines), add...), true), nil
}

// valueSpan acha o valor que começa depois de lines[i][:from] (o "="): onde
// ele começa e termina na linha i, a última linha que ele ocupa (array em
// várias linhas) e se é string multilinha.
func valueSpan(lines []string, i, from int) (start, end, endLine int, multi bool) {
	l := strings.TrimSuffix(lines[i], "\r")
	start = from
	for start < len(l) && (l[start] == ' ' || l[start] == '\t') {
		start++
	}
	rest := l[start:]
	switch {
	case strings.HasPrefix(rest, `"""`) || strings.HasPrefix(rest, "'''"):
		q := rest[:3]
		if j := strings.Index(rest[3:], q); j >= 0 {
			return start, start + 3 + j + 3, i, true
		}
		for k := i + 1; k < len(lines); k++ {
			if strings.Contains(lines[k], q) {
				return start, len(l), k, true
			}
		}
		return start, len(l), len(lines) - 1, true
	case strings.HasPrefix(rest, `"`):
		for j := 1; j < len(rest); j++ {
			if rest[j] == '\\' {
				j++
			} else if rest[j] == '"' {
				return start, start + j + 1, i, false
			}
		}
		return start, len(l), i, false
	case strings.HasPrefix(rest, "'"):
		if j := strings.IndexByte(rest[1:], '\''); j >= 0 {
			return start, start + j + 2, i, false
		}
		return start, len(l), i, false
	case strings.HasPrefix(rest, "["):
		depth, k, pos := 0, i, start
		for {
			ll := strings.TrimSuffix(lines[k], "\r")
			for ; pos < len(ll); pos++ {
				switch c := ll[pos]; c {
				case '#':
					pos = len(ll)
				case '"', '\'':
					if e := strings.IndexByte(ll[pos+1:], c); e >= 0 {
						pos += e + 1
					}
				case '[':
					depth++
				case ']':
					depth--
					if depth == 0 {
						if k == i {
							return start, pos + 1, k, false
						}
						return start, len(l), k, false
					}
				}
			}
			if k+1 >= len(lines) {
				return start, len(l), k, false
			}
			k, pos = k+1, 0
		}
	}
	end = len(l)
	if j := strings.IndexByte(rest, '#'); j >= 0 {
		end = start + j
	}
	for end > start && (l[end-1] == ' ' || l[end-1] == '\t') {
		end--
	}
	return start, end, i, false
}

// tomlValue escreve v em TOML: string com aspas e escape, float sempre com
// ponto decimal, int e bool como são.
func tomlValue(v any) string {
	switch x := v.(type) {
	case string:
		var b strings.Builder
		b.WriteByte('"')
		for _, r := range x {
			switch r {
			case '\\':
				b.WriteString(`\\`)
			case '"':
				b.WriteString(`\"`)
			case '\b':
				b.WriteString(`\b`)
			case '\t':
				b.WriteString(`\t`)
			case '\n':
				b.WriteString(`\n`)
			case '\f':
				b.WriteString(`\f`)
			case '\r':
				b.WriteString(`\r`)
			default:
				if r < 0x20 || r == 0x7f {
					fmt.Fprintf(&b, `\u%04X`, r)
				} else {
					b.WriteRune(r)
				}
			}
		}
		b.WriteByte('"')
		return b.String()
	case []string:
		items := make([]string, len(x))
		for i, e := range x {
			items[i] = tomlValue(e)
		}
		return "[" + strings.Join(items, ", ") + "]"
	case bool:
		return strconv.FormatBool(x)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		if math.IsInf(x, 0) || math.IsNaN(x) {
			return "0.0"
		}
		s := strconv.FormatFloat(x, 'f', -1, 64)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return s
	}
	return fmt.Sprint(v)
}
