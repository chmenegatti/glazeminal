# Glazeminal

Terminal para Linux com abas e splits estilo Tilix, configurado por clique: preferências com prévia ao vivo, perfis, temas com editor e importação, busca, hints e shell integration. Feito em Go, com o desenho num WebView ([Glaze](https://github.com/crgimenes/glaze), sem CGo).

> **Versão de teste (0.1.0-rc.2).** Já dá para usar no dia a dia; espere arestas. Chat de IA ainda não existe.

![Glazeminal com três painéis e duas abas](docs/img/main.png)

## Instalar

Baixe a última versão em [Releases](https://github.com/chmenegatti/glazeminal/releases) (x86_64).

**Ubuntu, Debian e derivados** — pacote `.deb`:

```sh
sudo apt install ./glazeminal_0.1.0-rc.2_amd64.deb
```

**Qualquer distro** — tarball, instala em `~/.local` sem sudo:

```sh
tar xzf glazeminal-0.1.0-rc.2-linux-amd64.tar.gz
cd glazeminal-0.1.0-rc.2 && ./install.sh          # ./install.sh --uninstall remove
```

O Glazeminal aparece no menu de aplicativos. Use um jeito só: se já instalou pelo tarball (ou por `make install-desktop`), rode `./install.sh --uninstall` antes do `.deb`, senão a cópia em `~/.local/bin` continua sendo a que abre. Para conferir o download: `sha256sum -c SHA256SUMS --ignore-missing`.

### Dependências

O terminal usa o WebKitGTK do sistema: o 6.0 (GTK 4) quando existe, senão o 4.1 (GTK 3).

| Distro | Pacote |
|---|---|
| Ubuntu 24.04+, Debian 13 | `libwebkitgtk-6.0-4` |
| Ubuntu 22.04, Debian 12 | `libwebkit2gtk-4.1-0` |
| Fedora | `webkitgtk6.0` (ou `webkit2gtk4.1`) |
| Arch | `webkitgtk-6.0` (ou `webkit2gtk-4.1`) |

O `.deb` já pede o pacote certo. Uma fonte monoespaçada com ícones (uma [Nerd Font](https://www.nerdfonts.com/)) é recomendada para prompts como Starship e Powerlevel10k.

### Compilar

Precisa de Go 1.26, Node 22 e pnpm 11.

```sh
git clone git@github.com:chmenegatti/glazeminal.git && cd glazeminal
make build              # bin/glazeminal
make install-desktop    # instala em ~/.local, com ícone e atalho no menu
```

## Primeiros passos

- **F1** mostra todos os atalhos, inclusive os que você mudou.
- **Ctrl+,** abre as preferências: shell, histórico, tema, fonte, cursor e perfis. Mudou, aplicou; não tem botão de salvar.
- **Ctrl+Shift+E** e **Ctrl+Shift+O** dividem o painel; **Alt+setas** trocam o foco; **Ctrl+Shift+T** abre aba.
- **Ctrl+Shift+.** troca o tema com prévia; **Ctrl+Shift+,** troca o perfil.
- A configuração fica em `~/.config/glazeminal/config.toml`. Pode editar à mão: recarrega ao salvar. Referência completa em [docs/config.md](docs/config.md).

## Recursos

**Preferências com prévia ao vivo.** Tudo o que está no arquivo também está na tela, com busca. Temas em galeria, com editor de cores que salva uma cópia e importação de temas do iTerm2, Ghostty, Alacritty, Windows Terminal, Gogh e base16 (colando o texto ou abrindo o arquivo).

![Preferências, seção Aparência](docs/img/prefs.png)

**Troca rápida de tema.** Ctrl+Shift+. lista os temas; setas mostram cada um no terminal antes de escolher.

![Troca de tema com prévia](docs/img/themes.png)

**Busca e hints.** Ctrl+Shift+F busca no histórico com regex. Ctrl+Shift+H marca URLs, caminhos, hashes e IPs da tela com uma letra: a letra abre, Shift+letra copia.

![Busca no histórico](docs/img/search.png)

**E também:**
- Perfis (shell, diretório, variáveis, tema e fonte) para trocar a janela inteira de uma vez.
- Shell integration automática para bash, zsh e fish, sem mexer nos seus arquivos: pula entre prompts (Ctrl+Shift+↑/↓) e avisa por notificação quando um comando de 10 s ou mais termina fora de vista.
- Painel novo abre no diretório do painel em foco.
- Fechar e abrir de novo restaura abas, splits e diretórios.
- Links e URLs sublinham ao passar o mouse; Ctrl+clique abre.
- Imagens na saída pelos protocolos do iTerm2, Sixel e Kitty (yazi, chafa, timg, image.nvim), presas às linhas (ver [docs/midia.md](docs/midia.md)).
- Vídeo, áudio e página HTML no meio da saída (`glz video -i`, `glz audio -i`, `glz html`), com ⇱ para a TV e **Abrir no mpv**.
- Nomes de imagem e vídeo no `ls` ficam pontilhados; um clique abre a imagem ou toca o vídeo.
- Ligaduras opcionais, zoom de fonte, sincronizar a digitação entre painéis.
- Visualização rápida de imagens: `glz show foto.png`, ou Ctrl+clique num caminho de imagem; setas passam pela pasta (ver [docs/glz.md](docs/glz.md)).
- Mini-player de rádio e música: `glz radio jazz` busca rádios no Radio Browser e `glz play ~/Música` toca uma pasta, num player flutuante com visor, espectro, favoritas e controle pelas teclas de mídia e pelo GNOME (Ctrl+Shift+M mostra ou esconde).
- Vídeo no player: `glz video filme.mp4`, uma pasta, um link do YouTube ou um link direto (`.mp4`, `.m3u8`…) tocam numa tela flutuante encaixada no player, com 1×, 2× e ⛶ (ocupa o terminal); Ctrl+clique num caminho de vídeo também abre.
- Plugins em WebAssembly (Extism), isolados e só com permissão: links na saída (tickets do Jira, PRs, commits), comandos na paleta (formatar JSON, decodificar JWT…) e painel próprio em iframe isolado — árvore de JSON/JWT e snippets que colam no prompt. Os plugins vêm num catálogo dentro do terminal: instalar, atualizar e desinstalar pela paleta, com um **jq** embutido (filtro ao vivo, saída colorida) e ferramentas de dev no estilo DevToys: YAML/TOML/CSV/XML, JSON → Go/TypeScript, base64, URL, JWT, hex, UUID, senha, hash, datas, regex, cron, CIDR, chmod, semver, diff, cores e bases numéricas (33 plugins). Ver [docs/plugins.md](docs/plugins.md).
- Sobre no menu ☰, com aviso de versão nova (consulta o GitHub no máximo uma vez por dia; desliga nas Preferências).

## Atalhos padrão

Todos configuráveis (preferências ou `[keys]` no `config.toml`).

| Atalho | Ação |
|---|---|
| F1 | Ajuda: todos os atalhos (com os da sua config) e onde configurar |
| Ctrl+, | Preferências: tema, fonte, cursor, shell e mais, com preview ao vivo |
| Ctrl+Shift+, | Trocar de perfil (tema, fonte e shell de uma vez) |
| Ctrl+Shift+. | Trocar de tema, com prévia ao vivo |
| Ctrl+Shift+T | Nova aba |
| Ctrl+Shift+W | Fechar painel |
| Ctrl+Alt+R ou Ctrl+Shift+E | Dividir lado a lado |
| Ctrl+Alt+D ou Ctrl+Shift+O | Dividir em cima e embaixo (no GNOME, Ctrl+Alt+D mostra a área de trabalho) |
| Alt+setas | Foco no painel vizinho |
| Ctrl+Shift+X | Maximizar/restaurar o painel |
| Ctrl+PageUp / Ctrl+PageDown | Aba anterior / próxima |
| Ctrl+Alt+S | Sincronizar a digitação entre os painéis da aba |
| Ctrl+Shift+arrastar | Mover o painel para um lado de outro |
| Ctrl+Shift+F | Buscar no histórico (regex; Enter/Shift+Enter navegam, Esc fecha) |
| Ctrl+Shift+↑ / Ctrl+Shift+↓ | Prompt anterior / próximo |
| Ctrl+Shift+H | Hints: letra abre URL/caminho, Shift+letra copia (também hashes e IPs) |
| Ctrl+clique | Abrir link (OSC 8 ou URL no texto) |
| Botão direito | Menu: copiar, colar, selecionar tudo, abrir/copiar link, dividir, nova aba, fechar, buscar, hints, preferências, abrir a configuração, ajuda (Shift+botão direito em vim/htop) |
| Barra de abas | Botões de nova aba, dividir à direita/abaixo e buscar; ☰ abre perfil, tema, preferências, configuração, hints e ajuda |

## Limitações desta versão

- Só Linux x86_64. macOS e Windows estão no plano.
- Sem RPM, AppImage, Flatpak nem atualização automática: atualize baixando a versão nova.
- O fish nunca foi testado de verdade; bash e zsh sim.
- O diálogo de arquivo (importar e exportar tema) ainda não foi usado fora do ambiente de desenvolvimento: se falhar, use "Colar tema…".
- Opacidade e blur da janela ainda não existem.

## Reportar problemas

Abra uma [issue](https://github.com/chmenegatti/glazeminal/issues) com a versão (`glazeminal --version`), a distro, o shell e, se der, uma captura. Para erro de desenho, rodar `glazeminal -debug` abre o inspetor do WebView (botão direito → Inspecionar → Console).

Mudanças de cada versão em [CHANGELOG.md](CHANGELOG.md).

## Sobre o projeto

**Ideia** — Emulador de terminal desktop em Go + Glaze, parser VT próprio, splits estilo Tilix + abas, configuração 100% visual, mídia rica (imagem, vídeo, música), chat de IA multi-provedor embutido, servidor MCP e plugins instaláveis do GitHub.

**Problema** — Terminais rápidos (Ghostty, Alacritty, Kitty) se configuram por arquivo e não têm mídia nem IA de verdade; os que têm UI amigável (Tilix) param no texto. Nenhum junta desempenho, configuração por clique, mídia, IA e extensão num só lugar.

**Status** — `em-andamento`. Fases 0–3c concluídas e versões de teste 0.1.0-rc.1 e rc.2; editor de atalhos (#34), paleta de comandos (#36), blocos por comando (#37), Sobre com aviso de versão nova e mídia (imagens, rádio/música e vídeo no player) e plugins (links, comandos na paleta, painel isolado e catálogo com jq) prontos; próximas: IA, MCP e instalação de plugins pelo GitHub. Plano em [PLANO.md](PLANO.md); spike inicial em [spike-fase0/RESULTADO.md](spike-fase0/RESULTADO.md).

**Notas**
- Glaze: pure-Go port do webview/webview via purego; WKWebView (macOS), WebKitGTK (Linux), WebView2 (Windows). Projeto de fev/2026, 1 mantenedor.
- Maior risco: vazão/latência da ponte Go↔WebView e desempenho de canvas no WebKitGTK. Fase 0 é spike go/no-go disso.
- Núcleo VT isolado do renderizador: se o WebView não aguentar, troca o front sem jogar fora o parser.
- Referências: Tilix (splits, perfis, UI de config), Ghostty (conformidade VT, shell integration), Alacritty (render rápido, simplicidade), Kitty (graphics protocol, kittens), WezTerm (multiplexador, Lua), Warp (blocos por comando).
