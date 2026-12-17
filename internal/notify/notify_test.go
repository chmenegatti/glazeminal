package notify

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNotifyWithoutBusFails(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nao/existe")
	if err := Send("a", "b"); err == nil {
		t.Fatal("esperava erro")
	}
}

// Sem DBUS_SESSION_BUS_ADDRESS e sem socket no XDG_RUNTIME_DIR: erro, sem
// tentar dbus-launch (que deixaria um daemon solto e mudaria o ambiente).
func TestNoAutolaunch(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "")
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	if _, err := SessionAddress(); err == nil {
		t.Fatal("esperava erro")
	}
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") != "" {
		t.Fatal("ambiente mudou")
	}
}

func TestAddressFromRuntimeDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "")
	t.Setenv("XDG_RUNTIME_DIR", dir)
	os.WriteFile(filepath.Join(dir, "bus"), nil, 0o600)
	if a, err := SessionAddress(); err != nil || a != "unix:path="+filepath.Join(dir, "bus") {
		t.Fatalf("%q %v", a, err)
	}
}

func TestNotifySessionAddress(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/x/bus")
	if a, err := SessionAddress(); err != nil || a != "unix:path=/x/bus" {
		t.Fatal(a, err)
	}
}
