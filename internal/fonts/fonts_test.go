package fonts

import (
	"slices"
	"testing"
)

func TestParseFamilies(t *testing.T) {
	got := parse("JetBrains Mono\nDejaVu Sans Mono,DejaVu Sans Mono Book\njetbrains mono\n\n")
	if want := []string{"DejaVu Sans Mono", "JetBrains Mono"}; !slices.Equal(got, want) {
		t.Fatalf("%q", got)
	}
}
