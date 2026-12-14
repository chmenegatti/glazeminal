package hints

import (
	"slices"
	"testing"
)

func rows(lines ...string) [][]rune {
	var out [][]rune
	for _, l := range lines {
		out = append(out, []rune(l))
	}
	return out
}

func texts(hs []Hint) []string {
	var out []string
	for _, h := range hs {
		out = append(out, h.Kind+":"+h.Text)
	}
	slices.Sort(out)
	return out
}

func TestFindURLTrimsPunctuation(t *testing.T) {
	hs := Find(rows("veja https://x.com/a). e (http://y.org/b)"))
	if got := texts(hs); !slices.Equal(got, []string{"url:http://y.org/b", "url:https://x.com/a"}) {
		t.Fatal(got)
	}
}

func TestFindURLKeepsBalancedParens(t *testing.T) {
	hs := Find(rows("https://pt.wikipedia.org/wiki/Go_(linguagem)"))
	if len(hs) != 1 || hs[0].Text != "https://pt.wikipedia.org/wiki/Go_(linguagem)" {
		t.Fatal(texts(hs))
	}
}

func TestFindPathAndHash(t *testing.T) {
	hs := Find(rows("src/main.go a1b2c3d deadbeef ~/x/y ./run.sh /etc/hosts"))
	want := []string{"hash:a1b2c3d", "path:./run.sh", "path:/etc/hosts", "path:src/main.go", "path:~/x/y"}
	if got := texts(hs); !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestFindIPWithPort(t *testing.T) {
	hs := Find(rows("ouvindo em 10.0.0.1:8080 e [::1]:9000, versão 1.2.3"))
	if got := texts(hs); !slices.Equal(got, []string{"ip:10.0.0.1:8080", "ip:[::1]:9000"}) {
		t.Fatal(got)
	}
}

func TestNoOverlap(t *testing.T) {
	hs := Find(rows("http://10.0.0.1/x/y"))
	if got := texts(hs); !slices.Equal(got, []string{"url:http://10.0.0.1/x/y"}) {
		t.Fatal(got)
	}
}

func TestWideCharsColumns(t *testing.T) {
	r := []rune("中 https://a.b")
	r = append(r[:1], append([]rune{0}, r[1:]...)...) // metade direita do largo
	hs := Find([][]rune{r})
	if len(hs) != 1 || hs[0].Col != 3 || hs[0].Row != 0 || hs[0].Len != 11 {
		t.Fatalf("%+v", hs)
	}
}

func TestLabelsBottomFirst(t *testing.T) {
	hs := Find(rows("http://a.b", "", "http://c.d"))
	if hs[0].Text != "http://c.d" || hs[0].Label != "a" || hs[1].Label != "s" {
		t.Fatalf("%+v", hs)
	}
}

func TestLabelsPrefixFree(t *testing.T) {
	l := Labels(26)
	if len(l) != 26 || l[0] != "a" || len(l[25]) != 1 {
		t.Fatal(l)
	}
	l = Labels(27)
	seen := map[string]bool{}
	for _, s := range l {
		if len(s) != 2 || seen[s] {
			t.Fatal(l)
		}
		seen[s] = true
	}
	if len(Labels(1000)) != 26*26 {
		t.Fatal("teto de rótulos")
	}
}
