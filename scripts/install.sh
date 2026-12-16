#!/usr/bin/env bash
# Instala o Glazeminal no menu do usuário (~/.local), sem sudo.
#   ./install.sh              instala (ou atualiza)
#   ./install.sh --uninstall  remove o que foi instalado (a config em
#                             ~/.config/glazeminal fica)
set -euo pipefail
src=$(cd "$(dirname "$0")" && pwd)
bin=$HOME/.local/bin
apps=$HOME/.local/share/applications
icons=$HOME/.local/share/icons/hicolor
sizes="16 32 48 64 128 256 512"

refresh() {
  command -v gtk-update-icon-cache >/dev/null && gtk-update-icon-cache -qt "$icons" 2>/dev/null || true
  command -v update-desktop-database >/dev/null && update-desktop-database -q "$apps" 2>/dev/null || true
}

if [ "${1:-}" = "--uninstall" ]; then
  [ -L "$bin/glz" ] && rm -f "$bin/glz" # só o nosso link, nunca um glz de outro programa
  rm -f "$bin/glazeminal" "$apps/glazeminal.desktop" "$icons/scalable/apps/glazeminal.svg"
  for s in $sizes; do rm -f "$icons/${s}x${s}/apps/glazeminal.png"; done
  refresh
  echo "Glazeminal removido (a config em ~/.config/glazeminal ficou)."
  exit 0
fi

install -Dm755 "$src/glazeminal" "$bin/glazeminal"
# glz: o mesmo binário (glz show foto.png); não pisa num glz que não seja link
if [ -L "$bin/glz" ] || [ ! -e "$bin/glz" ]; then ln -sfn glazeminal "$bin/glz"; fi
for s in $sizes; do install -Dm644 "$src/icons/glazeminal-$s.png" "$icons/${s}x${s}/apps/glazeminal.png"; done
install -Dm644 "$src/icons/glazeminal.svg" "$icons/scalable/apps/glazeminal.svg"
# Exec com caminho absoluto: na 1ª instalação ~/.local/bin ainda não está
# no PATH da sessão, e o menu esconderia o atalho até o próximo login
mkdir -p "$apps"
sed "s|^Exec=glazeminal|Exec=$bin/glazeminal|" "$src/glazeminal.desktop" > "$apps/glazeminal.desktop"
refresh
echo "Glazeminal $("$bin/glazeminal" --version | cut -d' ' -f2) instalado em $bin."
case ":$PATH:" in *":$bin:"*) ;; *) echo "Aviso: $bin não está no PATH: para chamar glazeminal no terminal, adicione-o (ou saia e entre de novo na sessão)." ;; esac
