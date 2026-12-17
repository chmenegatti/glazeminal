# Nomes de mídia clicáveis — plano

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** nomes de imagem/vídeo na saída ficam sublinhados (pontilhado) e um clique simples os abre.

**Architecture:** o front acha os nomes de mídia por linha (regex em TS) e desenha o pontilhado; clique simples sobre um deles manda o `open-at` que já existe. O Go reconhece nome solto de vídeo no `hints` (para o `hintAt` do clique) e avisa o front da tela alternativa.

**Tech Stack:** Go, TypeScript (vitest, happy-dom).

**Spec:** `docs/superpowers/specs/2026-12-17-media-links-design.md`

## Global Constraints

- Imagem: `png jpg jpeg gif webp svg bmp ico avif`; vídeo: `mp4 webm mkv mov m4v ogv` (sem diferenciar maiúsculas) — iguais a `internal/media`.
- Pontilhado = estilo de sublinhado 4 do renderer; cor do texto.
- Sem sublinhado nem clique simples na tela alternativa ou com mouse do app.
- Clique simples: botão 0, sem Ctrl/Shift/Alt/Meta, `detail === 1`, abre no mouseup se não arrastou.

## Review Focus

- Nome no meio de outro (`x.png.bak`, `férias.png` inteiro, `foto😀.png`) — front e Go precisam concordar no trecho.
- Duplo/triplo clique e Alt+arrastar não abrem.
- Sair do vim (tela alternativa → normal) volta a sublinhar.
- Linha com cluster largo (emoji/CJK) antes do nome: colunas do trecho batem com as células.
- Clique simples fora de nome de mídia continua só limpando a seleção.

---

### Task 1: Go — vídeo solto no hints e `alt` nos modos

**Files:** `internal/hints/hints.go`, `internal/hints/hints_test.go`, `internal/session/session.go`, `internal/session/session_test.go`

- [ ] Teste `TestFindBareVideoName`: `Find(rows("aula.mp4  clipe.WEBM  nota.txt  x.mp4.part"))` → `path:aula.mp4`, `path:clipe.WEBM`.
- [ ] Teste de sessão: depois de `ESC[?1049h`, chega `"t":"modes"` com `"alt":true`; depois de `ESC[?1049l`, `"alt":false`.
- [ ] Ver falhar; regex de nome solto ganha `mp4|webm|mkv|mov|m4v|ogv`; `modesMsg.Alt bool json:"alt"` de `s.scr.Modes().AltScreen`.
- [ ] `go test ./internal/hints ./internal/session` verde; commit `feat(hints): nome solto de vídeo e tela alternativa nos modos`.

### Task 2: Front — achar, desenhar e abrir

**Files:** criar `ui/src/medialinks.ts` + `.test.ts`; mudar `ui/src/renderer.ts`, `ui/src/input.ts`, `ui/src/input.test.ts`, `ui/src/panes.ts`, `ui/src/renderer.test.ts`

**Interfaces:**
- `mediaSpans(row: string): { start: number; end: number }[]` — colunas em caracteres (como `urlSpan`).
- `mediaSpanAt(row: string, col: number): { start: number; end: number } | null`
- `hoverAt(link, row, col, ctrl, media: boolean)` — sem link/URL e com `media`, devolve o trecho de mídia e `pointer: true` sem Ctrl.
- `plainClickOpens(e: {button, ctrlKey, shiftKey, altKey, metaKey, detail}, appMouse: boolean, onMedia: boolean): boolean`
- `Renderer.setMediaLinks(on: boolean)`; `Renderer.mediaLinks(): boolean`; `Renderer.mediaSpansOf(row: number)` (para teste).
- `TermModes` ganha `alt: boolean`.

- [ ] Testes `medialinks.test.ts`: `'foto.png  aula.MP4  leia.txt  x.png.bak'` → `[{0,8},{10,18}]`; `'férias.png'` inteiro; `'./a/b.jpg'` e `'/x/y.webm'` inteiros; `'foto😀.png'` → nada; `mediaSpanAt` dentro/fora.
- [ ] Testes `input.test.ts`: `hoverAt(0,'a.png',1,false,true)` → `{link:0, span:{0,5}, pointer:true}`; com `media=false` → nulo; URL continua com prioridade. `plainClickOpens`: verdadeiro só no caso plano; falso com cada modificador, `detail 2`, `appMouse`, fora de mídia, botão 1/2.
- [ ] Teste renderer: frame com `foto.png` na linha 0 → `mediaSpansOf(0)` = `[{0,8}]`; após `setMediaLinks(false)` → `[]`.
- [ ] Ver falhar; implementar. Renderer recalcula os trechos da linha em `drawRow` (só quando ligado) e `drawDecorations` usa estilo 4 quando a célula não tem sublinhado próprio, está num trecho e não está sob o hover. Input: `mousemove` passa `r.mediaLinks()` ao `hoverAt`; `mousedown` com `plainClickOpens` → `toOpen = openAt`. Panes: no `modes`, `alt` em `view.modes` e `renderer.setMediaLinks(!alt && !mouse)`.
- [ ] `pnpm test` e `pnpm build` verdes; commit `feat(ui): nomes de imagem e vídeo sublinhados abrem com clique`.

### Task 3: Docs

- [ ] `docs/glz.md` (seção de abrir), README "E também", CHANGELOG `[Não lançado]`. `make test` verde; commit `docs: clique em nomes de mídia`.
