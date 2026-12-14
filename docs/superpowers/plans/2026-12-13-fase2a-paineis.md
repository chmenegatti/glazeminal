# Fase 2a — Vários painéis: plano de implementação

> **Para agentes:** SUB-SKILL OBRIGATÓRIA: superpowers:executing-plans (escolhida: nativo) ou superpowers:subagent-driven-development. Os passos usam checkbox (`- [ ]`).

**Objetivo:** uma janela com abas e splits aninhados estilo Tilix, cada painel com seu próprio shell. Novo painel herda o cwd do painel atual, e dá para sincronizar a digitação entre os painéis de uma aba.

**Arquitetura:**
- Um único WebSocket multiplexa todos os painéis: frame v2 com o id do painel e mensagens do front com `pane`.
- A árvore de layout (abas → splits H/V → painéis) vive em Go, em `internal/layout`.
- `internal/workspace` junta layout e sessões: roteia mensagens, aplica ações e publica o layout num controle `{t:"layout"}`.
- O front continua em TypeScript puro. Calcula os retângulos a partir do layout, mantém um canvas e um `Renderer` por painel, desenha a barra de abas e os divisores, e transforma atalhos em ações.

**Stack:** Go 1.26 (CGO_ENABLED=0), creack/pty, coder/websocket; TypeScript + Vite + Vitest; sem React.

**Spec:** `PLANO.md` §3.2 (Janela, abas e splits) e §4 Fase 2, primeiro item. Issues #18, #19, #20 e #21. A decisão da divisão está na conversa de 2026-12-13: 1 WebSocket multiplexado, layout em Go, TS puro e atalhos do Tilix.

## Global Constraints

- Go 1.26, `CGO_ENABLED=0`; sem dependência nova em Go. No front, nada além do que já existe (sem React).
- Frame binário passa a ser **v2**: `'F'`, `ver=2`, `pane u32` logo após a versão; o resto igual ao v1. O front recusa outras versões.
- No máximo 2 frames em voo **por painel**; o ack leva `pane`.
- Atalhos padrão (configuráveis só na Fase 2b):
  - Ctrl+Shift+T: nova aba
  - Ctrl+Shift+W: fechar painel
  - Ctrl+Alt+R: split à direita
  - Ctrl+Alt+D: split abaixo
  - Alt+←/→/↑/↓: foco no vizinho
  - Ctrl+Shift+X: maximizar/restaurar
  - Ctrl+PageUp/PageDown: aba anterior/próxima
  - Ctrl+Alt+S: sincronizar input da aba
- Textos de UI em pt-BR.
- Commits em Conventional Commits, **sem** linha Co-Authored-By.
- Fechar o último painel da última aba fecha a janela. Fim de processo mantém a regra da Fase 1: a mensagem aparece no painel e a próxima tecla fecha **o painel**.

## Fora deste plano

- #29, aviso de comando longo: precisa do OSC 133 da shell integration e vai para o plano 2c.
- Restauração de sessão (#28): plano 2c.
- Config e atalhos configuráveis: plano 2b.

## Review Focus

1. **Fechar o painel em foco** dentro de splits aninhados: o irmão ocupa o lugar do pai, o foco vai para o painel mais próximo e a aba nunca fica sem painel. Teste na Task 1.
2. **Processo termina num painel que não está em foco:** só aquele painel mostra a mensagem, os outros seguem. A tecla que fecha é a do próprio painel. Teste na Task 4.
3. **Muitos splits no mesmo painel**, até painéis minúsculos: o front nunca pede `cols` < 2 ou `rows` < 1, e o resize de um painel não afeta os outros. Teste na Task 6.
4. **Input sincronizado com paste e com teclas de controle** (Ctrl+C) vai para todos os painéis da aba e só dessa aba; painéis que terminaram são pulados. Teste na Task 4.
5. **Arrastar um painel sobre ele mesmo, ou sobre o único irmão**, não perde nem duplica painel. Teste na Task 1.

---

### Task 1: Árvore de layout (#18, #19)

**Files:** Create `internal/layout/layout.go`, `internal/layout/layout_test.go`.

**Interfaces — Produces:**
```go
type PaneID uint32
type Dir uint8 // Horizontal (lado a lado) = 0, Vertical (em cima/embaixo) = 1
type Side uint8 // Left, Right, Top, Bottom
type Node struct { Pane PaneID; Dir Dir; Ratio float64; A, B *Node } // folha quando A == nil
type Tab struct { ID uint32; Root *Node; Focus PaneID; Zoomed bool; Sync bool }
type Layout struct { Tabs []*Tab; Active int }
func New() *Layout
func (l *Layout) NewTab(p PaneID) *Tab                       // vira a aba ativa, foco em p
func (l *Layout) Split(target PaneID, d Dir, p PaneID) error  // p entra depois de target (direita/abaixo), ratio 0.5, foco em p
func (l *Layout) Close(p PaneID) (tabClosed bool, err error)  // irmão sobe; foco vai para a primeira folha do irmão
func (l *Layout) SetRatio(p PaneID, d Dir, ratio float64) error // ajusta o split mais próximo de p na direção d; ratio limitada a [0.1, 0.9]
func (l *Layout) Move(p, target PaneID, s Side) error        // tira p e reinsere ao lado de target; p == target é no-op
func (l *Layout) Focus(p PaneID) error                       // também ativa a aba de p
func (l *Layout) Neighbor(p PaneID, s Side) (PaneID, bool)   // pela geometria no quadrado unitário; empate: maior sobreposição, depois o de cima/esquerda
func (l *Layout) ToggleZoom() ; func (l *Layout) ToggleSync() // na aba ativa
func (l *Layout) SelectTab(i int) ; func (l *Layout) Panes(tab int) []PaneID // ordem de folhas
func (l *Layout) Focused() PaneID
type Snapshot struct { Tabs []TabSnap `json:"tabs"`; Active int `json:"active"` }
type TabSnap struct { ID uint32 `json:"id"`; Root NodeSnap `json:"root"`; Focus PaneID `json:"focus"`; Zoomed bool `json:"zoomed"`; Sync bool `json:"sync"` }
type NodeSnap struct { Pane PaneID `json:"pane,omitempty"`; Dir Dir `json:"dir"`; Ratio float64 `json:"ratio,omitempty"`; A *NodeSnap `json:"a,omitempty"`; B *NodeSnap `json:"b,omitempty"` }
func (l *Layout) Snapshot() Snapshot
```

- [ ] **Step 1: Testes que falham:**
  - `TestSplitAndClose`: split H de 1 com 2, split V de 2 com 3, fechar 2 → raiz é H(1,3) e o foco vai para 3.
  - `TestCloseLastPaneClosesTab`: duas abas, fechar o único painel da segunda → `tabClosed == true`, ativa vira a primeira.
  - `TestSetRatioClamps`: ratio 0.95 vira 0.9 e 0.01 vira 0.1.
  - `TestMoveOntoSelfAndOnlySibling`: `Move(1,1,Right)` é no-op; com H(1,2), `Move(1,2,Bottom)` gera V(2,1); a contagem de painéis segue 2 (Review Focus 5).
  - `TestNeighbor`: em H(1, V(2,3)), Right de 1 → 2 (maior sobreposição, empate pelo de cima); Down de 2 → 3; Left de 3 → 1; Up de 1 → falso.
  - `TestCloseFocusedNested` (Review Focus 1): H(1, V(2, H(3,4))) com foco em 3; fechar 3 → V(2,4), foco 4; fechar todos até sobrar 1, sem erro e sem aba vazia.
  - `TestSnapshotJSON`: `json.Marshal` de H(1,2) tem `"dir":0` e `"ratio":0.5`, e folhas com `"pane"`.
- [ ] **Step 2:** `go test ./internal/layout/` → FAIL (pacote não existe).
- [ ] **Step 3:** Implementar. `Neighbor` calcula retângulos em [0,1]² a partir das ratios e procura candidatos cuja borda toca a borda `s` de `p`.
- [ ] **Step 4:** `go test -race ./internal/layout/` → PASS.
- [ ] **Step 5:** Commit `feat(layout): árvore de abas e splits com navegação por vizinho (#18, #19)`.

### Task 2: Frame v2 com id de painel (#19)

**Files:** Modify `internal/bridge/protocol.go`, `internal/bridge/bridge_test.go`, `internal/session/session.go` (`Options.Pane uint32`, passado ao `EncodeFrame`), `ui/src/frame.ts`, `ui/src/frame.test.ts`. Create `internal/bridge/testdata/frame_v2.bin`; remove `frame_v1.bin`.

**Interfaces — Produces:**
- `const ProtocolVersion = 2`, `const HeaderBytes = 30`.
- `func EncodeFrame(pane uint32, seq uint32, f *screen.Frame) []byte`.
- `ClientMsg` ganha `Pane uint32 \`json:"pane"\``, `Action string \`json:"action,omitempty"\``, `Dir uint8 \`json:"dir,omitempty"\``, `Ratio float64 \`json:"ratio,omitempty"\``, `Target uint32 \`json:"target,omitempty"\``, `Side uint8 \`json:"side,omitempty"\``, `Tab int \`json:"tab,omitempty"\``.
- TS: `DecodedFrame` ganha `pane: number`; `PROTOCOL_VERSION = 2`.

- [ ] **Step 1: Testes que falham:**
  - Go `TestEncodeFrameLayout` ajustado: `b[1] == 2`, `le.Uint32(b[2:]) == 9` (pane), seq em `b[6:]`, demais offsets +4.
  - `TestEncodeFrameGolden` lê `frame_v2.bin`.
  - TS `frame.test.ts` lê `frame_v2.bin` e espera `pane === 9`.
  - TS: frame com `ver=1` lança "versão de protocolo 1 não suportada".
- [ ] **Step 2:** FAIL nos dois lados.
- [ ] **Step 3:** Implementar. Gerar o golden com `-update` e conferir à mão pelo teste de layout.
- [ ] **Step 4:** `go test ./internal/bridge/ && (cd ui && pnpm test --run)` → PASS.
- [ ] **Step 5:** Commit `feat(bridge): frame v2 com id de painel e mensagens com pane (#19)`.

### Task 3: cwd do painel (#20)

**Files:** Create `internal/session/cwd.go`, `internal/session/cwd_test.go`. Modify `internal/session/session.go`.

**Interfaces — Produces:**
- `func (s *Session) Cwd() string`: o último OSC 7 com host vazio ou igual a `os.Hostname()`. Sem isso, `/proc/<pgid do foreground>/cwd` via `unix.IoctlGetInt(fd, unix.TIOCGPGRP)` (golang.org/x/sys já é dependência indireta do pty; se não for, usar `syscall` com `SYS_IOCTL`). Por último, `Options.Dir`.
- `Options` ganha `OnExit func(code int)`, chamado depois da mensagem de fim.

- [ ] **Step 1: Testes que falham:**
  - `TestCwdFromOSC7`: `printf '\033]7;file://'$(hostname)'/tmp\033\\'; sleep 1` → `Cwd() == "/tmp"`.
  - `TestCwdFromForeground`: `cd /usr && sleep 2`, sem OSC 7 → `Cwd() == "/usr"`.
  - `TestCwdRemoteHostIgnored`: OSC 7 com host `outro` → cai no foreground.
- [ ] **Step 2:** FAIL.
- [ ] **Step 3:** Implementar; `onEvent` guarda `EvCwd` num `atomic.Pointer[string]`.
- [ ] **Step 4:** `go test -race ./internal/session/` → PASS.
- [ ] **Step 5:** Commit `feat(session): cwd do painel por OSC 7 ou processo em primeiro plano (#20)`.

### Task 4: Workspace — sessões, ações e roteamento (#18, #19, #21)

**Files:** Create `internal/workspace/workspace.go`, `internal/workspace/workspace_test.go`.

**Interfaces:**
- Consumes: Task 1 (`layout.*`), Task 2 (`EncodeFrame(pane, …)`, `ClientMsg.Pane/Action/...`), Task 3 (`Cwd`, `OnExit`).
- Produces:
```go
type Options struct { Cmd []string; Out func([]byte); OnTitle func(string); OnQuit func() }
func New(o Options) *Workspace
func (w *Workspace) Handle(m bridge.ClientMsg) // thread-safe
func (w *Workspace) Reattach(out func([]byte))
func (w *Workspace) Close()
```
Mensagens (front → Go):
- `{t:"resize", pane, cols, rows}`. O primeiro resize sem nenhum painel cria a primeira aba. Um resize de painel inexistente é ignorado.
- `{t:"action", action, pane?, dir?, ratio?, target?, side?, tab?}`. Ações:
  - abas e splits: `new-tab`, `split` (dir; o novo painel começa com o tamanho do alvo até o front mandar o resize), `close`;
  - foco e navegação: `focus` (pane), `neighbor` (side), `tab` (índice), `tab-next`, `tab-prev`;
  - arranjo: `ratio` (pane, dir, ratio), `move` (pane, target, side);
  - modos: `zoom`, `sync`.
- As demais mensagens (`key`, `text`, `paste`, `mouse`, `scroll`, `select`, `copy`, `focus`, `ack`) vão para a sessão de `pane`. Com `Sync` ligado na aba, `key`, `text` e `paste` vão para todos os painéis vivos da aba.

Saída (Go → front): frames v2 de cada painel e `{t:"layout", snapshot, titles: {pane: título}}` sempre que o layout ou um título muda. Novo painel nasce em `Cwd()` do painel alvo. A tecla que chega num painel encerrado fecha esse painel. Quando o último painel fecha, chama `OnQuit`.

- [ ] **Step 1: Testes que falham** (com `sh` real, `Out` coletando as mensagens):
  - `TestFirstResizeCreatesTab`: o primeiro resize gera um `layout` com 1 aba e 1 painel.
  - `TestSplitInheritsCwd`: o painel 1 roda `cd /usr; exec sh`; split → o painel 2 tem `Cwd() == "/usr"`.
  - `TestExitInBackgroundPane` (Review Focus 2): sai o painel 2 (`exit 3`) enquanto o foco está no 1 → a tela do 2 mostra "código 3" e o 1 segue vivo; tecla no 2 → o layout fica só com o 1; tecla no 1 não fecha nada.
  - `TestSyncInputGoesToTabOnly` (Review Focus 4): duas abas; aba 1 com painéis A e B e sync ligado. Paste `"echo x"` e key Ctrl+C em A chegam em A e B (conferir pelo `Dump` da tela de cada um com `cat` no PTY), e nada chega na aba 2. Painel morto é pulado sem erro.
  - `TestCloseLastQuits`: fechar o único painel → `OnQuit` chamado uma vez.
  - `TestFramesCarryPane`: os frames emitidos trazem o pane do painel certo (`b[2:6]`).
- [ ] **Step 2:** FAIL.
- [ ] **Step 3:** Implementar. Um `sync.Mutex` guarda o layout e o mapa de sessões. As sessões chamam de volta sem a trava, como na regra da Fase 1 (eventos chegam com a tela travada). Cada sessão nasce com `Options.Pane` (Task 2).
- [ ] **Step 4:** `go test -race ./internal/workspace/ ./internal/session/` → PASS.
- [ ] **Step 5:** Commit `feat(workspace): abas, splits, foco, sync e fim de painel (#18, #19, #21)`.

### Task 5: App ligado ao workspace

**Files:** Modify `internal/app/app.go`.

- [ ] **Step 1:** Trocar a sessão única por `workspace.New`. `OnTitle` → `w.SetTitle` do painel em foco; `OnQuit` → `w.Terminate`. Recarregar a página vira `Reattach`.
- [ ] **Step 2:** `go vet ./... && go test -race ./...` → PASS; `make build` → ok.
- [ ] **Step 3:** Commit `feat(app): janela ligada ao workspace de painéis`.

### Task 6: Layout, abas e painéis no front (#18, #19)

**Files:** Create `ui/src/layout.ts`, `ui/src/layout.test.ts`, `ui/src/panes.ts`. Modify `ui/src/main.ts`, `ui/src/transport.ts`, `ui/src/style.css`, `ui/src/renderer.ts`.

**Interfaces — Produces:**
```ts
export interface NodeSnap { pane?: number; dir: 0|1; ratio?: number; a?: NodeSnap; b?: NodeSnap }
export interface LayoutSnap { tabs: { id: number; root: NodeSnap; focus: number; zoomed: boolean; sync: boolean }[]; active: number }
export interface Rect { x: number; y: number; w: number; h: number }
export const DIVIDER_PX = 4
export function paneRects(root: NodeSnap, area: Rect, zoomed?: number): Map<number, Rect> // divisor de 4 px entre A e B; zoomed ocupa a área toda
export function dividers(root: NodeSnap, area: Rect): { pane: number; dir: 0|1; rect: Rect }[] // pane = primeira folha de A
export function gridOf(r: Rect, cell: {w:number,h:number}): { cols: number; rows: number } // mínimo 2×1
```
`panes.ts` mantém `Map<pane, {div, canvas, renderer, lastGrid}>`. Para cada `layout` recebido:
- cria e destrói painéis;
- posiciona tudo com `position:absolute`;
- manda `resize` por painel quando o grid muda (debounce 50 ms);
- marca o painel em foco com borda de 1 px na cor do cursor e os painéis em sync com um ícone `⇄` no canto.

Barra de abas: 28 px; título da aba é o título do painel em foco; clique seleciona; botão `×` fecha a aba; botão `+` abre uma nova. Arrastar um divisor manda `{t:"action", action:"ratio"}`. Frames vão para o renderer do pane do frame; o ack leva `pane`.

- [ ] **Step 1: Testes que falham** (`layout.test.ts`):
  - `paneRects` de H(1,2) em 1000×600 → 1: {0,0,498,600}, 2: {502,0,498,600}.
  - Aninhado V dentro de H soma exatamente a área, sem sobreposição.
  - `zoomed` = 2 → só o 2, com a área toda.
  - `dividers` de H(1,V(2,3)) → 2 divisores, o vertical com `pane` 1.
  - `gridOf` de um retângulo 5×5 px → `{cols:2, rows:1}` (Review Focus 3).
- [ ] **Step 2:** `pnpm test --run` → FAIL.
- [ ] **Step 3:** Implementar `layout.ts`, `panes.ts` e a barra de abas; adaptar `main.ts`.
- [ ] **Step 4:** `pnpm test --run && pnpm build` → PASS.
- [ ] **Step 5:** Commit `feat(ui): abas, splits e painéis com divisores arrastáveis (#18, #19)`.

### Task 7: Entrada por painel, atalhos e arrastar painel (#19, #21)

**Files:** Modify `ui/src/input.ts`, `ui/src/input.test.ts`, `ui/src/panes.ts`.

**Interfaces — Produces:**
- `export function actionFor(e: KeyboardEvent): { action: string; dir?: 0|1; side?: 0|1|2|3 } | null` com os atalhos das Global Constraints. Ex.: Ctrl+Alt+R → `{action:"split", dir:0}`, Alt+ArrowLeft → `{action:"neighbor", side:0}`.
- `export function dropSide(r: Rect, x: number, y: number): 0|1|2|3`: o lado do retângulo mais próximo do ponto.
- `attachInput` passa a receber `focusedPane(): number` e manda `pane` em toda mensagem. O mouse usa o canvas do painel sob o ponteiro, e um clique num painel manda `{action:"focus"}`.
- Ctrl+Shift+arrastar a partir de um painel mostra a zona de soltura sobre o painel de destino e, ao soltar, manda `{action:"move", pane, target, side}`. Não há barra de título por painel nesta fase.

- [ ] **Step 1: Testes que falham:**
  - `actionFor` para cada atalho da lista.
  - Ctrl+Shift+T não vira `key` (`keyEventToMsg` → null).
  - Alt+ArrowLeft com `actionFor` ≠ null tem prioridade sobre o envio ao PTY.
  - `dropSide` nos 4 lados e no centro (o centro escolhe o lado do eixo maior).
- [ ] **Step 2:** FAIL.
- [ ] **Step 3:** Implementar.
- [ ] **Step 4:** `pnpm test --run && pnpm build` → PASS.
- [ ] **Step 5:** Verificação manual na janela, pelo dono:
  - Ctrl+Alt+R / Ctrl+Alt+D aninhados, Alt+setas, Ctrl+Shift+X, Ctrl+Shift+W até fechar a janela;
  - Ctrl+Alt+S e digitar em vários painéis; abas com Ctrl+Shift+T e Ctrl+PageDown;
  - arrastar divisor; novo split no mesmo cwd (`cd /tmp` antes); htop num painel enquanto se digita em outro.
- [ ] **Step 6:** Commit `feat(ui): atalhos do Tilix, foco por clique e mover painel (#19, #21)`.

### Task 8: Fechamento da 2a

**Files:** Modify `PLANO.md` (Fase 2, primeiro item, com o estado), `README.md` da ideia (status `em-andamento`).

- [ ] **Step 1:** `make test` → verde; flood de 100 MB num painel com outro painel aberto → drenagem ≤ 1,5 s (`-perf`).
- [ ] **Step 2:** Commit `docs: estado da Fase 2a`.
