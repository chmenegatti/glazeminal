# Fase 3c-3 — Importar e exportar temas Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Importar temas (arquivo pelo diálogo nativo ou texto colado) de 8 formatos para o editor da 3c-2, e exportar o tema em vigor no nosso `.toml`.

**Architecture:** `config.ImportTheme` detecta o formato pelo conteúdo e converte para `config.Theme`. O workspace ganha `Options.Files` (diálogos, nil no webrun) e trata `theme-import`/`theme-export` numa goroutine própria, fora da `prefsQueue`. O front ganha três botões sob a galeria, um campo de colar e liga a resposta da importação ao `ThemeEditor`.

**Tech Stack:** Go 1.26 (BurntSushi/toml, encoding/xml, encoding/json), Glaze `OpenFile`/`SaveFile`, TypeScript + Vite, Vitest (happy-dom por arquivo).

**Spec:** `docs/superpowers/specs/2026-12-15-fase3c3-import-export-design.md`

## Global Constraints

- Sem dependência nova (nada de biblioteca YAML). Textos em pt-BR.
- Botões: "Importar arquivo…", "Colar tema…", "Exportar…"; campo de colar com "Importar" e "Cancelar".
- Avisos: "formato não reconhecido"; "falta o fundo"; "falta o texto"; "faltam as cores: ansi 9–15" (lista em faixas, `–` = en dash); "arquivo maior que 1 MiB"; canto: "Tema exportado em <caminho>", "Tema copiado".
- Nome do importado: `name` do arquivo; senão nome do arquivo sem extensão; colado sem nome: "Importado". O editor abre com esse nome, sem "(cópia)".
- Sem cursor/seleção: cursor = texto, seleção = `mix(bg, fg, 0.25)` (igual a `parseTheme`).
- Diálogos: nunca na thread de UI nem na `prefsQueue`; cancelado = resposta `cancelled`, sem aviso.
- Exportar = `formatTheme(title, tema em vigor)`, nome sugerido `<chave>.toml`.

## Review Focus

- Arquivos reais dos sites trazem variações: CRLF, BOM UTF-8, comentários `#` (Ghostty, `.sh`), aspas simples/duplas, maiúsculas no hex, `palette = 0=#…` com espaços. Tudo isso tem de importar.
- `.itermcolors` com componentes fora de 0–1 ou sem `Color Space`, e cores ausentes (Cursor/Selection) — usa padrão, não falha.
- JSON do Windows Terminal dentro de `settings.json` completo (`schemes: [...]` entre outras chaves) e o `themes.json` do Gogh (array): pega o primeiro esquema.
- Duas importações seguidas, ou importar com o editor já aberto: o editor novo substitui o anterior sem deixar prévia órfã.
- Exportar com o diálogo cancelado não mostra aviso; erro de escrita (pasta sem permissão) aparece.

---

### Task 1: Go config — conversores e `ImportTheme`

**Files:**
- Create: `internal/config/themeimport.go`, `internal/config/themeimport_test.go`, `internal/config/testdata/import/` (um arquivo por formato, curto, cores reais de um tema conhecido)
- Modify: `internal/config/themes.go` (exportar o que o import reusa, se preciso)

**Interfaces:**
- Produces:
  - `func ImportTheme(data []byte, filename string) (name string, t Theme, err error)` — `filename` só para o nome de reserva (base sem extensão); `""` para texto colado.
  - `func FormatTheme(name string, t Theme) []byte` (renomeia `formatTheme` da 3c-2 para uso no export).

- [ ] **Step 1: Testes que falham** em `themeimport_test.go`, com fixtures em `testdata/import/` usando as cores do Dracula embutido (fundo `#282a36`, texto `#f8f8f2`, ansi conhecidas):
  - `TestImportFormats` (tabela): `dracula.itermcolors`, `dracula-wt.json`, `dracula-wt-settings.json` (dentro de `schemes`, entre outras chaves), `dracula-gogh.json` (array do `themes.json`), `dracula-alacritty.toml` (com `0x` numa cor), `dracula.toml` (nosso), `dracula.ghostty` (com comentário `#`, CRLF e hex sem `#`), `dracula-base16.yaml` (`base00: "282a36"`…), `dracula-gogh.yml` (aspas simples, `color_01`…), `dracula-gogh.sh` (`export COLOR_01="#…"`). Para cada um: `t.BG == 0x282a36`, `t.FG == 0xf8f8f2`, `t.ANSI[1] == 0xff5555` (base16: `ANSI[1] == base08`), e nome esperado da tabela.
  - `TestImportDefaultsCursorSelection`: Ghostty sem `cursor-color`/`selection-background` → `Cursor == FG`, `SelBG == mix(BG, FG, 0.25)`.
  - `TestImportITermComponents`: componente `1.0` → `0xff`, `0.5` → `0x80`; componente `1.2` → limitado a `0xff`.
  - `TestImportName`: sem nome no conteúdo → `ImportTheme(data, "/x/Meu Tema.itermcolors")` dá `"Meu Tema"`; com `filename == ""` → `"Importado"`.
  - `TestImportErrors`: texto qualquer → `formato não reconhecido`; Ghostty só com `palette = 0..8` e fundo/texto → `faltam as cores: ansi 9–15`; WT sem `background` → `falta o fundo`; mais de 1 MiB → `arquivo maior que 1 MiB`.
  - `TestImportBOM`: BOM UTF-8 no início de um WT JSON importa.
- [ ] **Step 2:** `go test ./internal/config/ -run Import` → FAIL (não compila).
- [ ] **Step 3: Implementar.** Tira BOM, normaliza CRLF. Detecção na ordem: `<plist` → iTerm (`encoding/xml` sobre `dict` alternando `key`/valor; componentes `Red/Green/Blue Component` em `real`, `round(clamp(v,0,1)*255)`); começa com `{`/`[` → JSON (`schemes[0]`, array[0] ou objeto; se tem `black` → WT com `purple`=magenta, `brightPurple`; se tem `color_01` → Gogh); `[colors.` → Alacritty (`toml.Decode` em struct com `primary`, `cursor`, `selection`, `normal`, `bright`; cor aceita `#`/`0x`); `ansi` + `foreground` com `toml` válido → `parseTheme`; linha `palette` → Ghostty; senão leitor de chaves (`chave: valor`, `chave=valor`, `export`, aspas, minúsculas na chave, só a última parte depois de espaços de indentação) → `base00` presente: base16 (mapeamento da spec); `color_01` presente: Gogh (`color_01..16`, `background`, `foreground`, `cursor`); nada → erro. Cores faltando → erro com faixas (`ansi 9–15`, `ansi 3, ansi 5–6`). Nome: chaves `name`/`scheme` do conteúdo (iTerm não tem), senão `filename`. Renomear `formatTheme` → `FormatTheme` (ajustar `SaveTheme`).
- [ ] **Step 4:** `go test ./internal/config/` → PASS.
- [ ] **Step 5: Commit** `feat(config): importar temas de iTerm2, Ghostty, Alacritty, WT, Gogh e base16`.

### Task 2: Go — diálogos, `theme-import`, `theme-export`

**Files:**
- Create: `internal/workspace/themefiles.go`, `internal/workspace/themefiles_test.go`
- Modify: `internal/workspace/workspace.go` (`Options.Files`, roteamento), `internal/workspace/prefs.go` (`files` no estado enviado), `internal/app/app.go` (`Serve` recebe `Files`; adaptador Glaze), `tools/webrun/main.go` (passa nil)

**Interfaces:**
- Consumes: `config.ImportTheme`, `config.FormatTheme`, `config.Themes`.
- Produces:
  - `type FileDialogs interface { OpenFile(title string, exts []string) (string, error); SaveFile(title, filename string) (string, error) }` em `workspace`; `Options.Files FileDialogs`.
  - `func Serve(ctx, cmd, st, files workspace.FileDialogs, onTitle, onQuit)`.
  - Respostas: `{t:"theme-import", name, colors}` | `{t:"theme-import", error}` | `{t:"theme-import", cancelled:true}`; `{t:"theme-export", path}` | `{text}` | `{error}` | `{cancelled:true}`. `colors` no formato `bridge.ThemeColors`.
  - `prefsMsg` ganha `Files bool \`json:"files"\`` (`Options.Files != nil`).

- [ ] **Step 1: Testes que falham** (`fakeFiles` com caminho a devolver e registro das chamadas):
  - `TestThemeImportText`: `theme-import` com `Text` = WT JSON do Dracula → resposta `name:"Dracula"`, `colors.bg == 0x282a36`; `fakeFiles.OpenFile` não chamado.
  - `TestThemeImportFile`: sem `Text`, `fakeFiles` devolve caminho de fixture `.itermcolors` → `colors.bg == 0x282a36`, nome do arquivo usado se o conteúdo não tem nome.
  - `TestThemeImportCancelled`: diálogo devolve `""` → `cancelled:true`.
  - `TestThemeImportNoDialog`: `Files == nil` e sem texto → `error` não vazio.
  - `TestThemeImportBadText`: texto `"oi"` → `error == "formato não reconhecido"`.
  - `TestThemeExportFile`: config com tema `nord` aplicado; `SaveFile` devolve `dir/x.toml` → arquivo gravado, relido por `config.Themes` com fundo do nord; resposta `path`; `SaveFile` recebeu `filename == "nord.toml"`.
  - `TestThemeExportNoDialog`: `Files == nil` → resposta `text` contém `background = "#2e3440"`.
  - `TestThemeExportCancelled` e `TestThemeExportWriteError` (caminho em pasta inexistente → `error`).
  - `TestPrefsStateFiles`: `prefs-get` com `Files` → `files:true`; sem → `false`.
- [ ] **Step 2:** `go test ./internal/workspace/ -run 'ThemeImport|ThemeExport|PrefsStateFiles'` → FAIL.
- [ ] **Step 3: Implementar.** `Handle` despacha `theme-import`/`theme-export` com `go w.themeFile(m)` (não na fila). Tema em vigor para exportar: `w.cfg.Theme` (sob `w.mu`), chave `w.cfg.Config.Theme.Name`; sem cfg → `config.Default()` + embutido. Leitura do arquivo limitada (lê no máximo 1 MiB + 1 e devolve o erro da spec). Filtro do diálogo: `itermcolors, toml, json, yaml, yml, sh, conf` e "Todos". Adaptador Glaze no `app.go`: `OpenFile` monta `glaze.FileDialogOptions{Title, Filters: [{Name:"Temas", Extensions: exts}, {Name:"Todos", Extensions: ["*"]}]}`; `SaveFile` com `Filename`. Chamado da goroutine, como pede o Glaze.
- [ ] **Step 4:** `go test -race ./internal/...` → PASS; `go build ./...` ok.
- [ ] **Step 5: Commit** `feat(workspace): theme-import e theme-export com diálogos nativos`.

### Task 3: UI — botões, colar, ligação com o editor

**Files:**
- Modify: `ui/src/prefsview.ts`, `ui/src/themeeditor.ts` (nome inicial opcional), `ui/src/panes.ts` (rotear `theme-import`/`theme-export` para a `PrefsView`), `ui/src/style.css`
- Test: `ui/src/prefsview.test.ts`, `ui/src/themeeditor.test.ts`

**Interfaces:**
- Consumes: respostas da Task 2; `PrefsMsg` ganha `files?: boolean`.
- Produces: `ThemeEditor` constructor ganha 5º parâmetro opcional `name?: string` (nome inicial; sem ele, regra da 3c-2); `PrefsView.importResult(m: ImportMsg): void`, `PrefsView.exportResult(m: ExportMsg): void`.

- [ ] **Step 1: Testes que falham:**
  - `themeeditor.test.ts`: `new ThemeEditor(base, send, done, frame, 'Dracula')` → campo Nome `"Dracula"`.
  - `prefsview.test.ts` (estado com `files: true`):
    - três botões abaixo da galeria com os rótulos da Global Constraints; com `files: false`, "Importar arquivo…" não aparece.
    - "Importar arquivo…" envia `{t:'theme-import'}`; "Exportar…" envia `{t:'theme-export'}`.
    - "Colar tema…" mostra `textarea.prefs-paste` com "Importar"/"Cancelar"; "Importar" envia `{t:'theme-import', text:<conteúdo>}`; "Cancelar" esconde o campo.
    - `importResult({name:'Dracula', colors})` abre o editor com Nome `"Dracula"` e prévia das cores (envia `theme-preview` com `colors`).
    - `importResult` com o editor já aberto: substitui o editor (sem `theme-preview ""` do anterior) e manda a prévia do novo; só um `.theme-editor` no DOM, com o nome novo.
    - `importResult({error:'formato não reconhecido'})` → texto visível na linha do tema (`.prefs-warn`); `cancelled` → nada muda.
    - `exportResult({path:'/x/nord.toml'})` → `showNotice('Tema exportado em /x/nord.toml')` (espiar `notice.ts` com `vi.mock`); `{text}` → `navigator.clipboard.writeText(text)` e "Tema copiado"; `{error}` → aviso na linha do tema.
- [ ] **Step 2:** `cd ui && pnpm vitest run src/prefsview.test.ts src/themeeditor.test.ts` → FAIL.
- [ ] **Step 3: Implementar.** Editor por importação: base sintética `ThemeInfo` com `name:''`, `user:false`, cores da resposta; nome inicial pelo 5º parâmetro; abrir manda a prévia uma vez (`repreview`). Aviso da linha do tema: reusar o mecanismo de `warnings` com a chave `theme.name`. `panes.ts`: casos `theme-import`/`theme-export` chamam a `PrefsView` (se fechada, `theme-export` ainda mostra o aviso no canto).
- [ ] **Step 4:** `make test` → PASS.
- [ ] **Step 5: Commit** `feat(ui): importar e exportar temas nas preferências`.

### Task 4: Docs e teste manual

**Files:**
- Modify: `docs/config.md`, `README.md`, `PLANO.md`

- [ ] **Step 1:** `docs/config.md`: parágrafo "Importar e exportar" (formatos da tabela da spec, arquivo e colar, abre o editor, exportar para `.toml`). `README.md`: menção a importar temas do iterm2colorschemes/Gogh. `PLANO.md`: 3c-3 marcada; #35 completa; segue #34.
- [ ] **Step 2: Teste manual no webrun** (`XDG_CONFIG_HOME=$SC/xdg4`): colar um tema Ghostty e um Gogh YAML reais (de `testdata`), ver a prévia, salvar; "Exportar…" copia o `.toml`; "Importar arquivo…" não aparece. Anotar se o navegador falhar.
- [ ] **Step 3:** `make test` → PASS. **Commit** `docs: importar e exportar temas`.
