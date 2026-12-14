package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readConf(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func profFile(dir, name string) string { return filepath.Join(dir, "profiles", name+".toml") }

func TestSetProfileWritesKey(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "profiles/noite.toml", "")
	if w, err := SetProfile(dir, "noite", "font.size", 16.0); err != nil || w != "" {
		t.Fatalf("w=%q err=%v", w, err)
	}
	got := readConf(t, profFile(dir, "noite"))
	if !strings.Contains(got, "[font]") || !strings.Contains(got, "size = 16.0") {
		t.Fatalf("arquivo: %q", got)
	}
	p, _, err := ParseProfile([]byte(got))
	if err != nil || p.Font.Size == nil || *p.Font.Size != 16 {
		t.Fatalf("relido: %+v %v", p, err)
	}
}

func TestSetProfileEnv(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "profiles/a.toml", "")
	if _, err := SetProfile(dir, "a", "env", []any{"A=1", "B=2"}); err != nil {
		t.Fatal(err)
	}
	if got := readConf(t, profFile(dir, "a")); !strings.Contains(got, `env = ["A=1", "B=2"]`) {
		t.Fatalf("arquivo: %q", got)
	}
	if _, err := SetProfile(dir, "a", "env", nil); err != nil {
		t.Fatal(err)
	}
	if got := readConf(t, profFile(dir, "a")); strings.Contains(got, "env") {
		t.Fatalf("não removeu: %q", got)
	}
}

func TestSetProfileRejectsKey(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "profiles/a.toml", "")
	if _, err := SetProfile(dir, "a", "cursor.style", "bar"); err == nil {
		t.Fatal("aceitou cursor.style")
	}
}

func TestSetProfileOutOfRange(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "profiles/a.toml", "# x\n")
	w, err := SetProfile(dir, "a", "font.size", 99.0)
	if err != nil || w == "" {
		t.Fatalf("w=%q err=%v", w, err)
	}
	if got := readConf(t, profFile(dir, "a")); got != "# x\n" {
		t.Fatalf("gravou: %q", got)
	}
}

func TestSetProfileMissing(t *testing.T) {
	_, err := SetProfile(t.TempDir(), "x", "font.size", 16.0)
	if err == nil || !strings.Contains(err.Error(), `perfil "x" não existe`) {
		t.Fatalf("err = %v", err)
	}
}

func TestSetActiveProfile(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "[font]\nsize = 12.0\n")
	if _, err := Set(dir, "profile", "noite"); err != nil {
		t.Fatal(err)
	}
	if got := readConf(t, filepath.Join(dir, "config.toml")); !strings.HasPrefix(got, "profile = \"noite\"\n") {
		t.Fatalf("arquivo: %q", got)
	}
	if _, err := Set(dir, "profile", "a/b"); err == nil {
		t.Fatal("aceitou a/b")
	}
}

func TestDuplicateProfile(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "profiles/noite.toml", "[font]\nsize = 18.0\n")
	n, err := DuplicateProfile(dir, "noite")
	if err != nil || n != "noite (cópia)" {
		t.Fatalf("n=%q err=%v", n, err)
	}
	n, err = DuplicateProfile(dir, "noite")
	if err != nil || n != "noite (cópia 2)" {
		t.Fatalf("n=%q err=%v", n, err)
	}
	if readConf(t, profFile(dir, n)) != "[font]\nsize = 18.0\n" {
		t.Fatal("conteúdo diferente")
	}
}

func TestRenameActive(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "profile = \"noite\"\n")
	writeConf(t, dir, "profiles/noite.toml", "")
	if err := RenameProfile(dir, "noite", "escuro"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(profFile(dir, "escuro")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(profFile(dir, "noite")); err == nil {
		t.Fatal("velho ficou")
	}
	if got := readConf(t, filepath.Join(dir, "config.toml")); got != "profile = \"escuro\"\n" {
		t.Fatalf("config: %q", got)
	}
}

func TestRenameCaseOnly(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "profiles/noite.toml", "")
	if err := RenameProfile(dir, "noite", "Noite"); err != nil {
		t.Fatal(err)
	}
	if got := ListProfiles(dir); len(got) != 1 || got[0] != "Noite" {
		t.Fatalf("perfis: %q", got)
	}
}

func TestRenameExisting(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "profiles/a.toml", "")
	writeConf(t, dir, "profiles/b.toml", "x = 1\n")
	err := RenameProfile(dir, "a", "B")
	if err == nil || !strings.Contains(err.Error(), `perfil "B" já existe`) {
		t.Fatalf("err = %v", err)
	}
	if got := ListProfiles(dir); len(got) != 2 {
		t.Fatalf("perfis: %q", got)
	}
}

func TestDeleteActive(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "config.toml", "profile = \"noite\"\n[font]\nsize = 12.0\n")
	writeConf(t, dir, "profiles/noite.toml", "")
	if err := DeleteProfile(dir, "Noite"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(profFile(dir, "noite")); err == nil {
		t.Fatal("arquivo ficou")
	}
	if got := readConf(t, filepath.Join(dir, "config.toml")); strings.Contains(got, "profile") {
		t.Fatalf("config: %q", got)
	}
}

func TestNewProfile(t *testing.T) {
	dir := t.TempDir()
	if err := NewProfile(dir, "noite"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(readConf(t, profFile(dir, "noite")), "# Perfil do Glazeminal") {
		t.Fatal("sem cabeçalho")
	}
	if err := NewProfile(dir, "NOITE"); err == nil || !strings.Contains(err.Error(), "já existe") {
		t.Fatalf("err = %v", err)
	}
}

func TestProfileOpsRejectBadName(t *testing.T) {
	dir := t.TempDir()
	writeConf(t, dir, "profiles/a.toml", "")
	if err := NewProfile(dir, "../x"); err == nil {
		t.Fatal("aceitou ../x")
	}
	if err := RenameProfile(dir, "a", "x/y"); err == nil {
		t.Fatal("aceitou x/y")
	}
	if _, err := os.Stat(filepath.Join(dir, "x.toml")); err == nil {
		t.Fatal("criou fora de profiles/")
	}
	if got := ListProfiles(dir); len(got) != 1 || got[0] != "a" {
		t.Fatalf("perfis: %q", got)
	}
}
