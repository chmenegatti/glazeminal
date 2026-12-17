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

**Sem o `glz`:** Ctrl+clique num caminho de imagem (ou num link `file://`, como os do `ls --hyperlink=auto`), "Abrir link" no menu do botão direito e a letra dos hints também abrem a visualização. Outros arquivos e links continuam abrindo no programa padrão.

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

## Como funciona e limites

- O `glz` escreve no terminal (`/dev/tty`, nunca no stdout) uma sequência invisível `OSC 7777` com o caminho e a senha do painel (`GLAZEMINAL_GLZ`, aleatória por painel). Sem a senha certa a sequência é ignorada: dar `cat` num arquivo com ela não abre nada.
- O Glazeminal só entrega à janela as imagens da pasta que você abriu, e só enquanto a visualização está aberta.
- **ssh:** não funciona (o arquivo está em outra máquina).
- **tmux:** não funciona nesta versão (o tmux não repassa a sequência).
