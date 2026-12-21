# Plugins 7c parte 1 — catálogo embutido + jq — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Plugins só de painel, catálogo de plugins embutido no binário com instalar/atualizar/desinstalar pela paleta, cores ANSI no tema dos painéis, e o plugin `jq` (gojq) com saída colorida.

**Architecture:** `internal/catalog` (novo, sem depender de `internal/plugins`) lê o catálogo de um `fs.FS` (embutido de `internal/catalog/dist`, montado pelo `make plugins`) e instala/remove pastas com a marca `.catalog`. O `plugins.Manager` recebe o `fs.FS`, publica as ações na mensagem `plugins` e executa `CatalogOp`; o front mostra itens planos na paleta. O `jq` é um `.wasm` (Go padrão, wasip1) com export `run`; o painel formata e colore no JS.

**Tech Stack:** Go 1.26, Extism go-sdk/go-pdk, BurntSushi/toml, fsnotify, gojq (novo, só em `plugins/`), TypeScript + vitest + happy-dom.

**Spec:** `docs/superpowers/specs/2026-12-18-plugins-catalog-design.md` (parte 1 da seção "Entrega em partes").

## Global Constraints

- Texto de interface, toasts, erros e docs em pt-BR. Commits em Conventional Commits, **sem** linha Co-Authored-By.
- Nenhuma permissão nova: só `pane.read`, `ui.panel`, `storage`, `pane.write`.
- `description` de plugin do catálogo: até ~60 caracteres, em português.
- O catálogo inteiro soma no máximo ~8 MB ao executável (`.wasm` comprimido com gzip).
- Plugin sem a marca `.catalog` nunca é apagado nem substituído pelo catálogo.
- "Atualizar" só quando a versão do catálogo é **mais nova** (semver, `update.ParseVersion`).
- Dados do plugin (`plugin-data/<nome>.json`) sobrevivem a desinstalar.
- Nada atualiza sozinho; instalação limpa não instala nada.
- Bibliotecas de terceiros nesta parte: só `github.com/itchyny/gojq` (MIT), só no módulo `plugins/`.
- Rótulos exatos da paleta: `Instalar plugin: <nome> — <descrição>`, `Atualizar plugin: <nome> (<de> → <para>)`, `Desinstalar plugin: <nome>`.
- Toasts exatos: `Plugin <nome> instalado`, `Plugin <nome> atualizado`, `Plugin <nome> desinstalado`.

## Review Focus

1. Filtro jq que não termina ou gera saída enorme enquanto se digita (`repeat(1)`, `range(1e9)`, `[range(1e8)]`): o painel mostra erro ou saída cortada e o plugin continua vivo (prazo no guest abaixo do prazo do host; teto de resultados e de bytes). Teste no Task 8.
2. Número inteiro grande (`{"id":12345678901234567890}`) sai com os dígitos exatos. Teste no Task 8.
3. Pasta de plugin do usuário com nome igual a um do catálogo (sem `.catalog`): nem instalar por cima, nem atualizar, nem desinstalar. Teste no Task 3.
4. Sobras de instalação interrompida (`.<nome>.tmp`, `.<nome>.old`) na pasta de plugins: não aparecem como "plugin com problema" e a próxima instalação limpa. Testes nos Tasks 1 e 3.
5. Pasta de plugins que ainda não existe (máquina nova): ações listam "instalar" para todos e instalar cria a pasta. Teste no Task 3.

---

### Task 1: Plugin só de painel

**Files:**
- Modify: `internal/plugins/manifest.go` (campo `Category`; `plugin.wasm` opcional)
- Modify: `internal/plugins/files.go` (`.wasm` opcional; ignora nomes com ponto no começo)
- Modify: `internal/plugins/manager.go` (`load` pula entradas com ponto; plugin sem runtime)
- Modify: `internal/plugins/runtime.go` (`plugin.noWasm`)
- Modify: `internal/plugins/api.go` (`call` sem wasm)
- Test: `internal/plugins/manifest_test.go`, `files_test.go`, `api_test.go`, `manager_test.go`

**Interfaces:**
- Produces: `Manifest.Category string` (toml `category`); `ReadFiles` devolve `code == nil` para plugin só de painel; `plugin.noWasm bool`; erro de `call` sem wasm: `"plugin sem wasm"`.

- [ ] **Step 1: Testes que falham**

```go
// manifest_test.go
func TestManifestPanelOnly(t *testing.T) // pasta com plugin.toml + panel/index.html, sem plugin.wasm,
// [panel] + permissions ["pane.read","ui.panel"]: ReadManifest ok; Category == "JSON e dados" (category no toml)
func TestManifestWasmRequiredForLinksAndCommands(t *testing.T) // sem plugin.wasm e com [links] → erro "falta o plugin.wasm";
// idem com [[commands]]

// files_test.go
func TestReadFilesPanelOnly(t *testing.T) // code == nil; sha estável; muda se plugin.toml ou arquivo do painel muda
func TestReadFilesSkipsDotFiles(t *testing.T) // entry na raiz ("index.html"): ".catalog" e ".x/y.js" fora de panel e do sha

// api_test.go
func TestAPICallPanelOnly(t *testing.T) // plugin só de painel permitido: API(... "call" ...) → erro "plugin sem wasm";
// "selection" e "storage.*" funcionam como num plugin com wasm

// manager_test.go
func TestLoadSkipsDotEntries(t *testing.T) // pastas ".fmt.tmp" e ".fmt.old" no Dir: nenhuma em errors nem em pending
func TestPanelOnlyPluginPublished(t *testing.T) // pendente → Allow → aparece em panels; sem comandos
```

- [ ] **Step 2: Rodar e ver falhar** — `go test ./internal/plugins/ -run 'PanelOnly|WasmRequired|DotFiles|DotEntries'` → FAIL ("falta o plugin.wasm", etc.)
- [ ] **Step 3: Implementar.** Em `ReadManifest`, o `os.Stat(plugin.wasm)` só vale com `m.Links || len(m.Commands) > 0`. Em `ReadFiles`, `plugin.wasm` ausente (`errors.Is(err, fs.ErrNotExist)`) → `code = nil` e fora de `sums`; no walk, nome com `.` no começo: arquivo pula, pasta `fs.SkipDir`. Em `load`, `strings.HasPrefix(e.Name(), ".")` → `continue`; com `code == nil` não chama `rt.start`: cria `&plugin{man: man, noWasm: true}`. `call` com `p.noWasm` → `errors.New("plugin sem wasm")` (não fatal).
- [ ] **Step 4: Rodar** — `go test ./internal/plugins/` → PASS
- [ ] **Step 5: Commit** — `feat(plugins): plugin só de painel, sem plugin.wasm`

### Task 2: Vigia da pasta de plugins e permissão removível

**Files:**
- Modify: `internal/plugins/consent.go`, `internal/plugins/manager.go` (`Watch`)
- Test: `internal/plugins/consent_test.go`, `manager_test.go`

**Interfaces:**
- Produces: `func (c ConsentStore) Remove(name string) error` (atômico como `Allow`; nome ausente = nil). `Watch` também observa `o.Dir`.

- [ ] **Step 1: Testes que falham**

```go
func TestConsentRemove(t *testing.T) // Allow a e b; Remove("a") → Load tem só b; Remove("x") → nil
func TestWatchPluginsDir(t *testing.T) // Manager com Load feito e go m.Watch(ctx); copia um plugin (e.install) para Dir;
// em até 2 s last()["pending"] contém o nome. Criar só ".x.tmp" não recarrega (contar publicações).
```

- [ ] **Step 2: Rodar e ver falhar** — `go test ./internal/plugins/ -run 'ConsentRemove|WatchPluginsDir'` → FAIL
- [ ] **Step 3: Implementar.** `Watch`: `os.MkdirAll(o.Dir)` e `w.Add(o.Dir)`; evento em `o.Dir` com base sem `.` no começo e `Create|Remove|Rename` → reinicia um `time.Timer` de 300 ms que chama `m.load()` (várias mudanças seguidas = uma carga).
- [ ] **Step 4: Rodar** — `go test ./internal/plugins/` → PASS
- [ ] **Step 5: Commit** — `feat(plugins): recarrega quando a pasta de plugins muda`

### Task 3: Pacote `internal/catalog`

**Files:**
- Create: `internal/catalog/catalog.go`, `internal/catalog/embed.go`, `internal/catalog/dist/.gitkeep`
- Modify: `.gitignore` (`internal/catalog/dist/*` e `!internal/catalog/dist/.gitkeep`)
- Test: `internal/catalog/catalog_test.go`

**Interfaces:**
- Produces:

```go
const Marker = ".catalog"
type Entry struct{ Name, Version, Description, Category string }
type Action struct {
	Kind        string `json:"kind"` // "install" | "update" | "remove"
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	From        string `json:"from,omitempty"`
	To          string `json:"to,omitempty"`
}
func FS() fs.FS                                  // embed.go: //go:embed all:dist; fs.Sub(…, "dist")
func List(fsys fs.FS) ([]Entry, error)           // <nome>/plugin.toml de cada pasta; ordenado por nome; pasta sem toml é ignorada
func Marked(dir, name string) bool
func Actions(entries []Entry, dir string) []Action
func Install(fsys fs.FS, dir, name string) error // instala ou atualiza
func Remove(dir, name string) error
```

- [ ] **Step 1: Testes que falham** (catálogo em `fstest.MapFS`; `.wasm` como `plugin.wasm.gz` com gzip de `"WASM"`)

```go
func TestList(t *testing.T) // duas entradas fora de ordem → ordenadas, com Version/Description/Category do toml
func TestActions(t *testing.T) // Dir inexistente → install para todas, com Description.
// instalado com marca e mesma versão → só remove; marca e versão do catálogo mais nova (0.1.0 → 0.2.0) → update{From:"0.1.0",To:"0.2.0"} e remove;
// marca e versão do catálogo mais velha → só remove; pasta sem marca com nome do catálogo → nenhuma ação;
// versão que não parseia → sem update
func TestInstall(t *testing.T) // Dir inexistente é criado; plugin.wasm descomprimido == "WASM"; panel copiado; .catalog existe;
// sem .<nome>.tmp nem .<nome>.old depois
func TestInstallReplacesAndCleans(t *testing.T) // instalado com marca + arquivo velho no painel + sobra ".<nome>.tmp" → Install troca a pasta inteira:
// arquivo velho some, sobra some
func TestInstallRefusesUserPlugin(t *testing.T) // pasta sem marca → erro "já existe um plugin <nome> que não veio do catálogo"; arquivos intactos
func TestInstallUnknown(t *testing.T) // nome fora do catálogo → erro "<nome> não está no catálogo"
func TestRemove(t *testing.T) // com marca → pasta some; sem marca → erro "<nome> não veio do catálogo; apague a pasta à mão" e pasta fica
```

- [ ] **Step 2: Rodar e ver falhar** — `go test ./internal/catalog/` → FAIL (pacote não existe)
- [ ] **Step 3: Implementar.** `toml.DecodeFS` lê o toml. `Actions` lê `dir/<nome>/plugin.toml` (versão) e a marca; compara com `update.ParseVersion` + `Compare` (com `Pre` zerado como em `manifest.go`). `Install`: `MkdirAll(dir)`; `RemoveAll(.<nome>.tmp)`; copia a árvore de `fsys/<nome>` para `.<nome>.tmp` (`plugin.wasm.gz` vira `plugin.wasm`); grava `.catalog` (conteúdo: a versão); se o destino existe (com marca), `Rename` para `.<nome>.old`; `Rename(tmp, destino)`; `RemoveAll(old)`.
- [ ] **Step 4: Rodar** — `go test ./internal/catalog/` → PASS
- [ ] **Step 5: Commit** — `feat(catalog): catálogo de plugins com instalar, atualizar e desinstalar`

### Task 4: Catálogo no Manager, no Workspace e no app

**Files:**
- Modify: `internal/plugins/manager.go` (`Options.Catalog`, `Publish`, `CatalogOp`)
- Modify: `internal/workspace/plugins.go` (interface `Plugins`, mensagem `plugin-catalog`), `internal/workspace/workspace.go:352` (rotear a mensagem)
- Modify: `internal/app/app.go` (`Catalog: catalog.FS()`)
- Test: `internal/plugins/catalog_test.go` (novo, pacote `plugins`), `internal/workspace/*_test.go` (onde está o fake de `Plugins`)

**Interfaces:**
- Consumes: Task 3 (`catalog.List/Actions/Install/Remove`), Task 2 (`ConsentStore.Remove`).
- Produces: `Options.Catalog fs.FS` (nil = sem catálogo); `func (m *Manager) CatalogOp(kind, name string) (string, error)` devolve o toast; `Publish` manda `"catalog": []catalog.Action` (nunca nil). Mensagem do front: `{t:"plugin-catalog", name, text: kind}`.

- [ ] **Step 1: Testes que falham**

```go
func TestPublishCatalog(t *testing.T) // Options.Catalog com MapFS de 2 plugins só de painel → last()["catalog"] tem 2 install
func TestCatalogOpInstallUpdateRemove(t *testing.T) // install → "Plugin x instalado", pendente aparece;
// Allow; remove → "Plugin x desinstalado", permissão some do plugins.json, arquivo de DataDir/x.json continua;
// kind desconhecido → erro
func TestWorkspacePluginCatalog(t *testing.T) // mensagem plugin-catalog chama CatalogOp(kind,name) e manda toast com o texto (ou o erro)
```

- [ ] **Step 2: Rodar e ver falhar** — `go test ./internal/plugins/ ./internal/workspace/ -run 'Catalog'` → FAIL
- [ ] **Step 3: Implementar.** `New` guarda `catalog.List(o.Catalog)` (erro vai para `errs` da primeira carga). `CatalogOp`: `install`/`update` → `catalog.Install`; `remove` → `catalog.Remove` + `consent.Remove`; depois `m.load()`; toast pelo kind (`instalado`/`atualizado`/`desinstalado`). `app.go` passa `catalog.FS()`.
- [ ] **Step 4: Rodar** — `go test ./internal/...` → PASS
- [ ] **Step 5: Commit** — `feat(plugins): catálogo na mensagem plugins e operação pela janela`

### Task 5: Paleta com o catálogo

**Files:**
- Modify: `ui/src/commands.ts`, `ui/src/commandview.ts`, `ui/src/panes.ts` (caso `plugins`)
- Test: `ui/src/commands.test.ts`

**Interfaces:**
- Consumes: Task 4 (`catalog` em `{t:"plugins"}`).
- Produces: `export interface CatalogAction { kind: 'install' | 'update' | 'remove'; name: string; description?: string; from?: string; to?: string }`; `CommandSources.catalog?: CatalogAction[]`; `CommandKind` ganha `'catalog'` (id `"<kind>/<nome>"`); `catalogMsg(id: string): object` → `{ t: 'plugin-catalog', name, text: kind }`; `CommandPalette.setCatalog(list: CatalogAction[])`.

- [ ] **Step 1: Teste que falha**

```ts
it('itens do catálogo', () => {
  const items = commandItems({ ...src, catalog: [
    { kind: 'install', name: 'jq', description: 'Filtros jq sobre JSON' },
    { kind: 'update', name: 'fmt', from: '0.1.0', to: '0.2.0' },
    { kind: 'remove', name: 'fmt' }] }, '');
  const labels = items.filter((i) => i.kind === 'catalog').map((i) => i.label);
  expect(labels).toEqual(['Instalar plugin: jq — Filtros jq sobre JSON', 'Atualizar plugin: fmt (0.1.0 → 0.2.0)', 'Desinstalar plugin: fmt']);
  expect(commandItems({ ...src, catalog: [{ kind: 'install', name: 'jq', description: 'x' }] }, 'instalar jq')[0].id).toBe('install/jq');
  expect(catalogMsg('remove/fmt')).toEqual({ t: 'plugin-catalog', name: 'fmt', text: 'remove' });
});
```

- [ ] **Step 2: Rodar e ver falhar** — `cd ui && npx vitest run src/commands.test.ts` → FAIL
- [ ] **Step 3: Implementar** os itens depois dos de painel e antes de "Plugins: recarregar"; `choose` manda `catalogMsg`; `panes.ts` chama `this.palette.setCatalog(c.catalog ?? [])`.
- [ ] **Step 4: Rodar** — `cd ui && npx vitest run` → PASS
- [ ] **Step 5: Commit** — `feat(ui): instalar, atualizar e desinstalar plugins pela paleta`

### Task 6: Cores ANSI no tema dos painéis

**Files:**
- Modify: `internal/workspace/workspace.go` (`configMsg.ANSI` nos 3 envios), `ui/src/config.ts` (`ansi?: number[]`), `ui/src/panes.ts:527`, `ui/src/pluginpanel.ts` (`PanelTheme.ansi?: string[]`), `internal/plugins/glz.js` (`applyTheme`)
- Test: o teste de workspace que lê `{t:"config"}`, `ui/src/glzsdk.test.ts`

**Interfaces:**
- Produces: `configMsg.ANSI [16]uint32` json `ansi`; `PanelTheme.ansi` com 16 `#rrggbb`; variáveis CSS `--glz-ansi-0` … `--glz-ansi-15`.

- [ ] **Step 1: Testes que falham** — Go: o `{t:"config"}` enviado tem `ansi` com 16 cores iguais a `Theme.ANSI`. TS: `glz.js` com evento `theme` `{ansi: ['#000000', …16]}` define `--glz-ansi-3` com a 4ª cor; sem `ansi`, nada quebra.
- [ ] **Step 2: Rodar e ver falhar** — `go test ./internal/workspace/ -run Config` e `cd ui && npx vitest run src/glzsdk.test.ts` → FAIL
- [ ] **Step 3: Implementar** (`panes.ts` passa `ansi: (c.ansi ?? []).map(hex)`).
- [ ] **Step 4: Rodar** — `make test` → PASS
- [ ] **Step 5: Commit** — `feat(plugins): painel recebe as 16 cores ANSI do tema`

### Task 7: Build do catálogo e kit dos painéis

**Files:**
- Modify: `Makefile` (`PLUGINS`, `CATALOG`, `plugins`, `install-plugins`, `build`)
- Create: `plugins/_kit/kit.css`, `plugins/_kit/kit.js`
- Modify: `plugins/{links,fmt,snippets}/plugin.toml` (`category`; `description` ≤ 60 caracteres)
- Test: `internal/catalog/embed_test.go`, `ui/src/kit.test.ts`

**Interfaces:**
- Produces: `PLUGINS := $(filter-out _kit dist testplug,$(notdir $(patsubst %/,%,$(wildcard plugins/*/))))`; `CATALOG := internal/catalog/dist`; `make plugins` monta `$(CATALOG)/<p>/` (`plugin.wasm.gz` só se `plugins/<p>/main.go` existe, com `gzip -9n`; `plugin.toml`; `panel/` + `plugins/_kit/*` copiados para `panel/`); `make build: ui plugins`; `make install-plugins` copia de `$(CATALOG)`, faz `gunzip` e grava `.catalog` com a versão. Kit: `GlzKit = { el(tag, cls?, text?), debounce(fn, ms), onOpenSelection(cb: (text: string, data: unknown) => void) }` (no evento `open`, chama `glz.selection()`; erro → `''`). `kit.css`: base com `--glz-*` (corpo, inputs, botões, textarea, `.toolbar`, `.out`, `.err`).

- [ ] **Step 1: Testes que falham**

```go
// embed_test.go: catálogo embutido válido quando montado
func TestEmbeddedCatalog(t *testing.T) // List(FS()) sem erro; vazio → t.Skip("rode make plugins");
// toda entrada com Description não vazia e ≤ 60 runas e Category não vazia
```
```ts
// kit.test.ts: debounce junta chamadas (fake timers); onOpenSelection entrega a seleção e '' quando glz.selection rejeita
```

- [ ] **Step 2: Rodar e ver falhar** — `make plugins && go test ./internal/catalog/ -run Embedded` → FAIL (descrição do `fmt` longa, sem category); `cd ui && npx vitest run src/kit.test.ts` → FAIL
- [ ] **Step 3: Implementar.** Categorias: `links` "Links", `fmt` "JSON e dados", `snippets` "Texto". Descrições curtas novas.
- [ ] **Step 4: Rodar** — `make build && go test ./internal/catalog/ && ls -l bin/glazeminal` → PASS; anotar o tamanho antes/depois (limite ~8 MB a mais)
- [ ] **Step 5: Commit** — `build: catálogo de plugins embutido e kit dos painéis`

### Task 8: Plugin `jq` (Go)

**Files:**
- Create: `plugins/jq/jq.go`, `plugins/jq/main.go` (`//go:build wasip1`), `plugins/jq/plugin.toml`
- Modify: `plugins/go.mod`, `plugins/go.sum` (`go get github.com/itchyny/gojq`)
- Test: `plugins/jq/jq_test.go`

**Interfaces:**
- Produces:

```go
type Request struct {
	Filter  string `json:"filter"`
	Input   string `json:"input"`
	Slurp   bool   `json:"slurp"`
	Raw     bool   `json:"raw"`
	Compact bool   `json:"compact"`
}
type Response struct {
	OK        bool   `json:"ok"`
	Out       string `json:"out,omitempty"`
	Error     string `json:"error,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}
const (MaxOut = 1 << 20; MaxResults = 10000; Deadline = 1500 * time.Millisecond)
func Run(ctx context.Context, r Request) Response
```
Exports do `.wasm`: `run` (entrada `Request` em JSON, saída `Response` em JSON, `ctx` com `Deadline`) e `command` (sem efeito, devolve `{}`: só para o aquecimento do runtime em `runtime.start`). `plugin.toml`: `name = "jq"`, `version = "0.1.0"`, `category = "JSON e dados"`, `description = "Filtros jq sobre JSON, com saída colorida"`, `permissions = ["pane.read", "ui.panel", "storage", "pane.write"]`, `[panel] title = "jq" entry = "panel/index.html" width = 560 height = 480`, sem `[[commands]]`.

- [ ] **Step 1: Testes que falham** (`cd plugins && go test ./jq/`)

```go
func TestRun(t *testing.T) // tabela:
// {".a", `{"a":1}`} → "1\n"
// {".", `{"a":[1,2]}`} → "{\n  \"a\": [\n    1,\n    2\n  ]\n}\n"
// Compact → "{\"a\":[1,2]}\n"
// ".s" em {"s":"x\ny"}: Raw → "x\ny\n"; sem Raw → "\"x\\ny\"\n"
// ".a" em "{\"a\":1}\n{\"a\":2}" → "1\n2\n"; Slurp + "length" → "2\n"
// ".id" em {"id":12345678901234567890} → "12345678901234567890\n"
// "." em "\"<a&b>\"" → "\"<a&b>\"\n" (sem escape de HTML)
// "." em "" → OK, Out ""
func TestRunErrors(t *testing.T) // ".[" → Error com prefixo "filtro: "; input "{" → prefixo "entrada: ";
// ".a.b" em {"a":1} → prefixo "erro: "
func TestRunLimits(t *testing.T) // "range(1e9)" → Truncated, len(Out) ≤ MaxOut;
// "[range(1e8)]" e "repeat(1)" com ctx de 200 ms → voltam em < 2 s com Error contendo "tempo" ou Truncated
```

- [ ] **Step 2: Rodar e ver falhar** — `cd plugins && go test ./jq/` → FAIL (pacote não existe)
- [ ] **Step 3: Implementar.** Entrada por `json.Decoder` com `UseNumber` em loop (vários JSON seguidos); converter os números para o que o gojq aceita sem perder dígitos (`gojq.NormalizeNumbers`, se existir na versão; senão `json.Number` → `int`/`*big.Int`/`float64` à mão). `gojq.Parse` + `gojq.Compile` + `code.RunWithContext`. Saída por `json.Encoder` com `SetEscapeHTML(false)` e `SetIndent("", "  ")` (ou sem indent com Compact); com Raw, string sai sem aspas. Cortar em `MaxResults` ou `MaxOut` (`Truncated`); `ctx` vencido → `Error: "filtro: passou do tempo (1,5 s)"`. As chaves saem ordenadas (o gojq não guarda a ordem): documentar.
- [ ] **Step 4: Rodar** — `cd plugins && go test ./jq/ && GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o /dev/null ./jq` → PASS
- [ ] **Step 5: Commit** — `feat(jq): plugin jq com gojq`

### Task 9: Painel do `jq`

**Files:**
- Create: `plugins/jq/panel/index.html`, `plugins/jq/panel/jqview.js`, `plugins/jq/panel/panel.js`, `plugins/jq/panel/style.css`
- Test: `ui/src/jqpanel.test.ts` (no estilo de `snippetspanel.test.ts`: JS carregado com `new Function`)

**Interfaces:**
- Consumes: Task 7 (`GlzKit`, `kit.css`), Task 8 (export `run`), Task 6 (`--glz-ansi-N`).
- Produces: `GlzJq = { tokens(text: string): { t: 'key' | 'str' | 'num' | 'lit' | 'null' | 'punct' | 'ws' | 'plain', s: string }[], shellQuote(s: string): string, command(filter: string, o: { raw: boolean, compact: boolean, slurp: boolean }): string, pushHistory(list: string[], f: string): string[] }`.

- [ ] **Step 1: Testes que falham**

```ts
// jqview.js
expect(L.tokens('{"a": "b:c", "n": -1.5e3, "t": true, "z": null}').filter((x) => x.t !== 'ws' && x.t !== 'punct'))
  .toEqual([{ t: 'key', s: '"a"' }, { t: 'str', s: '"b:c"' }, { t: 'key', s: '"n"' }, { t: 'num', s: '-1.5e3' },
            { t: 'key', s: '"t"' }, { t: 'lit', s: 'true' }, { t: 'key', s: '"z"' }, { t: 'null', s: 'null' }]);
expect(L.tokens('"a\\"b"')).toEqual([{ t: 'str', s: '"a\\"b"' }]);
expect(L.tokens('texto cru')).toEqual([{ t: 'plain', s: 'texto cru' }]); // saída -r não é colorida
expect(L.shellQuote("a'b")).toBe("'a'\\''b'");
expect(L.command('.x', { raw: true, compact: false, slurp: true })).toBe("jq -r -s '.x'");
expect(L.pushHistory(['.a', '.b'], '.b')).toEqual(['.b', '.a']); // sem repetir, mais recente na frente, até 20
// panel.js (glz falso, fake timers)
// open com seleção '{"a":1}' → entrada preenchida; filtro ".a" digitado → depois de 300 ms glz.call('run', {filter:'.a', input:'{"a":1}', slurp:false, raw:false, compact:false}) uma vez
// resposta {ok:false,error:'filtro: x'} → texto do erro visível na área de erro; saída anterior fica
// Enter no filtro grava o histórico no storage (chave "history"); ↑ volta ao filtro anterior
```

- [ ] **Step 2: Rodar e ver falhar** — `cd ui && npx vitest run src/jqpanel.test.ts` → FAIL
- [ ] **Step 3: Implementar.** Layout: barra com o filtro (`autofocus`), `-r`, `-c`, `-s` e botões "Copiar", "Colar no prompt", "Copiar comando"; entrada (textarea) e saída (`pre`) lado a lado ou empilhadas (visual livre). Cores por classe de token com `--glz-ansi-N` (escolha livre, legível no tema escuro e no claro). `Truncated` → aviso "saída cortada em 1 MiB".
- [ ] **Step 4: Rodar** — `make test` → PASS
- [ ] **Step 5: Commit** — `feat(jq): painel com filtro ao vivo e saída colorida`

### Task 10: Docs e teste na janela

**Files:**
- Modify: `docs/plugins.md` (seções "Catálogo", "Plugin só de painel", `jq`, `theme.ansi`, `category`, export `command` para aquecimento), `README.md`, `CHANGELOG.md` (`[Não lançado]`), `PLANO.md` (7c parte 1)

- [ ] **Step 1: Escrever as docs.** Inclui: `make install-plugins` grava a marca `.catalog`; quem instalou plugins antes desta versão roda `make install-plugins` de novo (sem a marca, o catálogo não mexe na pasta); o gojq ordena as chaves.
- [ ] **Step 2: Teste manual com XDG isolado** (`XDG_DATA_HOME`, `XDG_STATE_HOME`, `XDG_CONFIG_HOME` numa pasta temporária, `./bin/glazeminal`): paleta mostra "Instalar plugin: …" para os 4; instalar `jq` → caixa de permissão → painel abre pela paleta com a seleção; filtro ao vivo e cores; `repeat(1)` não derruba o plugin; desinstalar e reinstalar `snippets` mantém os snippets. O que só a janela real mostra fica para o Cesar.
- [ ] **Step 3: Rodar** — `make test` → PASS
- [ ] **Step 4: Commit** — `docs: catálogo de plugins e plugin jq`
