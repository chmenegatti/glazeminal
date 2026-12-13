package screen

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "reescreve os want dos golden tests")

type golden struct {
	cols, rows int
	input      string
	sections   map[string]string // seções cruas
	order      []string
}

// parseTxtar lê seções "-- nome --". Linhas de input e want são literais
// Go entre aspas implícitas (\x1b, \r, \n, ́ funcionam).
func parseTxtar(t *testing.T, path string) *golden {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	g := &golden{sections: map[string]string{}}
	cur := ""
	for _, ln := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(ln, "-- ") && strings.HasSuffix(ln, " --") {
			cur = strings.TrimSuffix(strings.TrimPrefix(ln, "-- "), " --")
			g.order = append(g.order, cur)
			continue
		}
		if cur == "" {
			continue
		}
		g.sections[cur] += ln + "\n"
	}
	if _, err := fmt.Sscanf(strings.TrimSpace(g.sections["size"]), "%dx%d", &g.cols, &g.rows); err != nil {
		t.Fatalf("%s: size inválido: %v", path, err)
	}
	for _, ln := range strings.Split(strings.TrimRight(g.sections["input"], "\n"), "\n") {
		g.input += unquote(t, ln)
	}
	return g
}

func unquote(t *testing.T, s string) string {
	t.Helper()
	u, err := strconv.Unquote(`"` + strings.ReplaceAll(s, `"`, `\"`) + `"`)
	if err != nil {
		t.Fatalf("linha %q: %v", s, err)
	}
	return u
}

func unquoteBlock(t *testing.T, s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, ln := range lines {
		lines[i] = unquote(t, ln)
	}
	return strings.Join(lines, "\n")
}

func quoteBlock(s string) string {
	lines := strings.Split(s, "\n")
	for i, ln := range lines {
		q := strconv.QuoteToGraphic(ln)
		q = q[1 : len(q)-1]
		lines[i] = strings.ReplaceAll(q, `\"`, `"`)
	}
	return strings.Join(lines, "\n") + "\n"
}

func TestGolden(t *testing.T) {
	files, _ := filepath.Glob("testdata/*.txtar")
	if len(files) == 0 {
		t.Fatal("nenhum caso golden")
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			g := parseTxtar(t, f)
			outs := map[string]string{}
			for _, byByte := range []bool{false, true} {
				s := New(g.cols, g.rows, Options{})
				if byByte {
					for i := 0; i < len(g.input); i++ {
						s.Write([]byte{g.input[i]})
					}
				} else {
					s.Write([]byte(g.input))
				}
				for _, sec := range []string{"want", "want-attrs"} {
					if _, ok := g.sections[sec]; !ok {
						continue
					}
					got := s.Dump()
					if sec == "want-attrs" {
						got = s.DumpAttrs()
					}
					if *update {
						outs[sec] = got
						continue
					}
					if want := unquoteBlock(t, g.sections[sec]); got != want {
						t.Errorf("%s (byte a byte=%v):\n--- got ---\n%s\n--- want ---\n%s", sec, byByte, got, want)
					}
				}
			}
			if *update {
				var b strings.Builder
				for _, sec := range g.order {
					b.WriteString("-- " + sec + " --\n")
					if o, ok := outs[sec]; ok {
						b.WriteString(quoteBlock(o))
					} else {
						b.WriteString(g.sections[sec])
					}
				}
				os.WriteFile(f, []byte(b.String()), 0o644)
			}
		})
	}
}

func TestBellEvent(t *testing.T) {
	var got []Event
	s := New(10, 2, Options{Event: func(e Event) { got = append(got, e) }})
	s.Write([]byte("a\x07"))
	if len(got) != 1 {
		t.Fatalf("eventos = %v", got)
	}
	if _, ok := got[0].(EvBell); !ok {
		t.Fatalf("evento = %T", got[0])
	}
}
