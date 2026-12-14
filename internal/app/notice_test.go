package app

import (
	"errors"
	"strings"
	"testing"
)

func TestConfigErrorNotice(t *testing.T) {
	err := errors.New("config.toml, linha 2: x")
	if n := configErrorNotice(err, false); !strings.Contains(n, "padrões") || strings.Contains(n, "anterior") {
		t.Fatalf("na partida não há config anterior: %q", n)
	}
	if n := configErrorNotice(err, true); !strings.Contains(n, "anterior") {
		t.Fatalf("depois de uma config boa: %q", n)
	}
}
