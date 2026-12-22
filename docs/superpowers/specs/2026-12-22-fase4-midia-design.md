# Fase 4 — mídia na saída do terminal (design)

Data: 2026-12-22. Fecha as issues #38, #39, #40, #41, #42, #43, #44 e #45.

## Intenção

A rc.2 entregou mídia **flutuante** (visualização rápida, mini-player, tela GLAZEMINAL TV). Falta a mídia **dentro da saída**: imagens dos protocolos que os programas de terminal já usam (yazi, chafa, timg), gráfico de dados que chegam por pipe, vídeo e HTML no meio da saída, e os detalhes do player e da prévia. Objetivo: fechar a Fase 4 inteira; critério do PLANO: "testado com yazi, chafa, timg".

## Objetivos

1. Camada de mídia presa às células: rola com o histórico, some com o clear, acompanha resize e restauração de sessão.
2. Protocolos de imagem: iTerm2 (OSC 1337), Sixel (DCS) e Kitty graphics (APC); testados com yazi, chafa, timg e image.nvim.
3. `glz chart`: gráfico de números, CSV/TSV e logs vindos por pipe.
4. `glz video -i`: vídeo na saída; ⇱ manda para a TV; fallback mpv.
5. `glz html`: página HTML na saída, isolada. `glz audio -i`: barra de player de 1 linha na saída.
6. Player: fila ("A seguir") e capa.
7. Prévia de imagem ao passar o mouse.

## Não-objetivos

- Zoom/interação no gráfico (para explorar dados há o plugin `csv-table`).
- Mídia sobre ssh/tmux (o arquivo está em outra máquina / o tmux não repassa). Exceção: os protocolos de imagem 1–3 mandam os bytes na própria sequência, então funcionam por ssh; tmux só com `allow-passthrough on` (DCS tmux passthrough desembrulhado).
- Fila persistente entre sessões.
- Kitty animation frames (`a=f`, `a=a`, `a=c`): fora; responde erro `ENOTSUP`.

## Anti-objetivos

- `cat` de arquivo malicioso não pode carregar nada da rede, nem rodar script fora do sandbox, nem estourar memória.
- Terminal não pode travar com imagem grande ou fluxo Sixel enorme.
- Nada abre o mpv sozinho.

## Abordagens consideradas (camada de mídia)

- **A — Camada HTML sobre o canvas (escolhida pelo usuário).** O Go guarda as posições; o front posiciona `<img>`, `<video>` e `<iframe>` sobre o canvas, recortados ao painel. Um mecanismo para imagem, GIF, vídeo, HTML e gráfico; o WebView decodifica.
- B — `drawImage` no canvas: sobreposição exata com texto, mas vídeo e HTML ainda pedem DOM; dois mecanismos.
- C — Imagem fatiada por célula: tráfego multiplicado, não serve para vídeo. Descartada.

## Design

### 1. Camada de mídia (base)

**Go (`internal/screen` + `internal/media`):**
- `Placement{ID uint64, Line int64 (absoluta, como a das marcas de bloco), Col int, W, H int (células), Kind (image|video|html|chart), Src string (chave no registro), Z int, Crop (x,y,w,h px, opcional)}`.
- Inserir mídia reserva H linhas: o cursor desce como se H linhas tivessem sido impressas (comportamento do iTerm2/Sixel), exceto onde o protocolo manda o contrário (Kitty `C=1`).
- Texto impresso por cima das células de uma imagem de `Z>=0` não apaga a imagem (igual ao kitty); `ED 2/3`, `RIS` e sair da tela alternativa apagam as posições da tela correspondente. Linha que cai do histórico leva a posição junto.
- Blocos recolhidos (`folds`): posição cuja linha está dentro de um bloco recolhido some junto com o texto e volta ao abrir. **Decisão minha.**
- **Rolagem por margens** (DECSTBM com IL, DL, SU, SD, IND/RI dentro da região — como o neovim rola): posições dentro da região andam com o texto e são recortadas nas margens; o que sai da região some (não vai para o histórico). Critério de aceite inclui o **image.nvim** (decisão do usuário).
- Reflow no resize: a posição segue a linha lógica de origem; tamanho em células fica fixo.
- A tela alternativa tem lista própria (yazi usa a alternativa).
- `Frame` ganha `Media []PlacementView` (só quando a lista visível muda): id, linha visível (pode ser negativa — parte acima do topo), col, w, h, kind, url, z, crop.
- Bytes: `media.Store` por janela, em memória, chave aleatória (`rand.Text()`), servidos pela rota de mídia existente (`/m/<chave>`), só o que está registrado. Limite total 256 MiB por janela com LRU das que não estão visíveis; limite por imagem 64 MiB decodificada (largura × altura × 4). Acima: descarta e mostra no lugar um quadro cinza "imagem grande demais". O Store guarda os bytes **codificados** (PNG/JPEG/GIF/SVG), e o limite de 256 MiB conta esses bytes; imagens Kitty sem posição (`a=t`) entram na conta. Mídia descartada pelo LRU que volta à tela vira quadro "imagem descartada"; um `a=p` do Kitty com id descartado responde `ENOENT`. **Decisão minha.**
- Restauração de sessão: posições não são salvas (o texto volta, a mídia não) — **decisão minha**: o scrollback restaurado já é só texto hoje.
- `MaxStringLen` passa de 1 MiB para 32 MiB **só** para DCS-sixel, APC e OSC 1337; o resto segue 1 MiB. Sixel é decodificado em streaming (não acumula a string inteira).

**Front (`ui/src/medialayer.ts`):**
- Uma `<div>` por painel sobre o canvas, `overflow:hidden`, mesmo tamanho. Cada posição vira um elemento com `left/top/width/height` em px de célula; reposiciona em cada quadro que traz `Media` e em rolagem/zoom/resize.
- `z<0`: elemento atrás do canvas; o renderer pinta **transparente** a célula cujo fundo é o padrão (só quando há alguma posição com z<0 visível, para não mudar o caminho quente).
- Elementos `z>=0` ficam por cima do canvas (cobrem seleção e cursor daquelas células, como no kitty). Imagem e gráfico têm `pointer-events:none` (arrastar para selecionar continua funcionando); vídeo e HTML recebem o mouse.

### 2. Protocolos de imagem

- **iTerm2 OSC 1337 `File=`**: `inline=1` obrigatório (sem ele, ignora — não baixamos arquivos); `width/height` em células, px, `%` ou `auto`; `preserveAspectRatio`. Formatos que o WebView decodifica (PNG, JPEG, GIF, WebP, BMP); outros → quadro "formato não suportado". Também `MultipartFile`/`FilePart`/`FileEnd`.
- **Sixel (DCS q)**: decodificador próprio em Go → PNG. Raster attributes, cores HLS/RGB, registradores de cor por imagem (modo 1070 privado), fundo transparente com `P2=1`. Responde `DA1` com o atributo 4 (sixel) e `XTSMGRAPHICS` (nº de cores 256, geometria máx. 4096×4096). DECSDM (modo 80) respeitado.
- **Kitty graphics (APC G)**: transmissão `t=d` (direta, em pedaços `m=1`), `t=f` (arquivo) e `t=t` (arquivo temporário: apagado depois, só se estiver em pasta temporária e o nome contiver `tty-graphics-protocol`, como manda o protocolo) — arquivo regular, legível pelo usuário, ≤ 64 MiB; `t=s` (memória compartilhada) recusado com `EBADF` (o cliente cai para `t=d`). Formatos `f=24/32/100`, compressão `o=z`. Ações `a=t,T,p,d,q`; ids `i`/`I`, posições `p`; `x,y,w,h` (recorte), `X,Y` (deslocamento), `c,r` (tamanho em células), `z`, `C`. Respostas `OK`/erros com `q` respeitado. Placeholder Unicode (`U=1`, U+10EEEE com diacríticos) suportado: a posição virtual vira posição real ao achar as células placeholder no quadro (yazi usa isso dentro do tmux).
- Testes: golden no Go por protocolo com amostras geradas por chafa/timg/img2sixel (commitadas em `testdata/`), e E2E manual com yazi, chafa e timg.

### 3. `glz chart` (#42)

- Lê um arquivo (`glz chart dados.csv`) ou stdin até EOF (ou com `-f`, continuamente). Detecção: uma coluna numérica → linha; CSV/TSV com cabeçalho (separador detectado: `,` `;` `\t`) → cada coluna numérica é uma série, primeira coluna texto/data é eixo X; rótulo + valor → barras; log → acha data/hora por linha (ISO 8601, syslog `Mmm dd hh:mm:ss`, `journalctl`, epoch) e conta eventos por intervalo (escala automática minuto/hora/dia).
- Opções: `--bar`, `--hist`, `-t título`, `--match REGEX` (só linhas que casam), `--by CAMPO` (séries por valor: `nivel` reconhece INFO/WARN/ERROR/DEBUG; outro nome = coluna do CSV), `-f` (atualiza o mesmo gráfico até Ctrl+C, no máx. 4×/s), `--csv`/`--log`/`--num` para forçar o formato, `--rows N` (altura, padrão 15 linhas).
- Renderização **no processo `glz`** para SVG (os dados nunca passam pelo OSC). O `glz` grava o SVG em `$XDG_RUNTIME_DIR/glazeminal/` (modo 0600) e manda só o caminho pelo OSC 7777 (verbos `chart` e, com `-f`, `chart-update` com o mesmo id). O terminal lê o arquivo, **valida o SVG no Go** (parser XML com lista de elementos e atributos permitidos; recusa script, `href`, `foreignObject`, `style` com `url(`) e registra no Store. **Decisão minha**: mantém o OSC 7777 em 1 MiB. Posição `chart` na camada. As cores usam variáveis CSS (`--glz-fg`, `--glz-bg`, `--glz-ansi-N`) que o front define no elemento a partir do tema atual; trocar de tema recolore os gráficos já na tela. O Go gera SVG só com elementos de desenho e texto (sem script, sem `href`, sem `foreignObject`); o front insere inline num shadow root para herdar as variáveis. Fora do Glazeminal (sem `GLAZEMINAL_GLZ`), o `glz chart` cai para um gráfico em blocos Unicode no stdout — **decisão minha**, para servir em ssh.
- Limites: 1 000 000 de pontos lidos; desenho reduz para ≤ 2000 pontos por série (min/máx por balde).

### 4. Vídeo na saída (#44) e HTML (#41)

- `glz video -i <arquivo|pasta|link>`: posição `video`, largura do texto, 12 linhas (`--rows N`). `<video>` local pela rota de mídia; YouTube pelo player oficial (mesma regra da TV). Controles no hover: ▶⏸, barra, som, ⇱. Só um vídeo/áudio da saída toca por vez na janela; pausa ao sair da tela pela rolagem. Dar play num vídeo ou áudio da saída **pausa o mini-player** (música; rádio para) — não retoma sozinho (decisão do usuário). ⇱ manda para a TV no mesmo ponto e a posição vira um quadro "tocando na TV".
- **mpv**: erro de decodificação (`MediaError` de formato/decodificação) mostra "não toca aqui" com **Abrir no mpv** se `mpv` estiver no PATH (checado no Go). `glz video --mpv x` abre direto. Nunca automático.
- `glz audio -i <arquivo|link>`: posição `audio`, 1 linha na largura do texto: ▶⏸, nome, barra, tempo, som. Mesmos formatos do `glz play`; mesma regra de "um por vez" e de pausar o mini-player. Verbo `inline-audio`.
- `glz html <arquivo>`: posição `html`, `<iframe sandbox="allow-scripts">` com o mesmo CSP dos painéis (sem rede; `img-src` só da própria rota), servido da rota de mídia. Arquivos relativos da mesma pasta (css/js/imagens) são servidos só se estiverem dentro da pasta do HTML. Altura `--rows N` (padrão 20). Tamanho máx. 16 MiB.
- Todos os verbos novos mandam **caminho**, nunca conteúdo, então o OSC 7777 segue com 1 MiB. O verbo novo do OSC 7777 segue o formato existente (`glz=<senha>;<verbo>;<base64>`), verbos `inline-video`, `inline-audio`, `html`, `chart`, `chart-update`.

### 5. Player: fila e capa (#43)

- Fila: `+ A seguir` em cada faixa da gaveta; `glz play --next <faixa|pasta>`. Toca após a atual, na ordem de entrada; depois volta para a pasta na faixa seguinte à que tocava antes da fila. ⏭ consome a fila. Fila no topo da gaveta ("A seguir", × remove). Tocar rádio/outra pasta limpa a fila. Só na janela, sem persistir. Com aleatório, a fila não é embaralhada e o retorno é a próxima da ordem embaralhada atual; com repetir-faixa, o fim da faixa repete (a fila espera), ⏭ vai para a fila. ⏮ volta pelo histórico do que tocou, inclusive faixas da fila. **Decisão minha.**
- Capa: embutida (ID3v2 APIC, FLAC PICTURE/Vorbis `METADATA_BLOCK_PICTURE`, MP4 `covr`), senão `cover.jpg|cover.png|folder.jpg|folder.png|front.jpg|front.png` da pasta (sem diferenciar maiúsculas). Rádio: favicon da estação (do Radio Browser), baixado pelo Go (http/https, ≤ 512 KiB, tipo imagem) e servido localmente — a página não busca na rede. No visor do player e no `mpris:artUrl` (`file://` de cópia em cache em `$XDG_CACHE_HOME/glazeminal/art/`).

### 6. Prévia no hover (#45)

- 400 ms parado sobre nome de imagem (sublinhado pontilhado) ou caminho de imagem → miniatura ≤ 320 px perto do cursor, nome e `L×A` embaixo. Some ao mover para fora, digitar ou rolar. Clique segue abrindo a visualização rápida. Desligado na tela alternativa. Config `hover_preview = true` (seção `[media]`) e na tela de preferências.

## Divisão em entregas

1. Camada + iTerm2 + Sixel + Kitty (#38, #39, #40).
2. HTML + vídeo e áudio na saída + mpv (#41, #44).
3. `glz chart` (#42).
4. Fila e capa + prévia no hover (#43, #45).

Cada parte: plano próprio, branch própria, PR próprio. Documentação (`docs/glz.md`, `docs/midia.md` novo para os protocolos), CHANGELOG e PLANO em cada parte.

## Deixado ao construtor

Nomes internos, estrutura de arquivos, decodificador de PNG/zlib (stdlib), formato exato das mensagens de erro (pt-BR, padrão `glz: …`), layout fino dos controles do vídeo.
