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

func kindsOf(line string) map[string]string {
	m := map[string]string{}
	for _, h := range Find([][]rune{[]rune(line)}) {
		m[h.Text] = h.Kind
	}
	return m
}

// ftp:// não abre (opener), então não vira hint de URL.
func TestNoFTPURL(t *testing.T) {
	for txt, k := range kindsOf("baixe ftp://x.org/a.tgz") {
		if k == "url" {
			t.Fatalf("%q virou url", txt)
		}
	}
}

// Versões com 4 números não são IP; octeto > 255 também não.
func TestIPNotVersion(t *testing.T) {
	for _, line := range []string{"go v1.2.3.4", "lib-1.2.3.4 ok", "pacote 1.2.3.4.5", "x 999.1.1.1", "build 1.2.3.4-rc1"} {
		for txt, k := range kindsOf(line) {
			if k == "ip" {
				t.Fatalf("%q: %q virou ip", line, txt)
			}
		}
	}
	if k := kindsOf("ping 10.0.0.1:8080 ok"); k["10.0.0.1:8080"] != "ip" {
		t.Fatalf("%v", k)
	}
}

// nome solto de imagem (saída do ls) também é caminho; outros nomes soltos não
func TestFindBareImageName(t *testing.T) {
	hs := Find(rows("azul.png  leia.txt  minha-foto_2.JPG  README.md  x.png.bak  ./a/b.png"))
	if got := texts(hs); !slices.Equal(got, []string{"path:./a/b.png", "path:azul.png", "path:minha-foto_2.JPG"}) {
		t.Fatal(got)
	}
}

// nomes com acento inteiros; nada de pedaço de nome (rias.png de férias.png)
func TestFindBareImageNameUnicode(t *testing.T) {
	hs := Find(rows("férias.png  /x/fotos/são.jpg  foto😀.png"))
	if got := texts(hs); !slices.Equal(got, []string{"path:/x/fotos/são.jpg", "path:férias.png"}) {
		t.Fatal(got)
	}
}

// nome solto de vídeo (saída do ls) também é caminho
func TestFindBareVideoName(t *testing.T) {
	hs := Find(rows("aula.mp4  clipe.WEBM  nota.txt  x.mp4.part"))
	if got := texts(hs); !slices.Equal(got, []string{"path:aula.mp4", "path:clipe.WEBM"}) {
		t.Fatal(got)
	}
}
