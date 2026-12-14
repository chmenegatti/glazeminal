# Fase 2b — Configuração: plano de implementação

> **Para agentes:** SUB-SKILL OBRIGATÓRIA: superpowers:executing-plans (escolhida: nativo). Passos com checkbox (`- [ ]`).

**Objetivo:** `~/.config/glazeminal/config.toml` com hot reload. Define temas (embutidos e do usuário), fonte, cursor, scrollback, shell e atalhos. Salvar o arquivo muda a janela aberta sem reiniciar sessões.

**Arquitetura:**
- `internal/config` carrega, valida e completa com padrões. Também resolve o tema (embutidos via `embed` + `~/.config/glazeminal/themes/*.toml`) e vigia o diretório com fsnotify.
- O workspace recebe a config e:
  - aplica nas sessões: paleta padrão do tema, cursor padrão e, para painéis novos, scrollback e shell;
  - manda ao front um controle `{t:"config"}` com fonte, padding, cursor e atalhos.
- Config inválida mantém a última boa e manda `{t:"notice", text}`, que o front mostra num aviso no canto.

**Stack:** Go 1.26 + `github.com/BurntSushi/toml` + `github.com/fsnotify/fsnotify` (ambos sem CGo); TS sem dependência nova.

**Spec:** `PLANO.md` §2 decisão 5 e §3.3 (a tela visual é da Fase 3; aqui só o arquivo). Issues #22, #23 e #24. Decisões aprovadas em 2026-12-14:
- TOML + fsnotify; Go manda e o front só aplica;
- ~10 temas embutidos + temas do usuário;
- fonte (família, tamanho, line-height, padding), sem ligaduras;
- `[keys]` ação → tecla(s); `""` desliga; conflito vira aviso;
- shell, scrollback e cursor.

## Global Constraints

- Dependências novas só `BurntSushi/toml` e `fsnotify/fsnotify`.
- Arquivo ausente = padrões de hoje. Nenhuma mudança visível para quem não tem config.
- Caminho: `$XDG_CONFIG_HOME/glazeminal/config.toml`, ou `~/.config/glazeminal/config.toml` sem XDG.
- Erro de config nunca derruba nem esvazia a janela: vale a última config boa, mais o aviso.
- Mensagens de aviso em pt-BR, com arquivo, linha quando houver, e o que está errado.
- Atalhos padrão:
  - os do Tilix (Fase 2a);
  - os do Terminator como alternativa: Ctrl+Shift+E split lado a lado, Ctrl+Shift+O split embaixo. Ctrl+Alt+D colide com "mostrar área de trabalho" do GNOME/Ubuntu.
- Commits Conventional, **sem** Co-Authored-By.

## Fora deste plano

- Ligaduras (exigem desenhar trechos, não células).
- Lista de fontes (`fc-list`) e qualquer tela de preferências: Fase 3.
- Perfis: Fase 3.
- Opacidade e blur.

## Review Focus

1. **Arquivo salvo pela metade ou com erro de sintaxe durante a edição:** a janela segue com a última config boa; o aviso some quando o arquivo volta a ser válido. Teste na Task 3.
2. **Editor que salva por rename (vim, VS Code) ou arquivo apagado e recriado:** o reload continua funcionando. Teste na Task 3.
3. **Trocar tema com um app que mudou cores via OSC 4/10/11:** a cor definida pelo app vale até ele resetar (OSC 104/110/111). Nesse momento volta a cor do tema novo, não a de fábrica. Teste na Task 4.
4. **Atalho inválido (`"ctrl+banana"`) ou duas ações na mesma tecla:** aviso claro; o resto da config vale; a primeira ação fica com a tecla. Testes nas Tasks 1 e 6.
5. **Mudar a fonte com vários painéis abertos:** todos recalculam o grid e mandam resize, e nenhum painel fica com canvas velho. Verificação manual na Task 5.

---

### Task 1: Pacote config — tipos, padrões, carga e validação (#22, #24)

**Files:** Create `internal/config/config.go`, `internal/config/config_test.go`. `go get github.com/BurntSushi/toml`.

**Interfaces — Produces:**
```go
type Config struct {
    Shell      []string          `toml:"-"`           // de Shell (string, dividida por espaços)
    ShellLine  string            `toml:"shell"`
    Scrollback int               `toml:"scrollback"`  // padrão 10000; limite [0, 1_000_000]
    Font       Font              `toml:"font"`
    Theme      ThemeRef          `toml:"theme"`
    Cursor     Cursor            `toml:"cursor"`
    Keys       map[string]Keys   `toml:"keys"`        // ação → teclas
}
type Font struct { Family string `toml:"family" json:"family"`; Size float64 `toml:"size" json:"size"`; LineHeight float64 `toml:"line_height" json:"lineHeight"`; Padding int `toml:"padding" json:"padding"` }
type ThemeRef struct { Name string `toml:"name"` }
type Cursor struct { Style string `toml:"style" json:"style"`; Blink bool `toml:"blink" json:"blink"` } // block|underline|bar
type Keys []string // aceita string ou lista no TOML (UnmarshalTOML)
func Default() Config
func Parse(data []byte) (Config, []string, error) // config completa, avisos, erro fatal (sintaxe)
func Path() string
```
Ações válidas (nomes do TOML → ação do front):
- `new_tab`, `close`, `split_right`, `split_down`, `zoom`, `sync`, `tab_next`, `tab_prev`;
- `focus_left`, `focus_right`, `focus_up`, `focus_down`;
- `copy`, `paste`, `font_up`, `font_down`, `font_reset`.

Padrões:
- os da Fase 2a, com Ctrl+Shift+C/V para copiar e colar e Ctrl+=/−/0 para a fonte;
- `split_right = ["ctrl+alt+r", "ctrl+shift+e"]`;
- `split_down = ["ctrl+alt+d", "ctrl+shift+o"]`.

Teclas válidas:
- modificadores `ctrl alt shift meta`;
- tecla final: letra, dígito, `f1`–`f12`, `left right up down pageup pagedown home end tab enter space insert delete equal minus plus`.
- Normalização: minúsculas, modificadores na ordem ctrl+alt+shift+meta.

- [ ] **Step 1: Testes que falham:**
  - `TestDefaultsWhenEmpty`: `Parse(nil)` == `Default()` e não tem avisos.
  - `TestPartialFillsDefaults`: `[font] size = 16` → Size 16, família padrão, line-height 1.2.
  - `TestUnknownKeyWarns`: `fonte = 1` → aviso que contém `fonte`, config = padrão.
  - `TestBadValuesWarnAndFallBack`: `scrollback = -5`, `cursor.style = "x"` e `font.size = 0` → 3 avisos, cada campo no padrão.
  - `TestSyntaxErrorIsFatal`: `[font` → `err != nil` com a linha na mensagem.
  - `TestKeysStringOrList`: `sync = ""` desliga; `zoom = "Ctrl+Shift+Z"` vira `["ctrl+shift+z"]`; `split_down = ["ctrl+alt+d","ctrl+shift+o"]`; ações não citadas mantêm o padrão.
  - `TestBadKeyAndConflict` (Review Focus 4): `zoom = "ctrl+banana"` → aviso, zoom mantém o padrão. `new_tab = "ctrl+alt+r"` colide com `split_right` → aviso, e a tecla fica com a primeira ação na ordem alfabética das ações.
  - `TestShellSplit`: `shell = "/bin/zsh -l"` → `Shell == ["/bin/zsh","-l"]`.
- [ ] **Step 2:** `go test ./internal/config/` → FAIL.
- [ ] **Step 3:** Implementar. `toml.Decode` em `Config` começando de `Default()`; `MetaData.Undecoded()` gera os avisos de chave desconhecida.
- [ ] **Step 4:** `go test -race ./internal/config/` → PASS.
- [ ] **Step 5:** Commit `feat(config): config.toml com padrões, validação e atalhos (#22, #24)`.

### Task 2: Temas (#23)

**Files:** Create `internal/config/themes.go`, `internal/config/themes_test.go`, `internal/config/themes/*.toml`.

**Interfaces — Produces:**
```go
type Theme struct { Name string; FG, BG, Cursor, SelBG uint32; ANSI [16]uint32 }
func Themes(userDir string) (map[string]Theme, []string) // embutidos + do usuário (sobrescrevem), avisos
func (t Theme) Palette() screen.Palette // 16 do tema + cubo 6×6×6 e cinzas como DefaultPalette
```
Formato do arquivo de tema:
```toml
name = "Dracula"
foreground = "#f8f8f2"; background = "#282a36"; cursor = "#f8f8f2"; selection = "#44475a"
ansi = ["#21222c", …16 cores]
```
Embutidos, com chave = nome do arquivo:
- `glazeminal` (a paleta atual de `DefaultPalette`), `glazeminal-claro`;
- `dracula`, `nord`, `gruvbox-escuro`, `solarized-escuro`, `solarized-claro`;
- `catppuccin-mocha`, `tokyo-night`, `one-dark`.

Tema desconhecido → aviso e `glazeminal`.

- [ ] **Step 1: Testes que falham:**
  - `TestBuiltinThemesComplete`: os 10 carregam, cada um com 16 ANSI, sem aviso.
  - `TestGlazeminalMatchesDefaultPalette`: `Themes()["glazeminal"].Palette() == screen.DefaultPalette()`.
  - `TestUserThemeOverrides`: `dracula.toml` no dir temporário com BG `#000000` → BG 0.
  - `TestBadUserTheme`: cor `"#12"` → aviso que cita o arquivo, e o tema é ignorado.
- [ ] **Step 2:** FAIL. **Step 3:** Implementar (arquivos de tema com `//go:embed themes/*.toml`). **Step 4:** PASS.
- [ ] **Step 5:** Commit `feat(config): temas embutidos e do usuário (#23)`.

### Task 3: Watcher com fsnotify (#22)

**Files:** Create `internal/config/watch.go`, `internal/config/watch_test.go`.

**Interfaces — Produces:**
```go
type Loaded struct { Config Config; Theme Theme; Warnings []string }
func Load(dir string) (Loaded, error)                 // config.toml + themes/; erro só de sintaxe
func Watch(ctx context.Context, dir string, onChange func(Loaded, error)) error
```
`Watch` vigia `dir` e `dir/themes`, com debounce de 100 ms, e cria `dir` se não existir. Em erro chama `onChange(Loaded{}, err)`, e quem recebe mantém a anterior.

- [ ] **Step 1: Testes que falham:**
  - `TestWatchReloadsOnWrite`: escrever `scrollback = 500` → `onChange` com 500.
  - `TestWatchSurvivesRenameSave` (Review Focus 2): escrever em `config.toml.tmp` e `os.Rename` sobre `config.toml` → reload; depois apagar e recriar → reload.
  - `TestWatchSyntaxErrorThenFix` (Review Focus 1): `[font` → `onChange(_, err)`; corrigir → `onChange(cfg, nil)`.
  - `TestWatchThemeFileChange`: mudar `themes/meu.toml` em uso → reload com a cor nova.
- [ ] **Step 2:** FAIL. **Step 3:** Implementar (`go get github.com/fsnotify/fsnotify`). **Step 4:** `go test -race` PASS.
- [ ] **Step 5:** Commit `feat(config): hot reload com fsnotify (#22)`.

### Task 4: Tema, cursor e scrollback nas sessões (#22, #23)

**Files:** Modify `internal/screen/osc.go`, `internal/screen/screen.go`, `internal/screen/modes.go` (DECSCUSR 0), `internal/session/session.go`, `internal/workspace/workspace.go`. Tests: `internal/screen/theme_test.go`, `internal/workspace/workspace_test.go`.

**Interfaces — Produces:**
- `func (s *Screen) SetBase(p Palette, style CursorStyle, blink bool)`:
  - troca a paleta base (usada por OSC 104/110/111/112 e RIS) e o cursor de DECSCUSR 0;
  - cores que o app não mudou passam a ser as da base nova; cores mudadas pelo app ficam.
- `session.Options` ganha `Palette *screen.Palette`, `CursorStyle screen.CursorStyle`, `CursorBlink bool`, `Scrollback int`; `func (s *Session) SetBase(p screen.Palette, style screen.CursorStyle, blink bool)`.
- `workspace.Options` ganha `Config config.Loaded`; `func (w *Workspace) Apply(l config.Loaded)`:
  - aplica `SetBase` em todas as sessões;
  - guarda shell e scrollback para painéis novos (`Options.Cmd` vazio → `l.Config.Shell`; `-- cmd` da linha de comando tem prioridade);
  - manda `{t:"config", font, cursor, keys, selection}` a cada mudança e a cada `Reattach`.

- [ ] **Step 1: Testes que falham:**
  - `TestSetBaseKeepsAppColors` (Review Focus 3): app manda OSC 4;1 vermelho-escuro e OSC 11 → `SetBase(dracula)` → cor 1 e BG seguem as do app e cor 2 vira a do Dracula; OSC 104;1 → cor 1 do Dracula; OSC 111 → BG do Dracula.
  - `TestSetBaseCursorDefault`: `SetBase(.., Bar, false)` → `CSI 0 SP q` dá Bar sem piscar.
  - `TestSetBaseMarksFrame`: depois de `SetBase`, `TakeFrame` traz a paleta.
  - workspace `TestApplyReachesPanesAndFront`: 2 painéis; `Apply(tema)` → os dois frames seguintes trazem o BG do tema, e sai um controle `config`.
  - workspace `TestNewPaneUsesConfigShellAndScrollback`: `Apply` com shell `sh -c 'echo $0'` → painel novo mostra `sh`.
- [ ] **Step 2:** FAIL. **Step 3:** Implementar. A paleta do screen guarda uma máscara "definida pelo app" por entrada. **Step 4:** `go test -race ./...` PASS.
- [ ] **Step 5:** Commit `feat: tema, cursor e scrollback da config nas sessões (#22, #23)`.

### Task 5: App — carga, watch e aviso; front aplica fonte e cursor (#22, #23)

**Files:** Modify `internal/app/app.go`, `ui/src/main.ts`, `ui/src/panes.ts`, `ui/src/renderer.ts`, `ui/src/style.css`. Create `ui/src/notice.ts`, `ui/src/config.ts`, `ui/src/config.test.ts`.

**Interfaces — Produces:**
- `app.Serve` carrega com `config.Load(dir)`. Erro de sintaxe na partida → padrões + aviso. `config.Watch` chama `ws.Apply`. Erro → `{t:"notice", text}`, mantendo a anterior. Avisos não fatais → um `notice` juntando todos.
- TS `config.ts`: `export interface UIConfig { font: {family,size,lineHeight,padding}; cursor: {style,blink}; keys: Record<string,string[]>; selection: number }` e `export function fontSpec(c: UIConfig): FontSpec` (família da config com `DEFAULT_FONT_FAMILY` como fallback depois dela).
- `Panes.applyConfig(c)`: `setFont` em todos, padding na área (`#area` com `inset` em px), relayout (resize de todos). O tamanho de Ctrl+=/− parte do `font.size` da config.
- `notice.ts`: `showNotice(text)` em caixa no canto inferior direito, que some em 8 s ou com clique. `{t:"notice", text:""}` esconde.

- [ ] **Step 1: Testes que falham** (`config.test.ts`): `fontSpec` com família `"Fira Code"` → `'"Fira Code", "JetBrains Mono", …'`; família vazia → `DEFAULT_FONT_FAMILY`; `lineHeight` 0 → 1.2.
- [ ] **Step 2:** FAIL. **Step 3:** Implementar. **Step 4:** `pnpm test --run && pnpm build && go test ./...` PASS.
- [ ] **Step 5:** Verificação manual via `tools/webrun` (Review Focus 5):
  - com 3 painéis, mudar `font.size` e `theme.name` no arquivo → muda ao vivo;
  - salvar com erro → aviso, nada muda; corrigir → aviso some.
- [ ] **Step 6:** Commit `feat: config ao vivo na janela, com aviso de erro (#22, #23)`.

### Task 6: Atalhos configuráveis no front (#24)

**Files:** Modify `ui/src/input.ts`, `ui/src/input.test.ts`, `ui/src/panes.ts`. Create `ui/src/keys.ts`, `ui/src/keys.test.ts`.

**Interfaces — Produces:**
- `export function chordOf(e: KeyboardEvent): string`: normaliza o evento para o formato do TOML (`ctrl+alt+shift+meta+<tecla>`), usando `e.code` (`KeyT` → `t`, `Digit1` → `1`, `ArrowLeft` → `left`, `Equal` → `equal`).
- `export class Keymap { constructor(keys: Record<string,string[]>); action(e: KeyboardEvent): WindowAction | LocalAction | null }`:
  - ações de janela viram `WindowAction` (Fase 2a);
  - `copy`, `paste`, `font_up/down/reset` viram `Shortcut`.
- `actionFor` e `localShortcut` passam a consultar o `Keymap` atual, com padrão = `Default()` do Go espelhado em `DEFAULT_KEYS`. Até chegar a config, vale o padrão.

- [ ] **Step 1: Testes que falham** (`keys.test.ts`):
  - `chordOf` de Ctrl+Shift+KeyT → `ctrl+shift+t`; de Alt+ArrowLeft → `alt+left`.
  - `Keymap(DEFAULT_KEYS)`: Ctrl+Shift+E → `{action:'split', dir:0}`; Ctrl+Shift+O → `{action:'split', dir:1}`; Ctrl+Alt+D → split dir 1.
  - `Keymap({...DEFAULT_KEYS, sync: []})`: Ctrl+Alt+S → null, e vira tecla para o PTY.
  - Remapear `zoom = ["ctrl+shift+z"]` → Ctrl+Shift+X deixa de ser zoom.
  - Os testes da Fase 2a de `actionFor` seguem verdes com o padrão.
- [ ] **Step 2:** FAIL. **Step 3:** Implementar; `DEFAULT_KEYS` tem que bater com `config.Default().Keys`. Teste Go `TestDefaultKeysMatchUI` lê `ui/src/keys.ts`, extrai o objeto `DEFAULT_KEYS` com regex e compara. **Step 4:** PASS.
- [ ] **Step 5:** Commit `feat(ui): atalhos configuráveis e split pelo Ctrl+Shift+E/O (#24)`.

### Task 7: Fechamento

**Files:** Create `docs/config.md` (todas as chaves, padrões, temas e formato de tema, com exemplo completo). Modify `README.md` (atalhos com as alternativas e link para `docs/config.md`), `PLANO.md` (item Config da Fase 2 marcado, com o estado).

- [ ] **Step 1:** `make test` → verde.
- [ ] **Step 2:** Commit `docs: configuração (Fase 2b)`.
