package plugins

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// MaxPanelBytes é o teto da pasta do painel (lida inteira para a memória).
const MaxPanelBytes = 8 << 20

// ReadFiles lê o plugin.wasm (nil se o plugin é só de painel) e os arquivos da pasta do painel (a pasta do
// entry), e calcula o sha do consentimento: sha256 da lista ordenada
// "caminho\0sha256\n" de plugin.wasm, plugin.toml e dos arquivos do painel
// (symlinks e nomes começados por ponto ignorados). As chaves de panel são relativas à pasta do painel,
// com "/"; nil sem [panel].
func ReadFiles(dir string, man Manifest) (code []byte, panel map[string][]byte, sha string, err error) {
	code, err = os.ReadFile(filepath.Join(dir, "plugin.wasm"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, nil, "", err
	}
	toml, err := os.ReadFile(filepath.Join(dir, "plugin.toml"))
	if err != nil {
		return nil, nil, "", err
	}
	sums := map[string][]byte{"plugin.toml": toml}
	if code != nil {
		sums["plugin.wasm"] = code
	}
	if man.Panel != nil {
		rel := path.Dir(filepath.ToSlash(man.Panel.Entry)) // "panel" (ou "." na raiz)
		root := filepath.Join(dir, filepath.FromSlash(rel))
		panel = map[string][]byte{}
		total := 0
		err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if p != root && strings.HasPrefix(d.Name(), ".") { // .catalog, .git…
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() {
				return nil // pastas seguem; symlinks e outros ficam de fora
			}
			name, _ := filepath.Rel(root, p)
			name = filepath.ToSlash(name)
			if rel == "." && (name == "plugin.wasm" || name == "plugin.toml") {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if total += len(b); total > MaxPanelBytes {
				return errors.New("painel grande demais (máximo 8 MiB)")
			}
			panel[name] = b
			sums[path.Join("panel:", name)] = b
			return nil
		})
		if err != nil {
			return nil, nil, "", fmt.Errorf("painel: %w", err)
		}
	}
	names := make([]string, 0, len(sums))
	for n := range sums {
		names = append(names, n)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		s := sha256.Sum256(sums[n])
		fmt.Fprintf(h, "%s\x00%s\n", n, hex.EncodeToString(s[:]))
	}
	return code, panel, hex.EncodeToString(h.Sum(nil)), nil
}
