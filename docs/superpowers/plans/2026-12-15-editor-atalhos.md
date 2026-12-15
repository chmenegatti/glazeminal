# Editor de atalhos (#34) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Seção "Atalhos" nas preferências para trocar, remover e restaurar atalhos apertando a combinação, com conflito resolvido por "Substituir?".

**Architecture:** O Go aprende a gravar listas no `config.toml` (`SetKey` com `[]string`) e ganha `SetKeys`, que grava várias ações numa escrita só com rede de segurança; `config.Prefs` passa a mandar o estado dos atalhos. O workspace roteia a mensagem nova `keys-set`. No front, `keyseditor.ts` tem a lógica pura (grupos, conflito, tecla reservada, mapa a enviar) e o `PrefsView` desenha a seção e a captura.

**Tech Stack:** Go (BurntSushi/toml, go test -race), TypeScript + Vitest (happy-dom nos testes de view).

**Spec:** `docs/superpowers/specs/2026-12-15-editor-atalhos-design.md`

## Global Constraints

- Textos em pt-BR, no tom das preferências existentes.
- Não perder comentários nem a ordem do `config.toml`; gravação atômica pelo `writeFile` existente.
- Nunca gravar um estado em que duas ações têm a mesma tecla.
- A tecla capturada não pode disparar ação da janela nem chegar ao terminal.
- Teclas no formato de `NormalizeKey`/`chordOf` (`ctrl+alt+shift+meta+<tecla>`).
- Commits em Conventional Commits, sem linha Co-Authored-By.
- `make test` verde ao fim de cada tarefa.

## Review Focus

1. Restaurar uma ação cujo padrão hoje está em outra ação (o usuário moveu a tecla): nada gravado, aviso na linha — teste `TestSetKeysRestoreConflictRefused` (Task 2).
2. `config.toml` sem `[keys]`, ou com `# [keys]` comentado do template: a primeira gravação cria/descomenta a tabela sem levar chaves do topo para dentro dela — teste `TestSetKeyListUnderCommentedTable` (Task 1).
3. Tecla escrita à mão inválida em outra ação (aviso já existente): `SetKeys` numa ação diferente ainda grava (aviso antigo não conta como novo) — `TestSetKeysIgnoresOldWarnings` (Task 2).
4. Captura com Esc, só modificadores, ou mudança de seção/fechar no meio: nada gravado e o listener sai — teste `captura: Esc e fechar não gravam` (Task 5).
5. Busca "ctrl+shift+f" ou "buscar" acha a ação na seção Atalhos mesmo estando em outra seção — teste `busca acha atalho por tecla e rótulo` (Task 5).

---

### Task 1: `SetKey` grava listas

**Files:**
- Modify: `internal/config/tomledit.go` (`tomlValue`, doc de `SetKey`)
- Test: `internal/config/tomledit_test.go`

**Interfaces:**
- Produces: `SetKey(src []byte, key string, value any)` aceita `value []string` e escreve `key = ["a", "b"]` (vazio: `[]`), cada item com o escape de string já existente.

- [ ] **Step 1: Testes que falham**

```go
func TestSetKeyList(t *testing.T) {
	out, err := SetKey([]byte("[keys]\nsearch = \"ctrl+f\"\n"), "keys.search", []string{"ctrl+shift+f", "f3"})
	// err nil; out == "[keys]\nsearch = [\"ctrl+shift+f\", \"f3\"]\n"
	out, _ = SetKey(out, "keys.search", []string{})
	// out == "[keys]\nsearch = []\n"
}
func TestSetKeyListUnderCommentedTable(t *testing.T) {
	// src = template de EnsureFile (Template) com scrollback = 5000 ativo no topo
	// SetKey(src, "keys.zoom", []string{"f11"}) → Parse do resultado: Keys["zoom"] == {"f11"},
	// Scrollback == 5000, nenhum aviso
}
```

- [ ] **Step 2:** `go test ./internal/config -run 'TestSetKeyList'` → FAIL (tipo não suportado).
- [ ] **Step 3:** caso `[]string` em `tomlValue`: `"[" + join(tomlValue(item), ", ") + "]"`.
- [ ] **Step 4:** mesmo comando → PASS; `go test ./internal/config` → PASS.
- [ ] **Step 5:** `git commit -m "feat(config): SetKey grava listas de texto"`

### Task 2: `SetKeys` e estado dos atalhos em `Prefs`

**Files:**
- Create: `internal/config/keyset.go`, `internal/config/keyset_test.go`
- Modify: `internal/config/prefs.go` (`PrefsState.Keys`)

**Interfaces:**
- Consumes: `SetKey` com `[]string` (Task 1); `ParseDetailed`, `NormalizeKey`, `Actions`, `Default`, `EnsureFile`, `writeFile`, `ErrUnsupported`.
- Produces:
  - `func SetKeys(dir string, keys map[string][]string) (warning string, err error)` — `nil` remove `keys.<ação>`; lista grava normalizada. Ação fora de `Actions` ou tecla inválida → `err`. Cria o arquivo pelo template se faltar.
  - `type KeyState struct { Action string `json:"action"`; Keys []string `json:"keys"`; Default []string `json:"default"`; InFile bool `json:"inFile"`; Warning string `json:"warning,omitempty"` }`
  - `PrefsState.Keys []KeyState `json:"keys"`` na ordem de `Actions`; `Keys` efetivos (nunca nil, `[]` se vazio); `InFile` = `keys.<ação>` presente no TOML; `Warning` = aviso de `ParseDetailed` com chave `keys.<ação>`. Com `Error` de sintaxe, `Keys` fica `[]`.

Rede de segurança de `SetKeys` (equivalente à do `setIn`): aplica todos os `SetKey` em memória; `ParseDetailed` do resultado; se surgir aviso cujo texto não existia antes, devolve esse texto como `warning` e não grava; se algum valor de `prefValues`/`profile` mudar, `ErrUnsupported`; senão `writeFile`.

- [ ] **Step 1: Testes que falham** (`keyset_test.go`, dir temporário)

```go
TestSetKeysWritesSeveral        // {"search": {"ctrl+shift+g"}, "hints": {"ctrl+shift+f"}} grava os dois; Parse: Keys["search"]=={"ctrl+shift+g"}, Keys["hints"]=={"ctrl+shift+f"}; sem aviso
TestSetKeysNilRestoresDefault   // arquivo com keys.zoom = ["f11"]; SetKeys({"zoom": nil}) → linha some; Parse: Keys["zoom"]==Default().Keys["zoom"]
TestSetKeysNormalizes           // {"zoom": {"Shift+Ctrl+X"}} grava "ctrl+shift+x"
TestSetKeysRejectsUnknown       // {"nope": {"f2"}} → err; {"zoom": {"ctrl+banana"}} → err; arquivo intacto
TestSetKeysConflictRefused      // {"zoom": {"ctrl+shift+f"}} (é de search) → warning != "", arquivo intacto
TestSetKeysRestoreConflictRefused // arquivo: hints = ["ctrl+shift+f"], search = ["f3"]; SetKeys({"search": nil}) → warning != "", arquivo intacto
TestSetKeysIgnoresOldWarnings   // arquivo: zoom = ["ctrl+banana"]; SetKeys({"sync": {"f4"}}) grava sem warning
TestSetKeysKeepsComments        // comentário e scrollback no arquivo seguem iguais
TestPrefsKeys                   // arquivo com zoom = ["f11"] e sync = ["ctrl+banana"]: len(Keys)==len(Actions); zoom: Keys {"f11"}, InFile, Default {"ctrl+shift+x"}; sync: InFile, Warning != ""; search: !InFile, Keys == Default
```

- [ ] **Step 2:** `go test ./internal/config -run 'TestSetKeys|TestPrefsKeys'` → FAIL (indefinido).
- [ ] **Step 3:** implementar `SetKeys` (chaves ordenadas pelo `Actions` para gravação determinística) e `KeyState` em `Prefs`.
- [ ] **Step 4:** `go test -race ./internal/config` → PASS.
- [ ] **Step 5:** `git commit -m "feat(config): SetKeys e estado dos atalhos nas preferências"`

### Task 3: mensagem `keys-set` no workspace

**Files:**
- Modify: `internal/bridge/protocol.go` (`ClientMsg.Keys map[string][]string `json:"keys,omitempty"``), `internal/workspace/workspace.go` (rota), `internal/workspace/prefs.go`
- Test: `internal/workspace/prefs_test.go`

**Interfaces:**
- Consumes: `config.SetKeys`.
- Produces: `{t:"keys-set", keys:{ação: [..] | null}}` vai pela `prefsQueue`; resposta é o `prefs` de sempre, com `warning: {key:"keys", text}` se `SetKeys` devolver aviso ou erro.

- [ ] **Step 1: Testes que falham**

```go
TestKeysSetWritesAndReplies // manda keys-set {"zoom":["f11"]}; resposta T=="prefs", sem warning; config.toml contém `zoom = ["f11"]`; state.keys tem zoom com inFile
TestKeysSetConflictWarns    // keys-set {"zoom":["ctrl+shift+f"]} → warning.key=="keys", texto não vazio
```
(o `prefsReply` do teste ganha `Keys []struct{Action string; Keys []string; InFile bool}` e `Warning *struct{Key, Text string}` se ainda não tiver.)

- [ ] **Step 2:** `go test ./internal/workspace -run TestKeysSet` → FAIL.
- [ ] **Step 3:** rota `"keys-set"` junto de `prefs-set`; em `prefs()`: `if m.T == "keys-set"` chama `config.SetKeys(dir, m.Keys)`, erro → texto, texto ≠ "" → `warn = &prefsWarning{"keys", text, ""}`.
- [ ] **Step 4:** `go test -race ./internal/workspace ./internal/bridge` → PASS.
- [ ] **Step 5:** `git commit -m "feat(workspace): mensagem keys-set"`

### Task 4: lógica do editor (`keyseditor.ts`)

**Files:**
- Create: `ui/src/keyseditor.ts`, `ui/src/keyseditor.test.ts`
- Modify: `ui/src/help.ts` (exportar `SECTIONS` como `HELP_SECTIONS`, sem mudar o comportamento)

**Interfaces:**
- Consumes: `HELP_SECTIONS` (`[title, [label, action|keys][]][]`), `formatChord` de `help.ts`.
- Produces:
  - `interface KeyRow { action: string; label: string; keys: string[]; default: string[]; inFile: boolean; warning?: string }`
  - `keyGroups(state: KeyState[]): { title: string; rows: KeyRow[] }[]` — grupos e ordem da ajuda, só linhas configuráveis, grupos vazios fora; ação do estado que a ajuda não lista vai num grupo "Outras".
  - `filterKeyRows(groups, q): groups` — casa (sem acento, minúsculas) rótulo, nome da ação, chord cru e `formatChord`.
  - `conflictOf(state: KeyState[], chord: string, action: string): string | null` — ação que já tem `chord` (não a própria).
  - `reservedForTerminal(chord: string): boolean` — sem modificador → true, exceto `f1`–`f12`; só `shift+` → true; só `ctrl+` com tecla de 1 caractere ou `space`/`minus`/`equal`/`comma`/`period` → true; o resto → false.
  - `addChord(state, action, chord): Record<string, string[]>` — nova lista da ação (sem duplicar) e, se houver dono, a lista dele sem o chord.
  - `removeChord(state, action, chord): Record<string, string[]>`
  - `restoreAll(state): Record<string, null>` — só ações `inFile`.

- [ ] **Step 1: Testes que falham** (`keyseditor.test.ts`)

```ts
keyGroups: primeiro grupo 'Abas e painéis' começa com new_tab 'Nova aba'; nenhuma linha com action undefined; 25 linhas no total com o estado de 25 ações
filterKeyRows: 'buscar' acha search; 'ctrl+shift+f' acha search; 'Ctrl+Shift+F' acha search; 'zzz' → []
conflictOf: ('ctrl+shift+f','zoom') → 'search'; ('ctrl+shift+f','search') → null; ('f9','zoom') → null
reservedForTerminal: 'c' true, 'shift+a' true, 'ctrl+c' true, 'ctrl+minus' true, 'f5' false, 'ctrl+shift+c' false, 'alt+x' false, 'ctrl+alt+c' false, 'ctrl+f5' false
addChord(state,'zoom','ctrl+shift+f') → {zoom:['ctrl+shift+x','ctrl+shift+f'], search:[]}; addChord(state,'zoom','f9') → {zoom:['ctrl+shift+x','f9']}; chord já da própria ação → {zoom:['ctrl+shift+x']}
removeChord(state,'split_right','ctrl+alt+r') → {split_right:['ctrl+shift+e']}
restoreAll: estado com zoom inFile → {zoom:null}; nenhum inFile → {}
```

- [ ] **Step 2:** `cd ui && pnpm vitest run src/keyseditor.test.ts` → FAIL (módulo não existe).
- [ ] **Step 3:** implementar.
- [ ] **Step 4:** `cd ui && pnpm vitest run src/keyseditor.test.ts src/help.test.ts` → PASS.
- [ ] **Step 5:** `git commit -m "feat(ui): lógica do editor de atalhos"`

### Task 5: seção Atalhos nas preferências

**Files:**
- Modify: `ui/src/prefs.ts` (`SectionId` + `SECTIONS` com `['atalhos', 'Atalhos']` depois de Perfis), `ui/src/prefsview.ts`, `ui/src/style.css`
- Test: `ui/src/prefsview.test.ts` (happy-dom)
- Docs: `docs/config.md` (parágrafo da seção Atalhos), `PLANO.md` (#34 marcado com link do plano)

**Interfaces:**
- Consumes: Task 3 (mensagem e `state.keys`, `warning.key === 'keys'`), Task 4 (todas as funções).
- Produces: `PrefsMsg.state.keys?: KeyState[]` (tipo exportado de `keyseditor.ts`); envio `{t:'keys-set', keys}`.

Comportamento:
- Seção: um bloco por grupo (`h3` título), linha = rótulo, etiquetas `.keychip` com `formatChord` + botão `×` (`aria-label="Remover Ctrl+Shift+F"`), botão `+` (`.keys-add`), botão `↺` (`.keys-restore`) só se `inFile`, aviso da linha (`row.warning`) e o aviso `keys` do último envio na linha que o originou.
- Topo: "Restaurar todos" (`.keys-restore-all`), desabilitado sem `inFile`; pede confirmação inline ("Apagar todas as personalizações de atalho?" Sim/Não) antes de enviar `restoreAll`.
- Captura: `+` troca a linha por "Pressione o atalho… (Esc cancela)". Listener `keydown` em `document` com `capture: true`, `preventDefault()` + `stopPropagation()` em toda tecla enquanto ativo. Esc → cancela. Tecla modificadora (`Control`, `Shift`, `Alt`, `Meta` em `e.key`) → ignora. Senão `chord = chordOf(e)`: dono → "Já usado em *rótulo*. Substituir?" [Substituir] [Cancelar]; reservado → "Os programas no terminal deixam de receber *Ctrl+C*." [Usar mesmo assim] [Cancelar]; ambos → as duas frases, um botão de confirmar; nenhum → envia direto. Re-render, troca de seção ou fechar removem o listener.
- Busca das preferências: com texto, além dos campos, mostra as linhas de atalho que casam (`filterKeyRows`), sob o título "Atalhos".

- [ ] **Step 1: Testes que falham** (`prefsview.test.ts`, `describe('atalhos')`, msg com `state.keys` de 25 ações)

```ts
'mostra grupos e etiquetas'      // seção atalhos: texto 'Nova aba' e chip 'Ctrl+Shift+T'
'× remove a tecla'               // clicar × de Ctrl+Alt+R → send {t:'keys-set', keys:{split_right:['ctrl+shift+e']}}
'captura grava tecla livre'      // + em zoom, keydown Ctrl+Shift+F9 (code F9) → send {keys:{zoom:['ctrl+shift+x','ctrl+shift+f9']}}; o keydown teve defaultPrevented
'captura com conflito pergunta'  // + em zoom, Ctrl+Shift+F → nada enviado; texto 'Já usado em Buscar no histórico'; Substituir → send {keys:{zoom:[...,'ctrl+shift+f'], search:[]}}
'captura reservada avisa'        // + em zoom, Ctrl+C → texto 'deixam de receber Ctrl+C'; Usar mesmo assim → send
'captura: Esc e fechar não gravam' // Esc → nada enviado, linha volta; + de novo e trocar seção → keydown depois não envia
'só modificador não termina'     // keydown Control → segue capturando
'restaurar e restaurar todos'    // ↺ só em inFile, envia {zoom:null}; Restaurar todos → confirmação → Sim envia {zoom:null}
'aviso keys na linha'            // msg com warning {key:'keys', text:'X'} após envio de zoom → texto X na linha de zoom
'busca acha atalho por tecla e rótulo' // busca 'ctrl+shift+f' e 'buscar no' mostram a linha de search
```

- [ ] **Step 2:** `cd ui && pnpm vitest run src/prefsview.test.ts` → FAIL nos novos.
- [ ] **Step 3:** implementar seção, captura, estilos e docs.
- [ ] **Step 4:** `make test` → PASS (Go + TS).
- [ ] **Step 5:** conferência visual: `make ui` e webrun com o demo (`$SC/shots-tool/up.sh`), abrir Preferências → Atalhos, capturar uma tecla, confirmar no `config.toml` do demo.
- [ ] **Step 6:** `git commit -m "feat(ui): seção Atalhos nas preferências (#34)"`
