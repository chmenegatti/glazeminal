# `glz` — linha de comando do Glazeminal

`glz` é o próprio Glazeminal chamado por outro nome: o `install.sh`, o `.deb` e o `make build` criam o link `glz → glazeminal`. Só funciona dentro de um painel do Glazeminal.

## `glz show`

```sh
glz show foto.png      # abre a visualização rápida
glz show .             # abre a primeira imagem da pasta
glz show ~/Imagens
```

A imagem abre por cima da janela, ajustada ao tamanho dela. Nada fica na saída do terminal.

| Tecla | O que faz |
|---|---|
| ← → | imagem anterior / seguinte da mesma pasta (ordem de nome) |
| Home / End | primeira / última |
| Espaço | alterna entre ajustada e tamanho real (com rolagem) |
| O | abre no visualizador do sistema e fecha |
| Esc ou clique fora | fecha |

Formatos: PNG, JPEG, GIF (animado), WebP, SVG, BMP, ICO e AVIF. Os que o WebView não desenha (HEIC, TIFF, RAW) mostram um aviso; **O** abre no visualizador do sistema.

**Sem o `glz`:** nomes de imagem e de vídeo na saída dos comandos (`ls`, `ls -la`, `find`, `tree`…) aparecem com sublinhado pontilhado, e um clique simples abre (arrastar continua selecionando; no vim, less e htop nada muda). O nome vale na pasta atual do terminal: depois de `ls ~/Fotos`, entre na pasta ou use o caminho. Nomes com espaço ainda não. Ctrl+clique num caminho de imagem (ou num link `file://`, como os do `ls --hyperlink=auto`), "Abrir link" no menu do botão direito e a letra dos hints também abrem a visualização. Outros arquivos e links continuam abrindo no programa padrão.

## `glz play`

```sh
glz play ~/Música/rock   # toca a pasta (em ordem de nome, sem subpastas)
glz play faixa.mp3       # toca a pasta da faixa, começando nela
```

Abre o mini-player flutuante. Formatos: MP3, OGG/OGA, Opus, FLAC, M4A, AAC e WAV.

## `glz radio`

```sh
glz radio                # abre o player na busca (mais ouvidas do Brasil)
glz radio jazz           # já busca "jazz" no Radio Browser
glz radio notícias       # gêneros em português valem (notícias, clássica, eletrônica…)
```

## `glz video`

```sh
glz video palestra.mp4                       # toca o vídeo; ⏮ ⏭ andam pela pasta
glz video ~/Vídeos                           # a pasta, em ordem de nome
glz video https://youtu.be/aqz-KE-bpKQ?t=90  # YouTube, começando em 1:30
glz video https://exemplo.com/live.m3u8      # link direto (mp4, webm, m3u8, mkv, mov)
```

**zsh:** links com `?` vão entre aspas (`glz video 'https://youtu.be/…?si=…'`), senão o zsh tenta expandir o `?` e responde `no matches found`.

Abre o player com a tela `GLAZEMINAL TV` encaixada em cima. Arquivos: MP4, WebM, MKV, MOV, M4V e OGV (o que o GStreamer da máquina decodificar). YouTube toca pelo player oficial de incorporação (pode ter anúncio; vídeos com incorporação bloqueada mostram **Abrir no navegador**). Vimeo e outros sites não tocam aqui. Na tela: **1×** e **2×** mudam o tamanho, **⛶** ocupa a área do terminal e a alça **◢** no canto da tela muda largura e altura à vontade (o tamanho fica guardado).

**Sem o `glz`:** Ctrl+clique num caminho de vídeo (ou `file://`) abre no player. Ctrl+clique num link do YouTube continua abrindo no navegador.

### Vídeo na saída: `glz video -i`

```sh
glz video -i demo.mp4                        # vídeo no meio da saída, 12 linhas de altura
glz video -i --rows 20 'https://youtu.be/aqz-KE-bpKQ'
glz video --mpv filme.mkv                    # abre direto no mpv
```

O vídeo fica preso às linhas, com a largura do terminal: rola com o texto e com o histórico. Os controles aparecem ao passar o mouse; **⇱** manda o vídeo para a TV no mesmo ponto. Rolou para fora da tela, pausa; voltou, está no mesmo ponto. Se o WebView não tocar o formato ou o codec, aparece **não toca aqui** e, se o `mpv` estiver instalado, o botão **Abrir no mpv**. O mpv nunca abre sozinho.

## `glz audio -i`

```sh
glz audio -i aviso.mp3                       # barra de 1 linha: ▶⏸, nome, barra, tempo e som
glz audio -i https://exemplo.com/podcast.mp3
```

Mesmos formatos do `glz play`.

**Um por vez:** só um vídeo ou áudio da saída toca por vez na janela (dar play num pausa o outro). Dar play num deles pausa a música ou o vídeo da TV do mini-player, e para a rádio; nada volta a tocar sozinho.

## `glz html`

```sh
glz html relatorio.html                      # página na saída, 20 linhas de altura
glz html --rows 40 site/index.html
```

A página roda isolada (iframe com scripts, sem acesso ao terminal) e **sem rede**: só carrega arquivos da própria pasta e das subpastas dela (CSS, JS, imagens, fontes), não faz pedidos para fora, e a janela recusa navegação para outro site. Até 16 MiB.

`--rows N` (1 a 200) muda a altura em linhas no `video -i` e no `html`.

## O mini-player

Fica flutuando por cima do terminal (arraste pela alça `GLAZEMINAL FM`) e lembra a posição, o volume e se está encolhido. Também abre por **Ctrl+Shift+M** (mostra/esconde sem parar o som), pelo menu ≡ → Player e pela paleta de comandos.

| Onde | O que faz |
|---|---|
| ⏮ ⏭ | rádio anterior/seguinte (favoritas ou resultados da busca) ou faixa anterior/seguinte |
| ▶ ⏸ ⏹ | tocar, pausar, parar |
| LISTA | abre a gaveta: busca, favoritas (★) e faixas da pasta |
| ▴ / ▾ | encolhe numa faixa fina / volta ao player inteiro |
| × | fecha (para o som) |

Clicar nos botões não tira o foco do terminal. Clicando no visor ou na lista, o player recebe o teclado: **Espaço** toca/pausa, **← →** anterior/seguinte, **↑ ↓** volume, **Enter** toca o item escolhido, **Esc** volta ao terminal.

As teclas de mídia do teclado e o controle de mídia do GNOME também mandam no player. O "tocando agora" das rádios que informam aparece no visor e no GNOME. Uma fonte por vez: tocar uma rádio descarta a pasta, e vice-versa. O som é da janela: fechou a janela, parou.

## Erros

| Mensagem | Quando |
|---|---|
| `glz: só funciona dentro do Glazeminal` | fora de um painel do Glazeminal (falta `GLAZEMINAL_GLZ`) |
| `glz: arquivo não encontrado: …` | o caminho não existe |
| `glz: não é uma imagem: …` | extensão fora da lista acima |
| `glz: nenhuma imagem em …` | pasta sem imagens |
| `glz: não é uma música: …` | `glz play` com arquivo que não é música |
| `glz: nenhuma música em …` | `glz play` com pasta sem músicas |
| `glz: não é um vídeo: …` | `glz video` com arquivo que não é vídeo |
| `glz: nenhum vídeo em …` | `glz video` com pasta sem vídeos |
| `glz: link não suportado: …` | `glz video` com link que não é do YouTube nem link direto de vídeo |
| `glz: não é uma página HTML: …` | `glz html` com arquivo que não termina em `.html` ou `.htm` |
| `glz: arquivo grande demais (máx. 16 MiB): …` | `glz html` com página maior que 16 MiB |
| `glz: --rows vai de 1 a 200` | `--rows` fora da faixa |

## Como funciona e limites

- O `glz` escreve no terminal (`/dev/tty`, nunca no stdout) uma sequência invisível `OSC 7777` com o caminho e a senha do painel (`GLAZEMINAL_GLZ`, aleatória por painel). Sem a senha certa a sequência é ignorada: dar `cat` num arquivo com ela não abre nada.
- O Glazeminal só entrega à janela as imagens da pasta que você abriu, e só enquanto a visualização está aberta.
- Vídeo, áudio e HTML da saída são servidos por um endereço com chave aleatória por item, que não revela o caminho do arquivo; a janela lembra as últimas 256.
- **ssh:** não funciona (o arquivo está em outra máquina).
- **tmux:** não funciona nesta versão (o tmux não repassa a sequência).
