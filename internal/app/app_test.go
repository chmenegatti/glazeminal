package app

import (
	"io/fs"
	"testing"
)

func TestAssetsHaveIndex(t *testing.T) {
	if _, err := fs.Stat(Assets(), "index.html"); err != nil {
		t.Fatalf("index.html ausente nos assets embutidos (rode make ui): %v", err)
	}
}
