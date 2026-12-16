# Sobre e verificação de atualizações — plano de implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Item "Sobre" no menu ☰ (projeto, autor, GitHub) com verificação de atualizações que só avisa: botão no Sobre e consulta automática ao abrir, no máximo uma por dia.

**Architecture:** Pacote Go novo `internal/update` (comparação de versões, escolha da release, GET na API do GitHub, horário da última consulta). O workspace recebe `update-check` da tela, guarda o último resultado e o reenvia na recarga; `app` liga a versão do binário e dispara a consulta automática na instância dona da sessão. A tela ganha `ui/src/about.ts` (painel + textos), o item no ☰ e o aviso do canto.

**Tech Stack:** Go (net/http, encoding/json, httptest), TypeScript + vitest (happy-dom).

**Spec:** `docs/superpowers/specs/2026-12-16-sobre-atualizacoes-design.md`

## Global Constraints

- Nunca baixar, instalar ou reiniciar: só avisar.
- Endpoint: `GET https://api.github.com/repos/chmenegatti/glazeminal/releases?per_page=20`; cabeçalhos `Accept: application/vnd.github+json` e `User-Agent: glazeminal/<versão>`; sem token; timeout 10 s.
- Pré-releases só contam se a versão em uso for pré-release. Drafts ignorados. Tag ilegível ignorada.
- "Nova" só se estritamente maior que a em uso. `0.1.0-rc.2 < 0.1.0`.
- Versão `dev`/ilegível: nada de rede; estado `dev`.
- Automática: só com `check_updates` ligado, só na instância dona da sessão (`State != nil`), só se a última consulta **bem-sucedida** foi há mais de 24 h ou nunca. Nunca bloqueia a abertura. Erro: só log.
- `update.json` em `state.Dir()` (`{"checked_at": "<RFC3339>"}`), gravado atômico (temp + rename), só em `latest`/`available`, só pela instância dona.
- Notas: texto do corpo, até 600 caracteres (runas), cortado com "…".
- Textos exatos: erro "Não foi possível verificar agora."; aviso "Glazeminal X disponível — veja em Sobre (menu ☰)"; "Verificando…"; "Você está na versão mais recente."; "Versão X disponível"; "Versão de desenvolvimento: sem verificação."; item "Sobre" / "Sobre · nova versão"; preferência "Verificar atualizações ao abrir" — "Consulta o GitHub no máximo uma vez por dia e avisa se houver versão nova. Não baixa nada."
- Sem dependência nova (Go ou npm).

## Review Focus

1. Tag com `v` e sem `v` misturadas, e pré-release com campos numéricos de largura diferente (`rc.10` vs `rc.9`): ordem semver correta. → teste em Task 1.
2. Resposta 403 de limite da API ou JSON truncado: estado `error`, sem pânico, sem gravar horário. → teste em Task 2.
3. Resultado automático pronto **antes** da tela conectar: o aviso não pode se perder. → teste em Task 4.
4. Botão clicado duas vezes rápido / resposta lenta: tela fica em "Verificando…" e o resultado final substitui; nenhum `toast` no resultado do botão. → teste em Task 4.
5. Notas com acentos/emoji cortadas no limite: não quebrar runa. → teste em Task 1.

---

### Task 1: `internal/update` — versões e escolha da release

**Files:**
- Create: `internal/update/version.go`, `internal/update/pick.go`
- Test: `internal/update/version_test.go`, `internal/update/pick_test.go`

**Interfaces:**
- Produces:
  - `type Version struct{ Major, Minor, Patch int; Pre []string }`
  - `func ParseVersion(s string) (Version, bool)` — aceita `v` opcional; `-pre` com campos separados por `.`; sem build metadata.
  - `func (a Version) Compare(b Version) int` — -1/0/1, semver (sem pre > com pre; campos numéricos comparados como número, numérico < texto, mais campos > prefixo).
  - `func (v Version) IsPre() bool`
  - `type Release struct{ Tag string \`json:"tag_name"\`; Draft bool \`json:"draft"\`; Prerelease bool \`json:"prerelease"\`; HTMLURL string \`json:"html_url"\`; Body string \`json:"body"\` }`
  - `type Result struct{ State, Version, URL, Notes, Error string }` com tags json `state`, `version,omitempty`, `url,omitempty`, `notes,omitempty`, `error,omitempty`.
  - Constantes de estado: `StateLatest = "latest"`, `StateAvailable = "available"`, `StateError = "error"`, `StateDev = "dev"`, `StateChecking = "checking"`.
  - `const ErrText = "Não foi possível verificar agora."`
  - `func Pick(current string, rels []Release) Result`
  - `func notesText(body string) string` (até 600 runas + "…").

- [ ] **Step 1: Testes que falham**

```go
func TestCompare(t *testing.T) {
	order := []string{"0.1.0-rc.1", "0.1.0-rc.2", "0.1.0-rc.10", "v0.1.0", "0.1.1", "0.2.0", "1.0.0"}
	for i := 0; i+1 < len(order); i++ {
		a, _ := ParseVersion(order[i]); b, _ := ParseVersion(order[i+1])
		if a.Compare(b) != -1 || b.Compare(a) != 1 { t.Fatalf("%s < %s", order[i], order[i+1]) }
	}
	a, _ := ParseVersion("v1.2.3"); b, _ := ParseVersion("1.2.3")
	if a.Compare(b) != 0 { t.Fatal("v opcional") }
	x, _ := ParseVersion("1.0.0-alpha"); y, _ := ParseVersion("1.0.0-alpha.1")
	if x.Compare(y) != -1 { t.Fatal("prefixo < mais campos") }
}

func TestParseVersionRejects(t *testing.T) {
	for _, s := range []string{"dev", "", "1.2", "1.2.x", "v", "1.2.3-"} {
		if _, ok := ParseVersion(s); ok { t.Fatalf("%q aceito", s) }
	}
}

func TestPick(t *testing.T) {
	rels := []Release{
		{Tag: "v0.3.0", Draft: true, HTMLURL: "d"},
		{Tag: "v0.2.0-rc.1", Prerelease: true, HTMLURL: "p", Body: "pre"},
		{Tag: "v0.1.1", HTMLURL: "s", Body: "estável"},
		{Tag: "lixo", HTMLURL: "x"},
	}
	// em versão de teste, pré-releases contam
	if r := Pick("0.1.0-rc.1", rels); r.State != StateAvailable || r.Version != "0.2.0-rc.1" || r.URL != "p" || r.Notes != "pre" { t.Fatalf("%+v", r) }
	// em estável, só estáveis
	if r := Pick("0.1.0", rels); r.State != StateAvailable || r.Version != "0.1.1" { t.Fatalf("%+v", r) }
	if r := Pick("0.1.1", rels); r.State != StateLatest { t.Fatalf("%+v", r) }
	if r := Pick("0.9.0", rels); r.State != StateLatest { t.Fatalf("mais nova que todas: %+v", r) }
	if r := Pick("dev", rels); r.State != StateDev { t.Fatalf("%+v", r) }
	if r := Pick("0.1.0", nil); r.State != StateLatest { t.Fatalf("sem releases: %+v", r) }
}

func TestNotesCut(t *testing.T) {
	body := strings.Repeat("ã", 700)
	n := notesText(body)
	if utf8.RuneCountInString(n) != 601 || !strings.HasSuffix(n, "…") || !utf8.ValidString(n) { t.Fatalf("len %d", utf8.RuneCountInString(n)) }
	if notesText("  curto\r\n") != "curto" { t.Fatal("trim e CRLF") }
}
```

- [ ] **Step 2: Rodar e ver falhar**

Run: `go test ./internal/update/`
Expected: FAIL (pacote/funções não existem).

- [ ] **Step 3: Implementar `ParseVersion`, `Compare`, `IsPre`, `Pick`, `notesText`**

`notesText`: `\r\n`→`\n`, TrimSpace, corta em 600 runas e acrescenta "…". `Pick`: versão em uso ilegível → `StateDev`; filtra drafts, tags ilegíveis e, se a em uso não for pré, releases com `Prerelease` ou `IsPre()`; pega a maior; `Version` sem `v` (`strings.TrimPrefix(tag, "v")`).

- [ ] **Step 4: Rodar e ver passar**

Run: `go test ./internal/update/`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/update
git commit -m "feat(update): versões semver e escolha da release mais nova"
```

### Task 2: `internal/update` — consulta HTTP e horário da última consulta

**Files:**
- Create: `internal/update/check.go`, `internal/update/stamp.go`
- Test: `internal/update/check_test.go`, `internal/update/stamp_test.go`

**Interfaces:**
- Consumes: `Pick`, `Result`, `Release`, constantes (Task 1).
- Produces:
  - `const DefaultAPI = "https://api.github.com/repos/chmenegatti/glazeminal/releases?per_page=20"`
  - `type Checker struct{ API string; Current string; Client *http.Client }` — `API` vazio = `DefaultAPI`; `Client` nil = cliente com `Timeout: 10 * time.Second`.
  - `func (c Checker) Check(ctx context.Context) Result` — versão em uso ilegível → `StateDev` sem rede; status ≠ 200, erro de rede ou JSON inválido → `Result{State: StateError, Error: ErrText}` (motivo real vai para `log.Printf`).
  - `func (r Result) OK() bool` — `latest` ou `available`.
  - `func LastCheck(dir string) (time.Time, bool)` — lê `dir/update.json`; ausente/ilegível → `false`.
  - `func SaveCheck(dir string, t time.Time) error` — `MkdirAll(dir, 0o700)`, grava `update.json.tmp` (0600) e `os.Rename`.
  - `func Due(last time.Time, ok bool, now time.Time) bool` — `!ok || now.Sub(last) >= 24*time.Hour`.

- [ ] **Step 1: Testes que falham**

```go
func TestCheckHeadersAndPick(t *testing.T) {
	var ua, accept string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua, accept = r.Header.Get("User-Agent"), r.Header.Get("Accept")
		w.Write([]byte(`[{"tag_name":"v0.2.0","html_url":"u","body":"b"}]`))
	}))
	defer srv.Close()
	r := Checker{API: srv.URL, Current: "0.1.0"}.Check(context.Background())
	if r.State != StateAvailable || r.Version != "0.2.0" { t.Fatalf("%+v", r) }
	if ua != "glazeminal/0.1.0" || accept != "application/vnd.github+json" { t.Fatalf("ua=%q accept=%q", ua, accept) }
}

func TestCheckErrors(t *testing.T) {
	for _, h := range []http.HandlerFunc{
		func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403); w.Write([]byte(`{"message":"rate limit"}`)) },
		func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`[{"tag_name":`)) },
	} {
		srv := httptest.NewServer(h)
		r := Checker{API: srv.URL, Current: "0.1.0"}.Check(context.Background())
		srv.Close()
		if r.State != StateError || r.Error != ErrText || r.OK() { t.Fatalf("%+v", r) }
	}
	r := Checker{API: "http://127.0.0.1:1", Current: "0.1.0"}.Check(context.Background())
	if r.State != StateError { t.Fatalf("sem rede: %+v", r) }
}

func TestCheckDevNoRequest(t *testing.T) {
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit = true }))
	defer srv.Close()
	if r := (Checker{API: srv.URL, Current: "dev"}).Check(context.Background()); r.State != StateDev || hit { t.Fatalf("%+v hit=%v", r, hit) }
}

func TestStamp(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "st")
	if _, ok := LastCheck(dir); ok { t.Fatal("sem arquivo") }
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	if err := SaveCheck(dir, now); err != nil { t.Fatal(err) }
	got, ok := LastCheck(dir)
	if !ok || !got.Equal(now) { t.Fatalf("%v %v", got, ok) }
	if _, err := os.Stat(filepath.Join(dir, "update.json.tmp")); !os.IsNotExist(err) { t.Fatal("temp ficou") }
	os.WriteFile(filepath.Join(dir, "update.json"), []byte("{"), 0o600)
	if _, ok := LastCheck(dir); ok { t.Fatal("ilegível = nunca") }
}

func TestDue(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	if !Due(time.Time{}, false, now) { t.Fatal("nunca") }
	if Due(now.Add(-23*time.Hour), true, now) { t.Fatal("23 h") }
	if !Due(now.Add(-24*time.Hour), true, now) { t.Fatal("24 h") }
}
```

- [ ] **Step 2: Rodar e ver falhar**

Run: `go test ./internal/update/`
Expected: FAIL (`Checker`, `LastCheck`… não definidos).

- [ ] **Step 3: Implementar `Checker.Check`, `Result.OK`, `LastCheck`, `SaveCheck`, `Due`**

`Check` usa `http.NewRequestWithContext`; lê o corpo com `io.LimitReader` (1 MiB).

- [ ] **Step 4: Rodar e ver passar**

Run: `go test -race ./internal/update/`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/update
git commit -m "feat(update): consulta às releases do GitHub e horário da última consulta"
```

### Task 3: opção `check_updates` (config, preferências, docs)

**Files:**
- Modify: `internal/config/config.go` (campo `CheckUpdates bool`, padrão `true` em `Default()`, `file.Updates *bool \`toml:"check_updates"\``, aplicar no parse), `internal/config/set.go` (`{"check_updates", "bool"}` logo após `restore_session`), `internal/config/prefs.go` (`"check_updates": c.CheckUpdates`), `internal/config/template.go` (bloco comentado após `restore_session`), `ui/src/prefs.ts` (campo após `restore_session`, seção `geral`, `control: { kind: 'toggle' }`, label/desc exatos dos Global Constraints), `docs/config.md` (exemplo completo + seção "## Atualizações" após "Restauração de sessão")
- Test: `internal/config/config_test.go`, `internal/config/prefs_test.go` (se listar chaves), `ui/src/prefs.test.ts` (KEYS ganha `'check_updates'` após `'restore_session'`; título "as 14 chaves")

**Interfaces:**
- Produces: `config.Config.CheckUpdates bool` (padrão `true`).

- [ ] **Step 1: Testes que falham**

```go
func TestCheckUpdates(t *testing.T) {
	if !Default().CheckUpdates { t.Fatal("check_updates deveria vir ligado") }
	c, _ := mustParse(t, "check_updates = false\n")
	if c.CheckUpdates { t.Fatal("check_updates = false ignorado") }
}
```

e em `prefs.test.ts` a lista `KEYS` com `'check_updates'` depois de `'restore_session'`.

- [ ] **Step 2: Rodar e ver falhar**

Run: `go test ./internal/config/ && (cd ui && pnpm test --run prefs)`
Expected: FAIL (campo inexistente; FIELDS sem a chave).

- [ ] **Step 3: Implementar** os campos listados em Files. Seção `## Atualizações` do `docs/config.md`: o que a opção faz, uma vez por dia, só a janela que guarda a sessão, botão no Sobre ignora a opção, nada é baixado, o único dado enviado é o pedido à API pública do GitHub com `User-Agent: glazeminal/<versão>`.

- [ ] **Step 4: Rodar e ver passar**

Run: `go test ./internal/config/ && (cd ui && pnpm test --run prefs)`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/config ui/src/prefs.ts ui/src/prefs.test.ts docs/config.md
git commit -m "feat(config): opção check_updates"
```

### Task 4: workspace — `update-check`, último resultado e aviso

**Files:**
- Modify: `internal/workspace/workspace.go` (Options, Handle, Reattach, campos)
- Create: `internal/workspace/update.go`
- Test: `internal/workspace/update_test.go`

**Interfaces:**
- Consumes: `update.Result`, `update.StateChecking`, `update.StateDev` (Task 1).
- Produces:
  - `workspace.Options.CheckUpdate func(context.Context) update.Result` — nil = sem verificação (botão responde `StateDev`).
  - `func (w *Workspace) UpdateResult(r update.Result, toast bool)` — guarda `r` como último; envia `{t:"update", ...r, toast:true?}`. Se `toast` e nenhum front ainda conectou (`Reattach` nunca chamado), marca aviso pendente em vez de perdê-lo.
  - Mensagem da tela `{t:"update-check"}`: envia `{t:"update", state:"checking"}`, roda `CheckUpdate` em goroutine e chama `UpdateResult(r, false)`.
  - `Reattach`: se há último resultado, reenvia com `toast` = pendente (e zera o pendente); `checking` não é guardado como último.
  - Mensagem JSON: `map[string]any{"t":"update","state":…}` + `version`/`url`/`notes`/`error` quando não vazios + `"toast": true` só quando verdadeiro.

- [ ] **Step 1: Testes que falham** (`newWS`-like com `Options{…, CheckUpdate: fake}`; capturar controles `C` como em `TestNoticeResentOnReattach`)

```go
func TestUpdateCheckButton(t *testing.T) {
	// fake devolve available; espera "checking" e depois available SEM toast
	// controles contêm `"state":"checking"` antes de `"state":"available","version":"0.2.0"` e nenhum `"toast"`
}
func TestUpdateCheckNilChecker(t *testing.T) {
	// Options sem CheckUpdate: update-check responde `"state":"dev"`
}
func TestUpdateResultResentOnReattachWithoutToast(t *testing.T) {
	// Reattach(out1); UpdateResult(available, true) → out1 recebe `"toast":true`
	// Reattach(out2) → out2 recebe `"state":"available"` sem `"toast"`
}
func TestUpdateToastPendingUntilFirstReattach(t *testing.T) {
	// UpdateResult(available, true) antes de qualquer Reattach;
	// Reattach(out) → out recebe `"toast":true`; segundo Reattach → sem toast
}
func TestUpdateCheckingNotStored(t *testing.T) {
	// CheckUpdate bloqueia num canal; durante a espera Reattach não reenvia "checking"
}
```

Cada teste tem as asserções escritas nos comentários; o implementador as escreve como `strings.Contains` sobre os controles capturados, com `waitFor` para o resultado assíncrono.

- [ ] **Step 2: Rodar e ver falhar**

Run: `go test -race ./internal/workspace/ -run Update`
Expected: FAIL (`CheckUpdate`/`UpdateResult` não definidos).

- [ ] **Step 3: Implementar** em `update.go` (`UpdateResult`, `handleUpdateCheck`, `updateMsg`) e ligar `case "update-check"` no `Handle`, campos `upd *update.Result`, `updToast bool`, `attached bool` sob `w.mu`, e o reenvio no `Reattach` logo após o do `notice`.

- [ ] **Step 4: Rodar e ver passar**

Run: `go test -race ./internal/workspace/`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/workspace
git commit -m "feat(workspace): verificação de atualizações pela tela e reenvio do resultado"
```

### Task 5: app — versão do binário e consulta automática

**Files:**
- Modify: `internal/app/app.go` (`Options.Version`, `Serve` ganha `ver string` como último parâmetro, `CheckUpdate` no workspace, consulta automática), `cmd/glazeminal/main.go` (`Version: version`), `tools/webrun/main.go`
- Create: `internal/app/update.go`
- Test: `internal/app/update_test.go`

**Interfaces:**
- Consumes: `update.Checker`, `update.LastCheck/SaveCheck/Due`, `Result.OK` (Task 2); `config.Config.CheckUpdates` (Task 3); `Workspace.UpdateResult`, `Options.CheckUpdate` (Task 4).
- Produces:
  - `func checkFunc(c update.Checker, stateDir string, owner bool, now func() time.Time) func(context.Context) update.Result` — chama `c.Check`; se `owner && r.OK()`, `SaveCheck(stateDir, now())`.
  - `func autoCheck(ctx context.Context, on, owner bool, stateDir string, check func(context.Context) update.Result, now func() time.Time, publish func(update.Result, bool))` — sai sem rede se `!on || !owner` ou se `!Due(LastCheck(stateDir), now())`; senão `r := check(ctx)`; `available` → `publish(r, true)`; `latest` → `publish(r, false)`; erro → só `log.Printf`.
  - `Serve(..., ver string)`: `owner := st != nil`; workspace com `CheckUpdate: checkFunc(update.Checker{Current: ver, API: os.Getenv("GLAZEMINAL_UPDATE_API")}, state.Dir(), owner, time.Now)`; depois da primeira config carregada, `go autoCheck(ctx, cfg.CheckUpdates, owner, state.Dir(), …, ws.UpdateResult)`. Versão vazia vira `"dev"`.
  - `tools/webrun`: passa `os.Getenv("GLAZEMINAL_VERSION")` (vazio = dev) para teste manual; `GLAZEMINAL_UPDATE_API` aponta para um servidor falso.

- [ ] **Step 1: Testes que falham**

```go
func TestAutoCheckSkips(t *testing.T) {
	now := func() time.Time { return time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC) }
	dir := t.TempDir()
	calls := 0
	check := func(context.Context) update.Result { calls++; return update.Result{State: update.StateAvailable, Version: "0.2.0"} }
	pub := func(update.Result, bool) { t.Fatal("não devia publicar") }
	autoCheck(context.Background(), false, true, dir, check, now, pub) // desligado
	autoCheck(context.Background(), true, false, dir, check, now, pub) // não é dona
	update.SaveCheck(dir, now().Add(-time.Hour))
	autoCheck(context.Background(), true, true, dir, check, now, pub) // consultou há 1 h
	if calls != 0 { t.Fatalf("consultou %d vezes", calls) }
}

func TestAutoCheckPublishesToast(t *testing.T) {
	// dir vazio, check devolve available → publish(r, true) uma vez
}

func TestAutoCheckErrorSilent(t *testing.T) {
	// check devolve StateError → publish nunca chamado
}

func TestCheckFuncSavesOnlyOwnerAndOK(t *testing.T) {
	// httptest com [{"tag_name":"v0.2.0"}]: owner=true grava update.json com now(); owner=false não grava;
	// servidor 500 com owner=true não grava
}
```

- [ ] **Step 2: Rodar e ver falhar**

Run: `go test ./internal/app/ -run 'AutoCheck|CheckFunc'`
Expected: FAIL (`autoCheck`/`checkFunc` não definidos).

- [ ] **Step 3: Implementar** `internal/app/update.go` e a ligação em `Serve`/`Run`/`main.go`/`webrun`.

- [ ] **Step 4: Rodar e ver passar**

Run: `go vet ./... && go test -race ./internal/app/ ./internal/update/ ./internal/workspace/ && go build ./cmd/... ./tools/...`
Expected: PASS, build sem erro.

- [ ] **Step 5: Commit**

```bash
git add internal/app cmd/glazeminal tools/webrun
git commit -m "feat(app): consulta automática de atualizações ao abrir"
```

### Task 6: tela — painel Sobre, item no ☰ e aviso

**Files:**
- Create: `ui/src/about.ts`
- Modify: `ui/src/contextmenu.ts` (`APP_IDS` com `'about'` após `'help'`; `appMenuItems(keys, updateAvailable = false)`), `ui/src/panes.ts` (`update?: UpdateMsg`, `setUpdate`, `toggleAbout`, `runAction('about')`, Esc fecha como a Ajuda, abrir Sobre fecha Ajuda e vice-versa, ☰ passa `this.update?.state === 'available'`), `ui/src/main.ts` (`case 'update'`), `ui/src/style.css` (reusa `.help-overlay`/`.help`; classes `about-*` só para o que for novo), `CHANGELOG.md` (seção `## [Não lançado]` com "Sobre" e verificação), `README.md` (uma linha em recursos/estado, se houver lista)
- Test: `ui/src/about.test.ts`, `ui/src/contextmenu.test.ts`

**Interfaces:**
- Consumes: protocolo `{t:"update", state, version?, url?, notes?, error?, toast?}` (Task 4); `{t:"update-check"}`; `{t:"open", text:url, kind:"url"}` já existente; `appVersion` de `help.ts`.
- Produces:
  - `export interface UpdateMsg { state: 'checking' | 'latest' | 'available' | 'error' | 'dev'; version?: string; url?: string; notes?: string; error?: string; toast?: boolean }`
  - `export function statusText(u: UpdateMsg | undefined, version: string): string` — `undefined` → `''` (ou o texto de `dev` se `version` vazio); `checking` → "Verificando…"; `latest` → "Você está na versão mais recente."; `available` → "Versão X disponível"; `error` → `u.error`; `dev` → "Versão de desenvolvimento: sem verificação.".
  - `export function toastText(u: UpdateMsg): string` — "Glazeminal X disponível — veja em Sobre (menu ☰)".
  - `export const ABOUT = { repo: 'https://github.com/chmenegatti/glazeminal', issues: 'https://github.com/chmenegatti/glazeminal/issues', author: 'Cesar Menegatti' }`
  - `export class AboutOverlay { constructor(version: string, update: UpdateMsg | undefined, send: (m: object) => void, onClose: () => void); setUpdate(u: UpdateMsg): void; destroy(): void }` — botão "Verificar atualizações" envia `{t:'update-check'}` e fica `disabled` em `checking`; com `available` mostra notas (`white-space: pre-wrap`) e botão "Ver release" que envia `{t:'open', text:url, kind:'url'}`; links do repo/issues também por `open`.

- [ ] **Step 1: Testes que falham**

```ts
describe('statusText', () => {
  it('cada estado', () => {
    expect(statusText({ state: 'checking' }, '0.1.0')).toBe('Verificando…');
    expect(statusText({ state: 'latest' }, '0.1.0')).toBe('Você está na versão mais recente.');
    expect(statusText({ state: 'available', version: '0.2.0' }, '0.1.0')).toBe('Versão 0.2.0 disponível');
    expect(statusText({ state: 'error', error: 'Não foi possível verificar agora.' }, '0.1.0')).toBe('Não foi possível verificar agora.');
    expect(statusText({ state: 'dev' }, '')).toBe('Versão de desenvolvimento: sem verificação.');
  });
});
it('toastText', () => {
  expect(toastText({ state: 'available', version: '0.2.0' })).toBe('Glazeminal 0.2.0 disponível — veja em Sobre (menu ☰)');
});
describe('AboutOverlay', () => {
  it('botão envia update-check e desabilita em checking', () => {
    const sent: object[] = [];
    const o = new AboutOverlay('0.1.0', undefined, (m) => sent.push(m), () => {});
    const btn = [...document.querySelectorAll('button')].find((b) => b.textContent === 'Verificar atualizações')!;
    btn.click();
    expect(sent).toEqual([{ t: 'update-check' }]);
    o.setUpdate({ state: 'checking' });
    expect(btn.disabled).toBe(true);
    o.setUpdate({ state: 'error', error: 'Não foi possível verificar agora.' });
    expect(btn.disabled).toBe(false);
    o.destroy();
  });
  it('available mostra notas e Ver release abre a url', () => {
    const sent: object[] = [];
    const o = new AboutOverlay('0.1.0', { state: 'available', version: '0.2.0', url: 'https://x/r', notes: 'novidades' }, (m) => sent.push(m), () => {});
    expect(document.body.textContent).toContain('novidades');
    [...document.querySelectorAll('button')].find((b) => b.textContent === 'Ver release')!.click();
    expect(sent).toContainEqual({ t: 'open', text: 'https://x/r', kind: 'url' });
    o.destroy();
  });
  it('mostra versão, autor e links', () => {
    const o = new AboutOverlay('0.1.0-rc.1', undefined, () => {}, () => {});
    const t = document.body.textContent!;
    expect(t).toContain('0.1.0-rc.1'); expect(t).toContain('Cesar Menegatti'); expect(t).toContain('github.com/chmenegatti/glazeminal');
    o.destroy();
  });
});
```

Em `contextmenu.test.ts`: a lista do ☰ passa a terminar em `'help', 'about'`; `item(appMenuItems(keys), 'about').label === 'Sobre'`; `item(appMenuItems(keys, true), 'about').label === 'Sobre · nova versão'`.

- [ ] **Step 2: Rodar e ver falhar**

Run: `cd ui && pnpm test --run about contextmenu`
Expected: FAIL (`./about` não existe; ☰ sem `about`).

- [ ] **Step 3: Implementar** `about.ts`, menu, `Panes` (`setUpdate(u)`: guarda e repassa ao Sobre aberto), `main.ts` (`case 'update': panes.setUpdate(c as UpdateMsg); if (c.toast && c.state === 'available') showNotice(toastText(c))`), CSS, CHANGELOG/README.

- [ ] **Step 4: Rodar e ver passar**

Run: `make test`
Expected: exit 0 (go vet, go test -race, vitest).

- [ ] **Step 5: Verificação no webrun** (sem commit de artefato)

Servidor falso local devolvendo `[{"tag_name":"v0.2.0","html_url":"https://example.invalid/r","body":"novidades"}]`; `GLAZEMINAL_VERSION=0.1.0 GLAZEMINAL_UPDATE_API=http://127.0.0.1:PORT/ ` no webrun, página com `?v=0.1.0`; pelo cdp: abrir ☰ → "Sobre", clicar "Verificar atualizações", ver "Versão 0.2.0 disponível" + notas; com o servidor falso parado, ver "Não foi possível verificar agora."; ☰ mostra "Sobre · nova versão" depois do resultado.
Expected: os três estados aparecem; screenshots no scratchpad.

- [ ] **Step 6: Commit**

```bash
git add ui/src CHANGELOG.md README.md
git commit -m "feat(ui): painel Sobre com verificação de atualizações"
```
