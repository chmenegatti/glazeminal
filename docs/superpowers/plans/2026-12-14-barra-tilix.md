# Barra de abas estilo Tilix Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Pôr na barra de abas botões de nova aba, split, busca e um menu ☰, numa linha só.

**Architecture:** `#tabs` ganha estrutura fixa criada uma vez em `Panes`: grupo esquerdo, faixa de abas (`.tabstrip`, a única parte que `drawTabs` redesenha) e grupo direito. ☰ reusa `ContextMenu` com itens de uma função pura nova `appMenuItems`; as ações passam por `Panes.runMenu`.

**Tech Stack:** TypeScript, Vite, Vitest (node, sem DOM), CSS puro.

**Spec:** `docs/superpowers/specs/2026-12-14-barra-tilix-design.md`

## Global Constraints

- Sem dependência nova; ícones em SVG inline.
- Barra continua com 28 px de altura, uma linha.
- Textos em pt-BR. Tooltips: `Nova aba`, `Dividir à direita`, `Dividir abaixo`, `Buscar`, `Menu`, seguidos de ` (<atalho>)` quando houver atalho configurado.
- Itens do ☰, nesta ordem: Perfil…, Preferências…, Abrir configuração…, —, Hints, Ajuda.

## Review Focus

- Clicar em ☰ com o menu aberto deve fechá-lo, não reabrir.
- Clicar nos botões não pode tirar o foco do terminal (teclado segue no painel).
- Tooltips devem refletir atalhos após recarregar a config (não só no boot).
- Muitas abas: botões dos grupos laterais nunca somem; só a faixa encolhe.
- Busca/split sem painel focado (janela recém-aberta): nada quebra.

---

### Task 1: `appMenuItems`

**Files:**
- Modify: `ui/src/contextmenu.ts`
- Test: `ui/src/contextmenu.test.ts`

**Interfaces:**
- Produces: `export function appMenuItems(keys: Record<string, string[]>): MenuItem[]`

- [ ] **Step 1: teste** — `describe('appMenuItems')`:
  - ids na ordem `['profile_switch','preferences','open_config','sep','hints','help']` (sep como `'sep'`);
  - rótulos `Perfil…`, `Preferências…`, `Abrir configuração…`, `Hints`, `Ajuda`;
  - com `keys = { preferences: ['ctrl+comma'] }`, item preferences tem `chord === formatChord('ctrl+comma')`.
- [ ] **Step 2:** `cd ui && pnpm vitest run src/contextmenu.test.ts` → FAIL (não exportado).
- [ ] **Step 3:** implementar reaproveitando os rótulos de `SPECS` (lista de ids `APP_IDS`, busca o rótulo em SPECS).
- [ ] **Step 4:** mesmo comando → PASS.
- [ ] **Step 5:** commit `feat(ui): itens do menu ☰`.

### Task 2: barra com botões e ☰

**Files:**
- Modify: `ui/src/panes.ts` (construtor, `drawTabs`, `applyConfig`, novo `appMenu`), `ui/src/style.css`, `README.md` (linha da barra, se houver seção de interface)

**Interfaces:**
- Consumes: `appMenuItems(keys)`; `runMenu(v, id, at)` existente; `windowAction`.

- [ ] **Step 1:** no construtor, montar `#tabs` = `.tb-left` (botões `newtab`, `split-right`, `split-down`) + `.tabstrip` + `.tb-right` (`search`, `menu`). `drawTabs` passa a redesenhar só `.tabstrip` (sem o "+" no fim).
- [ ] **Step 2:** ações: nova aba → `{t:'action', action:'new-tab'}`; splits → `runMenu(focused, 'split_right'|'split_down', …)`; busca → `openSearch(focused)`; sem painel focado, não faz nada. ☰ → `this.menu.open(window.innerWidth, barBottom, appMenuItems(this.keys), id => this.runMenu(...), () => this.kb?.focus())`; guardar se o menu estava aberto no `mousedown` do ☰ e, nesse caso, não reabrir no click (toggle).
- [ ] **Step 3:** `updateToolbarTitles()` define os tooltips com `formatChord(keys[id][0])`; chamar no construtor e em `applyConfig`.
- [ ] **Step 4:** CSS: grupos `flex: 0 0 auto`, `.tabstrip { flex: 1; min-width: 0; display: flex; overflow: hidden }`; botões 26×22 com ícone SVG 16 px `stroke: currentColor`, hover `#333`, separador sutil entre grupo esquerdo e faixa.
- [ ] **Step 5:** `make test` → tudo verde; build (`cd ui && pnpm build`, `go build -o $SCRATCH/webrun ./tools/webrun`) e conferir no Chrome: cada botão, ☰ abre/fecha/teclado, foco continua no terminal, muitas abas, tooltip após mudar atalho na config.
- [ ] **Step 6:** commit `feat(ui): barra de abas com botões de split, busca e menu`.
