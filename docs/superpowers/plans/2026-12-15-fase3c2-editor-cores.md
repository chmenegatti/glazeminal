# Fase 3c-2 — Editor de cores de tema Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Editor das 20 cores de um tema nas preferências, com prévia ao vivo e "Salvar como" em `themes/<arquivo>.toml`, ativando o tema gravado.

**Architecture:** O Go ganha `config.ThemeKey`/`config.SaveTheme` (slug, regras de nome, gravação atômica) e `ThemeInfo` completo; o workspace aceita `theme-preview` com `colors` e a mensagem nova `theme-save` na fila `prefsQueue`. O front ganha `ThemeEditor` (DOM próprio, testado com happy-dom), montado pela `PrefsView` no lugar da galeria da linha `theme.name` da base.

**Tech Stack:** Go 1.26 (BurntSushi/toml), TypeScript + Vite, Vitest (happy-dom por arquivo com `// @vitest-environment happy-dom`).

**Spec:** `docs/superpowers/specs/2026-12-15-fase3c2-editor-cores-design.md`

## Global Constraints

- Rótulos: botão "Editar cópia…" (base de fábrica) / "Editar" (tema próprio); campo "Nome"; cores "Texto", "Fundo", "Cursor", "Seleção"; fileiras "Normais" e "Claras"; botões "Cancelar" e "Salvar como".
- Nome padrão: `"<title> (cópia)"`; tema próprio: o `title` dele.
- Arquivo = slug do nome: minúsculas, sem acento, só `[a-z0-9-]`, qualquer sequência de outros caracteres vira um `-`, sem `-` nas pontas. `"Dracula (cópia)"` → `dracula-copia`.
- Recusas (texto exato): slug vazio → `nome vazio`; slug de tema de fábrica → `"<slug>" é nome de tema de fábrica`; slug de outro tema próprio (≠ base) → `tema "<slug>" já existe`.
- Aviso do `theme-save` usa a chave `theme.edit`. `selected` não é usado.
- Toda gravação e prévia passam por `prefsQueue`. A prévia nunca grava.
- Prévia limitada a uma por quadro (`requestAnimationFrame`).
- Sem dependência nova. Textos em pt-BR.

## Review Focus

- Fechar as preferências (Esc, ×, atalho, outra camada) com o editor aberto restaura o tema (`theme-preview ""`), e o editor some.
- Busca nas preferências que esconde a linha do tema não pode perder as edições nem deixar o editor órfão: o mesmo editor volta quando a linha reaparece.
- Recarga da config (watcher) com o editor aberto: a resposta `prefs` nova não fecha nem zera o editor.
- Tema próprio que sobrescreve um de fábrica (`themes/dracula.toml`): "Editar" e salvar com o mesmo nome grava (é o arquivo da pessoa), não recusa como "de fábrica".
- Hex com maiúsculas, sem `#` ou com espaços (`" #FF0000 "`, `ff0000`) é aceito; 3 dígitos ou letras inválidas é recusado e não vai à prévia.

---

### Task 1: Go config — `ThemeKey`, `SaveTheme`, `ThemeInfo` completo

**Files:**
- Create: `internal/config/themesave.go`, `internal/config/themesave_test.go`
- Modify: `internal/config/prefs.go` (`ThemeInfo` e montagem em `Prefs`), `internal/config/themes.go` (se preciso, helper de embutido)
- Test: `internal/config/prefs_test.go`

**Interfaces:**
- Produces:
  - `func ThemeKey(name string) string` — slug da Global Constraints.
  - `func SaveTheme(dir, name, base string, t Theme) (key string, err error)` — grava `dir/themes/<key>.toml` (cria a pasta), `name` dentro do arquivo = `name` com `TrimSpace`; erro com os textos exatos das recusas.
  - `ThemeInfo{Name, Title string; FG, BG, Cursor, Selection uint32; ANSI [16]uint32; User bool}` com tags JSON `name, title, fg, bg, cursor, selection, ansi, user`.

- [ ] **Step 1: Testes que falham** em `themesave_test.go`:
  - `TestThemeKey`: `"Dracula (cópia)"→"dracula-copia"`, `"  Meu  Tema!! "→"meu-tema"`, `"Ação"→"acao"`, `"--x--"→"x"`, `"!!!"→""`.
  - `TestSaveThemeWritesAndParses`: `SaveTheme(dir,"Dracula (cópia)","",th)` com `th` = dracula embutido e `ANSI[1]=0x123456` → key `dracula-copia`; `Themes(dir/themes)["dracula-copia"]` igual a `th` exceto `Name=="Dracula (cópia)"`; arquivo contém `cursor =` e `selection =`; nenhum arquivo `.tmp` sobrando em `themes/`.
  - `TestSaveThemeRefusesBuiltin`: nome `"Nord"` → erro `"nord" é nome de tema de fábrica`, nada gravado.
  - `TestSaveThemeRefusesOtherUser`: `themes/meu.toml` existe; `SaveTheme(dir,"meu","",th)` → erro `tema "meu" já existe`; com `base="meu"` → grava.
  - `TestSaveThemeUserOverridesBuiltin`: `themes/dracula.toml` existe; `SaveTheme(dir,"Dracula","dracula",th)` grava (Review Focus).
  - `TestSaveThemeEmptyName`: `"  !! "` → erro `nome vazio`.
  - Em `prefs_test.go`, `TestPrefsThemeInfoFull`: com `themes/meu.toml` válido, `Prefs(dir).Themes` tem `meu` com `User:true`, `Title` do arquivo, 16 ANSI e cursor/seleção do arquivo; `dracula` com `User:false`, `Title:"Dracula"`.
- [ ] **Step 2:** `go test ./internal/config/ -run 'ThemeKey|SaveTheme|ThemeInfoFull'` → FAIL (não compila / campos ausentes).
- [ ] **Step 3: Implementar.** Slug: `golang.org/x/text` não entra (sem dependência nova): tabela de acentos pt-BR (`áàâãä→a`, `éèêë→e`, `íìîï→i`, `óòôõö→o`, `úùûü→u`, `ç→c`, `ñ→n`) e o resto fora de `[a-z0-9]` vira separador. Embutido = `builtin.ReadFile("themes/"+key+".toml")` sem erro. Tema próprio = arquivo `themes/<key>.toml` existe. Ordem: vazio → (key==base e arquivo próprio existe: grava) → de fábrica → já existe → grava. Gravação: escreve `<key>.toml.tmp` na mesma pasta e `os.Rename`. Formato igual aos embutidos (`ansi` em 4 linhas de 4).
- [ ] **Step 4:** `go test ./internal/config/` → PASS.
- [ ] **Step 5: Commit** `feat(config): SaveTheme grava tema próprio; ThemeInfo completo`.

### Task 2: Go workspace — prévia por cores e `theme-save`

**Files:**
- Modify: `internal/bridge/protocol.go` (`ThemeColors`, `ClientMsg.Colors`), `internal/workspace/workspace.go` (roteamento e prévia), `internal/workspace/prefs.go` (`theme-save`)
- Test: `internal/workspace/theme_test.go`

**Interfaces:**
- Consumes: `config.SaveTheme`, `config.SetTheme(dir,name) (profile, warning string, err error)`.
- Produces:
  - `bridge.ThemeColors{FG, BG, Cursor, Selection uint32; ANSI [16]uint32}` tags `fg,bg,cursor,selection,ansi`; `ClientMsg.Colors *ThemeColors \`json:"colors,omitempty"\``.
  - `theme-preview {colors}` aplica as cores (como a prévia por nome, sob `themeMu`); `theme-save {name, colors, text}` (`Name`, `Colors`, `Text` = base) grava, chama `SetTheme(dir,key)` e responde `prefs` com `warning{key:"theme.edit"}` se `SaveTheme`/`SetTheme` falhar ou avisar.

- [ ] **Step 1: Testes que falham** em `theme_test.go`:
  - `TestThemePreviewColors`: `previewMsg` com `Colors` de BG `0x101010` → `session(1).Palette().BG==0x101010` e último `config` com fundo `0x101010`; depois `previewMsg("")` → volta a `0x282a36`.
  - `TestThemeSaveWritesAndActivates` (com `newWSPrefs`): `theme-save` nome `"Meu Tema"`, cores do dracula → resposta sem aviso; `themes/meu-tema.toml` existe; `config.toml` tem `name = "meu-tema"`.
  - `TestThemeSaveRefusedWarns`: nome `"Nord"` → `Warning.Key=="theme.edit"`, texto `"nord" é nome de tema de fábrica`; `config.toml` não existe.
- [ ] **Step 2:** `go test ./internal/workspace/ -run 'ThemePreviewColors|ThemeSave'` → FAIL.
- [ ] **Step 3: Implementar.** Rotear `"theme-save"` junto com os outros em `prefsQueue`. Prévia: extrair o trecho que aplica um `config.Theme` (SetBase + `configMsg`) para reuso entre nome e cores; `Colors` tem precedência sobre `Name`. `theme-save` sem `ConfigDir` cai no erro de "preferências indisponíveis" já existente. Falha não chama `previewTheme("")` (o editor segue aberto com a prévia).
- [ ] **Step 4:** `go test -race ./internal/workspace/` → PASS.
- [ ] **Step 5: Commit** `feat(workspace): prévia por cores e theme-save`.

### Task 3: UI — `ThemeEditor`

**Files:**
- Create: `ui/src/themeeditor.ts`, `ui/src/themeeditor.test.ts` (happy-dom)
- Modify: `ui/src/themeswitch.ts` (`ThemeInfo` com os campos novos), `ui/src/style.css`

**Interfaces:**
- Consumes: `ThemeInfo` da Task 1 (`ui/src/themeswitch.ts`, exportado; `prefsview.ts` passa a importar dele).
- Produces:
  - `export function parseHex(s: string): number | null` — aceita `#rrggbb`/`rrggbb`, maiúsculas, espaços nas pontas.
  - `export interface ThemeColors { fg: number; bg: number; cursor: number; selection: number; ansi: number[] }`
  - `export class ThemeEditor` — `constructor(base: ThemeInfo, send: (m: object) => void, onDone: () => void, frame: (f: () => void) => void = requestAnimationFrame)`; `readonly el: HTMLElement`; `cancel(): void` (manda `theme-preview ""`, chama `onDone`); `saved(): void` (chama `onDone` sem prévia); `fail(text: string): void` (aviso na linha do nome, reabilita Salvar); `get saving(): boolean`.

- [ ] **Step 1: Testes que falham** em `themeeditor.test.ts` (`frame = (f) => f()`):
  - `parseHex`: `" #FF0000 "→0xff0000`, `"ff0000"→0xff0000`, `"#f00"→null`, `"#gg0000"→null`.
  - nome inicial: base `{title:"Dracula", user:false}` → campo Nome `"Dracula (cópia)"`; base `user:true, title:"Meu"` → `"Meu"`.
  - 20 entradas de cor (`input[type=color]`) e 20 campos hex, com os valores da base.
  - mudar o hex de "Fundo" para `#101010` (evento `input`) → envia `{t:'theme-preview', colors:{…bg:0x101010…}}`; o `input[type=color]` correspondente passa a `#101010`.
  - hex inválido → campo com classe `invalid`, nenhuma prévia enviada.
  - duas mudanças no mesmo quadro (frame que guarda e roda depois) → uma prévia só, com o último valor.
  - "Salvar como" → envia `{t:'theme-save', name:'Dracula (cópia)', colors, text:''}`; base própria → `text:<name da base>`; `saving` true; segundo clique não envia de novo.
  - `fail("x")` → texto `x` visível, `saving` false.
  - "Cancelar" → `theme-preview ""` e `onDone` chamado; `saved()` → `onDone` sem prévia.
- [ ] **Step 2:** `cd ui && pnpm vitest run src/themeeditor.test.ts` → FAIL.
- [ ] **Step 3: Implementar** `ThemeEditor`. No fio a base vai em `text` (campo `Text` que o `ClientMsg` já tem). Esc dentro do editor chama `cancel()` e para a propagação. Estilo: grade compacta, quadrados 28px, hex em monoespaçada.
- [ ] **Step 4:** `pnpm vitest run` → PASS.
- [ ] **Step 5: Commit** `feat(ui): ThemeEditor com prévia por cores`.

### Task 4: UI — editor nas preferências, documentação

**Files:**
- Modify: `ui/src/prefsview.ts`, `ui/src/themeswitchview.ts` (amostra usa `ansi.slice(0, 8)`), `docs/config.md`, `README.md`, `PLANO.md`
- Test: `ui/src/prefsview.test.ts`

**Interfaces:**
- Consumes: `ThemeEditor` (Task 3), `theme-save` (Task 2).

- [ ] **Step 1: Testes que falham** em `prefsview.test.ts` (estado com `themes` completos; dracula `user:false`):
  - botão "Editar cópia…" abaixo da galeria; com tema em vigor próprio, o texto é "Editar".
  - clicar abre o editor no lugar da galeria (`.prefs-themes` some, `.theme-editor` aparece).
  - `close()` com o editor aberto → último envio `theme-preview ""`, editor removido.
  - `update(state)` com o editor aberto (recarga) mantém o mesmo elemento de editor e o Nome digitado.
  - busca que esconde a linha e depois limpa → o mesmo editor (mesmo nó) volta.
  - depois de "Salvar como", `update` sem aviso fecha o editor sem `theme-preview ""`; `update` com `warning:{key:'theme.edit', text:'x'}` mantém aberto com `x`.
  - o editor não aparece na seção Perfis (linha de tema de perfil sem botão).
  - amostras da galeria têm 8 pontos com `ansi` de 16.
- [ ] **Step 2:** `pnpm vitest run src/prefsview.test.ts` → FAIL.
- [ ] **Step 3: Implementar.** `PrefsView` guarda `editor?: ThemeEditor` (sobrevive a `build`); na linha `theme` sem perfil, se `editor` existe anexa `editor.el` no lugar da grade, senão grade + botão. `update`: se `editor.saving`, `warning.key==='theme.edit'` → `editor.fail`, senão `editor.saved()`. `close()` chama `editor.cancel()` antes de remover. `onDone` limpa `editor` e redesenha. Base = `ThemeInfo` cujo `name` é o `effective` de `theme.name`.
- [ ] **Step 4:** `make test` → PASS (Go com -race e Vitest).
- [ ] **Step 5: Docs.** `docs/config.md`: parágrafo "Editar cores" (botão, nome → arquivo, recusas, ativa ao salvar). `README.md`: linha do editor na lista de recursos de tema. `PLANO.md`: marcar 3c-2 com link do plano; seguem 3c-3 e #34.
- [ ] **Step 6: Commit** `feat(ui): editor de cores nas preferências`.

### Teste manual (antes da revisão final)

`cd ui && pnpm build`, `go build -o $SC/webrun ./tools/webrun`, `XDG_CONFIG_HOME=$SC/xdg $SC/webrun`: editar cópia do tema em vigor, mexer em Fundo pelo hex e pelo seletor (anotar se o seletor abre), Cancelar restaura; salvar "Teste" → `themes/teste.toml`, tema ativo; "Editar" no tema próprio e salvar com o mesmo nome; recusas "Nord" e nome vazio.
