# Glazeminal

O terminal que mostra o que o comando fez. Imagens, vídeo, áudio e páginas HTML no meio da saída, presos às linhas; abas e splits estilo Tilix; tudo configurado por clique, com prévia ao vivo; e um catálogo de 33 plugins de ferramentas. Para Linux, feito em Go, com o desenho num WebView ([Glaze](https://github.com/crgimenes/glaze), sem CGo).

**Site:** https://www.cesarmenegatti.com/glazeminal/

![Imagem, vídeo, barra de áudio e página HTML na saída de comandos](docs/img/media.png)

## Sumário

- [Instalar](#instalar)
- [Primeiros passos](#primeiros-passos)
- [Recursos](#recursos)
- [O comando glz](#o-comando-glz)
- [Atalhos padrão](#atalhos-padrão)
- [Documentação](#documentação)
- [Limitações desta versão](#limitações-desta-versão)
- [Reportar problemas](#reportar-problemas)

## Instalar

Baixe a última versão em [Releases](https://github.com/chmenegatti/glazeminal/releases) (x86_64).

**Ubuntu, Debian e derivados** — pacote `.deb`:

```sh
sudo apt install ./glazeminal_0.1.0_amd64.deb
```

**Qualquer distro** — tarball, instala em `~/.local` sem sudo:

```sh
tar xzf glazeminal-0.1.0-linux-amd64.tar.gz
cd glazeminal-0.1.0 && ./install.sh          # ./install.sh --uninstall remove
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

**Mídia na saída.** Imagens pelos protocolos do iTerm2, Sixel e Kitty (yazi, chafa, timg, image.nvim) ficam presas às linhas: rolam com o texto, entram no histórico e somem com `clear`. `glz video -i`, `glz audio -i` e `glz html` põem vídeo (arquivo, YouTube ou link direto), uma barra de áudio ou uma página HTML no meio da saída. Toca um por vez; sair da tela pausa e voltar retoma no mesmo ponto; ⇱ leva o vídeo para a TV flutuante; o que o WebView não toca abre no mpv. A página HTML roda isolada, sem rede e só com os arquivos da pasta dela. Ver [docs/midia.md](docs/midia.md).

**Mini-player de rádio, música e vídeo.** `glz radio jazz` busca rádios no Radio Browser, `glz play ~/Música` toca uma pasta e `glz video` abre arquivos, links diretos e YouTube numa tela encaixada no player (1×, 2×, ⛶). Visor, espectro, favoritas, teclas de mídia e controle pelo GNOME (MPRIS). Ctrl+Shift+M mostra ou esconde.

![Mini-player com a TV tocando um vídeo](docs/img/player.png)

**Plugins.** O catálogo vem dentro do terminal: Ctrl+Shift+P → **Instalar plugin**. Cada plugin roda isolado em WebAssembly (Extism) e só com as permissões que você aceitou. Um **jq** embutido filtra a seleção enquanto você digita, com saída colorida e cópia do comando equivalente. Ferramentas no estilo DevToys: YAML/TOML/CSV/XML, JSON → Go/TypeScript, base64, URL, JWT, hex, UUID, senha, hash, datas, regex, cron, CIDR, chmod, semver, diff, cores e bases numéricas. Também dá para escrever os seus: links na saída, comandos na paleta e painéis próprios. Ver [docs/plugins.md](docs/plugins.md).

![Painel do plugin jq filtrando o JSON selecionado](docs/img/plugins.png)

**Paleta de comandos.** Ctrl+Shift+P busca ações, temas, perfis, preferências e plugins num lugar só.

![Paleta de comandos listando os plugins do catálogo](docs/img/palette.png)

**Abas e splits.** Divida lado a lado ou em cima e embaixo, arraste painéis com Ctrl+Shift, maximize um painel, sincronize a digitação entre os painéis da aba. Painel novo abre no diretório do painel em foco, e fechar e abrir de novo restaura abas, splits e diretórios.

![Glazeminal com três painéis e duas abas](docs/img/main.png)

**Preferências com prévia ao vivo.** Tudo o que está no arquivo também está na tela, com busca. Temas em galeria, com editor de cores que salva uma cópia e importação de temas do iTerm2, Ghostty, Alacritty, Windows Terminal, Gogh e base16 (colando o texto ou abrindo o arquivo).

![Preferências, seção Aparência](docs/img/prefs.png)

**Troca rápida de tema.** Ctrl+Shift+. lista os temas; setas mostram cada um no terminal antes de escolher.

![Troca de tema com prévia](docs/img/themes.png)

**Busca e hints.** Ctrl+Shift+F busca no histórico com regex. Ctrl+Shift+H marca URLs, caminhos, hashes e IPs da tela com uma letra: a letra abre, Shift+letra copia.

![Busca no histórico](docs/img/search.png)

**Blocos por comando.** Com a shell integration (automática em bash, zsh e fish, sem mexer nos seus arquivos), cada comando vira um bloco: Ctrl+Shift+↑/↓ pulam entre prompts, a margem mostra se o comando deu certo, a saída longa recolhe num clique e **Copiar saída** pega só ela. Comando de 10 s ou mais que termina fora de vista gera notificação.

**E também:**
- Perfis (shell, diretório, variáveis, tema e fonte) para trocar a janela inteira de uma vez.
- Links e URLs sublinham ao passar o mouse; Ctrl+clique abre.
- Nomes de imagem e vídeo no `ls` ficam pontilhados; um clique abre a imagem ou toca o vídeo.
- Visualização rápida de imagens: `glz show foto.png`, ou Ctrl+clique num caminho de imagem; setas passam pela pasta.
- Ligaduras opcionais, zoom de fonte, editor de atalhos.
- Sobre no menu ☰, com aviso de versão nova (consulta o GitHub no máximo uma vez por dia; desliga nas Preferências).

## O comando glz

O `glz` vem junto e só funciona dentro do Glazeminal. Referência completa em [docs/glz.md](docs/glz.md).

| Comando | O que faz |
|---|---|
| `glz show <arquivo\|pasta>` | Visualização rápida de imagens, com setas para passar pela pasta |
| `glz play <pasta\|arquivo>` | Toca música no mini-player |
| `glz radio [termo]` | Busca e toca rádios (Radio Browser) |
| `glz video <arquivo\|pasta\|link>` | Toca na TV do player (arquivo, link direto, HLS ou YouTube) |
| `glz video -i [--rows N] <alvo>` | Vídeo no meio da saída |
| `glz video --mpv <alvo>` | Abre direto no mpv |
| `glz audio -i <arquivo\|link>` | Barra de áudio de uma linha na saída |
| `glz html [--rows N] <arquivo>` | Página HTML isolada na saída, sem rede |

## Atalhos padrão

Todos configuráveis (preferências ou `[keys]` no `config.toml`).

| Atalho | Ação |
|---|---|
| F1 | Ajuda: todos os atalhos (com os da sua config) e onde configurar |
| Ctrl+, | Preferências: tema, fonte, cursor, shell e mais, com preview ao vivo |
| Ctrl+Shift+P | Paleta de comandos (ações, temas, perfis e plugins) |
| Ctrl+Shift+M | Mostrar ou esconder o mini-player |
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

## Documentação

- [docs/config.md](docs/config.md): todas as opções do `config.toml`, perfis, temas, atalhos e shell integration.
- [docs/glz.md](docs/glz.md): o comando `glz` e o mini-player.
- [docs/midia.md](docs/midia.md): imagens, vídeo, áudio e HTML na saída.
- [docs/plugins.md](docs/plugins.md): usar e escrever plugins.
- [docs/conformidade.md](docs/conformidade.md): testes de conformidade VT (vttest, esctest2) e latência.
- [CHANGELOG.md](CHANGELOG.md): mudanças de cada versão.

## Limitações desta versão

- Só Linux x86_64. macOS e Windows estão no plano.
- Sem RPM, AppImage, Flatpak nem atualização automática: atualize baixando a versão nova.
- O fish nunca foi testado de verdade; bash e zsh sim.
- O diálogo de arquivo (importar e exportar tema) ainda não foi usado fora do ambiente de desenvolvimento: se falhar, use "Colar tema…".
- Opacidade e blur da janela ainda não existem.
- Imagens dentro do tmux ainda não aparecem (#107).
- Chat de IA e servidor MCP ainda não existem.

## Reportar problemas

Abra uma [issue](https://github.com/chmenegatti/glazeminal/issues) com a versão (`glazeminal --version`), a distro, o shell e, se der, uma captura. Para erro de desenho, rodar `glazeminal -debug` abre o inspetor do WebView (botão direito → Inspecionar → Console).

Mudanças de cada versão em [CHANGELOG.md](CHANGELOG.md).

## Sobre o projeto

**Ideia** — Emulador de terminal desktop em Go + Glaze, parser VT próprio, splits estilo Tilix + abas, configuração 100% visual, mídia rica (imagem, vídeo, música), chat de IA multi-provedor embutido, servidor MCP e plugins instaláveis do GitHub.

**Problema** — Terminais rápidos (Ghostty, Alacritty, Kitty) se configuram por arquivo e não têm mídia nem IA de verdade; os que têm UI amigável (Tilix) param no texto. Nenhum junta desempenho, configuração por clique, mídia, IA e extensão num só lugar.

**Status** — `em-andamento`. Versão 0.1.0 lançada em 2026-12-22, com terminal, configuração visual, mídia (imagens, vídeo, áudio e HTML na saída; mini-player) e plugins com catálogo. Próximas: gráficos na saída (`glz chart`), fila e capa no player, chat de IA, servidor MCP e instalação de plugins pelo GitHub. Plano em [PLANO.md](PLANO.md); spike inicial em [spike-fase0/RESULTADO.md](spike-fase0/RESULTADO.md).

**Notas**
- Glaze: pure-Go port do webview/webview via purego; WKWebView (macOS), WebKitGTK (Linux), WebView2 (Windows). Projeto de fev/2026, 1 mantenedor.
- Maior risco: vazão/latência da ponte Go↔WebView e desempenho de canvas no WebKitGTK. Fase 0 é spike go/no-go disso.
- Núcleo VT isolado do renderizador: se o WebView não aguentar, troca o front sem jogar fora o parser.
- Referências: Tilix (splits, perfis, UI de config), Ghostty (conformidade VT, shell integration), Alacritty (render rápido, simplicidade), Kitty (graphics protocol, kittens), WezTerm (multiplexador, Lua), Warp (blocos por comando).
