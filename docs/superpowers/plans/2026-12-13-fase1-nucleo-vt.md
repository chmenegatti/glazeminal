# Fase 1 — Núcleo VT: plano de implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Terminal de um painel só, usável de verdade: parser VT completo em Go, tela com scrollback e reflow, entrada (teclado do kitty, mouse, paste, IME) e renderer canvas no Glaze. vim, neovim, tmux, htop, less, fzf, mc e lazygit têm de rodar sem artefatos.

**Architecture:** O Go faz tudo que é terminal. `vt` é uma máquina de estados pura que chama um `Handler`. `screen` implementa o `Handler` e guarda grade, modos, scrollback e seleção. `input` codifica teclado e mouse conforme os modos da tela. `bridge` serializa frames de linhas alteradas e fala WebSocket binário com token. `session` liga PTY, tela e ponte. O front (TypeScript + Vite, sem framework nesta fase) só decodifica frames, desenha num canvas 2D com atlas de glifos e manda eventos estruturados de volta.

**Tech Stack:** Go 1.26, `github.com/crgimenes/glaze`, `github.com/creack/pty`, `github.com/coder/websocket`, `github.com/rivo/uniseg`; TypeScript, Vite, Vitest.

**Spec:** [PLANO.md](../../../PLANO.md) §2 e §3.1, issues #3–#17 do milestone "Fase 1 — Núcleo VT" e [spike-fase0/RESULTADO.md](../../../spike-fase0/RESULTADO.md). O spike (`spike-fase0/`) é referência de abordagem, não código a reaproveitar.

## Global Constraints

- Build com `CGO_ENABLED=0`. Nenhuma dependência com CGo.
- Linux primeiro: GTK4 + webkitgtk-6.0 (o padrão do Glaze). macOS e Windows ficam para a Fase 8.
- Módulo `github.com/chmenegatti/terminal-glaze` na raiz. `spike-fase0/` continua um módulo separado e intocado.
- Ponte: WebSocket binário em `127.0.0.1` com token aleatório de 128 bits na query, e no máximo 2 frames em voo.
- `TERM=xterm-256color` e `COLORTERM=truecolor` no processo filho. Terminfo próprio só depois.
- Parser sem alocação no caminho quente (`go test -bench` mostra `0 allocs/op` em texto ASCII/SGR) e vazão ≥ 200 MB/s, o piso medido no spike.
- Strings OSC/DCS/APC limitadas a `vt.MaxStringLen = 1 << 20` bytes. O excesso é descartado sem erro.
- Commits em Conventional Commits, em pt-BR, referenciando a issue (`(#N)`) e **sem** trailer `Co-Authored-By`.
- Textos de UI e mensagens de erro em pt-BR.

## Review Focus

1. **Leitura do PTY cortada em qualquer byte** (no meio de UTF-8, de CSI ou de OSC) → a tela fica idêntica à da entrada inteira. O executor de golden tests (Task 3) roda cada caso também byte a byte.
2. **Caractere largo ou emoji na última coluna, ou sobrescrevendo metade de um largo** → nunca sobra meia célula órfã. Testes na Task 3.
3. **Resize extremo** (1×1, 500×200, dentro da tela alternativa, com o cursor na borda) → sem panic, cursor ajustado, conteúdo preservado pelo reflow. Testes na Task 6.
4. **Colar texto contendo `\x1b[201~`** (injeção para sair do bracketed paste) → a sequência é removida antes de ir para o PTY. Teste na Task 8.
5. **Processo do shell termina** com a janela aberta → aparece `[processo terminou com código N — pressione uma tecla para fechar]`, e a próxima tecla fecha a janela. Teste na Task 11.

---

## Estrutura de arquivos

```
cmd/terminal-glaze/main.go          entrada: flags (-debug), chama app.Run
internal/vt/params.go               Params (parâmetros e subparâmetros)
internal/vt/parser.go               máquina de estados + Handler
internal/screen/cell.go             Color, Attr, Cell, Line
internal/screen/screen.go           Screen: lock, Write, Resize, cursor, print
internal/screen/csi.go              despacho CSI/ESC/C0
internal/screen/sgr.go              SGR
internal/screen/modes.go            Modes, DEC/ANSI set/reset, respostas
internal/screen/scrollback.go       ring buffer + viewport
internal/screen/reflow.go           rewrap no resize
internal/screen/osc.go              OSC + eventos
internal/screen/selection.go        seleção e extração de texto
internal/screen/frame.go            Frame/FrameRow e TakeFrame
internal/screen/dump.go             Dump() para golden tests
internal/screen/testdata/*.txtar    casos golden
internal/input/key.go               teclado legado + kitty
internal/input/mouse.go             mouse X10/1006/1016
internal/input/paste.go             paste e focus
internal/bridge/protocol.go         EncodeFrame + mensagens JSON
internal/bridge/server.go           HTTP+WS com token
internal/session/session.go         PTY + Screen + loop de flush
internal/app/app.go                 janela Glaze + assets embutidos
ui/                                 Vite + TS: src/{main,transport,frame,renderer,atlas,input}.ts
docs/conformidade.md                checklist de apps, vttest, esctest2, latência por câmera
Makefile, .github/workflows/ci.yml
```

---

### Task 1: Estrutura do repositório e CI (#3)

**Files:** Create `go.mod`, `cmd/terminal-glaze/main.go`, `internal/app/app.go`, `ui/{package.json,tsconfig.json,vite.config.ts,index.html,src/main.ts}`, `Makefile`, `.github/workflows/ci.yml`, `.gitignore`.

**Interfaces:**
- Produces: `app.Run(opts app.Options) error` com `Options{Debug bool}`; `app.Assets fs.FS` (embed de `ui/dist`); alvos `make ui`, `make build`, `make test`, `make dev`.

- [ ] **Step 1:** `go mod init github.com/chmenegatti/terminal-glaze`; adicionar glaze, pty, websocket, uniseg.
- [ ] **Step 2:** Scaffold do Vite (vanilla-ts) em `ui/`, com Vitest. `vite build` gera `ui/dist`; `internal/app` faz `//go:embed all:dist` a partir de um `ui/embed.go` (pacote `ui`, `var Dist embed.FS`).
- [ ] **Step 3:** `app.Run` abre uma janela Glaze 1000×700 com título `terminal-glaze` e uma página que diz `ok`, servida por um `http.FileServerFS` em loopback.
- [ ] **Step 4:** Makefile: `ui` (`cd ui && pnpm i && pnpm build`), `build` (`make ui && CGO_ENABLED=0 go build -o bin/terminal-glaze ./cmd/terminal-glaze`), `test` (`go vet ./... && go test -race ./... && cd ui && pnpm test --run`), `dev`.
- [ ] **Step 5:** CI no `ubuntu-latest`: setup Go 1.26 + Node 22 + pnpm; `make test` e `make build`. Testes de GUI ficam fora do CI.
- [ ] **Step 6:** Rodar `make build && ./bin/terminal-glaze`. Esperado: janela com "ok".
- [ ] **Step 7:** Commit `chore: estrutura do repositório, Makefile e CI (#3)`.

### Task 2: Parser VT (#4)

**Files:** Create `internal/vt/params.go`, `internal/vt/parser.go`, `internal/vt/parser_test.go`, `internal/vt/fuzz_test.go`.

**Interfaces:**
- Produces:
```go
const MaxParams = 32
const MaxStringLen = 1 << 20
type Params struct{ /* vals [MaxParams]int32; sub [MaxParams]bool; n int */ }
func (p *Params) Len() int
func (p *Params) Get(i, def int) int      // ausente ou 0 → def
func (p *Params) Raw(i int) (v int, ok bool) // distingue 0 de ausente
func (p *Params) Sub(i int) []int          // subparâmetros ':' após o parâmetro i
type Handler interface {
    Print(r rune)
    PrintASCII(b []byte)                   // corrida 0x20–0x7e; b só vale durante a chamada
    Execute(b byte)                        // C0 e C1 de 8 bits
    ESCDispatch(inter []byte, final byte)
    CSIDispatch(p *Params, priv byte, inter []byte, final byte)
    OSCDispatch(data []byte)               // sem terminador
    DCSDispatch(p *Params, priv byte, inter []byte, final byte, data []byte)
    APCDispatch(data []byte)
}
func NewParser(h Handler) *Parser
func (p *Parser) Write(b []byte)
```
Estados segundo o diagrama de Paul Williams (vt100.net/emu/dec_ansi_parser): ground, escape, escape_intermediate, csi_entry/param/intermediate/ignore, osc_string, dcs_entry/param/intermediate/passthrough/ignore, sos_pm_apc_string. UTF-8 é decodificado no ground, com bytes inválidos virando U+FFFD. CAN/SUB abortam a sequência. ST aceita `ESC \` e BEL (em OSC).

- [ ] **Step 1: Testes que falham** em `parser_test.go`, com um `recorder` que grava as chamadas como strings:
  - `TestCSIParams`: `"\x1b[1;38:2::10:20:30m"` → `CSI m params=[1,38] sub(1)=[2,0,10,20,30]`.
  - `TestPrivateAndIntermediate`: `"\x1b[?1049h"` → `priv='?' final='h' [1049]`; `"\x1b[0 q"` → `inter=" " final='q'`.
  - `TestOSCTerminators`: `"\x1b]0;título\x07"` e `"\x1b]0;título\x1b\\"` → `OSC "0;título"` nos dois.
  - `TestUTF8AndInvalid`: `"ç\xff日"` → `Print('ç') Print(U+FFFD) Print('日')`.
  - `TestSplitEverywhere`: para cada caso acima, alimentar byte a byte dá o mesmo registro.
  - `TestCANAborts`: `"\x1b[12\x18A"` → `Print('A')`, sem CSI.
  - `TestStringLimit`: OSC com 2 MiB → `OSCDispatch` recebe `MaxStringLen` bytes, ou nada; nunca mais que isso.
  - `TestTooManyParams`: 100 parâmetros → `Len()==MaxParams`, sem panic.
- [ ] **Step 2:** `go test ./internal/vt/` → FAIL (símbolos indefinidos).
- [ ] **Step 3:** Implementar. Buffers de string reaproveitados (zero alocação); corridas ASCII saem por `PrintASCII`.
- [ ] **Step 4:** `FuzzParser` (sementes = casos acima): sem panic, e nenhum handler recebe string acima de `MaxStringLen`. `BenchmarkParser` com 8 MiB de texto+SGR → ≥ 200 MB/s e `0 allocs/op`.
- [ ] **Step 5:** `go test ./internal/vt/ && go test -fuzz FuzzParser -fuzztime 30s ./internal/vt/ && go test -bench . -benchmem ./internal/vt/` → PASS e metas atingidas.
- [ ] **Step 6:** Commit `feat(vt): parser de máquina de estados DEC/ANSI (#4)`.

### Task 3: Tela — grade, cursor, impressão, CSI/ESC básicos e golden tests (#5, #7, #15)

**Files:** Create `internal/screen/{cell,screen,csi,dump}.go`, `internal/screen/golden_test.go`, `internal/screen/testdata/*.txtar`.

**Interfaces:**
- Consumes: `vt.Handler`, `vt.NewParser`.
- Produces:
```go
type Color uint32 // 0 padrão | 0x01000000|índice | 0x02000000|RGB
type Attr uint16  // Bold, Dim, Italic, Blink, Inverse, Invisible, Strike, Overline, WideHead, WideTail; sublinhado em 3 bits (UnderlineMask): 0 nenhum,1 simples,2 duplo,3 ondulado,4 pontilhado,5 tracejado
type Cell struct { Ch rune; Cluster uint32; FG, BG, UL Color; Attr Attr; Link uint16 }
type Line struct { Cells []Cell; Wrapped bool }
type Options struct { Scrollback int; Reply func([]byte); Event func(Event) }
func New(cols, rows int, o Options) *Screen
func (s *Screen) Write(b []byte)        // trava, alimenta o parser
func (s *Screen) Resize(cols, rows int) // nesta task: corta/preenche; reflow vem na Task 6
func (s *Screen) Dump() string          // linhas sem espaço à direita + "cursor=x,y"
func (s *Screen) Cluster(id uint32) string
```
Grapheme clusters via `uniseg`: o primeiro rune vai em `Ch`; clusters de vários runes vão numa tabela (`Cluster` = id > 0). Largura pelo `uniseg.StringWidth`. Rune combinante que chega sozinho é anexado ao cluster da célula anterior. Linhas são slices de ponteiros, e o scroll gira ponteiros como no spike.

Cobertura de CSI/ESC nesta task: CUU/CUD/CUF/CUB/CNL/CPL/CHA/CUP/HVP/VPA/HPA/HPR/VPR, ED (0–3), EL, ECH, ICH, DCH, IL, DL, SU, SD, DECSTBM, DECSC/DECRC (ESC 7/8 e CSI s/u), IND, NEL, RI, RIS, HTS, TBC, CHT, CBT, REP, DECALN, além das C0 BS, HT, LF, VT, FF, CR e BEL (→ `Event` Bell).

- [ ] **Step 1: Executor golden** `golden_test.go`: cada `testdata/*.txtar` tem `-- size --` (`80x24`), `-- input --` (com escapes `\x1b`, `\r`, `\n` interpretados) e `-- want --` (saída de `Dump()`). Cada caso roda duas vezes: entrada inteira e byte a byte.
- [ ] **Step 2: Casos que falham:** `print_wrap.txtar` (auto-wrap e scroll), `cup_erase.txtar`, `insert_delete.txtar`, `scroll_region.txtar` (LF no fim da região rola só a região), `tabs.txtar`, `wide_last_col.txtar` (`日` na coluna 80 vai para a próxima linha e a coluna 80 fica vazia), `wide_overwrite.txtar` (escrever `a` sobre a metade direita de `日` → a metade esquerda vira espaço), `combining.txtar` (`é` ocupa uma célula), `emoji_zwj.txtar` (👨‍👩‍👧 ocupa 2 células, um cluster), `rep.txtar`, `decaln.txtar`.
- [ ] **Step 3:** `go test ./internal/screen/` → FAIL.
- [ ] **Step 4:** Implementar até passar.
- [ ] **Step 5:** `go test -race ./internal/screen/` → PASS.
- [ ] **Step 6:** Commit `feat(screen): grade, cursor, edição e golden tests (#5, #7, #15)`.

### Task 4: SGR completo (#5)

**Files:** Create `internal/screen/sgr.go`, `testdata/sgr_*.txtar`. Modify `dump.go`: com `-- want-attrs --`, o golden compara também os atributos, em notação compacta por célula (`[b,fg=1:3,bg=2:0a0b0c,ul=3]`).

- [ ] **Step 1: Casos que falham:** 0/1/2/3/4/5/7/8/9/53 e seus resets (21 = sublinhado duplo, 22, 23, 24, 25, 27, 28, 29, 55); 30–37/90–97/39; 40–47/100–107/49; `38;5;n`, `38;2;r;g;b`, `38:2::r:g:b`, `38:2:r:g:b`; `4:0`..`4:5`; `58`/`59` (cor do sublinhado); SGR vazio = 0; `38;5` incompleto é ignorado sem afetar os parâmetros seguintes.
- [ ] **Step 2:** FAIL → implementar → PASS.
- [ ] **Step 3:** Commit `feat(screen): SGR completo com sublinhado estilizado e colorido (#5)`.

### Task 5: Modos, tela alternativa e respostas (#5, #9)

**Files:** Create `internal/screen/modes.go`, `modes_test.go`, `testdata/modes_*.txtar`.

**Interfaces:**
- Produces:
```go
type MouseTracking uint8 // MouseOff, MouseX10(9), MouseNormal(1000), MouseButton(1002), MouseAny(1003)
type MouseEncoding uint8 // EncDefault, EncSGR(1006), EncSGRPixels(1016)
type CursorStyle uint8   // Block, Underline, Bar (DECSCUSR 0–6; ímpar = pisca)
type Modes struct {
    AppCursor, AppKeypad, AutoWrap, Origin, Insert, ReverseVideo bool
    CursorVisible, CursorBlink bool; CursorStyle CursorStyle
    AltScreen, BracketedPaste, FocusEvents, SyncOutput bool
    Mouse MouseTracking; MouseEnc MouseEncoding
    KittyFlags uint8 // topo da pilha do CSI > u
}
func (s *Screen) Modes() Modes
```
DEC privados: 1, 5, 6, 7, 12, 25, 47, 1047, 1048, 1049, 9, 1000, 1002, 1003, 1004, 1006, 1016, 2004, 2026. ANSI: 4 (IRM), 20 (LNM). Respostas via `Options.Reply`: DA1 `\x1b[?62;22;52c`, DA2 `\x1b[>1;10;0c`, DA3, DSR 5/6 (respeitando o DECOM), DECRQM (`CSI ? Ps $ p` → `CSI ? Ps;Pm $ y`, com 0–4 corretos), XTVERSION (`CSI > q` → `DCS > | terminal-glaze <versão> ST`), DECSCUSR, kitty `CSI > flags u` / `CSI < n u` / `CSI = flags;mode u` / `CSI ? u` (pilha de até 16).
SyncOutput (2026): enquanto ativo, `TakeFrame` (Task 9) devolve nil; o modo se desliga sozinho após 150 ms, para nunca congelar a tela.

- [ ] **Step 1: Testes que falham:** `TestAltScreen1049` (salva o cursor, limpa, restaura a tela principal intacta); `TestDECRQM` (`?2004` antes e depois de ligar → `;2$y` e `;1$y`; modo desconhecido → `;0$y`); `TestDSRWithOrigin`; `TestKittyStack` (push 1, push 3, `CSI ? u` → `\x1b[?3u`, pop → `\x1b[?1u`); `TestXTVERSION`; `TestSyncTimeout` (relógio injetável via `Options.Now func() time.Time`).
- [ ] **Step 2:** FAIL → implementar → PASS (`go test -race ./internal/screen/`).
- [ ] **Step 3:** Commit `feat(screen): modos DEC/ANSI, tela alternativa e respostas (#5, #9)`.

### Task 6: Scrollback e reflow (#6)

**Files:** Create `internal/screen/scrollback.go`, `reflow.go`, `scrollback_test.go`, `reflow_test.go`.

**Interfaces:**
- Produces:
```go
func (s *Screen) ScrollbackLen() int
func (s *Screen) Viewport() int           // 0 = no fim; n = n linhas acima
func (s *Screen) ScrollViewport(delta int) // limitado a [0, ScrollbackLen]
func (s *Screen) Resize(cols, rows int)   // agora com reflow
```
Ring buffer de `*Line` com capacidade `Options.Scrollback` (padrão 10 000). Só a tela principal alimenta o scrollback, e só quando a região de scroll é a tela inteira. Saída nova volta o viewport para 0. O reflow reagrupa as linhas lógicas (sequências com `Wrapped`) da tela principal e do scrollback, e reposiciona o cursor na mesma célula lógica. A tela alternativa só corta ou preenche.

- [ ] **Step 1: Testes que falham:** `TestScrollbackCap` (capacidade 100, 500 linhas → `ScrollbackLen()==100`, guardando as mais recentes); `TestReflowNarrowWiden` (linha de 100 chars em 80 colunas → 50 colunas → 120 colunas: o texto lógico é o mesmo e `Wrapped` está correto); `TestReflowCursor` (o cursor no meio do texto continua sobre o mesmo caractere); `TestReflowWideBoundary` (largo que cai na borda após o reflow é empurrado para a linha seguinte); `TestResizeExtremes` (1×1, 500×200, alternada ↔ principal, cursor na borda: sem panic, cursor dentro dos limites); `TestViewportResetOnOutput`; `BenchmarkScrollFlood` (100 MiB com scrollback 10 000 → ≥ 150 MB/s).
- [ ] **Step 2:** FAIL → implementar → PASS.
- [ ] **Step 3:** Commit `feat(screen): scrollback em ring buffer e reflow no resize (#6)`.

### Task 7: OSC e eventos (#8)

**Files:** Create `internal/screen/osc.go`, `osc_test.go`.

**Interfaces:**
- Produces:
```go
type Event interface{ isEvent() }
type EvBell struct{}
type EvTitle struct{ Title string }
type EvCwd struct{ Host, Path string }            // OSC 7 file://host/path, decodificado
type EvClipboard struct{ Target string; Data []byte } // OSC 52 escrita; a aplicação decide a permissão
type EvColorsChanged struct{}
type Palette struct{ Colors [256]uint32; FG, BG, Cursor uint32 }
func (s *Screen) Palette() Palette
func (s *Screen) Link(id uint16) (uri string, ok bool)
```
OSC 0/2 título (o 1 é ignorado); 4 (define/consulta, `?` responde `rgb:rrrr/gggg/bbbb`); 10/11/12 (define/consulta); 104/110/111/112 (reset); 7; 8 (hyperlink: `Cell.Link` recebe o id; ids com `id=` igual são reaproveitados; a tabela é limpa quando nenhuma célula referencia o id, varrendo no scroll); 52 só escrita (consulta `?` é ignorada por segurança); 133 é aceito e ignorado (a Fase 2 usa). Cores aceitam `rgb:`, `#rrggbb` e nomes X11 básicos (os 16 da paleta).

- [ ] **Step 1: Testes que falham:** `TestOSCTitle`, `TestOSC7Decode` (`file://host/home/c%C3%A9sar` → `Path=/home/césar`), `TestOSC8LinkCells` (texto entre abrir e fechar tem `Link` igual e `Link(id)` devolve a URI), `TestOSC52WriteOnly` (consulta não gera `Reply`), `TestOSC4Query`, `TestOSC11Set`.
- [ ] **Step 2:** FAIL → implementar → PASS.
- [ ] **Step 3:** Commit `feat(screen): OSC de título, cores, cwd, hyperlinks e clipboard (#8)`.

### Task 8: Codificação de entrada — teclado, mouse, paste, foco (#10)

**Files:** Create `internal/input/{key,mouse,paste}.go` e testes.

**Interfaces:**
- Consumes: `screen.Modes`.
- Produces:
```go
type Mods uint8 // Shift=1, Alt=2, Ctrl=4, Super=8, CapsLock=64, NumLock=128 (bits do kitty)
type Key struct {
    Code string // KeyboardEvent.code ("KeyA", "ArrowUp", "F5", "Numpad1"…)
    Key  string // KeyboardEvent.key
    Text string // texto produzido (vazio para teclas de função)
    Mods Mods
    Kind uint8  // 1 press, 2 repeat, 3 release
}
func EncodeKey(k Key, m screen.Modes) []byte  // nil = não envia (ex.: release sem flag 2)
type MouseAction uint8 // Press, Release, Move, WheelUp, WheelDown
type Mouse struct{ Col, Row, PX, PY int; Button int; Action MouseAction; Mods Mods }
func EncodeMouse(e Mouse, m screen.Modes) []byte // nil se o modo não reporta esse evento
func EncodePaste(text string, m screen.Modes) []byte
func EncodeFocus(in bool, m screen.Modes) []byte
```
Legado: o mesmo comportamento do xterm (`modifyOtherKeys` desligado). Setas/Home/End com SS3 em AppCursor e `CSI 1;mod X` com modificador; F1–F4 em SS3, F5–F12 em `CSI n ~`; Alt = prefixo ESC; Ctrl+letra = C0; Backspace = DEL (Ctrl+Backspace = BS). Kitty: flags 1 (desambiguar), 2 (eventos), 4 (alternativas), 8 (tudo como escape), 16 (texto associado), seguindo a especificação em sw.kovidgoyal.net/kitty/keyboard-protocol. `EncodePaste` remove `\x1b[201~` e `\x1b[200~` do texto, troca `\r\n`/`\n` por `\r` e embrulha se `BracketedPaste`. Mouse: no default, coordenadas > 223 não são enviadas; 1006 usa `M`/`m`; 1016 usa pixels.

- [ ] **Step 1: Testes que falham (tabelas):** setas normal × AppCursor × Ctrl (`\x1b[A`, `\x1bOA`, `\x1b[1;5A`); `Alt+x` → `\x1bx`; `Ctrl+c` → `\x03`; F5 → `\x1b[15~`; kitty flag 1: `Ctrl+i` → `\x1b[105;5u` e `Escape` → `\x1b[27u`; flag 2 release → `\x1b[97;1:3u`; flag 8 `a` → `\x1b[97u`; `TestPasteInjection` (`"a\x1b[201~rm -rf ~\n"` com bracketed → `"\x1b[200~arm -rf ~\r\x1b[201~"`); mouse 1006 press/release/move com botão 1003; wheel → botões 64/65; default com coluna 300 → nil; foco `\x1b[I`/`\x1b[O` só com 1004.
- [ ] **Step 2:** FAIL → implementar → PASS (`go test ./internal/input/`).
- [ ] **Step 3:** Commit `feat(input): teclado legado e kitty, mouse, paste seguro e foco (#10)`.

### Task 9: Seleção e frames (#11, #14)

**Files:** Create `internal/screen/selection.go`, `frame.go` e testes.

**Interfaces:**
- Produces:
```go
type SelMode uint8 // SelChar, SelWord, SelLine, SelBlock
type Point struct{ Col, Row int } // Row relativo ao viewport visível
func (s *Screen) SelectStart(p Point, mode SelMode)
func (s *Screen) SelectExtend(p Point)
func (s *Screen) SelectClear()
func (s *Screen) SelectionText() string  // linhas com Wrapped juntadas, sem espaços à direita, '\n' entre linhas lógicas
type FrameRow struct{ Y int; Cells []Cell; Clusters map[int]string; Selected []bool }
type Frame struct {
    Cols, Rows, CursorX, CursorY int
    Cursor CursorStyle; CursorVisible, CursorBlink bool
    Viewport, ScrollbackLen int
    Rows []FrameRow
    Palette *Palette   // != nil só quando mudou
    Title *string      // != nil só quando mudou
}
func (s *Screen) TakeFrame() *Frame // linhas sujas do viewport; nil se nada mudou ou SyncOutput ativo
```
A seleção guarda coordenadas absolutas (índice no scrollback + linha) e sobrevive ao scroll. Palavra = sequência sem espaço nem `()[]{}<>"'│`. A seleção é limpa quando a saída altera alguma linha selecionada. `TakeFrame` também marca como sujas as linhas onde o cursor estava e onde está agora.

- [ ] **Step 1: Testes que falham:** `TestSelectionAcrossWrap` (texto com wrap volta sem `\n`); `TestSelectionWord`; `TestSelectionBlock`; `TestSelectionScrolls` (seleção feita, 3 linhas de saída, `SelectionText` inalterado); `TestTakeFrameDamage` (escrever na linha 5 → frame só com a linha 5; segunda chamada → nil); `TestTakeFrameCursorMove` (só o cursor mudou → frame com as 2 linhas); `TestTakeFrameViewport` (`ScrollViewport(3)` → frame cheio com o conteúdo do scrollback).
- [ ] **Step 2:** FAIL → implementar → PASS.
- [ ] **Step 3:** Commit `feat(screen): seleção e frames com damage por linha (#11, #14)`.

### Task 10: Protocolo da ponte e servidor (#11)

**Files:** Create `internal/bridge/{protocol,server}.go`, testes, `internal/bridge/testdata/frame_v1.bin`.

**Interfaces:**
- Consumes: `screen.Frame`.
- Produces:
```go
const ProtocolVersion = 1
func EncodeFrame(seq uint32, f *screen.Frame) []byte
func EncodeControl(v any) []byte // 'C' + JSON
type ClientMsg struct {
    T string `json:"t"` // key|text|paste|mouse|resize|scroll|ack|select|copy|focus
    Key *input.Key `json:"key,omitempty"`; Mouse *input.Mouse `json:"mouse,omitempty"`
    Text string `json:"text,omitempty"`; Cols, Rows, Delta, N int
    Sel *SelMsg `json:"sel,omitempty"`; In bool `json:"in,omitempty"`
}
type SelMsg struct{ Op string; Col, Row int; Mode uint8 } // Op: start|extend|clear
type Server struct{ /* … */ }
func NewServer(assets fs.FS, onConn func(c *Conn)) (*Server, error) // escuta 127.0.0.1:0
func (s *Server) URL() string                                     // http://127.0.0.1:P/?token=…
func (c *Conn) Send(b []byte) error
func (c *Conn) Recv() (ClientMsg, error)
```
Frame binário v1, little endian:
```
'F' u8 | ver u8 | seq u32 | cols u16 | rows u16 | cx u16 | cy u16
cursor u8 (bit0 visível, bit1 pisca, bits2-3 estilo) | flags u8 (bit0 paleta, bit1 título)
viewport u32 | sblen u32 | nrows u16
[paleta: 259 × u32 (256, fg, bg, cursor)] [título: u16 len + UTF-8]
nrows × ( y u16 | nclusters u16 | nclusters × (x u16 | len u16 | UTF-8) | cols × célula )
célula (20 bytes): ch u32 (bit31 = célula selecionada) | fg u32 | bg u32 | ul u32 | attr u16 | link u16
```
O token é comparado com `subtle.ConstantTimeCompare`. A página e o `/ws` recusam requisições sem token, e só uma conexão WS por vez é aceita (a segunda leva 409).

- [ ] **Step 1: Testes que falham:** `TestEncodeFrameGolden` (frame fixo → bytes idênticos a `testdata/frame_v1.bin`, gerado por `go test -update`); `TestServerRejectsBadToken` (403 na página e no `/ws`); `TestServerSingleConn`; `TestRoundTrip` (cliente WS de teste manda `{"t":"resize","cols":90,"rows":30}` e recebe um frame enviado).
- [ ] **Step 2:** FAIL → implementar → PASS.
- [ ] **Step 3:** Commit `feat(bridge): protocolo de frame v1 e servidor WebSocket com token (#11)`.

### Task 11: Sessão e aplicação de ponta a ponta

**Files:** Create `internal/session/session.go`, `session_test.go`. Modify `internal/app/app.go`, `cmd/terminal-glaze/main.go`.

**Interfaces:**
- Consumes: `screen`, `input`, `bridge`.
- Produces:
```go
type Session struct{ /* … */ }
func Start(cmd []string, cols, rows int, out func([]byte)) (*Session, error) // out recebe frames/controles prontos
func (s *Session) Handle(m bridge.ClientMsg)
func (s *Session) Done() <-chan int // código de saída
func (s *Session) Close()
```
O shell vem de `$SHELL` (fallback `/bin/sh`), com `-l`, cwd `$HOME` e env + `TERM`/`COLORTERM`/`TERM_PROGRAM=terminal-glaze`. O loop de flush segue o spike: dispara a cada leitura ou ack, com no máximo 2 frames em voo. `EvTitle` muda o título da janela via `Dispatch`. `EvClipboard` vira controle `{"t":"clipboard","data":base64}`, e o front escreve no clipboard (a confirmação por permissão fica para a Fase 3; nesta fase OSC 52 é aceito). `EvBell` vira `{"t":"bell"}`. Quando o processo termina, a sessão escreve na tela `\r\n[processo terminou com código N — pressione uma tecla para fechar]`, e a próxima tecla manda `{"t":"close"}`, que fecha a janela.

- [ ] **Step 1: Testes que falham** (sem GUI, com `out` capturado): `TestEchoRoundTrip` (cmd `cat`, `Handle(key 'a')`, um frame acaba contendo `a`); `TestExitMessage` (cmd `sh -c "exit 3"` → `Done()` dá 3 e a tela contém a mensagem com `código 3`); `TestCloseAfterExit` (tecla depois da saída → controle `close`); `TestBackpressure` (cmd `cat` de 5 MiB sem acks → no máximo 2 frames emitidos; depois dos acks, termina).
- [ ] **Step 2:** FAIL → implementar → PASS (`go test -race ./internal/session/`).
- [ ] **Step 3:** `app.Run` passa a usar `bridge.Server` + `session.Start` e navega a janela para `URL()`. O front ainda é um placeholder.
- [ ] **Step 4:** Commit `feat(session): PTY, tela e ponte ligados; fim de processo tratado`.

### Task 12: Renderer canvas (#12)

**Files:** Create `ui/src/{transport,frame,renderer,atlas,palette}.ts`, `ui/src/frame.test.ts`, `ui/src/atlas.test.ts`. Modify `ui/src/main.ts`.

**Interfaces:**
- Consumes: frame v1 (Task 10) e `internal/bridge/testdata/frame_v1.bin`.
- Produces:
```ts
export interface DecodedFrame { seq: number; cols: number; rows: number; cx: number; cy: number;
  cursor: { visible: boolean; blink: boolean; style: 0|1|2 }; viewport: number; sblen: number;
  palette?: Uint32Array; title?: string;
  rows: { y: number; ch: Uint32Array; fg: Uint32Array; bg: Uint32Array; ul: Uint32Array;
          attr: Uint16Array; link: Uint16Array; selected: Uint8Array; clusters: Map<number,string> }[] }
export function decodeFrame(buf: ArrayBuffer): DecodedFrame
export class Transport { constructor(url: string); onFrame?: (f: DecodedFrame)=>void; onControl?: (c: any)=>void; send(msg: object): void }
export class Renderer { constructor(canvas: HTMLCanvasElement, font: FontSpec); apply(f: DecodedFrame): void; cellSize(): {w:number,h:number}; gridFor(px: {w:number,h:number}): {cols:number,rows:number} }
export interface FontSpec { family: string; sizePx: number; lineHeight: number }
```
O renderer guarda o modelo da grade, aplica o frame na hora e desenha as linhas sujas no próximo rAF, mandando um `ack` com o número de frames aplicados. O atlas é um `OffscreenCanvas` com chave `cluster|bold|italic|fg` e LRU de 4096 glifos. Desenha: fundos em corridas, sublinhados nos 5 estilos com cor `ul`, tachado, sobrelinha, dim (alfa 0,5), invisível, inverso (troca fg/bg), seleção (overlay com a cor de seleção), cursor nos 3 estilos (piscando a 530 ms quando `blink` e a janela tem foco; vazado quando sem foco). O DPR vem de `devicePixelRatio` e é atualizado por `matchMedia`. Fonte padrão: `"JetBrains Mono", "DejaVu Sans Mono", monospace`, 14 px, line-height 1,2. Uma flag de URL `?desync=1` liga `getContext('2d', {alpha:false, desynchronized:true})` e o desenho imediato (sem rAF), para a medição da Task 14.

- [ ] **Step 1: Testes que falham (Vitest):** `decodeFrame` lê `frame_v1.bin` e confere cols, rows, cursor, cluster, flag de seleção e paleta; `Atlas` devolve a mesma entrada para a mesma chave e despeja a menos usada acima de 4096.
- [ ] **Step 2:** `pnpm test --run` → FAIL → implementar → PASS.
- [ ] **Step 3:** Verificação manual: `make dev`, rodar `printf` de teste de cores (`for i in {0..255}; do printf "\e[48;5;${i}m %3d" $i; done`), truecolor, sublinhados `\e[4:3m` e emoji. Tudo aparece correto.
- [ ] **Step 4:** Commit `feat(ui): renderer canvas com atlas de glifos, estilos, cursor e DPR (#12)`.

### Task 13: Entrada no front: teclado, IME, paste, mouse, scroll, clipboard (#13, #14)

**Files:** Create `ui/src/input.ts`, `ui/src/input.test.ts`. Modify `main.ts`.

**Interfaces:**
- Consumes: `Transport.send`, `Renderer.cellSize`, mensagens da Task 10.
- Produces: `export function keyEventToMsg(e: KeyboardEvent): object | null` (monta `{t:"key", key:{code,key,text,mods,kind}}`; atalhos locais devolvem null).

Um `<textarea>` invisível, posicionado sobre o cursor, recebe o foco e os eventos de composição. Durante `isComposing`, as teclas são ignoradas; `compositionend` manda `{t:"text"}`. Dead keys pt-BR (`´` + `a` = `á`) chegam como `text`. Atalhos locais nesta fase: Ctrl+Shift+C copia (pede `copy`; a resposta `{"t":"copy","text":…}` vai para `navigator.clipboard`), Ctrl+Shift+V cola (`paste`), Shift+PageUp/PageDown rola o viewport, Ctrl+= / Ctrl+- / Ctrl+0 mudam o tamanho da fonte (resize). Mouse: se o modo do app reporta mouse e Shift não está apertado, manda `mouse`; senão, seleção (`select` start/extend; duplo clique = palavra, triplo = linha, Alt+arrastar = bloco). Roda sem mouse reportado: `scroll` de 3 linhas por notch; na tela alternativa vira setas (como no xterm, `alternateScroll`). O foco da janela manda `focus`. Resize do container (ResizeObserver, debounce de 50 ms) manda `resize` com `gridFor`.

- [ ] **Step 1: Testes que falham:** `keyEventToMsg` para `a`, `Ctrl+c`, `ArrowUp` com Shift, `F5`, evento com `isComposing` (→ null) e `Ctrl+Shift+C` (→ null, atalho local).
- [ ] **Step 2:** FAIL → implementar → PASS.
- [ ] **Step 3:** Verificação manual: digitar `ação`, `é`, `ç` e `ñ` no zsh; colar texto multilinha no vim com `:set paste` desligado (não deve autoindentar em cascata); selecionar palavra/linha/bloco e copiar; rolar o scrollback; mouse no htop e no mc.
- [ ] **Step 4:** Commit `feat(ui): teclado, IME, paste, mouse, seleção e scroll (#13, #14)`.

### Task 14: Conformidade, latência e critério da fase (#15, #16, #17)

**Files:** Create `docs/conformidade.md`. Modify `PLANO.md` (marcar a Fase 1).

- [ ] **Step 1:** Rodar o `vttest` (menus 1, 2, 3, 6, 8 e 11.6) e registrar em `docs/conformidade.md` o que passa e o que falha. Falhas viram issues novas no milestone da Fase 1, ou da Fase 2 se não bloquearem o critério.
- [ ] **Step 2:** Rodar o esctest2 dentro do terminal (`esctest.py --expected-terminal=xterm`), registrar a taxa de aprovação e as falhas por categoria.
- [ ] **Step 3:** Checklist de apps em `docs/conformidade.md`: vim, neovim, tmux (splits + mouse), htop, less, fzf, mc, lazygit. Cada um com uma linha "ok / problema", e capturas em `docs/img/`.
- [ ] **Step 4:** Procedimento de latência por câmera em `docs/conformidade.md` (celular a 240 fps, 30 teclas, Ghostty × terminal-glaze × terminal-glaze `?desync=1`, contar frames entre a tecla tocar e o caractere aparecer). Os números ficam com o dono do projeto e vão para a #16.
- [ ] **Step 5:** `go test -bench . ./internal/vt/ ./internal/screen/` e flood de 100 MB (o mesmo arquivo do spike). Registrar e conferir: parser ≥ 200 MB/s, nenhum rAF > 50 ms.
- [ ] **Step 6:** Commit `docs: conformidade, latência e critério da Fase 1 (#15, #16, #17)`.
