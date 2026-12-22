#!/bin/sh
# Copia as bibliotecas de terceiros dos painéis do catálogo para dentro dos
# plugins (os painéis não podem usar CDN nem módulos). Rode de novo só para
# trocar de versão; os arquivos gerados vão para o git.
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
(cd "$tmp" && npm pack --silent js-yaml@4.1.0 smol-toml@1.6.1 >/dev/null)
mkdir -p "$tmp/js-yaml" "$tmp/smol-toml"
tar -xzf "$tmp"/js-yaml-4.1.0.tgz -C "$tmp/js-yaml"
tar -xzf "$tmp"/smol-toml-1.6.1.tgz -C "$tmp/smol-toml"

banner() { # nome versão licença arquivo-de-licença
	printf '/*! %s %s (%s), copiado de npm sem mudanças no código.\n' "$1" "$2" "$3"
	sed 's/\*\//* \//g' "$4"
	printf '*/\n'
}

out=plugins/yaml-json/panel/js-yaml.js
mkdir -p "$(dirname "$out")"
{ banner js-yaml 4.1.0 MIT "$tmp/js-yaml/package/LICENSE"; cat "$tmp/js-yaml/package/dist/js-yaml.min.js"; } > "$out"

out=plugins/toml-json/panel/smol-toml.js
mkdir -p "$(dirname "$out")"
{
	banner smol-toml 1.6.1 BSD-3-Clause "$tmp/smol-toml/package/LICENSE"
	printf 'var SmolToml = (function () { var module = { exports: {} }, exports = module.exports;\n'
	cat "$tmp/smol-toml/package/dist/index.cjs"
	printf '\nreturn module.exports; })();\n'
} > "$out"
ls -l plugins/yaml-json/panel/js-yaml.js plugins/toml-json/panel/smol-toml.js
