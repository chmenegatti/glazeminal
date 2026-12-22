# Fase 4 parte 1 — camada de mídia + iTerm2, Sixel e Kitty Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** imagens dos protocolos iTerm2 (OSC 1337), Sixel (DCS q) e Kitty graphics (APC G) aparecem na saída presas às células, rolam com o histórico e com as margens, e funcionam com yazi, chafa, timg e image.nvim.

**Architecture:** cada linha (`screen.Line`) carrega fatias de imagem (`Gfx []GfxRef`: id da posição, linha k da imagem, coluna na tela, coluna inicial na imagem, largura). Como as fatias moram nas linhas, rolagem (inclusive por margens), histórico, clear, tela alternativa e reflow as levam junto sem código especial. Os bytes da imagem ficam num `media.Store` por janela, servido na rota `gfx`; o quadro binário (protocolo v5) leva as fatias das linhas alteradas e as definições novas; o front desenha cada fatia como uma faixa `<div>` recortada com um `<img>` dentro, numa camada sobre (ou, com z<0, sob) o canvas.

**Tech Stack:** Go 1.27 (stdlib `image/png|jpeg|gif`, `compress/zlib`; nova dependência `golang.org/x/image` só para `DecodeConfig` de BMP e WebP), TypeScript (vitest + happy-dom).

**Spec:** `docs/superpowers/specs/2026-12-22-fase4-midia-design.md` (seções "1. Camada de mídia" e "2. Protocolos de imagem").

## Global Constraints

- Textos de interface e mensagens em pt-BR; commits em Conventional Commits, sem coautor.
- Limite de sequência: 32 MiB (`vt.MaxBigStringLen = 32 << 20`) só para DCS com final `q` sem intermediário, APC que começa com `G` e OSC que começa com `1337;`; o resto continua `vt.MaxStringLen` (1 MiB).
- `media.Store`: 256 MiB de bytes codificados por janela (LRU, o mais antigo sai primeiro); por imagem, largura × altura × 4 ≤ 64 MiB e lados ≤ 10 000 px; Sixel ≤ 4096 × 4096.
- Imagem acima do limite: quadro cinza com o texto `imagem grande demais`; formato não decodificável: `formato não suportado`; imagem descartada pelo LRU que volta à tela: `imagem descartada` (o front mostra quando o `<img>` dá erro).
- Kitty animação (`a=f`, `a=a`, `a=c`) responde `ENOTSUP`; `t=s` responde `EBADF`.
- Tamanho de célula em px vem do front (`resize` com `cw`, `ch`); padrão 8 × 16 até chegar.
- A sessão restaurada não traz imagens (só texto).
- tmux: o passthrough (`DCS tmux;`) fica fora desta parte (ruling abaixo).
- Nada da página busca rede: a rota `gfx` só serve chaves registradas, com `Cache-Control: no-store` e `X-Content-Type-Options: nosniff`.

## Rulings do plano (divergências do spec)

- **Sixel acumulado, não em streaming**: o parser junta a DCS até 32 MiB e decodifica no fim. Mais simples; o teto de 32 MiB limita a memória. Custo se errado: pico de 32 MiB por painel durante um sixel gigante.
- **tmux passthrough fora**: o parser de Williams encerra a DCS no primeiro ESC, e o passthrough dobra os ESC; tratar exige um estado novo no parser. Nenhum critério de aceite usa tmux. Fica como issue nova. Custo: yazi dentro do tmux não mostra imagem.
- **Uma faixa por linha no front** (não um elemento por imagem): serve igual para posições normais, recortes por margem e placeholders Unicode do Kitty. O WebKit decodifica cada URL uma vez.

## Review Focus

1. Imagem no meio de uma região com margens (neovim/image.nvim: `DECSTBM` + `SU`/`SD`/`IL`/`DL`) → as faixas andam com o texto, somem ao sair da região, não vão para o histórico.
2. `clear` (ED 2), `RIS`, sair da tela alternativa e `ED 3` → nenhuma imagem sobra na tela; imagens do histórico somem com `ED 3`.
3. Redimensionar a janela com imagens no histórico (reflow) → a imagem continua inteira nas mesmas linhas lógicas, sem duplicar nem sumir.
4. Recarregar a página (Reattach) → as imagens visíveis voltam (definições reenviadas).
5. Sequência malformada (base64 inválido, PNG truncado, sixel sem dados, kitty sem `i` em `a=p`) → nada trava, nada aparece, e o Kitty responde o erro certo.

Cada item tem teste na tarefa dona (marcado com **RF n**).

---

### Task 1: Limite de 32 MiB por tipo de sequência no parser

**Files:**
- Modify: `internal/vt/parser.go`
- Test: `internal/vt/parser_test.go`

**Interfaces:**
- Produces: `const MaxBigStringLen = 32 << 20`. O resto do `vt.Handler` não muda.

- [ ] **Step 1: testes**
  - `TestBigOSC1337Passes`: OSC `1337;File=inline=1:` + 2 MiB de `A` + ST → `OSCDispatch` chamado com 2 MiB + prefixo.
  - `TestBigOSCOtherDropped`: OSC `2;` + 2 MiB → `OSCDispatch` não chamado.
  - `TestBigSixelPasses`: `ESC P q` + 2 MiB de `?` + ST → `DCSDispatch` com final `q` e 2 MiB.
  - `TestBigDCSOtherDropped`: `ESC P $ q` + 2 MiB → não chamado.
  - `TestBigAPCGraphicsPasses` (`ESC _ G…` 2 MiB → chamado) e `TestBigAPCOtherDropped` (`ESC _ X…` → não chamado).
  - `TestOver32MiBDropped`: APC `G` com 33 MiB → não chamado; o texto depois do ST é impresso normalmente.
- [ ] **Step 2:** `go test ./internal/vt/ -run Big -v` → FAIL (descartado em 1 MiB).
- [ ] **Step 3:** o limite da string atual é escolhido quando dá para saber o tipo: DCS ao chegar o final (`q` sem intermediário e sem privado), APC no primeiro byte (`G`), OSC quando os 5 primeiros bytes são `1337;`. Sem crescer o buffer antes da hora (append normal).
- [ ] **Step 4:** `go test ./internal/vt/ -v` → PASS (inclusive os antigos).
- [ ] **Step 5:** `git commit -m "feat(vt): limite de 32 MiB para sequências de imagem"`

### Task 2: `media.Store` e rota `gfx`

**Files:**
- Create: `internal/media/store.go`, `internal/media/store_test.go`
- Modify: `internal/app/app.go` (rota `"gfx": store`)

**Interfaces:**
- Produces:
  - `type Store struct` (valor zero pronto; `Max int64` — 0 = 256 MiB).
  - `func (s *Store) Put(data []byte, mime string) string` → chave nova (`rand.Text()`); descarta as mais antigas até caber.
  - `func (s *Store) Has(key string) bool`, `func (s *Store) Drop(key string)`.
  - `ServeHTTP`: `GET /<chave>` → bytes com o `Content-Type` guardado; SVG com `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'`; desconhecida → 404.
  - `type GfxStore interface { Put([]byte, string) string; Has(string) bool; Drop(string) }` em `internal/screen` (para o screen não importar `media`).

- [ ] **Step 1: testes** `TestStorePutServe` (200, tipo, nosniff, no-store), `TestStoreUnknown404`, `TestStoreEvictsOldest` (Max=10, três Put de 4 bytes → a primeira some), `TestStoreDrop`, `TestStoreTooBigAlone` (Put maior que Max → não guarda, `Has` falso).
- [ ] **Step 2:** `go test ./internal/media/ -run Store` → FAIL.
- [ ] **Step 3:** implementar; registrar `"gfx"` no mapa de rotas do `app.go`, uma `Store` por janela.
- [ ] **Step 4:** `go test ./internal/media/ ./internal/app/` → PASS.
- [ ] **Step 5:** `git commit -m "feat(media): store de imagens em memória com LRU"`

### Task 3: Fatias de imagem nas linhas da tela

**Files:**
- Create: `internal/screen/gfx.go`, `internal/screen/gfx_test.go`
- Modify: `internal/screen/cell.go` (`Line.Gfx`, `resetMarks`), `screen.go` (`Options.Gfx`), `reflow.go` (`lineBlank`, reflow, `cropLines`), `frame.go` (`FrameRow.Gfx`, `Frame.GfxDefs`), `csi.go` (XTWINOPS 14/16, fullReset), `report.go`/`modes.go` (DA1)

**Interfaces:**
- Consumes: `GfxStore` (Task 2).
- Produces:
  - `type GfxRef struct { ID uint32; Row uint16; X uint16; C0 uint16; N uint16 }` — fatia: posição `ID`, linha `Row` da imagem, começa na coluna `X` da tela, mostra as colunas `C0..C0+N-1` da imagem.
  - `type GfxDef struct { ID uint32; Key string; Cols, Rows uint16; OffX, OffY uint8; Z int32 }`.
  - `Line.Gfx []GfxRef`; `FrameRow.Gfx []GfxRef`; `Frame.GfxDefs []GfxDef` (só as que o front ainda não recebeu).
  - `func (s *Screen) SetCellPx(w, h int)` e `func (s *Screen) CellPx() (w, h int)` (padrão 8 × 16).
  - `func (s *Screen) placeGfx(key string, cols, rows int, z int32, offX, offY uint8, moveCursor bool) uint32` — cria a posição na coluna e linha do cursor; com `moveCursor`, faz `index()` a cada linha (rolando se preciso) e deixa o cursor na linha seguinte à imagem, na coluna inicial; sem, o cursor fica onde está e linhas abaixo da tela são cortadas.
  - `func (s *Screen) placeholderGfx(key string, text string) uint32` — quadro cinza com texto (SVG gerado `<svg …><rect fill="#444"/><text …>texto</text></svg>`) colocado com `placeGfx` em 20 × 3 células.
  - `func (s *Screen) dropGfx(match func(GfxRef) bool)` — tira fatias da tela e do histórico.

- [ ] **Step 1: testes** (tela 20 × 6, store falso em memória):
  - `TestPlaceGfxRowsAndCursor`: cursor (2,1), `placeGfx(k,4,3,0,0,0,true)` → linhas 1–3 têm `GfxRef{Row:0..2, X:2, C0:0, N:4}`; cursor em (2,4).
  - `TestPlaceGfxScrollsToHistory`: cursor na linha 5, imagem de 3 linhas → tela rola 2, as fatias 0 e 1 ficam nas linhas 3 e 4 … e, depois de mais 10 `\n`, estão no histórico (`visibleLine` com viewport).
  - `TestGfxClippedAtRightEdge`: coluna 18, imagem de 5 colunas → `N:2`.
  - **RF 1** `TestGfxMovesWithMargins`: `DECSTBM 2;5`, imagem nas linhas 2–3, `CSI S` → fatias nas linhas 1–2 da região (y=1,2) e nada no histórico; mais 3 `CSI S` → nenhuma fatia; `CSI L` (IL) dentro da região empurra as fatias para baixo.
  - **RF 2** `TestGfxClearedByED2`, `TestGfxClearedByRIS`, `TestGfxAltScreenSeparate` (imagem na alternativa some ao sair; a da principal continua), `TestGfxScrollbackClearedByED3`.
  - `TestTextOverGfxKeepsGfx`: imprimir texto sobre as células → fatias continuam.
  - **RF 3** `TestGfxSurvivesReflow`: imagem de 3 linhas no histórico, `Resize(10,6)` e volta `Resize(20,6)` → 3 fatias, `Row` 0,1,2, em linhas consecutivas, uma vez cada; linha só com imagem não é descartada como vazia.
  - `TestGfxInFrame`: `TakeFrame` traz `FrameRow.Gfx` nas linhas e `GfxDefs` com a definição uma vez; segundo `TakeFrame` após `markAll` não repete a definição; **RF 4** após `Invalidate()` repete.
  - `TestGfxFolded`: bloco recolhido com imagem → linhas escondidas não vêm no quadro; abrir traz de volta.
  - `TestXTWINOPSPixels`: `CSI 14 t` → `ESC[4;<6*16>;<20*8>t`; `CSI 16 t` → `ESC[6;16;8t`; após `SetCellPx(10,20)` usa 10 × 20.
  - `TestDA1HasSixel`: resposta do DA1 contém `;4`.
- [ ] **Step 2:** `go test ./internal/screen/ -run 'Gfx|XTWINOPS|DA1' -v` → FAIL.
- [ ] **Step 3:** implementar. `resetMarks` também zera `Gfx` (é chamado em toda reciclagem de linha, ED 2 e RIS). `lineBlank` é falso com `Gfx`. No reflow, as fatias de cada linha física vão para a primeira linha física nova da mesma linha lógica (linha de imagem não tem wrap, então fica 1:1). `cropLines` copia `Gfx` cortando `N` na largura nova. Defs enviadas: `map[uint32]bool` zerado em `Invalidate`. `ED 3` chama `dropGfx` no histórico e `Store.Drop` das chaves que ficaram sem fatia não é necessário (o LRU cuida) — só Kitty com maiúscula libera dados (Task 7).
- [ ] **Step 4:** `go test ./internal/screen/ -race` → PASS (todos, inclusive golden).
- [ ] **Step 5:** `git commit -m "feat(screen): fatias de imagem presas às linhas"`

### Task 4: Protocolo v5, camada no front e tamanho da célula

**Files:**
- Modify: `internal/bridge/protocol.go` (+ teste), `internal/session/session.go` (`resize` com `cw`,`ch`; `pty.Winsize` com `X`/`Y` px), `internal/bridge/msg.go` ou onde estiver `ClientMsg` (campos `CW`, `CH`)
- Create: `ui/src/gfxlayer.ts`, `ui/src/gfxlayer.test.ts`
- Modify: `ui/src/frame.ts` (+ teste), `ui/src/panes.ts` (camada por painel; `resize` manda `cw`,`ch`), `ui/src/renderer.ts` (fundo padrão transparente), `ui/src/style.css` (ou o css do painel)

**Interfaces:**
- Consumes: `FrameRow.Gfx`, `Frame.GfxDefs` (Task 3).
- Produces:
  - Protocolo `ProtocolVersion = 5`; `flags & 16` = há seção gráfica, que vem depois de todas as linhas: `u16 nDefs`, cada def `u32 id, u16 len, key, u16 cols, u16 rows, u8 offx, u8 offy, i32 z`; `u16 nRefs`, cada ref `u16 y, u32 id, u16 row, u16 x, u16 c0, u16 n`. Linha enviada sem refs = linha sem imagem.
  - TS: `FrameLine.gfx: GfxRef[]` (vazio se nenhuma), `DecodedFrame.gfxDefs: GfxDef[]`.
  - `class GfxLayer { constructor(host: HTMLElement, url: (key: string) => string); apply(f: DecodedFrame): void; layout(cw: number, ch: number): void; hasBehind(): boolean; clear(): void }`.
  - `Renderer.transparentDefault: boolean` — com true, células de fundo padrão são `clearRect` em vez de pintadas.

- [ ] **Step 1: testes**
  - Go `TestEncodeFrameGfx`: frame com 1 def e 2 refs → bytes da seção conferidos campo a campo; sem gfx, `flags&16 == 0`.
  - TS `frame.test.ts` "decodifica seção gráfica": monta o buffer à mão e confere `gfxDefs` e `lines[i].gfx`.
  - TS `gfxlayer.test.ts`:
    - "faixa por ref": def 4×3, refs nas linhas 1–3 → 3 `div.gfx-strip` com `left = x*cw`, `top = y*ch`, `width = n*cw`, `height = ch`; o `img` dentro tem `width = cols*cw`, `height = rows*ch`, `left = -c0*cw`, `top = -row*ch`, `src = url(key)`.
    - "offx/offy deslocam o img" (def com `offx=3, offy=2` → `img` com `left` e `top` somados de 3 e 2 px).
    - "linha sem gfx apaga as faixas da linha".
    - "z<0 vai para a camada de trás" e `hasBehind()` true.
    - "img com erro mostra imagem descartada" (dispara `error` → classe `gfx-gone`, texto `imagem descartada`).
    - "layout reposiciona" ao mudar `cw`/`ch`.
  - TS `renderer.test.ts` "fundo padrão transparente": com `transparentDefault`, a célula de bg 0 chama `clearRect`.
- [ ] **Step 2:** `go test ./internal/bridge/ -run Gfx` e `cd ui && npx vitest run src/gfxlayer.test.ts src/frame.test.ts src/renderer.test.ts` → FAIL.
- [ ] **Step 3:** implementar. Camada da frente: `pointer-events:none`, acima do canvas; de trás: abaixo do canvas, com o fundo do tema no host. Quando `hasBehind()` muda, `renderer.transparentDefault` muda e marca tudo para redesenho. `resize` do front manda `cw`/`ch` (px CSS da célula); a sessão chama `SetCellPx` e põe `X = cols*cw`, `Y = rows*ch` no `pty.Winsize`.
- [ ] **Step 4:** `make test` → PASS.
- [ ] **Step 5:** `git commit -m "feat(ui): camada de imagens sobre o canvas (protocolo v5)"`

### Task 5: iTerm2 (OSC 1337)

**Files:**
- Create: `internal/screen/iterm.go`, `internal/screen/iterm_test.go`, `internal/screen/testdata/gfx/` (PNG 16×32, JPEG, GIF, WebP pequenos)
- Modify: `internal/screen/osc.go` (`case 1337`), `go.mod` (`golang.org/x/image`)

**Interfaces:**
- Consumes: `placeGfx`, `placeholderGfx`, `CellPx`, `Options.Gfx`.
- Produces: `func parseITermFile(args string) (itermFile, error)` com `inline`, `width`, `height` (strings cruas), `preserveAspectRatio` (padrão true), `size`, `name`; `func cellsFor(spec string, px, cellPx, avail int) (int, bool)` para `N`, `Npx`, `N%`, `auto`.

- [ ] **Step 1: testes**
  - `TestITermInlinePNG`: PNG 16×32 com célula 8×16 → `placeGfx` 2×2; store recebeu os bytes com `image/png`; cursor 2 linhas abaixo.
  - `TestITermWidthCells` (`width=10` → 10 colunas, altura pela proporção), `TestITermWidthPercent` (`width=50%` com 20 colunas → 10), `TestITermPx` (`height=64px` → 4 linhas), `TestITermNoAspect` (`preserveAspectRatio=0`, `width=4;height=4` → 4×4).
  - `TestITermNotInlineIgnored`: sem `inline=1` → nada.
  - `TestITermMultipart`: `MultipartFile=inline=1` + dois `FilePart=` + `FileEnd` → uma imagem igual à inteira.
  - **RF 5** `TestITermBadBase64` e `TestITermTruncatedPNG` → nada colocado, sem pânico; `TestITermUnknownFormat` (bytes aleatórios de 100 B) → placeholder `formato não suportado`; `TestITermTooBig` (cabeçalho PNG 20000×20000) → placeholder `imagem grande demais`.
- [ ] **Step 2:** `go test ./internal/screen/ -run ITerm -v` → FAIL.
- [ ] **Step 3:** implementar: `image.DecodeConfig` (png, jpeg, gif + `x/image/bmp`, `x/image/webp`) só para o tamanho; os bytes originais vão para o store.
- [ ] **Step 4:** `go test ./internal/screen/` → PASS.
- [ ] **Step 5:** `git commit -m "feat(screen): imagens do iTerm2 (OSC 1337)"`

### Task 6: Sixel

**Files:**
- Create: `internal/sixel/sixel.go`, `internal/sixel/sixel_test.go`, `internal/screen/sixel.go`, `internal/screen/sixel_test.go`
- Modify: `internal/screen/csi.go` (`dcs` com final `q`; `CSI ? Pi;Pa;Pv S` XTSMGRAPHICS), `internal/screen/modes.go` (modo 80 DECSDM)

**Interfaces:**
- Produces: `func sixel.Decode(p2 int, data []byte, maxW, maxH int) (*image.NRGBA, error)` — `"Pan;Pad;Ph;Pv` (raster), `#Pc;Pu;Px;Py;Pz` (cor; Pu 1 = HLS, 2 = RGB em %), `!n` (repetição), `$` (volta ao começo da banda), `-` (próxima banda), caracteres `?`..`~`; paleta inicial VT340 de 16 cores; `p2 == 1` → pixels não pintados transparentes, senão cor 0 da paleta; tamanho = raster se veio, senão o maior pintado; acima de `maxW×maxH` → erro.

- [ ] **Step 1: testes**
  - `TestDecodeSingleSixel`: `#0;2;100;0;0~` → imagem 1×6 vermelha.
  - `TestDecodeRepeatAndBands`: `"1;1;4;12#1;2;0;100;0!4~-!4~` → 4×12 toda verde.
  - `TestDecodeHLS`: `#1;1;120;50;100` (HLS do VT340: 120° = verde) → pixel verde.
  - `TestDecodeTransparent`: `p2=1`, só a banda de cima pintada, raster 2×12 → pixels de baixo com alfa 0.
  - `TestDecodeTooBig`: raster 5000×10 → erro.
  - Screen `TestSixelPlaces`: DCS `0;1;q` + imagem 16×32 → PNG no store, `placeGfx` 2×2, cursor abaixo, na coluna inicial.
  - `TestSixelDECSDM`: com `CSI ? 80 h`, imagem no canto (0,0) e cursor parado.
  - `TestXTSMGRAPHICS`: `CSI ? 1;1 S` → `ESC[?1;0;256S`; `CSI ? 2;1 S` → `ESC[?2;0;4096;4096S`; outro → `ESC[?<Pi>;3;0S`.
  - **RF 5** `TestSixelEmpty`: DCS `q` + ST → nada colocado.
- [ ] **Step 2:** `go test ./internal/sixel/ ./internal/screen/ -run 'Decode|Sixel|XTSM' -v` → FAIL.
- [ ] **Step 3:** implementar.
- [ ] **Step 4:** `go test ./internal/sixel/ ./internal/screen/` → PASS.
- [ ] **Step 5:** `git commit -m "feat(screen): imagens Sixel"`

### Task 7: Kitty graphics — transmitir, posicionar, apagar, consultar

**Files:**
- Create: `internal/screen/kittygfx.go`, `internal/screen/kittygfx_test.go`
- Modify: `internal/screen/screen.go` (`APCDispatch` → `kittyGfx`)

**Interfaces:**
- Consumes: `placeGfx`, `dropGfx`, `GfxStore`, `CellPx`.
- Produces: estado por tela (principal e alternativa compartilham as imagens, como no kitty): `images map[uint32]*kImage` (`key`, `w`, `h` px, número `I`), `placements map[[2]uint32]uint32` (`(i,p)` → id da posição), transmissão em pedaços pendente; `func (s *Screen) kittyGfx(data []byte)`.

Regras (do protocolo do kitty; o que não está aqui responde `EINVAL`):
- Chaves `a t f o s v S O i I p m q x y w h X Y c r C z d U`.
- `a=t` guarda; `a=T` guarda e posiciona; `a=p` posiciona imagem guardada; `a=d` apaga; `a=q` consulta (valida e responde, não guarda); `a=f|a|c` → `ENOTSUP`.
- `t=d` (padrão) base64 no payload; `t=f` e `t=t` payload = caminho em base64: arquivo regular, ≤ 64 MiB; `t=t` apaga o arquivo depois só se estiver numa pasta temporária (`os.TempDir()`, `/tmp`, `/dev/shm`) e o nome tiver `tty-graphics-protocol`; `t=s` → `EBADF`.
- `f=24|32` (RGB/RGBA cru, exige `s` e `v`) e `f=100` (PNG); `o=z` → zlib. O Go converte 24/32 para PNG antes do store.
- `m=1` pedaço com mais por vir; só o primeiro traz as chaves (os seguintes só `m` e `q`).
- Recorte `x,y,w,h` em px → o Go recorta e grava um PNG novo para a posição. `X,Y` → `OffX/OffY`. `c,r` em células; sem eles, pelo tamanho em px e `CellPx`. `z` → `Z`. `C=1` → `placeGfx(..., moveCursor=false)`.
- `(i,p)` já existente → a posição antiga sai (`dropGfx`) antes da nova.
- `d=a|A` todas visíveis; `i|I` por id (e `p` se vier); `c|C` na célula do cursor; `p|P` na célula `x,y` (1-based); `x|X` coluna; `y|Y` linha; `z|Z` por `z`. Maiúscula também libera os dados da imagem (`Store.Drop`) quando nenhuma posição sobra.
- `I` (número) → o terminal escolhe um `i` livre e a resposta traz `i` e `I`.
- Respostas `ESC _ G i=<i>[,I=<I>][,p=<p>];OK ESC \`; erros `ENOENT:…`, `EINVAL:…`, `EBADF:…`, `ENOTSUP:…`, `EFBIG:…`; `q=1` cala OK, `q=2` cala tudo; sem `i` nem `I` não responde.

- [ ] **Step 1: testes** (cada um com o store falso e as respostas capturadas):
  - `TestKittyTransmitPNGDirect` (`a=T,f=100,i=1` → `OK`, posição colocada pelo tamanho/célula).
  - `TestKittyChunked` (3 pedaços `m=1,m=1,m=0` → uma imagem igual).
  - `TestKittyRGBA` (`f=32,s=2,v=2`, 16 bytes) → PNG 2×2 no store; `TestKittyRGBZlib` (`f=24,o=z`).
  - `TestKittyFile` (arquivo PNG em `t.TempDir()`, `t=f`) e `TestKittyTempFileDeleted` (`t=t`, nome com `tty-graphics-protocol` em `os.TempDir()` → apagado; nome sem → não apagado).
  - `TestKittyShmRefused` → `EBADF`; `TestKittyAnimationNotSupported` (`a=f`) → `ENOTSUP`.
  - `TestKittyPutStored` (`a=t,i=5` e depois `a=p,i=5,c=4,r=2` → posição 4×2); **RF 5** `TestKittyPutUnknown` (`a=p,i=9`) → `ENOENT`.
  - `TestKittyReplacePlacement` (`a=p,i=5,p=1` duas vezes → só uma posição).
  - `TestKittyCrop` (`x=0,y=0,w=1,h=1` de 2×2 → PNG 1×1 no store).
  - `TestKittyNoCursorMove` (`C=1`).
  - `TestKittyDelete`: `d=i,i=5` tira as fatias e mantém dados (`a=p` depois funciona); `d=I` libera (`a=p` depois → `ENOENT`); `d=a`; `d=c`; `d=z,z=-1`.
  - `TestKittyQuery` (`a=q,i=31,s=1,v=1,f=24` com 3 bytes → `ESC_Gi=31;OK ESC\`, nada guardado).
  - `TestKittyQuiet` (`q=1` sem OK, `q=2` sem erro).
  - `TestKittyImageNumber` (`I=7` → resposta com `i=<novo>,I=7`).
- [ ] **Step 2:** `go test ./internal/screen/ -run Kitty -v` → FAIL.
- [ ] **Step 3:** implementar.
- [ ] **Step 4:** `go test ./internal/screen/ -race` → PASS.
- [ ] **Step 5:** `git commit -m "feat(screen): protocolo de imagens do kitty"`

### Task 8: Kitty — placeholders Unicode (`U=1`)

**Files:**
- Create: `internal/screen/kittyph.go`, `internal/screen/kittyph_diacritics.go` (tabela), `internal/screen/kittyph_test.go`
- Modify: `internal/screen/kittygfx.go` (`U=1` cria posição virtual), `internal/screen/frame.go` (fatias sintéticas)

**Interfaces:**
- Produces: `var rowColDiacritics []rune` — a lista de 297 diacríticos do kitty (`rowcolumn-diacritics.txt`, documentação do protocolo; é dado do Unicode, sem código copiado); `func diacriticIndex(r rune) int` (−1 se não for); posição virtual `virtual map[uint32]uint32` (id da imagem → id de def).

Regra: célula com `U+10EEEE`; o cluster traz até 3 diacríticos: linha, coluna, byte alto do id. Id da imagem = cor do texto (RGB 24 bits, ou índice 256) | byte alto << 24; id da posição = cor do sublinhado (opcional). Sem diacrítico de linha/coluna: herda da célula à esquerda (mesma linha, coluna +1). Fatias da linha: corridas de células consecutivas da mesma imagem e linha, com colunas consecutivas → `GfxRef{ID: def virtual, Row: linha, X: x inicial, C0: coluna inicial, N: tamanho}`. Calculadas no `TakeFrame` para as linhas enviadas, sem gravar em `Line.Gfx`.

- [ ] **Step 1: testes**
  - `TestPlaceholderRun`: `a=T,U=1,i=42,c=3,r=2,f=100` + duas linhas impressas com FG `38;5;42` e `U+10EEEE` + diacríticos (linha 0 col 0, depois só `U+10EEEE` herdando) → `FrameRow.Gfx` das duas linhas: `{Row:0,X:0,C0:0,N:3}` e `{Row:1,…}`.
  - `TestPlaceholderRGBId` (FG `38;2;0;1;2` → id 0x000102).
  - `TestPlaceholderUnknownImage` → sem fatias.
  - `TestPlaceholderScrollsWithText` (texto rolado na região → fatias acompanham, porque vêm das células).
  - `TestDiacriticTable` (`len == 297`, primeiro `U+0305`, todos distintos, `diacriticIndex(0x0305) == 0`).
- [ ] **Step 2:** `go test ./internal/screen/ -run 'Placeholder|Diacritic' -v` → FAIL.
- [ ] **Step 3:** implementar.
- [ ] **Step 4:** `go test ./internal/screen/ -race` → PASS.
- [ ] **Step 5:** `git commit -m "feat(screen): placeholders Unicode do kitty"`

### Task 9: Documentação e teste na janela real

**Files:**
- Create: `docs/midia.md` (protocolos suportados, limites, o que não funciona: tmux passthrough, animação do kitty, `t=s`)
- Modify: `README.md`, `CHANGELOG.md` (Não lançado › Adicionado: "Imagens na saída: iTerm2, Sixel e Kitty…"), `PLANO.md` (Fase 4: primeiro item marcado com link do plano), `docs/conformidade.md` (DA1 com sixel, XTSMGRAPHICS, XTWINOPS 14/16)

- [ ] **Step 1:** escrever os docs.
- [ ] **Step 2:** `make test` → PASS; `make build`.
- [ ] **Step 3: E2E** (no webrun ou na janela): `yazi` numa pasta com PNG/JPEG (prévia aparece e troca ao mudar de arquivo, some ao sair); `printf` de uma sequência iTerm2 gerada em teste; Sixel e Kitty pelos arquivos de `testdata/gfx` (`cat`); se `chafa`/`timg` estiverem instalados, `chafa -f sixel foto.png`, `chafa -f kitty`, `timg -pi`, `timg -pk`; `nvim` com image.nvim fica para o usuário (configuração dele). Anotar no ledger o que foi visto.
- [ ] **Step 4:** `git commit -m "docs: imagens na saída (iTerm2, Sixel, Kitty)"`
