# Primeira release: v0.1.0-rc.1 — design

## Intenção
Pôr o Glazeminal na mão do Cesar e de colegas de trabalho que usam Linux,
para uso diário e para achar o que os testes não acham (diálogos nativos,
seletor de cor, ligaduras e restauração nunca rodaram numa janela real
de outra pessoa). Prerelease, não final.

## Metas
- Versão no binário: `VERSION` (`0.1.0-rc.1`), injetada por `-ldflags`
  (`main.version`), `glazeminal --version` imprime `glazeminal 0.1.0-rc.1`;
  a ajuda (F1) mostra a versão no rodapé (vai à página pelo parâmetro `v=`).
- `make dist`: em `dist/`,
  - `glazeminal-<V>-linux-amd64.tar.gz` com `glazeminal`, `icons/`,
    `glazeminal.desktop`, `install.sh` (instala em `~/.local`, como o
    `make install-desktop`; `--uninstall` desfaz);
  - `glazeminal_<Vdeb>_amd64.deb` (`Vdeb` troca `-` por `~`, para o rc
    ordenar antes do final) via `dpkg-deb`, com binário em `/usr/bin`,
    ícones em `/usr/share/icons/hicolor`, `.desktop` em
    `/usr/share/applications`; `Depends: libwebkitgtk-6.0-4 | libwebkit2gtk-4.1-0`;
  - `SHA256SUMS`.
- `release.yml`: tag `v*` → confere tag = `v$(cat VERSION)`, `make test`,
  `make dist`, `gh release create` com `--prerelease` quando a versão tem
  `-`, notas tiradas da seção do CHANGELOG, anexos do `dist/`. Fecha a #67.
- `CHANGELOG.md` com `[0.1.0-rc.1]` agrupando os recursos das fases 1–3c.
- README para quem usa: o que é + captura; Instalar (`.deb`, tarball,
  dependências por distro, compilar); Primeiros passos; Recursos com 3–4
  capturas; atalhos; Limitações da rc; Reportar problemas; e no fim
  "Sobre o projeto" com Ideia/Problema/Status/Notas (convenção do repo de
  ideias).
- Capturas da janela real (`GDK_BACKEND=x11` + `import -window`) com
  config e shell de demonstração (prompt limpo, dados de exemplo, sem
  hostname/diretórios do Cesar), em `docs/img/`.

## Não-metas
RPM, AppImage, Flatpak, atualização automática, assinatura, macOS/Windows,
decidir a #66 (licença/visibilidade). Repo segue privado: colegas entram
como colaboradores para baixar.

## Abordagens
- Pacote: `dpkg-deb` direto (escolhida: sem dependência nova no CI) ×
  nfpm/goreleaser (mais formatos, mais uma ferramenta para uma rc só Linux).
- Versão na UI: parâmetro `v=` na URL da página (escolhida: `Options.Query`
  já existe) × mensagem nova da ponte.

## Fica com quem constrói
Texto do README e do CHANGELOG; quais telas capturar.
