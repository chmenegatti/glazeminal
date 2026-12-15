#!/usr/bin/env bash
# Testa scripts/release-notes.sh com um CHANGELOG de exemplo.
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cat > "$tmp/CHANGELOG.md" <<'MD'
# Changelog

## [0.2.0] — 2027-01-01

- coisa nova

## [0.1.0-rc.1] — 2026-12-15

### Abas
- splits

## [0.0.1] — 2026-01-01

- velha
MD
got=$(scripts/release-notes.sh 0.1.0-rc.1 "$tmp/CHANGELOG.md")
want=$'### Abas\n- splits'
[ "$got" = "$want" ] || { echo "FALHOU: notas da 0.1.0-rc.1:"; echo "$got"; exit 1; }
if scripts/release-notes.sh 9.9.9 "$tmp/CHANGELOG.md" >/dev/null 2>&1; then
  echo "FALHOU: versão sem seção deveria falhar"; exit 1
fi
printf '# Changelog\n\n## [1.0.0]\n\n' > "$tmp/vazio.md"
if scripts/release-notes.sh 1.0.0 "$tmp/vazio.md" >/dev/null 2>&1; then
  echo "FALHOU: seção vazia deveria falhar"; exit 1
fi
echo "release-notes ok"
