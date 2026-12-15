# Paleta de comandos (#36) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ctrl+Shift+P abre uma lista com filtro de ações, temas, perfis e seções das preferências; escolher executa.

**Architecture:** A paleta é mais uma `SwitchList` (`ui/src/commandview.ts`) sobre um modelo puro (`ui/src/commands.ts`: itens, busca tolerante, recentes). Toda ação passa por `Panes.runAction`, que o menu do botão direito, o menu ☰ e a paleta usam; os atalhos locais rodam pelo mesmo `runShortcut` do teclado, exposto como `Keyboard.run`. No Go só entra a ação `command_palette`.

**Tech Stack:** Go 1.x (`internal/config`), TypeScript + vitest + happy-dom (`ui/src`).

**Spec:** `docs/superpowers/specs/2026-12-15-paleta-comandos-design.md`

## Global Constraints

- Ação nova `command_palette`, padrão `ctrl+shift+p`, em `config.Actions`, `Default().Keys` e `DEFAULT_KEYS` (TestDefaultKeysMatchUI).
- Grupos na ordem: ações, `Tema: <nome>`, `Perfil: <nome>` / `Perfil: nenhum`, `Preferências: <seção>`.
- Ações = as de `HELP_SECTIONS` com nome de ação (menos `command_palette`) + `select_all` "Selecionar tudo" + `open_config` "Abrir configuração". Rótulo = o da ajuda.
- Busca: sem acento e sem caixa; "nva aba" acha "Nova aba"; "drac" acha "Tema: dracula"; início de palavra antes de meio de palavra antes de subsequência; empate mantém a ordem.
- Recentes: até 5 ações, no topo só com filtro vazio, só em memória.
- Tema: escolher manda `theme-set` (sem prévia); perfil: `prefs-set profile`; seção: abre as preferências nela.
- Textos em pt-BR. Commits Conventional, sem Co-Authored-By.

## Review Focus

1. Ação que abre outra camada (busca, preferências, listas de tema/perfil, ajuda) escolhida na paleta: a camada abre e fica com o foco (a paleta fecha antes de rodar a ação). Teste na Task 4 (`run` chamado depois de `onClose`).
2. Estado novo (`prefs`) chega com a paleta aberta e filtro digitado: filtro e itens se mantêm, temas/perfis aparecem. Teste na Task 4.
3. Filtro sem resultado: "Nenhum comando."; Enter não faz nada. Teste na Task 4.
4. Perfil já ativo ou tema já em vigor escolhido: nada é enviado. Teste na Task 4.
5. `command_palette` desativado (`[]`) ou trocado na seção Atalhos: a ação aparece no grupo certo da tela de atalhos (não em "Outras") e o atalho novo fecha a paleta. Teste na Task 1 (grupo) e Task 4 (toggle com keys trocadas).

---

### Task 1: ação `command_palette`

**Files:**
- Modify: `internal/config/config.go` (Actions, Default)
- Modify: `internal/config/config_test.go`
- Modify: `ui/src/keys.ts` (DEFAULT_KEYS, ACTIONS `command_palette: 'commandPalette'`)
- Modify: `ui/src/input.ts` (Shortcut `'commandPalette'`, `InputCtx.openPalette?()`, case em runShortcut)
- Modify: `ui/src/help.ts` (grupo 'Ajuda': `['Paleta de comandos', 'command_palette']` primeiro)
- Modify: `ui/src/keyseditor.test.ts` (26 ações)
- Modify: `docs/config.md` (linha na tabela de atalhos)

**Interfaces:**
- Produces: Shortcut `'commandPalette'`; `InputCtx.openPalette?(): void`.

- [ ] **Step 1: testes** — em `config_test.go`, `TestCommandPaletteDefault`: `Default().Keys["command_palette"]` = `{"ctrl+shift+p"}` e `"command_palette"` está em `Actions`. Em `keyseditor.test.ts`, mudar para 26 ações e acrescentar: `keyGroups` coloca `command_palette` no grupo 'Ajuda'.
- [ ] **Step 2:** `go test ./internal/config -run 'CommandPalette|DefaultKeysMatchUI'` e `cd ui && pnpm vitest run src/keyseditor.test.ts` → FAIL.
- [ ] **Step 3:** implementar (Actions em ordem alfabética; DEFAULT_KEYS igual; help.ts; Shortcut/case `commandPalette: ctx.openPalette?.()`; docs/config.md).
- [ ] **Step 4:** mesmos comandos + `pnpm vitest run src/help.test.ts` → PASS.
- [ ] **Step 5:** `git commit -m "feat(config): ação command_palette (Ctrl+Shift+P)"`

### Task 2: modelo da paleta (`commands.ts`)

**Files:**
- Create: `ui/src/commands.ts`, `ui/src/commands.test.ts`

**Interfaces:**
- Consumes: `HELP_SECTIONS`, `formatChord` (help.ts); `SECTIONS`, `normalize` (prefs.ts).
- Produces:
  ```ts
  export type CommandKind = 'action' | 'theme' | 'profile' | 'section';
  export interface CommandItem { kind: CommandKind; id: string; label: string; chord: string; active: boolean }
  export interface CommandSources {
    keys: Record<string, string[]>; themes: string[]; activeTheme: string;
    profiles: string[]; activeProfile: string; recents: string[];
  }
  export function matchScore(q: string, label: string): number | null; // menor = melhor; null = não casa
  export function commandItems(src: CommandSources, q: string): CommandItem[];
  export function pushRecent(recents: string[], id: string): string[];
  ```
  `id`: nome da ação / nome do tema / nome do perfil (`''` = nenhum) / SectionId. `chord`: `formatChord` do primeiro atalho (só ações; `''` sem atalho). Perfis: grupo só existe se `profiles.length > 0`; `Perfil: nenhum` primeiro.

- [ ] **Step 1: testes** em `commands.test.ts`:
  - `matchScore('nova', 'Nova aba')` = 0; `matchScore('aba', 'Nova aba')` = 0 (início de palavra); `matchScore('ov', 'Nova aba')` = 1; `matchScore('nva aba', 'Nova aba')` = 2; `matchScore('xyz', 'Nova aba')` = null; `matchScore('', 'x')` = 0; `matchScore('preferencias', 'Preferências: Geral')` = 0.
  - sem filtro: primeiro item é ação `new_tab` "Nova aba" com chord "Ctrl+Shift+T"; contém `select_all` e `open_config`; não contém `command_palette`; depois das ações vêm `Tema: …`, `Perfil: nenhum`, `Perfil: …`, `Preferências: Geral`… na ordem.
  - sem perfis: nenhum item `profile`.
  - `active`: tema em vigor e perfil ativo marcados; `activeProfile ''` marca "Perfil: nenhum".
  - `commandItems(src, 'drac')` com tema `dracula` → primeiro item `{kind:'theme', id:'dracula', label:'Tema: dracula'}`.
  - recentes `['zoom','split_right']` com filtro vazio: os dois primeiros itens são zoom e split_right e não aparecem de novo; com filtro, recentes não sobem.
  - `pushRecent(['a','b'],'b')` = `['b','a']`; limite 5.
  - acento: `commandItems(src, 'aparencia')` acha "Preferências: Aparência".
- [ ] **Step 2:** `cd ui && pnpm vitest run src/commands.test.ts` → FAIL (módulo não existe).
- [ ] **Step 3:** implementar. `matchScore`: normalizar os dois; vazio → 0; `label` contém `q` começando em 0 ou após espaço/`:` → 0; contém em outro ponto → 1; `q` é subsequência de `label` → 2; senão null. Ordenar por score com sort estável.
- [ ] **Step 4:** mesmo comando → PASS.
- [ ] **Step 5:** `git commit -m "feat(ui): itens e busca da paleta de comandos"`

### Task 3: executor único de ações

**Files:**
- Modify: `ui/src/keys.ts` (`shortcutFor`), `ui/src/keys.test.ts`
- Modify: `ui/src/input.ts` (`Keyboard.run`)
- Modify: `ui/src/panes.ts` (`runAction` no lugar do corpo de `runApp` e dos casos genéricos de `runMenu`)

**Interfaces:**
- Produces: `shortcutFor(name: string): Shortcut | null` (keys.ts); `Keyboard.run(s: Shortcut): void` (roda o `runShortcut` do teclado, sem evento: prompt vai com `key` indefinida); `Panes.runAction(id: string, v?: PaneView): void`.
- `runAction`: `select_all` → `{t:'select', pane, all:true}`; `open_config` → `{t:'action', action:'open-config'}`; `copy`/`paste`/`search`/`hints` com `v` dado usam o painel `v` (como o menu faz hoje); ação de janela → `{t:'action', ...a}` com `pane: v.pane` só se `v` veio; resto → `shortcutFor(id)` → `kb.run`. `runMenu` fica só com `open_link`/`copy_link` e delega o resto a `runAction(id, v)`; `runApp(id)` vira `runAction(id)`.

- [ ] **Step 1: teste** em `keys.test.ts`: `shortcutFor('font_up')` = `'fontUp'`; `shortcutFor('split_right')` = null; `shortcutFor('nada')` = null; `shortcutFor('command_palette')` = `'commandPalette'`.
- [ ] **Step 2:** `pnpm vitest run src/keys.test.ts` → FAIL.
- [ ] **Step 3:** implementar `shortcutFor`, `Keyboard.run`, `runAction`, enxugar `runMenu`/`runApp`.
- [ ] **Step 4:** `pnpm vitest run` (suíte toda, contextmenu incluso) e `pnpm exec tsc --noEmit` → PASS, sem erros.
- [ ] **Step 5:** `git commit -m "refactor(ui): executor único de ações (menu, ☰ e paleta)"`

### Task 4: lista da paleta (`commandview.ts`)

**Files:**
- Create: `ui/src/commandview.ts`, `ui/src/commandview.test.ts` (`// @vitest-environment happy-dom`)
- Modify: `ui/src/style.css` (`.pswitch-item .cmd-chord` à direita, tom apagado; `.cmd-group` prefixo apagado)

**Interfaces:**
- Consumes: `commandItems`, `pushRecent`, `CommandItem` (Task 2); `SwitchList`, `h` (switchlist.ts); `PrefsMsg` (prefsview.ts); `SectionId` (prefs.ts).
- Produces:
  ```ts
  export class CommandPaletteView extends SwitchList<CommandItem> {
    constructor(send: (m: object) => void, keys: () => Record<string, string[]>, onClose: () => void,
                run: (id: string) => void, openPrefsAt: (s: SectionId) => void);
    update(m: PrefsMsg): void; // ignora se fechada
    refresh(): void;           // prefs-get se aberta
  }
  ```
  Opções: aria "Paleta de comandos", placeholder "Comando, tema, perfil…", empty "Nenhum comando.", toggleKey `command_palette`. `loaded = true` já ao abrir (ações não dependem do Go); `onOpen` manda `prefs-get`. Tema em vigor: campo `theme.name` `effective`; perfil ativo: `activeOf(profile, configured)`. Escolher ação: `pushRecent` e `run(id)`. Linha: rótulo (prefixo do grupo em `.cmd-group`) + `.cmd-chord`.

- [ ] **Step 1: testes** (helper que abre, digita no `.pswitch-q` e despacha `input`; Enter por keydown no `.pswitch`):
  - abre com ações já listadas antes do estado; `send` recebeu `{t:'prefs-get'}`; linha de "Nova aba" mostra "Ctrl+Shift+T".
  - `update` com temas `['dracula','nord']` e filtro "drac" já digitado → primeiro item "Tema: dracula"; filtro preservado.
  - Enter em "Tema: dracula" → `send({t:'theme-set', value:'dracula'})`; tema em vigor → nada enviado além do prefs-get.
  - perfil `work` → `send({t:'prefs-set', name:'profile', value:'work'})`; "Perfil: nenhum" com perfil ativo → `value: null`; perfil ativo → nada.
  - "Preferências: Atalhos" → `openPrefsAt('atalhos')`.
  - ação "Nova aba" → `run('new_tab')`, chamado depois do `onClose` (ordem registrada); reabrir com filtro vazio → primeiro item é "Nova aba" (recente).
  - filtro "xyz" → texto "Nenhum comando."; Enter não chama `run`.
  - keys com `command_palette: ['ctrl+alt+p']`: keydown Ctrl+Alt+P na caixa fecha.
- [ ] **Step 2:** `pnpm vitest run src/commandview.test.ts` → FAIL.
- [ ] **Step 3:** implementar + CSS.
- [ ] **Step 4:** mesmo comando → PASS.
- [ ] **Step 5:** `git commit -m "feat(ui): lista da paleta de comandos"`

### Task 5: ligar na janela + docs

**Files:**
- Modify: `ui/src/panes.ts` (campo `palette`, `openPalette()`, fechar nas outras `open*`, `captureKey`, `modalFocus`, `refreshPrefs`, update no `prefs`)
- Modify: `ui/src/main.ts` (`openPalette: () => panes.openPalette()` no InputCtx)
- Modify: `docs/config.md` (parágrafo "Paleta de comandos"), `README.md` (status), `PLANO.md` (separar a linha "Paleta de comandos e blocos por comando." em duas e marcar só a da paleta, com link para este plano)

**Interfaces:**
- Consumes: `CommandPaletteView` (Task 4), `runAction` (Task 3).
- `openPalette()`: fecha ajuda, prefs, switcher, themes e abre a paleta; `openPrefs/openProfiles/openThemes` também fecham a paleta. A paleta é criada com `run: (id) => this.runAction(id)` e `openPrefsAt: (s) => this.openPrefs(s)`.

- [ ] **Step 1:** implementar a ligação.
- [ ] **Step 2:** `make test` → exit 0.
- [ ] **Step 3:** conferir no webrun + Chrome headless (CDP, `$SC/shots-tool`): Ctrl+Shift+P abre; "drac" + Enter troca o tema; "busc" + Enter abre a barra de busca com foco nela; Esc fecha e o terminal recebe teclas.
- [ ] **Step 4:** `git commit -m "feat(ui): paleta de comandos na janela (#36)"`
