# Fase 3c-1 — Troca rápida de tema Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lista de temas (Ctrl+Shift+.) com prévia ao vivo pelo Go, confirmação gravando no perfil ou no config.toml, e prévia ao passar o mouse na galeria.

**Architecture:** Duas mensagens novas do front, `theme-preview {name}` e `theme-set {value}`, passam pela fila `prefsQueue`. A prévia aplica a paleta nas sessões sem gravar, e `name:""` restaura `w.cfg`. O front ganha uma base `SwitchList`, usada pela lista de perfis (que já existe) e pela nova lista de temas.

**Tech Stack:** Go 1.26 (BurntSushi/toml), TypeScript + Vite, Vitest em node.

**Spec:** `docs/superpowers/specs/2026-12-15-fase3c1-troca-tema-design.md`

## Global Constraints

- Ação `theme_switch`, padrão `ctrl+shift+period`; nome de tecla novo `period` (Go `NormalizeKey`, TS `NAMED.Period`), exibido como `.` por `formatChord`.
- Rótulos: menu "Tema…" (contexto, logo após "Perfil…"; ☰, logo após "Perfil…"), ajuda "Trocar tema", placeholder "Tema…".
- A prévia nunca grava em disco. `theme-preview` com nome desconhecido não muda nada.
- `theme-set`: grava no perfil ativo se ele define `theme.name`; senão `theme.name` no config.toml.
- Toda gravação passa por `prefsQueue`, como nas 3a e 3b.
- Sem dependência nova. Textos em pt-BR.

## Review Focus

- Fechar a lista por qualquer caminho sem escolher (Esc, o atalho, a ☰/menu abrindo outra camada) tem que restaurar o tema da config.
- Prévia seguida de Enter não pode piscar de volta ao tema antigo antes do watcher aplicar o novo (Enter não manda `theme-preview ""`).
- App que definiu cores (OSC 4/10/11) mantém essas cores durante a prévia e depois dela (`SetBase` já faz isso, então não trocar por outro caminho).
- Perfil ativo sem `theme.name` grava no config.toml; perfil sumido/quebrado também.
- Recarga da config com a prévia aberta: `Apply` vence; a lista segue utilizável.

---

### Task 1: Go — ação, tecla `period`, `SetTheme`

**Files:**
- Modify: `internal/config/config.go` (lista de ações, `Default().Keys`, nomes de tecla), `internal/config/set.go` ou novo `internal/config/theme_set.go`
- Test: `internal/config/config_test.go`, `internal/config/set_test.go`

**Interfaces:**
- Produces: `func SetTheme(dir, name string) (string, error)` (mesmo retorno de `Set`: aviso, erro).

- [ ] **Step 1: testes**
  - `TestDefaultKeysThemeSwitch`: `Default().Keys["theme_switch"]` == `["ctrl+shift+period"]`.
  - `TestNormalizeKeyPeriod`: `NormalizeKey("Ctrl+Shift+Period")` → `"ctrl+shift+period"`, sem erro.
  - `TestSetThemeNoProfile`: config.toml sem `profile` → `SetTheme(dir,"nord")` grava `theme.name = "nord"` no config.toml.
  - `TestSetThemeProfileDefinesTheme`: `profile = "escuro"`, `profiles/escuro.toml` com `[theme] name = "dracula"` → grava `nord` no perfil, config.toml intacto byte a byte.
  - `TestSetThemeProfileWithoutTheme`: perfil ativo só com `font.size` → grava no config.toml, perfil intacto.
  - `TestSetThemeMissingProfile`: `profile = "sumido"` sem arquivo → grava no config.toml.
- [ ] **Step 2:** `go test ./internal/config/ -run 'ThemeSwitch|Period|SetTheme'` → FAIL (indefinidos).
- [ ] **Step 3:** implementar. Perfil ativo = `profile` lido do config.toml; "define theme.name" = `ParseProfile` do arquivo (`ProfilePath`) sem erro e `"theme.name"` em `Keys()`.
- [ ] **Step 4:** mesmo comando → PASS; `go test ./internal/config/` → PASS.
- [ ] **Step 5:** commit `feat(config): ação theme_switch, tecla period e SetTheme`.

### Task 2: Go — `theme-preview` e `theme-set` no workspace

**Files:**
- Modify: `internal/workspace/workspace.go` (roteamento no `Handle` para `prefsQueue`), `internal/workspace/prefs.go`
- Test: `internal/workspace/prefs_test.go` (ou o arquivo de testes de prefs que já existe)

**Interfaces:**
- Consumes: `config.SetTheme`, `config.Themes(dir/themes)`, `Theme.Palette()`, `session.SetBase`.
- Produces: mensagens `{t:"theme-preview", name}` (usa `ClientMsg.Name`) e `{t:"theme-set", value}` (usa `ClientMsg.Value`, string JSON).

- [ ] **Step 1: testes**
  - `TestThemePreviewAppliesAndRestores`: workspace com um painel e cfg de tema `glazeminal`. `theme-preview` com `dracula` → `Palette()` da sessão == `Themes(...)["dracula"].Palette()`, e o front recebe um `config` com `background` do dracula. Depois, `theme-preview` com `""` → paleta volta à de `glazeminal`.
  - `TestThemePreviewUnknownIgnored`: `name:"naoexiste"` → paleta inalterada, nenhum `config` enviado.
  - `TestThemePreviewWritesNothing`: depois da prévia, config.toml continua idêntico (ou ausente).
  - `TestThemeSetWrites`: `theme-set` com `"nord"` → config.toml tem `theme.name = "nord"` e o front recebe `prefs` (estado relido).
- [ ] **Step 2:** `go test -race ./internal/workspace/ -run Theme` → FAIL.
- [ ] **Step 3:** implementar `previewTheme(name)`: `""` → `SetBase` com a paleta de `w.cfg.Theme` + `sendConfig()`. Senão, tema de `Themes` → `SetBase` (cursor e piscar de `w.cfg`) + `configMsg` com `Selection`/`BG` desse tema. `theme-set` → `SetTheme`; o aviso vira `prefsWarning{"theme.name", …}` e responde `prefs` como `prefs-set`.
- [ ] **Step 4:** mesmo comando → PASS; `go test -race ./internal/...` → PASS.
- [ ] **Step 5:** commit `feat(workspace): prévia e troca de tema`.

### Task 3: Front — base `SwitchList` e perfis migrados

**Files:**
- Create: `ui/src/switchlist.ts`
- Modify: `ui/src/profileswitchview.ts`
- Test: `ui/src/profileswitch.test.ts` (deve seguir verde sem mudança)

**Interfaces:**
- Produces: `abstract class SwitchList<T extends { label: string; active: boolean }>`, com:
  - `constructor(cls: { aria: string; placeholder: string; toggleKey: string }, keys: () => Record<string,string[]>, onClose: () => void)`;
  - público: `open()`, `close()`, `isOpen`, `focusTarget()`, `key(e)`;
  - protegido: `abstract items(q: string): T[]`, `abstract choose(it: T): void`, `row(it: T): HTMLElement` (conteúdo da linha; padrão = rótulo), `onSelect(it: T | undefined): void` (padrão: nada), `onCancel(): void` (padrão: nada; chamado por todo fechamento que não veio de `choose`), `loaded`/`render()`;
  - teclado, filtro, foco, `.pswitch*` e a regra "o atalho `toggleKey` fecha" ficam na base.

- [ ] **Step 1:** extrair a base de `ProfileSwitchView` sem mudar o comportamento. `ProfileSwitchView extends SwitchList<SwitchItem>`.
- [ ] **Step 2:** `cd ui && pnpm vitest run && npx tsc --noEmit -p .` → PASS (testes de perfil inalterados).
- [ ] **Step 3:** conferir no webrun: Ctrl+Shift+, abre, setas, Enter troca, Esc fecha sem vazar ao shell.
- [ ] **Step 4:** commit `refactor(ui): base SwitchList para listas de troca`.

### Task 4: Front — lista de temas, atalho, menus, galeria

**Files:**
- Create: `ui/src/themeswitch.ts` (puro), `ui/src/themeswitchview.ts`
- Modify: `ui/src/keys.ts` (`DEFAULT_KEYS.theme_switch`, `NAMED.Period`, mapa ação→`themeSwitch`), `ui/src/input.ts` (`openThemes`), `ui/src/help.ts` (linha + `period`→`.` em `formatChord`), `ui/src/contextmenu.ts` (SPECS e `APP_IDS`), `ui/src/panes.ts` (instância, `openThemes`, `runMenu`/`runApp`, `captureKey`/`modalFocus`, `refreshPrefs`/`control` repassam `prefs`), `ui/src/main.ts`, `ui/src/prefsview.ts` (hover nos cartões), `ui/src/style.css` (amostra na linha)
- Test: `ui/src/themeswitch.test.ts`, `ui/src/keys.test.ts`, `ui/src/contextmenu.test.ts`, `ui/src/help.test.ts`

**Interfaces:**
- Consumes: `SwitchList` (Task 3); mensagens da Task 2; `PrefsMsg.state.themes` (`ThemeInfo{name,fg,bg,ansi[8]}`) e o campo `theme.name` de `state.fields` (valor em vigor).
- Produces: `export type ThemeItem = { name: string; label: string; active: boolean; fg: number; bg: number; ansi: number[] }`; `export function themeItems(themes: ThemeInfo[], active: string, q: string): ThemeItem[]`.

- [ ] **Step 1: testes**
  - `themeItems`: mantém a ordem recebida e marca `active`. O filtro `"SOLAR"` devolve `solarized-claro` e `solarized-escuro`, e o filtro ignora acento.
  - `keys.test`: `chordOf` para `{code:'Period', ctrlKey, shiftKey}` → `'ctrl+shift+period'`; `DEFAULT_KEYS.theme_switch` → `['ctrl+shift+period']`.
  - `help.test`: `formatChord('ctrl+shift+period')` → `'Ctrl+Shift+.'`; tabela da ajuda tem 'Trocar tema'.
  - `contextmenu.test`: `menuItems` tem `theme_switch` logo após `profile_switch`; `appMenuItems` → `['profile_switch','theme_switch','preferences','open_config','sep','hints','help']`; rótulo 'Tema…'.
- [ ] **Step 2:** `cd ui && pnpm vitest run` → FAIL nesses casos.
- [ ] **Step 3:** implementar.
  - `ThemeSwitchView`: `onSelect` → `theme-preview` do item. `choose` → `theme-set` (sem `theme-preview ""`); escolher o ativo só fecha e restaura. `onCancel` → `theme-preview ""`. A linha mostra a amostra (fundo, texto, 8 pontos), como a galeria.
  - Galeria: `mouseenter` no cartão → `theme-preview`; `mouseleave` da grade → `theme-preview ""`.
- [ ] **Step 4:** `make test` → PASS.
- [ ] **Step 5:** `docs/config.md` (linha `theme_switch` e parágrafo "Trocar tema" na seção de temas), `README.md` (linha Ctrl+Shift+.), `PLANO.md` (3c-1). Commit `feat(ui): troca rápida de tema com prévia`.
- [ ] **Step 6:** manual no webrun (com `XDG_CONFIG_HOME` temporário):
  - setas mudam as cores do terminal ao vivo;
  - Esc volta ao tema anterior, e o config.toml fica intacto;
  - Enter grava;
  - com um perfil que define tema, grava no perfil;
  - hover na galeria faz prévia e sair da grade restaura;
  - fechar com o atalho restaura.
