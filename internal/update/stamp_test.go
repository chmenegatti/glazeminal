package update

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStamp(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "st")
	if _, ok := LastCheck(dir); ok {
		t.Fatal("sem arquivo")
	}
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	if err := SaveCheck(dir, now); err != nil {
		t.Fatal(err)
	}
	got, ok := LastCheck(dir)
	if !ok || !got.Equal(now) {
		t.Fatalf("%v %v", got, ok)
	}
	if _, err := os.Stat(filepath.Join(dir, "update.json.tmp")); !os.IsNotExist(err) {
		t.Fatal("temp ficou")
	}
	os.WriteFile(filepath.Join(dir, "update.json"), []byte("{"), 0o600)
	if _, ok := LastCheck(dir); ok {
		t.Fatal("ilegível = nunca")
	}
}

func TestDue(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	if !Due(time.Time{}, false, now) {
		t.Fatal("nunca")
	}
	if Due(now.Add(-23*time.Hour), true, now) {
		t.Fatal("23 h")
	}
	if !Due(now.Add(-24*time.Hour), true, now) {
		t.Fatal("24 h")
	}
}
