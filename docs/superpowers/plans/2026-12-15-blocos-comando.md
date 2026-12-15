# Blocos por comando (#37, parte 1) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Barra de status por comando na margem do painel e copiar a saída de um comando (menu e ação `copy_output`), a partir das marcas OSC 133 da shell integration.

**Architecture:** `screen.Line` guarda o estado do comando na linha do prompt e a marca de início de saída; o frame v3 leva 2 bytes por linha e um bit "marcas vistas" no cabeçalho; a tela guarda as marcas por linha visível e desenha barras (divs) numa margem de 4 px à esquerda do canvas. Copiar saída é uma mensagem `copy-output` que o Go responde com `copy` ou `toast`.

**Tech Stack:** Go (`internal/screen`, `internal/bridge`, `internal/session`, `internal/config`), TypeScript + vitest (+ happy-dom) em `ui/src`.

**Spec:** `docs/superpowers/specs/2026-12-15-blocos-comando-design.md`

## Global Constraints

- Estados do comando (2 bits): 0 nenhum, 1 prompt sem comando, 2 rodando, 3 terminou. Código de saída 0–255 (fora disso: 255).
- Barra só para estados 2 e 3: verde (ANSI 2) se terminou com 0, vermelha (ANSI 1) se ≠ 0, cinza (ANSI 8) rodando. Título: "Saiu com N" / "Rodando".
- Margem esquerda fixa `GUTTER = 4` px por painel; barra de 3 px.
- Textos: "Copiar saída do comando" (menu), "Copiar saída do último comando" (ajuda/paleta), toasts "Comando sem saída" e "Nenhum comando aqui".
- `copy_output` em `config.Actions`, padrão sem atalho (`[]`).
- `ProtocolVersion`/`PROTOCOL_VERSION` = 3.
- Commits Conventional em pt-BR, sem Co-Authored-By.

## Review Focus

1. Comando sem 133;C (Enter vazio, Ctrl+C no prompt): o 133;D chega com o prompt ainda em estado 1 — nenhuma barra deve aparecer. Teste na Task 1 (`TestBlockEmptyEnterNoState`).
2. Prompt que já saiu para o histórico quando o 133;D chega (saída longa): o estado tem que ir para a linha certa no scrollback. Teste na Task 1 (`TestBlockEndAfterScrollback`).
3. Redimensionar (reflow) uma linha de prompt marcada com wrap: estado, código e início de saída sobrevivem. Teste na Task 1 (`TestBlockMarksSurviveReflow`).
4. Linha reaproveitada (histórico cheio, scroll de região, RIS) não herda marca antiga. Teste na Task 1 (`TestBlockMarksResetOnRecycle`).
5. Painel sem shell integration: nada de barra nem item de menu. Teste na Task 2 (bit do cabeçalho zero) e Task 5 (menu sem o item).

---

### Task 1: marcas de bloco na tela (Go)

**Files:**
- Modify: `internal/screen/cell.go` (campos em `Line`, `resetMarks`), `internal/screen/osc.go` (133 A/C/D), `internal/screen/reflow.go`, `internal/screen/screen.go`, `internal/screen/scrollback.go`, `internal/screen/csi.go` (reset onde a linha é reaproveitada), `internal/screen/frame.go` (`FrameRow.Mark`, `FrameRow.Exit`, `Frame.Marks`)
- Create: `internal/screen/blocks.go` (`OutputText`, helpers de busca do prompt)
- Test: `internal/screen/marks_test.go`

**Interfaces:**
- Produces:
  ```go
  const (CmdNone, CmdIdle, CmdRunning, CmdDone uint8 = 0, 1, 2, 3)
  // em Line: Cmd uint8; Exit uint8; Output bool
  func (l *Line) resetMarks() // Prompt, Cmd, Exit, Output = zero
  // FrameRow: Mark uint8 (bits 0-1 = Cmd, bit 2 = Output), Exit uint8
  // Frame: Marks bool (alguma marca 133 já chegou nesta tela)
  func (s *Screen) OutputText(row int) (text string, ok bool)
  // row = linha visível; row < 0 = último comando terminado.
  // ok=false: não há bloco com comando ali (toast "Nenhum comando aqui").
  ```
- Regras: 133;A → `Prompt=true`, `Cmd=CmdIdle` na linha do cursor. 133;C → linha do cursor `Output=true`; prompt mais próximo em/acima do cursor (subindo pelo histórico) vai a `CmdRunning`. 133;D;N → esse prompt, se `CmdRunning`, vai a `CmdDone` com `Exit=N` (sem N = 0; fora de 0–255 = 255). Prompt visível que muda de estado fica sujo. `s.marks = true` em qualquer 133 A/C/D.
- `OutputText`: prompt mais próximo em/acima da linha; precisa estar em Running/Done e ter `Output` entre ele e o próximo prompt (senão ok=false). Texto = do início da saída até a linha antes do próximo prompt (ou a linha do cursor), wrap juntado como `SelectionText`, brancos finais e linhas vazias finais cortados.

- [ ] **Step 1: testes** em `marks_test.go` (escrever com `s.Write` e o helper existente):
  - `TestBlockStates`: `"\x1b]133;A\x07$ ls\r\n\x1b]133;C\x07a\r\nb\r\n\x1b]133;D;2\x07\x1b]133;A\x07$ "` → `s.lines[0].Cmd == CmdDone`, `Exit == 2`, `s.lines[1].Output`, `s.lines[3].Cmd == CmdIdle`.
  - `TestBlockEmptyEnterNoState`: A, `\r\n`, D;0, A → `s.lines[0].Cmd == CmdIdle`.
  - `TestBlockEndAfterScrollback`: tela de 3 linhas; A, C, 10 linhas de saída, D;1 → o prompt no histórico (`lineAt(abs)`) tem `CmdDone`, `Exit 1`.
  - `TestBlockMarksSurviveReflow`: prompt com wrap (comando maior que a largura), C, D;0; `Resize` para mais colunas e de volta → a linha do prompt mantém `CmdDone`/`Exit 0`, a de saída mantém `Output`.
  - `TestBlockMarksResetOnRecycle`: histórico de 2 linhas cheio de linhas marcadas; mais saída → nenhuma linha nova da tela tem `Cmd`/`Output`; RIS (`\x1bc`) zera marcas.
  - `TestOutputText`: o primeiro caso → `OutputText(1)` = `"a\nb"`, ok; `OutputText(0)` (clique no prompt) igual; `OutputText(-1)` igual; comando sem saída (A, cmd, C, D, A) → `""`, ok; tela sem marcas → `""`, false.
  - `TestFrameCarriesMarks`: `TakeFrame` do primeiro caso → linha 0 `Mark == 3`, `Exit == 2`; linha 1 `Mark&4 != 0`; `Frame.Marks == true`; tela sem 133 → `Frame.Marks == false`.
- [ ] **Step 2:** `go test ./internal/screen -run 'Block|OutputText|FrameCarriesMarks'` → FAIL (campos não existem).
- [ ] **Step 3:** implementar; trocar todo `Wrapped, Prompt, WidePad = false…` / reset de linha reaproveitada por `resetMarks()` + os demais campos.
- [ ] **Step 4:** `go test -race ./internal/screen` → PASS.
- [ ] **Step 5:** `git commit -m "feat(screen): marcas de bloco por comando (OSC 133)"`

### Task 2: frame v3

**Files:**
- Modify: `internal/bridge/protocol.go`, `internal/bridge/bridge_test.go`, `ui/src/frame.ts`, `ui/src/frame.test.ts`

**Interfaces:**
- Consumes: `FrameRow.Mark/Exit`, `Frame.Marks` (Task 1).
- Produces: cabeçalho de linha = y u16, nclusters u16, mark u8, exit u8 (6 bytes); bit 3 (`8`) de `flags` = `Marks`. TS: `FrameLine.mark: number`, `FrameLine.exit: number`, `DecodedFrame.marks: boolean`.

- [ ] **Step 1: testes**: Go — `TestEncodeFrameMarks`: frame com uma linha `Mark: 3, Exit: 2`, `Marks: true` → byte da versão 3, flags&8 ≠ 0, os 2 bytes depois de y/ncl são 3 e 2. TS — em `frame.test.ts`, encode à mão de um frame v3 com uma linha mark=6, exit=0 e flags 8 → `lines[0].mark === 6`, `marks === true`; o teste v2 existente vira v3.
- [ ] **Step 2:** `go test ./internal/bridge` e `cd ui && pnpm vitest run src/frame.test.ts` → FAIL.
- [ ] **Step 3:** implementar.
- [ ] **Step 4:** mesmos comandos → PASS.
- [ ] **Step 5:** `git commit -m "feat(bridge): frame v3 com marcas de bloco"`

### Task 3: `copy-output` e ação `copy_output` (Go)

**Files:**
- Modify: `internal/session/session.go` (case `copy-output`), `internal/session/session_test.go`, `internal/config/config.go` (Actions, `Default().Keys["copy_output"] = Keys{}`), `internal/config/config_test.go`, `ui/src/keys.ts` (`copy_output: []` em DEFAULT_KEYS)

**Interfaces:**
- Consumes: `OutputText` (Task 1).
- Produces: mensagem do cliente `{t:"copy-output", pane, sel?:{row}}`; resposta `{t:"copy", pane, text}` ou `{t:"toast", text:"Comando sem saída" | "Nenhum comando aqui"}`. Sem `sel` → `OutputText(-1)`.

- [ ] **Step 1: testes**: session — `TestCopyOutput` no estilo dos testes de controle existentes (`k.hasControl`): escreve no PTY falso os bytes do `TestBlockStates`, manda `copy-output` com `sel.row=1` → control `"t":"copy"` com `"text":"a\nb"`; sem marcas → toast "Nenhum comando aqui". config — `Default().Keys["copy_output"]` existe e vazio; `copy_output` em `Actions`.
- [ ] **Step 2:** `go test ./internal/session -run CopyOutput` e `go test ./internal/config` → FAIL.
- [ ] **Step 3:** implementar (sel nil → -1; ok && "" → toast sem saída).
- [ ] **Step 4:** `go test -race ./internal/session ./internal/config` → PASS.
- [ ] **Step 5:** `git commit -m "feat(session): copiar saída de um comando"`

### Task 4: margem e barras na tela

**Files:**
- Create: `ui/src/gutter.ts`, `ui/src/gutter.test.ts`
- Modify: `ui/src/layout.ts` (`GUTTER = 4`; `gridOf` desconta), `ui/src/layout.test.ts`, `ui/src/renderer.ts` (guarda `mark`/`exit` por linha visível; `onMarks?: () => void` quando mudam; `color(i: number): string`), `ui/src/panes.ts` (div `.gutter` por painel, canvas deslocado `GUTTER` px, atualiza barras em `onMarks` e na troca de paleta), `ui/src/style.css` (`.gutter`, `.cmdbar`)

**Interfaces:**
- Consumes: `FrameLine.mark/exit` (Task 2).
- Produces:
  ```ts
  export interface Bar { row: number; kind: 'ok' | 'err' | 'run'; title: string }
  export function gutterBars(marks: Uint8Array, exits: Uint8Array): Bar[];
  export const GUTTER = 4; // layout.ts
  ```
  Cor: ok → `renderer.color(2)`, err → `color(1)`, run → `color(8)`. Barra: `top = row*h`, `height = h`, largura 3 px, `title`.

- [ ] **Step 1: testes**: `gutter.test.ts` — marks `[3,4,0,2,1]`, exits `[0,0,0,0,0]` → `[{row:0,kind:'ok',title:'Saiu com 0'},{row:3,kind:'run',title:'Rodando'}]`; mark 3 exit 127 → `{kind:'err', title:'Saiu com 127'}`; estado 1 e linhas só com bit 2 → sem barra. `layout.test.ts` — `gridOf({x:0,y:0,w:84,h:20},{w:10,h:10}).cols === 8` (84−4=80).
- [ ] **Step 2:** `pnpm vitest run src/gutter.test.ts src/layout.test.ts` → FAIL.
- [ ] **Step 3:** implementar gutter, GUTTER, renderer e painel; `pnpm exec tsc --noEmit` limpo.
- [ ] **Step 4:** mesmos testes → PASS; `pnpm vitest run` inteiro → PASS.
- [ ] **Step 5:** `git commit -m "feat(ui): barra de status dos comandos na margem"`

### Task 5: menu, ação e docs

**Files:**
- Modify: `ui/src/contextmenu.ts` (item `copy_output_here` "Copiar saída do comando" depois de "Selecionar tudo", só com `MenuState.blocks`), `ui/src/contextmenu.test.ts`, `ui/src/panes.ts` (`MenuState.blocks` = último frame do painel tinha `marks`; `runMenu` `copy_output_here` → `{t:'copy-output', pane, sel:{op:'open', col, row, mode:0}}`; `runAction('copy_output')` → `{t:'copy-output', pane}` do alvo), `ui/src/renderer.ts` (guarda `marks` do frame), `ui/src/help.ts` (`['Copiar saída do último comando', 'copy_output']` em "Texto e histórico" depois de Colar), `ui/src/keyseditor.test.ts` (27 ações), `ui/src/commands.test.ts` se precisar, `docs/config.md` (tabela + seção "Blocos por comando" em Shell integration), `README.md`, `PLANO.md` (linha "Blocos por comando" vira "[x] … status e copiar saída (parte 1); recolher na parte 2" com link)

**Interfaces:**
- Consumes: Tasks 1–4.

- [ ] **Step 1: testes**: `contextmenu.test.ts` — `menuItems(keys, {hasSelection:false, link:false, blocks:true})` contém `copy_output_here` com label "Copiar saída do comando"; com `blocks:false` não contém. `keyseditor.test.ts` → 27. `commands.test.ts`: item `copy_output` com rótulo "Copiar saída do último comando" e chord `''`.
- [ ] **Step 2:** `pnpm vitest run src/contextmenu.test.ts src/keyseditor.test.ts src/commands.test.ts` → FAIL.
- [ ] **Step 3:** implementar + docs.
- [ ] **Step 4:** `make test` → exit 0.
- [ ] **Step 5:** conferir no webrun (bash com shell integration, CDP): `true`, `false`, `sleep 3` mostram barra verde/vermelha/cinza→verde; botão direito na saída de `ls` → "Copiar saída do comando" copia só a saída (clipboard pelo control `copy`); painel com `sh` sem integração não mostra barra nem item.
- [ ] **Step 6:** `git commit -m "feat(ui): copiar saída do comando no menu e na paleta (#37)"`
