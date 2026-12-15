#!/usr/bin/env bash
# Imprime a seção "## [VERSÃO]" do CHANGELOG, sem o título e sem linhas
# vazias nas pontas. Falha se a seção não existe ou está vazia.
#   scripts/release-notes.sh 0.1.0-rc.1 [CHANGELOG.md]
set -euo pipefail
v=${1:?versão}
f=${2:-CHANGELOG.md}
notes=$(awk -v v="$v" '
  index($0, "## [" v "]") == 1 { on = 1; next }
  on && /^## \[/ { exit }
  on { print }
' "$f" | sed -e '/./,$!d' | sed -e ':a' -e '/^\n*$/{$d;N;ba' -e '}')
[ -n "$notes" ] || { echo "CHANGELOG sem notas para $v" >&2; exit 1; }
printf '%s\n' "$notes"
