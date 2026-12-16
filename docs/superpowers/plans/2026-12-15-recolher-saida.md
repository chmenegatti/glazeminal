# Recolher a saída (#37, parte 2) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Recolher e abrir a saída de um comando terminado (clique na barra, aviso "▸ N linhas" ou menu), com o Go escondendo intervalos de linhas na tradução tela ↔ histórico.

**Architecture:** `internal/screen` guarda intervalos escondidos (`folds`) e passa a traduzir linha visível ↔ linha absoluta pulando-os; `viewport` conta linhas exibidas. Frame v4 leva, por linha, um u32 com as linhas escondidas logo abaixo e o bit 3 na marca. A tela desenha o aviso e torna barra/aviso/menu clicáveis, mandando `{t:"fold", pane, sel:{row}}`.

**Tech Stack:** Go (`internal/screen`, `internal/bridge`, `internal/session`), TypeScript + vitest (+ happy-dom) em `ui/src`.

**Spec:** `docs/superpowers/specs/2026-12-15-recolher-saida-design.md`

## Global Constraints

- Só bloco `CmdDone` com saída não vazia recolhe; intervalo = do `Output` até a linha antes do próximo prompt (o texto do copiar saída).
- `viewport` = linhas exibidas acima do fim; máximo = exibidas − `rows`; `Frame.ScrollbackLen` = esse máximo.
- Abrir sozinho: escrita/IL/DL/região/ED/EL em linha escondida; ocorrência atual da busca escondida; intervalo cujo prompt saiu do histórico some. Abrir tudo: reflow, ED 2/3, RIS, tela alternativa. Modo de mouse ligado: abre os da tela atual e recusa `fold` na tela atual.
- Com `viewport > 0`, recolher/abrir mantém a linha clicada na mesma linha da tela.
- Frame v4: cabeçalho de linha = y u16, ncl u16, mark u8 (bit 3 = escondidas logo abaixo), exit u8, folded u32 (10 bytes). `ProtocolVersion`/`PROTOCOL_VERSION` = 4.
- Textos: "Recolher saída", "Mostrar saída", aviso "▸ N linhas" (N com separador de milhar pt-BR, "▸ 1 linha" no singular), `title` do aviso "Mostrar saída".
- Commits Conventional pt-BR, sem Co-Authored-By.

## Review Focus

1. Recolher com `viewport == 0` um bloco que atravessa histórico e tela: o cursor fica na linha certa e digitar no prompt continua no lugar. Teste na Task 1 (`TestFoldCursorRow`).
2. Comando novo produzindo saída com um bloco recolhido acima: a tela continua coerente (sem linha repetida ou sumida). Teste na Task 1 (`TestFoldThenMoreOutput`).
3. Selecionar com o mouse depois de recolher: a linha clicada mapeia para a linha exibida, não para a escondida. Teste na Task 1 (`TestFoldSelectionMapping`).
4. Hints com bloco recolhido na tela: `VisibleRunes` devolve só as linhas exibidas. Teste na Task 1 (`TestFoldHidesOutput`).
5. Rolar até o topo com blocos recolhidos (e com menos linhas exibidas que `rows`): sem pânico, linhas vazias no lugar do que não existe. Teste na Task 1 (`TestFoldViewportMax`).

---

### Task 1: intervalos escondidos e tradução (Go)

**Files:**
- Create: `internal/screen/folds.go`, `internal/screen/folds_test.go`
- Modify: `internal/screen/selection.go` (`absOfVisible`), `internal/screen/scrollback.go` (`visibleLine`, `ScrollViewport`, `ScrollbackLen`, `JumpPrompt`, `VisibleRunes` se precisar), `internal/screen/search.go` (`showCurrent` usa `viewportFor`), `internal/screen/frame.go` (`CursorY`, `ScrollbackLen`, `FrameRow.Folded`, bit 3), `internal/screen/blocks.go` (reaproveitar o cálculo do intervalo do `OutputText`)

**Interfaces:**
- Produces:
  ```go
  type foldRange struct{ start, end int64 } // absolutas, inclusive; ordenados, sem sobreposição
  // em Screen: folds []foldRange
  func (s *Screen) Fold(row int) bool          // alterna o bloco da linha visível row; true se mudou
  func (s *Screen) absOfVisible(row int) int64 // pula escondidos; antes da 1ª linha guardada: < firstAbs
  func (s *Screen) visibleLine(y int) *Line    // linha vazia compartilhada (s.blank) fora do guardado
  func (s *Screen) maxViewport() int
  func (s *Screen) viewportFor(topAbs int64) int // viewport que põe topAbs na linha 0 (limitado)
  func (s *Screen) cursorRow() int             // linha visível do cursor (-1 = fora da tela)
  func (s *Screen) blockRange(abs int64) (prompt, start, end int64, ok bool) // intervalo da saída do bloco de abs
  // FrameRow.Folded uint32; FrameRow.Mark |= 8 quando Folded > 0
  ```
- Sem intervalos, toda tradução se comporta exatamente como hoje (os testes existentes continuam passando sem mudança).
- `Fold` com `viewport > 0`: depois de mudar, `viewport = viewportFor(abs da linha clicada) ` ajustado para ela continuar em `row`.

- [ ] **Step 1: testes** em `folds_test.go` (helper `foldSample`: prompt, `\r\n`, C, 3 linhas `a`,`b`,`c`, D;0, A `$ `):
  - `TestFoldHidesOutput`: 6 linhas; `Fold(0)` → true; `Dump` mostra o prompt e logo o `$ ` seguinte; `TakeFrame` linha 0 `Mark&8 != 0`, `Folded == 3`; `VisibleRunes` sem "a"/"b"/"c".
  - `TestFoldToggle`: `Fold(0)` duas vezes → tela igual à original.
  - `TestFoldRefuses`: bloco rodando (sem D), bloco sem saída, linha fora de bloco → `Fold` false.
  - `TestFoldCursorRow`: depois de recolher, `TakeFrame().CursorY` = linha do `$ ` seguinte na tela (1) e `CursorX` igual ao de antes.
  - `TestFoldPullsHistory`: tela de 4 linhas com 5 linhas antigas no histórico antes do bloco; recolher → a primeira linha visível passa a ser uma antiga (as exibidas descem).
  - `TestFoldThenMoreOutput`: recolher; escrever mais 10 linhas e outro bloco → `Dump` tem as linhas novas em ordem, sem a, b, c, e a última linha é a do cursor.
  - `TestFoldSelectionMapping`: recolher; `SelectStart(Point{0,1})`, `SelectExtend(Point{1,1})`, `SelectionText()` = "$ " (a linha exibida 1), não "a".
  - `TestFoldViewportMax`: histórico de 20 linhas + bloco recolhido; `ScrollViewport(1_000_000)` → `Viewport() == maxViewport()`; `Dump` não entra em pânico; tela de 6 linhas com só 3 linhas exibidas → linhas vazias no topo.
  - `TestFoldAnchorScrolled`: rolar para o prompt ficar na linha 2 da tela; `Fold(2)` → a linha 2 continua sendo o prompt; `Fold(2)` de novo → idem.
  - `TestFoldKeepsCopyAndJump`: `OutputText` do bloco recolhido ainda devolve "a\nb\nc"; `JumpPrompt(-1)` para no prompt recolhido.
- [ ] **Step 2:** `go test ./internal/screen -run Fold` → FAIL (`Fold` não existe).
- [ ] **Step 3:** implementar. A tradução anda das linhas absolutas de baixo para cima pulando os intervalos (laço sobre poucos intervalos, sem materializar listas).
- [ ] **Step 4:** `go test -race ./internal/screen` → PASS (inclusive todos os testes antigos).
- [ ] **Step 5:** `git commit -m "feat(screen): recolher a saída de um comando"`

### Task 2: abrir sozinho

**Files:**
- Modify: `internal/screen/folds.go`, `internal/screen/screen.go` (`mark`, `markRange`), `internal/screen/csi.go` (ED 2/3, RIS), `internal/screen/reflow.go`, `internal/screen/modes.go` (tela alternativa, modo de mouse), `internal/screen/scrollback.go` (descarte do histórico), `internal/screen/search.go` (`showCurrent`)
- Test: `internal/screen/folds_test.go`

**Interfaces:**
- Consumes: Task 1.
- Produces: `func (s *Screen) unfoldAt(abs int64)`, `func (s *Screen) unfoldAll()`, `func (s *Screen) unfoldScreen()` (os que tocam a tela atual).

- [ ] **Step 1: testes**:
  - `TestFoldOpensOnWrite`: recolher bloco na tela; `ESC[3;1H` + "X" sobre uma linha escondida → `len(s.folds) == 0`.
  - `TestFoldOpensOnErase`: idem com `ESC[3;1H ESC[2K`; e com DL (`ESC[M`) numa região que inclui linha escondida.
  - `TestFoldOpensOnSearch`: `Search` de "b" (só na saída escondida) → bloco aberto e a ocorrência visível.
  - `TestFoldDroppedOnClearResizeRIS`: três casos (ED 2, `Resize`, `\x1bc`) → sem intervalos; e ED 3.
  - `TestFoldAltScreen`: recolher; `ESC[?1049h` → sem intervalos; `Fold` na tela alternativa → false.
  - `TestFoldPrunedWhenHistoryDrops`: histórico de 5 linhas; recolher; 50 linhas novas → sem intervalos, sem pânico.
  - `TestFoldMouseMode`: recolher bloco na tela; `ESC[?1000h` → aberto; com o modo ligado, `Fold` num bloco na tela → false; num bloco só no histórico → true.
- [ ] **Step 2:** `go test ./internal/screen -run Fold` → FAIL nos novos.
- [ ] **Step 3:** implementar.
- [ ] **Step 4:** `go test -race ./internal/screen` → PASS.
- [ ] **Step 5:** `git commit -m "feat(screen): saída recolhida abre ao escrever, buscar ou limpar"`

### Task 3: frame v4 e mensagem `fold`

**Files:**
- Modify: `internal/bridge/protocol.go`, `internal/bridge/bridge_test.go` (golden `frame_v4.bin`, apaga o v3), `ui/src/frame.ts`, `ui/src/frame.test.ts`, `internal/session/session.go` (case `fold`), `internal/session/session_test.go`

**Interfaces:**
- Consumes: `FrameRow.Folded` (Task 1), `Fold` (Task 1).
- Produces: TS `FrameLine.folded: number`; mensagem `{t:"fold", pane, sel:{row}}` → `s.scr.Fold(row)` + `poke`.

- [ ] **Step 1: testes**: `sampleFrame` com `Folded: 70000` e `Mark: 8|3`; layout confere versão 4 e os 4 bytes depois do exit; `frame.test.ts` lê `frame_v4.bin` → `folded === 70000`. Session `TestFoldMsg`: shell `printf` com o bloco de 3 linhas, `Handle({T:"fold", Sel:{Row:0}})` → `s.scr.Dump()` sem "a".
- [ ] **Step 2:** `go test ./internal/bridge ./internal/session -run 'Encode|Fold'` e `pnpm vitest run src/frame.test.ts` → FAIL.
- [ ] **Step 3:** implementar.
- [ ] **Step 4:** mesmos comandos → PASS.
- [ ] **Step 5:** `git commit -m "feat(bridge): frame v4 e mensagem fold"`

### Task 4: tela — barra clicável, aviso e menu

**Files:**
- Modify: `ui/src/gutter.ts` (+ `foldChips`, `foldLabel`), `ui/src/gutter.test.ts`, `ui/src/renderer.ts` (guarda `folded` por linha; `onMarks` também quando muda), `ui/src/panes.ts` (barra de comando terminado com `cursor: pointer` e clique → `fold`; aviso "▸ N linhas" à direita da linha, clique → `fold`; menu), `ui/src/contextmenu.ts` (`MenuState.fold?: 'collapse' | 'expand'`; item `fold` "Recolher saída"/"Mostrar saída" depois de "Copiar saída do comando"), `ui/src/contextmenu.test.ts`, `ui/src/style.css` (`.foldchip`)

**Interfaces:**
- Consumes: `FrameLine.folded` (Task 3).
- Produces:
  ```ts
  export interface Chip { row: number; text: string } // "▸ 3 linhas"
  export function foldChips(folded: Uint32Array): Chip[];
  export function foldLabel(n: number): string; // "▸ 1 linha", "▸ 12.345 linhas"
  /** estado do menu para a linha clicada: sobe até o prompt mais próximo (mark&3 != 0) */
  export function foldStateAt(marks: Uint8Array, row: number): 'collapse' | 'expand' | undefined;
  ```
  `foldStateAt`: alguma linha de `row` até o prompt acima com bit 3 → 'expand'; prompt achado com estado 3 → 'collapse'; senão undefined (sem item).

- [ ] **Step 1: testes**: `foldLabel(1)` = "▸ 1 linha", `foldLabel(12345)` = "▸ 12.345 linhas"; `foldChips(Uint32Array.from([0,3,0]))` = `[{row:1, text:'▸ 3 linhas'}]`; `foldStateAt([3,4,4,1], 2)` = 'collapse', `foldStateAt([3|8,1], 0)` = 'expand', `foldStateAt([3|8,1], 1)` = undefined (linha 1 é outro prompt sem comando), `foldStateAt([0,0], 1)` = undefined; menu com `fold:'collapse'` tem item `fold` "Recolher saída", com 'expand' "Mostrar saída", sem `fold` não tem.
- [ ] **Step 2:** `pnpm vitest run src/gutter.test.ts src/contextmenu.test.ts` → FAIL.
- [ ] **Step 3:** implementar; `pnpm exec tsc --noEmit` limpo.
- [ ] **Step 4:** `pnpm vitest run` → PASS.
- [ ] **Step 5:** `git commit -m "feat(ui): recolher a saída pela barra, aviso e menu"`

### Task 5: docs e conferência

**Files:**
- Modify: `docs/config.md` (Shell integration: recolher), `README.md` (status), `PLANO.md` (marca a parte 2 com link)

- [ ] **Step 1:** docs.
- [ ] **Step 2:** `make test` → exit 0.
- [ ] **Step 3:** webrun + CDP com bash: `seq 50` e `true`; clicar na barra do `seq` recolhe (aviso "▸ 50 linhas", tela puxa o histórico); clicar no aviso abre; recolher, rolar para cima e conferir que nada some; buscar "37" abre o bloco; digitar no prompt depois de recolher segue normal.
- [ ] **Step 4:** `git commit -m "docs: recolher a saída (#37)"`
