# Changelog

Formato baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/); versões seguem [SemVer](https://semver.org/lang/pt-BR/).

## [Não lançado]

## [0.1.0] — 2026-12-22

Primeira versão estável. Abaixo, o que veio depois da rc.2; o resto está nas seções das versões de teste.

### Adicionado
- **Site** em https://www.cesarmenegatti.com/glazeminal/ (pasta `site/`, publicado pelo GitHub Pages).
- **Plugins (primeira parte)**: plugins WebAssembly pelo Extism, sem rede nem arquivos, com tempo e memória limitados e permissão pedida numa caixa antes de rodar. Pontos de extensão: links na saída (sublinham, Ctrl+clique, hints e menu) e comandos na paleta. Dois plugins no repositório: `links` (regras `padrão → URL` no `[plugin.links]`) e `fmt` (JSON, JWT, timestamp e base64 da seleção). `make install-plugins` instala; ver `docs/plugins.md`.
- **Painel de plugin**: com `[panel]` e a permissão `ui.panel`, o plugin ganha uma janela HTML própria por cima do terminal (arrasta, redimensiona, lembra posição), num iframe isolado (sandbox, CSP sem rede) que só fala com o terminal pela API `glz`. Permissões novas `storage` (dados próprios, até 1 MiB) e `pane.write` (colar no terminal, em destaque na caixa). O `fmt` ganhou **Ver JSON** e **Ver JWT** (árvore com busca, caminho no estilo do `jq`, datas do JWT em hora local) e chegou o plugin **snippets** (comandos guardados com busca e tags; colam no prompt sem Enter). A janela só navega para o próprio terminal e para o player do YouTube.
- **Catálogo de plugins**: os plugins vêm dentro do Glazeminal; **Instalar plugin**, **Atualizar plugin** e **Desinstalar plugin** na paleta (dados do plugin ficam ao desinstalar; plugin seu, sem a marca `.catalog`, nunca é tocado). Plugin pode ser só de painel, sem `.wasm`. Os painéis recebem as 16 cores ANSI do tema. Plugin novo **jq**: filtros jq (gojq) sobre a seleção, com resultado colorido enquanto você digita, `-r`/`-c`/`-s`, histórico e cópia do comando `jq` equivalente.
- **17 plugins de ferramentas no catálogo**: `yaml-json`, `toml-json`, `csv-table`, `xml-fmt`, `json-go`, `json-ts`, `base64`, `url-encode`, `html-entities`, `hex`, `jwt` (confere HS256/384/512), `text-binary`, `uuid` (v4, v7, ULID), `password` (senha e frase-senha), `hash` (MD5 a SHA-512 e HMAC), `lorem` e `now`. Só de painel, abrem com a seleção, rodam sem rede.
- **Mais 12 plugins no catálogo**: `regex` (casamentos e grupos), `cron` (explica e mostra as próximas), `cidr` (IPv4 e IPv6), `chmod`, `http-status`, `semver` (faixas do npm), `diff`, `case`, `count`, `lines`, `color` e `base-conv`. O catálogo fica com 33 plugins.
- **Imagens na saída**: os protocolos do iTerm2 (OSC 1337), Sixel e Kitty (inclusive placeholders Unicode) mostram imagens presas às linhas, que rolam com o texto, com o histórico e com a rolagem de uma região (neovim), somem com `clear` e acompanham o redimensionamento. Funciona com yazi, chafa, timg e image.nvim. O terminal informa o tamanho da célula em pixels (`CSI 14/16 t` e o tamanho do PTY). Ver `docs/midia.md`.
- **Vídeo, áudio e HTML na saída**: `glz video -i` (arquivo, pasta, YouTube ou link direto), `glz audio -i` (barra de 1 linha) e `glz html` (página isolada, sem rede, só com os arquivos da pasta) põem a mídia no meio da saída, presa às linhas. Um toca por vez e o play pausa o mini-player; ⇱ manda o vídeo para a TV no mesmo ponto; vídeo que não toca oferece **Abrir no mpv**, e `glz video --mpv` abre direto.

### Corrigido
- Bash aberto de dentro de um terminal VTE (GNOME Terminal, Console): a marca do shell integration saía crua na tela (`e]133;C;glz=…`), porque o `vte.sh` do Ubuntu deixa o `PS0` terminando em barra. O `VTE_VERSION` herdado também não vai mais ao shell.
- A caixa de permissão de plugin ficava embaixo do mini-player, e o botão **Permitir** não recebia o clique.

## [0.1.0-rc.2] — 2026-12-17

### Adicionado
- **Nomes de mídia clicáveis**: nomes de imagem e de vídeo na saída dos comandos (`ls`, `find`, `tree`…) ficam com sublinhado pontilhado e abrem com um clique simples — imagem na visualização rápida, vídeo no player. Desligado na tela alternativa (vim, less, htop).
- **Vídeo no player**: `glz video <arquivo|pasta|link>` e Ctrl+clique num caminho de vídeo tocam na tela `GLAZEMINAL TV`, encaixada em cima do player (1×, 2×, ⛶ para ocupar o terminal e a alça ◢ para arrastar largura e altura). Arquivos MP4, WebM, MKV, MOV, M4V e OGV, links diretos de vídeo (inclusive HLS `.m3u8`) e links do YouTube pelo player oficial de incorporação. O `.deb` recomenda os codecs do GStreamer (`gstreamer1.0-libav`, `-plugins-good`, `-plugins-bad`).
- **Mini-player de rádio e música**: flutua por cima do terminal, com visor, espectro, gaveta de busca e favoritas, e encolhe numa faixa fina. Rádios do Radio Browser (busca por nome ou gênero, em português; "tocando agora" das rádios que informam) e pastas de música (`glz play`, `glz radio`). Teclas de mídia e controle de mídia do GNOME (MPRIS). Ctrl+Shift+M, menu ≡ → Player ou paleta.
- **Visualização rápida de imagens**: `glz show foto.png` (ou `glz show <pasta>`), Ctrl+clique e hints num caminho de imagem abrem a imagem por cima da janela, com ← → pelas imagens da pasta, Espaço para o tamanho real e O para o visualizador do sistema. `glz` é o próprio Glazeminal com outro nome (ver `docs/glz.md`).
- **Editor de atalhos** nas preferências: captura a tecla, avisa conflito e tecla reservada, restaura o padrão.
- **Paleta de comandos** (Ctrl+Shift+P): ações, temas, perfis e preferências por busca, com recentes.
- **Blocos por comando**: barra na margem com o estado do comando (rodando, ok, erro), copiar a saída de um comando e recolher/abrir a saída longa.
- **Sobre** no menu ☰: versão, autor e links do projeto, com botão "Verificar atualizações". Ao abrir, o Glazeminal consulta as releases do GitHub no máximo uma vez por dia e avisa se houver versão nova (só avisa; não baixa nada). Desliga com `check_updates = false` ou nas Preferências.

## [0.1.0-rc.1] — 2026-12-15

Primeira versão de teste, para uso diário em Linux. Mídia, chat de IA, servidor MCP e plugins ainda não existem.

### Terminal
- Parser VT próprio em Go: vttest em 80 colunas, esctest2 613/640; truecolor, sublinhados estilizados, cores de sublinhado, modo de colagem e de foco, teclado kitty.
- Desenho em canvas 2D com cache de glifos, ligaduras opcionais e caracteres largos/emoji.
- Histórico configurável (até 1 000 000 de linhas), seleção por palavra, linha e bloco, colagem com o botão do meio.

### Abas e painéis
- Abas e splits em mosaico, estilo Tilix: dividir, redimensionar arrastando, mover painel com Ctrl+Shift+arrastar, maximizar e sincronizar a digitação.
- Painel novo abre no diretório do painel em foco.
- Restauração de sessão: abas, splits e diretórios voltam ao abrir.
- Barra de abas com botões de nova aba, dividir, buscar e menu ☰.

### Configuração
- Tela de preferências (Ctrl+,) com busca e prévia ao vivo; o `config.toml` é editado só na linha que mudou e recarrega ao salvar.
- Perfis (shell, diretório, variáveis, tema e fonte) com troca rápida (Ctrl+Shift+,).
- 10 temas embutidos, troca rápida com prévia (Ctrl+Shift+.), editor de cores que salva uma cópia, importação de iTerm2, Ghostty, Alacritty, Windows Terminal, Gogh e base16, e exportação no nosso `.toml`.
- Fonte com lista das instaladas, ligaduras e zoom (Ctrl+= / Ctrl+-).
- Atalhos configuráveis; F1 mostra todos, com os da sua config.

### Produtividade
- Shell integration automática para bash, zsh e fish: pular entre prompts, aviso de comando longo por notificação.
- Busca no histórico com regex (Ctrl+Shift+F).
- Hints (Ctrl+Shift+H): URLs, caminhos, hashes e IPs da tela por letra; Shift+letra copia.
- Links OSC 8 e URLs no texto: sublinham ao passar o mouse, Ctrl+clique abre.
- Menu de contexto no botão direito.

### Distribuição
- Pacotes `.deb` e tarball com `install.sh` (instala em `~/.local`, sem sudo); `glazeminal --version`.

### Correções desta versão
- A letra R fora de trecho com ligadura abortava o desenho da tela (com ligaduras desligadas, o padrão).
