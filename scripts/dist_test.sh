#!/usr/bin/env bash
# Confere os pacotes que o `make dist` deixou em dist/ (rode `make dist` antes).
set -euo pipefail
cd "$(dirname "$0")/.."
V=$(cat VERSION)
VDEB=${V//-/\~}
TAR=dist/glazeminal-$V-linux-amd64.tar.gz
DEB=dist/glazeminal_${V}_amd64.deb # sem ~: o GitHub troca ~ por . no nome do anexo
fail() { echo "FALHOU: $*" >&2; exit 1; }

for f in "$TAR" "$DEB" dist/SHA256SUMS; do [ -f "$f" ] || fail "falta $f"; done

list=$(tar -tzf "$TAR")
for f in glazeminal install.sh glazeminal.desktop icons/glazeminal.svg icons/glazeminal-256.png; do
  grep -qx "glazeminal-$V/$f" <<<"$list" || fail "tarball sem $f"
done

[ "$(dpkg-deb -f "$DEB" Version)" = "$VDEB" ] || fail "Version do .deb"
[ "$(dpkg-deb -f "$DEB" Architecture)" = amd64 ] || fail "Architecture do .deb"
[ "$(dpkg-deb -f "$DEB" Depends)" = "libwebkitgtk-6.0-4 | libwebkit2gtk-4.1-0" ] || fail "Depends do .deb"
[ "$(dpkg-deb -f "$DEB" Recommends)" = "gstreamer1.0-libav, gstreamer1.0-plugins-good, gstreamer1.0-plugins-bad" ] || { echo "Recommends errado"; exit 1; }
contents=$(dpkg-deb -c "$DEB" | awk '{print $6}')
for f in ./usr/bin/glazeminal ./usr/share/applications/glazeminal.desktop \
  ./usr/share/icons/hicolor/256x256/apps/glazeminal.png ./usr/share/icons/hicolor/scalable/apps/glazeminal.svg; do
  grep -qx "$f" <<<"$contents" || fail ".deb sem $f"
done
dpkg-deb -c "$DEB" | grep -q ' \./usr/bin/glz -> glazeminal$' || fail ".deb sem o link /usr/bin/glz"

(cd dist && sha256sum -c --quiet SHA256SUMS) || fail "SHA256SUMS"

# install.sh num HOME temporário, chamado de outro diretório
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
tar -xzf "$TAR" -C "$tmp"
mkdir "$tmp/home" "$tmp/outro"
(cd "$tmp/outro" && HOME="$tmp/home" "$tmp/glazeminal-$V/install.sh" >/dev/null)
for f in .local/bin/glazeminal .local/share/applications/glazeminal.desktop \
  .local/share/icons/hicolor/256x256/apps/glazeminal.png .local/share/icons/hicolor/scalable/apps/glazeminal.svg; do
  [ -f "$tmp/home/$f" ] || fail "install.sh não instalou $f"
done
[ "$("$tmp/home/.local/bin/glazeminal" --version)" = "glazeminal $V" ] || fail "binário instalado sem a versão"
[ "$(readlink "$tmp/home/.local/bin/glz")" = glazeminal ] || fail "install.sh não criou o link glz"
code=0; "$tmp/home/.local/bin/glz" >/dev/null 2>&1 || code=$?
[ "$code" = 2 ] || fail "glz sem argumentos saiu com $code (esperado 2: uso)"
# Exec com caminho absoluto: ~/.local/bin pode não estar no PATH da sessão
grep -qx "Exec=$tmp/home/.local/bin/glazeminal" "$tmp/home/.local/share/applications/glazeminal.desktop" || fail ".desktop instalado sem o caminho do binário"
(cd "$tmp/outro" && HOME="$tmp/home" "$tmp/glazeminal-$V/install.sh" --uninstall >/dev/null)
left=$(find "$tmp/home" \( -type f -name 'glazeminal*' \) -o \( -type l -name glz \))
[ -z "$left" ] || fail "--uninstall deixou: $left"
(cd "$tmp/outro" && HOME="$tmp/home" "$tmp/glazeminal-$V/install.sh" --uninstall >/dev/null) || fail "--uninstall de novo falhou"

# glz de outro programa (arquivo ou link para outro lugar): nem instalar nem
# desinstalar mexe nele
for kind in arquivo link; do
  h="$tmp/home-$kind"; mkdir -p "$h/.local/bin"
  if [ $kind = arquivo ]; then echo outro > "$h/.local/bin/glz"; else ln -s /usr/bin/true "$h/.local/bin/glz"; fi
  before=$(ls -l "$h/.local/bin/glz" | awk '{print $1, $NF}')
  (cd "$tmp/outro" && HOME="$h" "$tmp/glazeminal-$V/install.sh" >/dev/null)
  [ "$(ls -l "$h/.local/bin/glz" | awk '{print $1, $NF}')" = "$before" ] || fail "install.sh trocou o glz de outro programa ($kind)"
  (cd "$tmp/outro" && HOME="$h" "$tmp/glazeminal-$V/install.sh" --uninstall >/dev/null)
  [ -e "$h/.local/bin/glz" ] || [ -L "$h/.local/bin/glz" ] || fail "--uninstall apagou o glz de outro programa ($kind)"
done

echo "dist ok: $(basename "$TAR") $(basename "$DEB")"
