#!/usr/bin/env bash
# Monta em dist/ o tarball, o .deb e o SHA256SUMS a partir de bin/glazeminal
# (rode `make dist`, que compila antes).
set -euo pipefail
cd "$(dirname "$0")/.."
V=$(cat VERSION)
VDEB=${V//-/\~} # 0.1.0-rc.1 → 0.1.0~rc.1: o rc ordena antes do 0.1.0
SIZES="16 32 48 64 128 256 512"
[ "$(bin/glazeminal --version)" = "glazeminal $V" ] || { echo "bin/glazeminal não é a $V: rode make build" >&2; exit 1; }

rm -rf dist
mkdir -p dist
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# tarball
t=$work/glazeminal-$V
mkdir -p "$t/icons"
install -m755 bin/glazeminal scripts/install.sh "$t/"
install -m644 assets/glazeminal.desktop "$t/"
install -m644 assets/icons/glazeminal.svg assets/icons/glazeminal-*.png "$t/icons/"
tar -C "$work" --owner=0 --group=0 -czf "dist/glazeminal-$V-linux-amd64.tar.gz" "glazeminal-$V"

# .deb
d=$work/deb
install -Dm755 bin/glazeminal "$d/usr/bin/glazeminal"
ln -s glazeminal "$d/usr/bin/glz"
install -Dm644 assets/glazeminal.desktop "$d/usr/share/applications/glazeminal.desktop"
install -Dm644 assets/icons/glazeminal.svg "$d/usr/share/icons/hicolor/scalable/apps/glazeminal.svg"
for s in $SIZES; do
  install -Dm644 "assets/icons/glazeminal-$s.png" "$d/usr/share/icons/hicolor/${s}x${s}/apps/glazeminal.png"
done
mkdir -p "$d/DEBIAN"
cat > "$d/DEBIAN/control" <<CTL
Package: glazeminal
Version: $VDEB
Section: x11
Priority: optional
Architecture: amd64
Depends: libwebkitgtk-6.0-4 | libwebkit2gtk-4.1-0
Recommends: gstreamer1.0-libav, gstreamer1.0-plugins-good, gstreamer1.0-plugins-bad
Installed-Size: $(du -sk --exclude=DEBIAN "$d" | cut -f1)
Maintainer: Cesar Menegatti <chmenegatti@users.noreply.github.com>
Homepage: https://github.com/chmenegatti/glazeminal
Description: emulador de terminal com abas, splits e configuração visual
 Terminal em Go com WebView (WebKitGTK): abas e splits estilo Tilix,
 tela de preferências com prévia ao vivo, perfis, temas (com editor e
 importação), busca, hints, shell integration e restauração de sessão.
CTL
# arquivo sem ~ (o GitHub troca ~ por . no nome do anexo); a versão do pacote mantém o ~
dpkg-deb --root-owner-group -Zxz --build "$d" "dist/glazeminal_${V}_amd64.deb" >/dev/null

(cd dist && sha256sum ./*.tar.gz ./*.deb | sed 's| \./| |' > SHA256SUMS)
ls -1 dist
