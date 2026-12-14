# Fase 2c — Produtividade Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Shell integration com marcas de comando, aviso de comando longo, busca no histórico, hints pelo teclado, hyperlinks clicáveis e mensagem de erro de tema clara.

**Architecture:** Toda a lógica (marcas OSC 133, busca, detecção de hints, resolução e abertura de links) fica no Go, que tem o histórico inteiro; o front recebe ranges/listas por mensagens de controle e desenha. Destaque de busca vai no frame em bits livres de `Attr`. Abrir qualquer coisa passa por um único `opener` com lista de esquemas permitidos.

**Tech Stack:** Go 1.26 (CGO_ENABLED=0), creack/pty, BurntSushi/toml, fsnotify, **novo:** github.com/godbus/dbus/v5; front TypeScript + Vite + Vitest, sem bibliotecas.

**Spec:** `docs/superpowers/specs/2026-12-14-fase2c-design.md`

## Global Constraints

- `CGO_ENABLED=0`; a única dependência nova permitida é `github.com/godbus/dbus/v5`.
- Textos para o usuário em pt-BR; commits em Conventional Commits, sem trailer de coautoria.
- Atalhos novos entram em `config.Actions`, `config.Default().Keys` e `ui/src/keys.ts` `DEFAULT_KEYS` juntos (`TestDefaultKeysMatchUI`).
- Padrões: `search` = `ctrl+shift+f`, `hints` = `ctrl+shift+u`, `prompt_prev` = `ctrl+shift+up`, `prompt_next` = `ctrl+shift+down`; `shell_integration = true`; `notify_after = 10` (segundos, 0 desliga, faixa 0–86400).
- Abrir só aceita `http`, `https`, `mailto`, `file` e caminhos que existem; abre com `xdg-open`.
- Sem `config.toml`, tudo que já existia se comporta igual.

## Review Focus

1. `.bashrc`/`.zshrc` que mexem no prompt (starship, oh-my-zsh, powerlevel10k, `PROMPT_COMMAND` próprio): as marcas continuam saindo e o prompt do usuário fica intacto. → Task 3, `TestBashKeepsUserPromptCommand`.
2. Busca com saída chegando e histórico girando além do limite: nada de pânico nem destaque em linha errada; a contagem se refaz. → Task 5, `TestSearchSurvivesRingWrap`.
3. Link OSC 8 vindo de saída não confiável (`cat` de arquivo) com `javascript:`/`ssh:`/esquema estranho: não abre, avisa. → Tasks 7 e 8, `TestTargetRejectsSchemes`, `TestOpenAtRejectsUnsafeLink`.
4. Sem barramento D-Bus (webrun, CI, SSH): notificação falha calada, sem travar o painel. → Task 4, `TestNotifyWithoutBusFails`, `TestNotifyErrorIgnored`.
5. Shell fora da lista (sh, dash, nu), `-- cmd` explícito, ou zsh com `ZDOTDIR` próprio: nada muda / o `.zshrc` do usuário continua carregado. → Task 3, `TestInjectUnknownShellUnchanged`, `TestZshKeepsUserZdotdir`.

---

### Task 1: Mensagem de erro de tema clara

**Files:**
- Modify: `internal/config/themes.go`
- Test: `internal/config/themes_test.go`

**Interfaces:**
- Produces: avisos de `Themes(userDir)` no formato `tema <nome do arquivo>: <motivo>`; para `themes/config.toml`, o aviso exato `config.toml está em themes/; mova para ~/.config/glazeminal/`.

- [ ] **Step 1: Testes que falham**

```go
func TestConfigInThemesDirWarning(t *testing.T) {
	dir := t.TempDir()
	writeTheme(t, dir, "config.toml", "[font]\nsize = 18\n[cursor]\nstyle = \"bar\"\n")
	_, w := Themes(dir)
	if len(w) != 1 || w[0] != "config.toml está em themes/; mova para ~/.config/glazeminal/" {
		t.Fatalf("avisos: %q", w)
	}
}

func TestThemeErrorIsShort(t *testing.T) {
	dir := t.TempDir()
	writeTheme(t, dir, "ruim.toml", "foreground = 3\n")
	_, w := Themes(dir)
	if len(w) != 1 || !strings.HasPrefix(w[0], "tema ruim.toml: ") || strings.Contains(w[0], dir) {
		t.Fatalf("aviso: %q", w)
	}
}
```

- [ ] **Step 2:** `go test ./internal/config/ -run 'ConfigInThemes|ThemeErrorIsShort'` → FAIL (mensagem atual traz caminho completo e texto do toml).
- [ ] **Step 3:** Em `Themes`, usar `filepath.Base` no prefixo; erro de tipo do toml (`toml.ParseError` ou erro de decode) vira "campo <chave> com tipo errado" quando der para extrair a chave, senão a linha (`linha N: ...` como no config). Arquivo `config.toml` é pulado com o aviso fixo acima.
- [ ] **Step 4:** `go test ./internal/config/` → PASS.
- [ ] **Step 5:** `git commit -m "fix(config): aviso de tema curto e config.toml em themes/ explicado"`

---

### Task 2: Marcas OSC 133 no screen e pulo entre prompts

**Files:**
- Modify: `internal/screen/osc.go`, `internal/screen/cell.go`, `internal/screen/reflow.go`, `internal/screen/scrollback.go`
- Test: `internal/screen/marks_test.go`

**Interfaces:**
- Produces:
  - `Line.Prompt bool` — linha onde começou um prompt (133;A).
  - `type EvCommandStart struct{}` (133;C) e `type EvCommandEnd struct{ Exit int }` (133;D[;n], sem n = 0).
  - `func (s *Screen) JumpPrompt(dir int) bool` — `dir` -1 = prompt anterior (acima da linha do topo), +1 = próximo; põe a linha do prompt no topo da visão (viewport limitado a [0, sb.n]); devolve false se não há prompt nessa direção.
  - 133;B só é aceito (sem efeito).

- [ ] **Step 1: Testes que falham** (`marks_test.go`)

```go
func TestOSC133MarksPromptLine(t *testing.T) {
	s := New(20, 5, Options{})
	s.Write([]byte("saida\r\n\x1b]133;A\x07$ "))
	if s.lines[0].Prompt || !s.lines[1].Prompt {
		t.Fatal("marca na linha errada")
	}
}

func TestOSC133Events(t *testing.T) {
	var ev []Event
	s := New(20, 5, Options{Event: func(e Event) { ev = append(ev, e) }})
	s.Write([]byte("\x1b]133;C\x07x\x1b]133;D;3\x07\x1b]133;C\x07\x1b]133;D\x07"))
	want := []Event{EvCommandStart{}, EvCommandEnd{Exit: 3}, EvCommandStart{}, EvCommandEnd{Exit: 0}}
	if !reflect.DeepEqual(filterCmd(ev), want) {
		t.Fatalf("%v", ev)
	}
}

func TestJumpPrompt(t *testing.T) {
	s := New(20, 5, Options{Scrollback: 1000})
	for i := range 3 { // prompts nas linhas absolutas 0, 31, 62
		s.Write([]byte("\x1b]133;A\x07$ cmd\r\n"))
		for j := range 30 { fmt.Fprintf(s, "%d-%d\r\n", i, j) }
	}
	if !s.JumpPrompt(-1) || !s.lineAtTop().Prompt { t.Fatal("anterior") }
	top := s.Viewport()
	if !s.JumpPrompt(-1) || s.Viewport() <= top { t.Fatal("anterior de novo") }
	if !s.JumpPrompt(+1) || s.Viewport() != top { t.Fatal("próximo") }
}

func TestPromptMarkSurvivesReflow(t *testing.T) {
	s := New(20, 5, Options{})
	s.Write([]byte("\x1b]133;A\x07$ " + strings.Repeat("x", 30)))
	s.Resize(10, 5)
	s.Resize(40, 5)
	n := 0
	for _, l := range s.lines { if l.Prompt { n++ } }
	if n != 1 { t.Fatalf("%d marcas", n) }
}
```

(`filterCmd` e `lineAtTop` são helpers do arquivo de teste: `lineAtTop` = `s.lineAt(s.absOfVisible(0))`.)

- [ ] **Step 2:** `go test ./internal/screen/ -run 'OSC133|JumpPrompt|PromptMark'` → FAIL (não compila).
- [ ] **Step 3:** Implementar. OSC 133 no switch do `osc.go`; `Prompt` copiado para a primeira linha física da linha lógica no reflow; `newLine`/reuso do ring zera `Prompt`. `JumpPrompt` varre com `lineAt(abs)` a partir de `absOfVisible(0)∓1` e chama `markAll` ao mudar.
- [ ] **Step 4:** `go test -race ./internal/screen/` → PASS.
- [ ] **Step 5:** `git commit -m "feat(screen): marcas OSC 133 e pulo entre prompts (#25)"`

---

### Task 3: Scripts de shell integration e injeção

**Files:**
- Create: `internal/shellint/shellint.go`, `internal/shellint/scripts/glazeminal.bash`, `internal/shellint/scripts/zsh/.zshenv`, `internal/shellint/scripts/glazeminal.zsh`, `internal/shellint/scripts/glazeminal.fish`
- Modify: `internal/config/config.go` (campo `ShellIntegration bool`, toml `shell_integration`, padrão true), `internal/workspace/workspace.go` (`startPane`)
- Test: `internal/shellint/shellint_test.go`, `internal/workspace/workspace_test.go`

**Interfaces:**
- Produces:
  - `func Install(dir string) error` — grava os scripts embutidos (`embed`) em `dir` (bash/, zsh/, fish/fish/vendor_conf.d/).
  - `func Inject(cmd, env []string, dir string) ([]string, []string)` — por `filepath.Base(cmd[0])`:
    - `bash`: `[bash, --rcfile, dir/bash/glazeminal.bash, -i]`; se `cmd` tinha `-l`/`--login`, env `GLAZEMINAL_BASH_LOGIN=1` (o wrapper então carrega `/etc/profile` e o primeiro de `~/.bash_profile`, `~/.bash_login`, `~/.profile`; senão `~/.bashrc`). Hooks instalados **depois** dos rc: `PROMPT_COMMAND` com nossa função na frente do que o usuário definiu, `PS0` para 133;C.
    - `zsh`: env `ZDOTDIR=dir/zsh` e `GLAZEMINAL_ZDOTDIR=<ZDOTDIR original ou $HOME>`; `.zshenv` restaura `ZDOTDIR`, carrega o `.zshenv` original e registra `precmd`/`preexec` via `add-zsh-hook`.
    - `fish`: env `XDG_DATA_DIRS=dir/fish:<valor anterior ou /usr/local/share:/usr/share>`; eventos `fish_prompt`, `fish_preexec`, `fish_postexec`.
    - outro shell: devolve `cmd, env` sem mudança.
  - Todos os scripts emitem `133;A` antes do prompt, `133;C` antes do comando, `133;D;$?` depois, e OSC 7 (`file://$HOSTNAME$PWD`) a cada prompt.
  - `workspace.startPane`: injeta só quando o comando veio da config/`$SHELL` (não de `Options.Cmd`) e `ShellIntegration` é true. `Install` roda uma vez por processo em `os.MkdirTemp("", "glazeminal-shell-*")`, removido no `Close`.

- [ ] **Step 1: Testes que falham**

```go
func TestInjectUnknownShellUnchanged(t *testing.T) {
	for _, c := range [][]string{{"/bin/sh", "-l"}, {"dash"}, {"nu"}} {
		got, env := Inject(c, []string{"A=1"}, "/x")
		if !reflect.DeepEqual(got, c) || !reflect.DeepEqual(env, []string{"A=1"}) { t.Fatal(c) }
	}
}

func TestInjectBashLogin(t *testing.T) {
	got, env := Inject([]string{"/bin/bash", "-l"}, nil, "/x")
	if !reflect.DeepEqual(got, []string{"/bin/bash", "--rcfile", "/x/bash/glazeminal.bash", "-i"}) || !slices.Contains(env, "GLAZEMINAL_BASH_LOGIN=1") {
		t.Fatal(got, env)
	}
}

func TestZshKeepsUserZdotdir(t *testing.T) {
	_, env := Inject([]string{"zsh"}, []string{"ZDOTDIR=/home/u/.zsh"}, "/x")
	if !slices.Contains(env, "ZDOTDIR=/x/zsh") || !slices.Contains(env, "GLAZEMINAL_ZDOTDIR=/home/u/.zsh") { t.Fatal(env) }
}

// roda o shell de verdade num PTY com HOME temporário e confere as marcas
func TestBashEmitsMarks(t *testing.T)       // "true\nfalse\nexit\n" → EvCommandStart×2, EvCommandEnd{0}, EvCommandEnd{1}, ≥2 linhas Prompt
func TestBashKeepsUserPromptCommand(t *testing.T) // .bashrc com PROMPT_COMMAND='echo MEU' → saída tem "MEU" e as marcas
func TestZshEmitsMarks(t *testing.T)        // t.Skip se zsh não está no PATH; .zshrc do usuário (GLAZEMINAL_ZDOTDIR) cria marcador
func TestFishEmitsMarks(t *testing.T)       // t.Skip se fish não está no PATH
```

Os testes de shell real usam um helper `runShell(t, cmd []string, home, input string) (*screen.Screen, []screen.Event)` que sobe o comando injetado com `creack/pty`, alimenta um `screen.Screen` e espera até 5 s pelo fim.

Em `workspace_test.go`: `TestExplicitCmdNotInjected` (com `Options.Cmd = ["bash"]` o processo filho não recebe `--rcfile`; conferir por `/proc/<pid>/cmdline` via `session.Pid()` se existir, ou expor `Session.Cmd() []string`).

- [ ] **Step 2:** `go test ./internal/shellint/ ./internal/workspace/ -run 'Inject|Zsh|Bash|Fish|ExplicitCmd'` → FAIL.
- [ ] **Step 3:** Implementar scripts, `Install`, `Inject`, campo de config (validação: bool), wiring no `startPane`. Expor `func (s *Session) Cmd() []string` em `internal/session` para o teste.
- [ ] **Step 4:** `go test -race ./internal/shellint/ ./internal/workspace/ ./internal/config/` → PASS (zsh/fish podem pular).
- [ ] **Step 5:** `git commit -m "feat: shell integration bash/zsh/fish injetada automaticamente (#25)"`

---

### Task 4: Aviso de comando longo (#29)

**Files:**
- Create: `internal/notify/notify.go`
- Modify: `internal/session/session.go` (eventos de comando), `internal/workspace/workspace.go`, `internal/config/config.go` (`NotifyAfter int`, toml `notify_after`), `internal/app/app.go`, `ui/src/panes.ts` (marca na aba), `ui/src/style.css`
- Test: `internal/notify/notify_test.go`, `internal/workspace/workspace_test.go`

**Interfaces:**
- Consumes: `screen.EvCommandStart`, `screen.EvCommandEnd` (Task 2).
- Produces:
  - `notify.Send(title, body string) error` — `org.freedesktop.Notifications.Notify` no barramento de sessão (app_name "Glazeminal", ícone "glazeminal", timeout -1).
  - `session.Options.OnCommand func(exit int, d time.Duration)` — chamado no 133;D com a duração desde o 133;C (sem C antes, não chama).
  - `workspace.Options.Notify func(title, body string) error` — nil = não notifica.
  - Regra: duração ≥ `notify_after` s (0 desliga) **e** (painel ≠ foco **ou** janela sem foco) → `Notify("Comando terminou", "<título do painel> — <duração arredondada>, saída <exit>")` e o painel entra em `activity`. Erro de `Notify` é ignorado (log uma vez).
  - `layoutMsg` ganha `Activity []layout.PaneID` (json `activity`); painel sai da lista quando ganha foco. O front põe a classe `activity` (um ponto) na aba que contém algum painel em `activity`.

- [ ] **Step 1: Testes que falham**

```go
func TestNotifyWithoutBusFails(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nao/existe")
	if err := Send("a", "b"); err == nil { t.Fatal("esperava erro") }
}
```

Em `workspace_test.go` (comando simulado com `sh -c` emitindo `133;C`, `sleep`, `133;D;<n>`; `notify_after` = 1 via `Apply`):

```go
func TestLongCommandInBackgroundNotifies(t *testing.T)  // painel 1 roda, foco vai ao painel 2 → 1 chamada, corpo contém "saída 4"; layout seguinte tem activity [1]
func TestShortCommandDoesNotNotify(t *testing.T)         // sleep 0.1 → nenhuma chamada
func TestFocusedCommandDoesNotNotify(t *testing.T)       // janela com foco e painel em foco → nenhuma
func TestUnfocusedWindowNotifies(t *testing.T)           // painel em foco mas Handle(focus In:false) → 1 chamada
func TestActivityClearedOnFocus(t *testing.T)            // focar o painel 1 → layout sem activity
func TestNotifyErrorIgnored(t *testing.T)                // Notify devolve erro → painel segue respondendo a texto
```

- [ ] **Step 2:** `go test ./internal/notify/ ./internal/workspace/ -run 'Notify|Command|Activity'` → FAIL.
- [ ] **Step 3:** Implementar (godbus `dbus.ConnectSessionBus`, conexão aberta por chamada; `go get github.com/godbus/dbus/v5`). `app.Serve` passa `notify.Send`; `tools/webrun` passa nil. Config: faixa 0–86400, fora → aviso e padrão.
- [ ] **Step 4:** `go test -race ./...` → PASS.
- [ ] **Step 5:** `git commit -m "feat: notificação de comando longo em painel sem foco (#29)"`

---

### Task 5: Busca no histórico (Go)

**Files:**
- Create: `internal/screen/search.go`
- Modify: `internal/screen/frame.go`, `internal/screen/cell.go` (bits), `internal/session/session.go`, `internal/bridge/protocol.go` (doc dos campos)
- Test: `internal/screen/search_test.go`, `internal/session/session_test.go`

**Interfaces:**
- Produces:
  - `const Match Attr = 1 << 13`, `MatchCurrent Attr = 1 << 14` — só no frame, nunca gravados na célula.
  - `func (s *Screen) Search(re *regexp.Regexp) (count int)` — busca no histórico + tela (tela alternativa: só ela), juntando linhas `Wrapped` numa linha lógica; guarda as ocorrências como posições absolutas; no máximo 10 000; a atual começa na mais recente (mais embaixo) e a visão rola até ela.
  - `func (s *Screen) SearchStep(dir int) (index, count int)` — dir +1 = mais antiga (para cima), -1 = mais nova; dá a volta; refaz a busca antes se o histórico mudou desde a última (contador `pushed`/geração); rola a visão para a atual ficar visível.
  - `func (s *Screen) SearchClear()`.
  - Sessão: `{t:"search", pane, text, delta}` — delta 0 = busca nova com `text`, ±1 = `SearchStep`; `{t:"search-clear", pane}`. Resposta: `{t:"search", pane, count, index}` ou `{t:"search", pane, error:"regex inválida: ..."}`.
  - `func compileQuery(q string) (*regexp.Regexp, error)` (session) — smart case: sem maiúscula na consulta → `(?i)`.

- [ ] **Step 1: Testes que falham**

```go
func TestSearchFindsInScrollback(t *testing.T)   // 200 linhas, "alvo" só na 10 → count 1, visão rolada com a linha visível
func TestSearchMarksFrame(t *testing.T)          // "foo bar foo": TakeFrame tem Match nas células 0-2 e 8-10, MatchCurrent só na mais recente
func TestSearchAcrossWrappedLine(t *testing.T)   // tela de 10 colunas, "abcdefghijKLM" quebrada; busca "jK" → 1
func TestSearchStepWraps(t *testing.T)           // 3 ocorrências: step +1 três vezes volta à primeira; índices 1-based
func TestSearchClear(t *testing.T)               // depois do clear, nenhum bit Match no frame
func TestSearchSurvivesRingWrap(t *testing.T)    // scrollback 100; busca; escreve 20 000 linhas; SearchStep sem pânico e count = ocorrências ainda no histórico
func TestSearchSmartCase(t *testing.T)           // compileQuery("erro") casa "ERRO"; compileQuery("Erro") não casa "erro"
func TestSearchInvalidRegex(t *testing.T)        // sessão responde error com "regex inválida"
```

- [ ] **Step 2:** `go test ./internal/screen/ ./internal/session/ -run Search` → FAIL.
- [ ] **Step 3:** Implementar. O texto de cada linha lógica é montado com um mapa byte→(abs, col) para converter os índices do `regexp` em células.
- [ ] **Step 4:** `go test -race ./internal/screen/ ./internal/session/` → PASS.
- [ ] **Step 5:** `git commit -m "feat(screen): busca no histórico com destaque (#26)"`

---

### Task 6: Barra de busca, pulo entre prompts e atalhos no front

**Files:**
- Create: `ui/src/search.ts`, `ui/src/search.test.ts`
- Modify: `ui/src/keys.ts`, `ui/src/input.ts`, `ui/src/panes.ts`, `ui/src/renderer.ts`, `ui/src/style.css`, `internal/config/config.go` (Actions + padrões), `internal/session/session.go` (`{t:"prompt", pane, delta}` → `JumpPrompt`)
- Test: `ui/src/keys.test.ts`, `ui/src/search.test.ts`, `internal/session/session_test.go`

**Interfaces:**
- Consumes: mensagens da Task 5; `JumpPrompt` (Task 2).
- Produces:
  - Ações de config `search`, `prompt_prev`, `prompt_next` (padrões nas Global Constraints); `Shortcut` ganha `'search' | 'promptPrev' | 'promptNext'`.
  - `class SearchBar` (`search.ts`): `constructor(host: HTMLElement, send: (m: object) => void)`, `open()`, `close()`, `result(c: { count: number; index: number; error?: string })`, `get isOpen(): boolean`. Digitar manda `{t:'search', text, delta:0}` com debounce de 150 ms; Enter → `delta: 1`; Shift+Enter → `delta: -1`; Esc → `{t:'search-clear'}` e fecha; rótulo "index/count", "sem ocorrências" ou o erro.
  - `export function matchColors(p: Uint32Array): { match: number; current: number }` (renderer) — `match` = amarelo ANSI (índice 3) misturado 40% sobre o fundo (257); `current` = amarelo ANSI 11 puro; célula com `MatchCurrent` usa texto na cor do fundo.

- [ ] **Step 1: Testes que falham**

```ts
// keys.test.ts
expect(km.action(ev({ code: 'KeyF', ctrlKey: true, shiftKey: true }))).toBe('search');
expect(km.action(ev({ code: 'ArrowUp', ctrlKey: true, shiftKey: true }))).toBe('promptPrev');

// search.test.ts (jsdom do vitest ou host fake com addEventListener)
it('digitar busca com debounce', async () => { /* 'ab' → uma mensagem {t:'search', text:'ab', delta:0} após 150 ms */ });
it('Enter e Shift+Enter navegam', ...);   // delta 1 e -1
it('Esc limpa e fecha', ...);             // {t:'search-clear'}, isOpen false
it('mostra contagem e erro', ...);        // result({count:17,index:3}) → '3/17'; result({count:0,index:0}) → 'sem ocorrências'

// renderer: matchColors com paleta padrão devolve current = p[11]
```

Go: `TestPromptJumpMessage` (sessão com prompts escritos → `{t:"prompt", delta:-1}` muda o Viewport). `TestDefaultKeysMatchUI` precisa continuar verde.

- [ ] **Step 2:** `cd ui && pnpm test --run` e `go test ./internal/config/ ./internal/session/` → FAIL.
- [ ] **Step 3:** Implementar. A barra fica no topo do `div` do painel; atalhos `search`/`promptPrev`/`promptNext` são tratados como os outros atalhos locais no painel em foco; resposta `search` do Go vai para a barra do painel certo.
- [ ] **Step 4:** testes → PASS; `pnpm build` ok.
- [ ] **Step 5:** `git commit -m "feat(ui): barra de busca e pulo entre prompts (#25, #26)"`

---

### Task 7: Hints pelo teclado e o opener

**Files:**
- Create: `internal/hints/hints.go`, `internal/opener/opener.go`, `ui/src/hints.ts`, `ui/src/hints.test.ts`
- Modify: `internal/screen/screen.go` (`VisibleRunes`), `internal/session/session.go`, `internal/workspace/workspace.go`, `internal/app/app.go`, `internal/config/config.go` (ação `hints`), `ui/src/keys.ts`, `ui/src/panes.ts`, `ui/src/main.ts`
- Test: `internal/hints/hints_test.go`, `internal/opener/opener_test.go`, `ui/src/hints.test.ts`

**Interfaces:**
- Produces:
  - `func (s *Screen) VisibleRunes() [][]rune` — uma runa por coluna da visão atual; metade direita de caractere largo = 0.
  - `type Hint struct { Row, Col, Len int; Text, Kind, Label string }` (json `row,col,len,text,kind,label`); `Kind` ∈ `url`, `path`, `hash`, `ip`.
  - `func Find(rows [][]rune) []Hint` — URLs (`https?|ftp|file://…`, pontuação final `.,;:!?` e `)` sem par aparados), caminhos (`~/…`, `./…`, `../…`, `/a/b`, `a/b.c`), hashes git (7–40 hex com ao menos um dígito e uma letra), IPv4 com porta opcional e IPv6 entre colchetes; sem sobreposição (prioridade url > path > ip > hash); rótulos atribuídos de baixo para cima.
  - `func Labels(n int) []string` — alfabeto `asdfghjklqwertyuiopzxcvbnm`; n ≤ 26 → uma letra; senão duas letras para todos (livre de prefixo).
  - `func Target(text, kind, cwd string) (string, error)` (opener) — URL com esquema permitido → ela mesma; caminho: expande `~`, relativo ao `cwd`, precisa existir → `file://<abs>`; `hash`/`ip` e esquemas fora da lista → erro `não dá para abrir "<text>"`.
  - `func Open(target string) error` — `exec.Command("xdg-open", target).Start()` com `Process.Release`.
  - Sessão: `{t:"hints", pane}` → `{t:"hints", pane, hints:[...]}`; `{t:"open", pane, text, kind}` → `Target` com o cwd do painel → `Options.Open`; erro → `{t:"toast", text}`.
  - `session.Options.Open func(target string) error` (app: `opener.Open`; webrun: log).
  - Front: ação `hints` (`ctrl+shift+u`); `class HintOverlay` (`hints.ts`): `show(hints, cell)`, `key(e: KeyboardEvent): boolean` (consome a tecla enquanto ativo), letra(s) → `{t:'open', text, kind}`, Shift+letra(s) → copia `text` para a área de transferência pelo mesmo caminho do copiar atual, Esc ou tecla sem rótulo → fecha. `toast` → `showNotice`.

- [ ] **Step 1: Testes que falham**

```go
func TestFindURLTrimsPunctuation(t *testing.T)   // "veja https://x.com/a)." → "https://x.com/a"
func TestFindURLKeepsBalancedParens(t *testing.T) // "https://pt.wikipedia.org/wiki/Go_(linguagem)" inteiro
func TestFindPathAndHash(t *testing.T)           // "src/main.go a1b2c3d deadbeef" → path, hash; "deadbeef" (sem dígito) fora
func TestFindIPWithPort(t *testing.T)            // "10.0.0.1:8080" → ip
func TestNoOverlap(t *testing.T)                 // "http://10.0.0.1/x" → só a url
func TestWideCharsColumns(t *testing.T)          // "中 https://a.b" → Col 3
func TestLabelsPrefixFree(t *testing.T)          // Labels(26) uma letra; Labels(27) todas de duas, sem repetição
func TestTargetRejectsSchemes(t *testing.T)      // "javascript:alert(1)", "ssh://h", "data:text/html,x" → erro
func TestTargetRelativePathUsesCwd(t *testing.T) // arquivo em temp dir, "a.txt" com cwd=dir → "file://<dir>/a.txt"
func TestTargetMissingPath(t *testing.T)         // erro
```

```ts
it('letra abre, Shift+letra copia, Esc fecha', ...);
it('rótulo de duas letras espera a segunda', ...);
```

- [ ] **Step 2:** `go test ./internal/hints/ ./internal/opener/` e `pnpm test --run` → FAIL.
- [ ] **Step 3:** Implementar.
- [ ] **Step 4:** `go test -race ./...` e `pnpm test --run` → PASS.
- [ ] **Step 5:** `git commit -m "feat: hints pelo teclado para URLs, caminhos, hashes e IPs (#27)"`

---

### Task 8: Hyperlinks com Ctrl+clique

**Files:**
- Modify: `internal/screen/osc.go` (`LinkAt`), `internal/session/session.go`, `ui/src/input.ts`, `ui/src/renderer.ts`
- Test: `internal/screen/osc_test.go`, `internal/session/session_test.go`, `ui/src/input.test.ts`

**Interfaces:**
- Consumes: `hints.Find`, `opener.Target`, `session.Options.Open` (Task 7).
- Produces:
  - `func (s *Screen) LinkAt(p Point) (string, bool)` — URI OSC 8 da célula visível.
  - Sessão: `{t:"open-at", pane, sel:{col,row}}` → URI OSC 8 da célula; senão o hint `url`/`path` de `Find` que cobre a célula; → `Target` → `Open`; nada encontrado → nada; erro → `toast`.
  - Front: Ctrl+clique (botão 0, sem Shift) manda `open-at`. Se o app pediu mouse, só intercepta quando a célula tem link OSC 8 (`link[x] != 0` no frame); senão o clique vai ao app como hoje. Com Ctrl pressionado sobre célula com link OSC 8: `renderer.setHoverLink(id)` sublinha as células com o mesmo id e o cursor vira `pointer`; soltar Ctrl ou sair → `setHoverLink(0)`.

- [ ] **Step 1: Testes que falham**

```go
func TestLinkAt(t *testing.T)                    // "\x1b]8;;https://a.b\x07link\x1b]8;;\x07" → LinkAt({1,0}) = "https://a.b"; ({5,0}) false
func TestOpenAtUsesOSC8(t *testing.T)            // Open fake recebe "https://a.b"
func TestOpenAtPlainURL(t *testing.T)            // texto "ver https://c.d" e clique na col 6 → "https://c.d"
func TestOpenAtRejectsUnsafeLink(t *testing.T)   // OSC 8 com "javascript:alert(1)" → Open não chamado, toast enviado
```

```ts
it('Ctrl+clique manda open-at', ...);
it('com mouse do app, Ctrl+clique sem link vai ao app', ...);
```

- [ ] **Step 2:** testes → FAIL.
- [ ] **Step 3:** Implementar.
- [ ] **Step 4:** `go test -race ./...` e `pnpm test --run` → PASS.
- [ ] **Step 5:** `git commit -m "feat: Ctrl+clique abre hyperlinks OSC 8 e URLs"`

---

### Task 9: Documentação e verificação manual

**Files:**
- Modify: `docs/config.md`, `README.md`, `PLANO.md`

- [ ] **Step 1:** `docs/config.md`: `shell_integration`, `notify_after`, ações novas na tabela; seção curta "Shell integration" (quais shells, como desligar, que `-- cmd` não injeta). README: atalhos novos e recursos. PLANO: marcar a linha da 2c, notar a 2d (#28, #75, #76).
- [ ] **Step 2:** Verificação manual via `tools/webrun` no Chrome com `XDG_CONFIG_HOME` temporário: prompts marcados no bash, Ctrl+Shift+↑/↓, busca com destaque e navegação, hints abrindo/copiando, Ctrl+clique em link OSC 8 (`printf '\e]8;;https://example.com\e\\link\e]8;;\e\\\n'`). Notificação: na janela real (`make build`), comando `sleep 12` em painel sem foco.
- [ ] **Step 3:** `make test` → verde.
- [ ] **Step 4:** `git commit -m "docs: shell integration, busca, hints e links (Fase 2c)"`
