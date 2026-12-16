package update

import "testing"

func TestCompare(t *testing.T) {
	order := []string{"0.1.0-rc.1", "0.1.0-rc.2", "0.1.0-rc.10", "v0.1.0", "0.1.1", "0.2.0", "1.0.0"}
	for i := 0; i+1 < len(order); i++ {
		a, _ := ParseVersion(order[i])
		b, _ := ParseVersion(order[i+1])
		if a.Compare(b) != -1 || b.Compare(a) != 1 {
			t.Fatalf("%s < %s", order[i], order[i+1])
		}
	}
	a, _ := ParseVersion("v1.2.3")
	b, _ := ParseVersion("1.2.3")
	if a.Compare(b) != 0 {
		t.Fatal("v opcional")
	}
	x, _ := ParseVersion("1.0.0-alpha")
	y, _ := ParseVersion("1.0.0-alpha.1")
	if x.Compare(y) != -1 {
		t.Fatal("prefixo < mais campos")
	}
	n, _ := ParseVersion("1.0.0-1")
	s, _ := ParseVersion("1.0.0-a")
	if n.Compare(s) != -1 {
		t.Fatal("numérico < texto")
	}
}

func TestParseVersionRejects(t *testing.T) {
	for _, s := range []string{"dev", "", "1.2", "1.2.x", "v", "1.2.3-", "1.2.3-rc..1"} {
		if _, ok := ParseVersion(s); ok {
			t.Fatalf("%q aceito", s)
		}
	}
	if v, ok := ParseVersion("0.1.0-rc.1"); !ok || !v.IsPre() {
		t.Fatal("rc é pré")
	}
	if v, _ := ParseVersion("0.1.0"); v.IsPre() {
		t.Fatal("estável não é pré")
	}
}
