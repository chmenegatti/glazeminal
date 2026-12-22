# Plugins 7c parte 2 — JSON e dados, codificação, gerar

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 17 plugins só de painel no catálogo (itens 2–18 do spec), cada um instalável pela paleta.

**Architecture:** Cada plugin é `plugins/<nome>/` com `plugin.toml` e `panel/` (sem `main.go`). A lógica fica num arquivo puro `panel/<nome>.js` que expõe um global `Glz<Nome>` (testado em vitest com `new Function`, como `jqview.js`); `panel/panel.js` liga o DOM. Código comum a alguns plugins (bytes/UTF-8, hashes, forma de JSON) fica em `plugins/_lib/` e o `make plugins` copia para o painel só o que o `index.html` referencia.

**Tech Stack:** JS puro (ES2017) nos painéis, vitest + happy-dom, Makefile, Go só nos testes do catálogo.

**Spec:** `docs/superpowers/specs/2026-12-18-plugins-catalog-design.md` (seções "Os 30 plugins", "Bibliotecas de terceiros", "Testes", "Entrega em partes" item 2).

## Global Constraints

- Todos só de painel: sem `main.go`, sem `plugin.wasm`. Versão `0.1.0`, `author = "Glazeminal"`, `api = 1`.
- Permissões: exatamente `["pane.read", "ui.panel", "pane.write"]`. Nenhum plugin desta parte usa `storage` (o segredo do `jwt` nunca é guardado).
- `description` em português, 1 a 60 caracteres; `category` é `"JSON e dados"` (itens 2–7), `"Codificação"` (8–13) ou `"Gerar"` (14–18).
- Nada de rede: nenhum `http://`/`https://` em `src`/`href`, nenhum `fetch`, `XMLHttpRequest`, `WebSocket`, `EventSource`, `import(` nos arquivos do painel (a CSP já bloqueia; o teste garante).
- Nada de `eval`/`new Function` nos painéis (a CSP não tem `unsafe-eval`).
- Aleatório só de `crypto.getRandomValues`, sem viés (rejeição), nunca `Math.random` (exceto o `lorem`, que aceita um gerador injetado).
- Bibliotecas de terceiros: `js-yaml` 4.1.0 (MIT) no `yaml-json`; `smol-toml` 1.6.1 (BSD-3-Clause) no `toml-json`. Copiadas para dentro do painel com o aviso de licença no topo. Nada mais de terceiros.
- Catálogo inteiro (`internal/catalog/dist`) até 8 MB.
- Todo painel segue o kit: `kit.css` + `kit.js` depois do `glz.js`; entrada preenchida com a seleção ao abrir (`GlzKit.onOpenSelection`); botões **Copiar** e **Colar no prompt** (cola sem Enter e sem a quebra de linha final).
- Erro de entrada: mostra a mensagem na `.err` (com linha quando a biblioteca der) e **limpa a saída** (Copiar/Colar não mandam resultado velho).
- Textos da interface em português.

## Review Focus

1. Bytes que não são UTF-8 (base64 de um binário, hex `ff fe`, binário cortado no meio de um caractere): mensagem clara ("não é texto UTF-8") e o hex dos bytes, nunca `�` silencioso nem exceção solta.
2. Acentos e emoji (fora do BMP, `😀`) ida e volta em base64, hex, binário, URL, entidades HTML e nos hashes (que batem com o `node:crypto`).
3. Entrada grande (seleção de ~1 MiB) no `csv-table`, `hash`, `xml-fmt`: o painel não congela; a tabela mostra no máximo 1000 linhas com aviso.
4. Entrada malformada (YAML com tab, TOML com chave repetida, CSV com aspas abertas, XML com tag trocada, JSON inválido no `json-go`): erro com linha, saída limpa, painel segue usável.
5. Geradores (`uuid`, `password`): `getRandomValues` com rejeição; UUID v7 ordenado no mesmo milissegundo; ULID com 26 caracteres Crockford.

---

### Task 1: Base comum (`_lib`, kit, testes de catálogo)

**Files:**
- Modify: `Makefile` (alvo `plugins`, `PLUGINS`)
- Modify: `plugins/_kit/kit.js`
- Create: `plugins/_lib/bytes.js`, `plugins/_lib/hash.js`
- Create: `ui/src/catalog/load.ts`, `ui/src/catalog/lib.test.ts`, `ui/src/catalog/panels.test.ts`
- Modify: `ui/src/kit.test.ts`
- Modify: `internal/catalog/embed_test.go`

**Interfaces:**
- Produces:
  - Makefile: `PLUGINS` exclui também `_lib`; depois de copiar o painel, para cada `plugins/_lib/X.js`, copia para `panel/` se `panel/index.html` contém `src="X.js"`.
  - `GlzKit.bindOutput(get: () => string)`: liga `#copy` (→ `glz.copy(get())`) e `#paste` (→ `glz.paste(get().replace(/\n$/, ''))`); botão sem texto para copiar não chama nada.
  - `GlzKit.showError(msg: string)`: põe `msg` em `#err` (string vazia limpa).
  - `GlzBytes` (`_lib/bytes.js`): `utf8(s: string): Uint8Array`, `text(b: Uint8Array): string | null` (null se não é UTF-8 válido; `TextDecoder` com `fatal: true`), `toHex(b, sep = ''): string`, `fromHex(s): Uint8Array` (aceita espaços, `0x`, `:`; lança `Error("hex inválido")` com caractere ruim ou quantidade ímpar), `toB64(b, url = false): string` (url: sem `=`, `-_`), `fromB64(s): Uint8Array` (aceita os dois alfabetos, com ou sem `=`, espaços; lança `Error("base64 inválido")`).
  - `GlzHash` (`_lib/hash.js`): `md5`, `sha1`, `sha256`, `sha384`, `sha512`: `(b: Uint8Array) => Uint8Array`; `hmac(alg: 'md5'|'sha1'|'sha256'|'sha384'|'sha512', key: Uint8Array, msg: Uint8Array): Uint8Array`. Síncronos, código nosso (sem `crypto.subtle`).
  - `ui/src/catalog/load.ts`: `lib<T>(plugin: string, file: string, global: string, deps?: string[]): T` (carrega `plugins/<plugin>/panel/<file>` ou `plugins/_lib/<file>`, com os arquivos de `deps` antes, e devolve o global); `boot(plugin: string, sel?: string): { on, glz }` (monta o body do `index.html`, um `glz` falso como o de `jqpanel.test.ts`, carrega `kit.js`, os `<script>` do `index.html` na ordem — de `_lib` se não estiver no painel — e o `panel.js`).

- [ ] **Step 1: Testes que falham**

`ui/src/catalog/lib.test.ts`:
- `GlzBytes`: `toHex(utf8('é😀'))` é `'c3a9f09f9880'`; `text(fromHex('ff fe'))` é `null`; `fromHex('0x4a:4B')` dá `[0x4a, 0x4b]`; `fromHex('abc')` lança `hex inválido`; `toB64(utf8('😀?'), true)` é `'8J-YgD8'`, sem url `'8J+YgD8='`; `fromB64('8J-YgD8')` e `fromB64('8J+Y gD8=')` dão os mesmos bytes; `fromB64('a$')` lança `base64 inválido`.
- `GlzHash`: para `''`, `'abc'`, `'é😀'` e 200 000 bytes `'a'`, cada algoritmo bate com `createHash` do `node:crypto`; `hmac` de cada algoritmo com chave curta, chave de 200 bytes (maior que o bloco) bate com `createHmac`.

`ui/src/kit.test.ts`: `bindOutput` com `get` retornando `'x\n'`: clique em `#copy` chama `glz.copy('x\n')`, em `#paste` chama `glz.paste('x')`; com `''`, nenhum dos dois é chamado. `showError('e')` põe `'e'` em `#err`.

`ui/src/catalog/panels.test.ts`, para cada pasta de `plugins/` que tem `panel/` e não tem `main.go` (lista lida do disco; pula `_kit`, `_lib`, `testplug`):
- `plugin.toml` tem `category`, `version`, descrição de 1 a 60 caracteres e, se a pasta não é `snippets`, permissões exatamente `pane.read`, `ui.panel`, `pane.write`.
- Todo `src`/`href` do `index.html` existe em `panel/`, em `_kit/` ou em `_lib/`; nenhum começa com `http`.
- Nenhum `.js` do painel contém `fetch(`, `XMLHttpRequest`, `WebSocket`, `EventSource`, `import(`, `eval(`, `new Function`, `Math.random` (o `lorem` só pode ter `Math.random` como gerador padrão: liste a exceção pelo nome).
- `boot(plugin, 'abc')` + `on.open(null)` deixa `'abc'` no `#input` (todo painel desta parte tem `#input`; os geradores `uuid`, `password`, `lorem` são a exceção: com eles o teste só confere que `#out` tem texto depois do open).

Antes da Task 2 esses testes passam vazios para os painéis de hoje? Não: `snippets` e `jq` têm `storage`/permissões diferentes e `jq` tem `main.go` (fica de fora); exclua `snippets` e `fmt` da regra de permissões e do `#input` pelo nome.

`internal/catalog/embed_test.go`: `TestEmbeddedCatalogSize` soma o tamanho de todos os arquivos de `FS()` e falha acima de `8 << 20`.

- [ ] **Step 2: Rodar e ver falhar**

Run: `cd ui && npx vitest run src/catalog src/kit.test.ts`
Expected: FAIL (`_lib/bytes.js` não existe, `bindOutput` não é função).

- [ ] **Step 3: Implementar** `_lib/bytes.js`, `_lib/hash.js` (MD5 RFC 1321, SHA-1/256 FIPS 180-4 em 32 bits, SHA-384/512 com pares de 32 bits — sem BigInt; HMAC RFC 2104), `bindOutput`/`showError` no kit, `load.ts`, e a cópia de `_lib` no Makefile.

- [ ] **Step 4: Rodar e ver passar**

Run: `cd ui && npx vitest run && cd .. && make plugins && go test ./internal/catalog/`
Expected: PASS.

- [ ] **Step 5: Commit** `feat(plugins): base comum dos painéis do catálogo (_lib, kit)`

---

### Task 2: `yaml-json` e `toml-json`

**Files:**
- Create: `plugins/yaml-json/{plugin.toml, panel/index.html, panel/panel.js, panel/yamljson.js, panel/js-yaml.js}`
- Create: `plugins/toml-json/{plugin.toml, panel/index.html, panel/panel.js, panel/tomljson.js, panel/smol-toml.js}`
- Create: `tools/vendor-panel-libs.sh`
- Test: `ui/src/catalog/yamljson.test.ts`, `ui/src/catalog/tomljson.test.ts`

**Interfaces:**
- Consumes: `GlzKit.bindOutput`, `GlzKit.showError`, `load.ts`.
- Produces:
  - `tools/vendor-panel-libs.sh`: baixa com `npm pack js-yaml@4.1.0 smol-toml@1.6.1` numa pasta temporária; copia `dist/js-yaml.min.js` como `plugins/yaml-json/panel/js-yaml.js` (global `jsyaml`); embrulha `dist/index.cjs` do smol-toml em `var SmolToml = (function () { var module = { exports: {} }, exports = module.exports; … return module.exports; })();` como `plugins/toml-json/panel/smol-toml.js`. Os dois começam com comentário: nome, versão, licença e o texto da licença (do `LICENSE` do pacote). Os arquivos gerados vão para o git.
  - `GlzYamlJson.convert(text: string, dir: 'auto'|'y2j'|'j2y', indent: 2|4): { out: string, dir: 'y2j'|'j2y' } | { error: string }`. `auto`: texto que `JSON.parse` aceita é JSON → YAML; senão YAML → JSON. YAML com vários documentos (`---`) vira lista JSON. Erro do js-yaml: `"YAML, linha N: <motivo>"` (linha base 1, da `mark`).
  - `GlzTomlJson.convert(text, dir: 'auto'|'t2j'|'j2t', indent)`: mesma forma. Datas TOML viram string ISO no JSON. JSON com `null` → erro `"TOML não tem null (em <caminho>)"`. JSON cuja raiz não é objeto → erro `"TOML precisa de um objeto na raiz"`.

Painel (os dois iguais): `#input` (textarea), seletor `#dir` (Automático / X → JSON / JSON → X), seletor `#indent` (2/4), `#out` (pre), `#err`, `#note` (mostra o sentido usado: "YAML → JSON"), `#copy`, `#paste`. Converte enquanto digita (debounce 200 ms) e ao trocar os seletores.

- [ ] **Step 1: Testes que falham**

`yamljson.test.ts`: `'a: 1\nb: [x, y]'` auto → `{"a": 1, "b": ["x","y"]}` indentado em 2 e `dir: 'y2j'`; `'{"a":{"b":null}}'` auto → `'a:\n  b: null\n'`, `dir: 'j2y'`; `'---\na: 1\n---\na: 2'` → lista de dois; `'a:\n\tb: 1'` → `error` contendo `linha 2`; `'é😀: "ç"'` ida e volta sem perder; painel: open com `'a: 1'` mostra JSON no `#out` e `#note` "YAML → JSON"; erro limpa `#out`.

`tomljson.test.ts`: `'[srv]\nport = 8080\nat = 1979-05-27T07:32:00Z'` → `{"srv":{"port":8080,"at":"1979-05-27T07:32:00.000Z"}}` (forma exata do smol-toml registrada no teste depois de rodar uma vez); `'{"a":{"b":[1,2]}}'` → `'[a]\nb = [ 1, 2 ]\n'` (forma do smol-toml); `'a = 1\na = 2'` → erro com `linha 2`; `'{"a":null}'` → `TOML não tem null (em a)`; `'[1]'` → `TOML precisa de um objeto na raiz`.

- [ ] **Step 2: Rodar e ver falhar.** Run: `cd ui && npx vitest run src/catalog/yamljson.test.ts src/catalog/tomljson.test.ts` — Expected: FAIL (arquivos não existem).
- [ ] **Step 3: Rodar `tools/vendor-panel-libs.sh`, implementar os dois plugins.**
- [ ] **Step 4: Rodar e ver passar.** Run: `cd ui && npx vitest run src/catalog` — Expected: PASS (inclui `panels.test.ts` com os plugins novos).
- [ ] **Step 5: Commits** `feat(plugins): yaml-json` e `feat(plugins): toml-json`.

---

### Task 3: `csv-table` e `xml-fmt`

**Files:**
- Create: `plugins/csv-table/{plugin.toml, panel/index.html, panel/panel.js, panel/csv.js, panel/style.css}`
- Create: `plugins/xml-fmt/{plugin.toml, panel/index.html, panel/panel.js, panel/xmlfmt.js}`
- Test: `ui/src/catalog/csv.test.ts`, `ui/src/catalog/xmlfmt.test.ts`

**Interfaces:**
- Produces:
  - `GlzCsv.parse(text: string, delim?: ',' | '\t' | ';' | '|'): { rows: string[][], delim: string } | { error: string }`. RFC 4180: aspas, `""` dentro de aspas, quebra de linha dentro de aspas, `\r\n`. Sem `delim`: escolhe o que aparece mais vezes e de forma igual nas 5 primeiras linhas fora de aspas (empate: vírgula). Aspas sem fechar → `"aspas abertas na linha N"`.
  - `GlzCsv.sort(rows: string[][], col: number, desc: boolean): string[][]` (cabeçalho fica; números comparados como número quando os dois lados são número, senão `localeCompare` pt-BR).
  - `GlzCsv.toJSON(rows, header: boolean): string` (lista de objetos com header; lista de listas sem), indentado em 2.
  - `GlzCsv.toMarkdown(rows, header: boolean): string` (`|` escapado como `\|`; sem header, cabeçalho `col1…colN`).
  - `GlzXml.format(text: string, indent: number): { out: string } | { error: string }`: tokenizador nosso (declaração `<?…?>`, comentário, CDATA, `<!DOCTYPE …>`, tags com atributos em `'` ou `"`, auto-fechadas, texto). Texto só de espaço entre tags some; texto curto sem quebra fica na mesma linha da tag (`<a>x</a>`). Erros com linha: `"linha N: esperava </a>, veio </b>"`, `"linha N: <a> não fechada"`, `"linha N: tag malformada"`.
  - `GlzXml.minify(text): { out } | { error }`.

Painel `csv-table`: `#input`, `#delim` (Automático/vírgula/tab/ponto e vírgula/barra), `#header` (checkbox, marcado), tabela `#table` (clique no cabeçalho ordena; segundo clique inverte), `#note` ("N linhas × M colunas", e "mostrando 1000 de N" quando passar), `#err`, botões `#json` e `#md` (copiam), `#paste` cola o Markdown. Tabela mostra no máximo 1000 linhas de dados.

Painel `xml-fmt`: `#input`, `#indent` (2/4), `#minify` (checkbox), `#out`, `#err`, `#note` ("XML válido"), `#copy`, `#paste`.

- [ ] **Step 1: Testes que falham**

`csv.test.ts`: `'a,b\n1,"x, ""y"""\n'` → `[['a','b'],['1','x, "y"']]`; `'a\tb\n1\t2'` escolhe `\t`; `'a;b\n"1\n2";3'` mantém a quebra; `'a,b\n"x,1'` → `aspas abertas na linha 2`; `sort` com `10` e `9` numérico e `'é'`/`'e'` pt-BR; `toMarkdown([['a|b','c'],['1','2']], true)` = `'| a\\|b | c |\n| --- | --- |\n| 1 | 2 |'`; `toJSON` com header; 200 000 linhas parseiam em menos de 1 s; painel com 1500 linhas renderiza 1000 `<tr>` de dados e o aviso.

`xmlfmt.test.ts`: `'<?xml version="1.0"?><a x="1"><b>t</b><c/><!-- k --></a>'` indent 2 → `'<?xml version="1.0"?>\n<a x="1">\n  <b>t</b>\n  <c/>\n  <!-- k -->\n</a>'`; CDATA intacto; `'<a>\n<b></a>'` → `linha 2: esperava </b>, veio </a>`; `'<a>'` → `<a> não fechada`; `minify` tira espaços entre tags e mantém texto; 1 MiB de XML formata em menos de 1 s.

- [ ] **Step 2: Rodar e ver falhar.** Run: `cd ui && npx vitest run src/catalog/csv.test.ts src/catalog/xmlfmt.test.ts` — Expected: FAIL.
- [ ] **Step 3: Implementar os dois plugins.**
- [ ] **Step 4: Rodar e ver passar.** Run: `cd ui && npx vitest run src/catalog` — Expected: PASS.
- [ ] **Step 5: Commits** `feat(plugins): csv-table` e `feat(plugins): xml-fmt`.

---

### Task 4: `json-go` e `json-ts`

**Files:**
- Create: `plugins/_lib/jsonshape.js`
- Create: `plugins/json-go/{plugin.toml, panel/index.html, panel/panel.js, panel/jsongo.js}`
- Create: `plugins/json-ts/{plugin.toml, panel/index.html, panel/panel.js, panel/jsonts.js}`
- Test: `ui/src/catalog/jsonshape.test.ts`

**Interfaces:**
- Produces:
  - `GlzShape.infer(v: unknown): Shape`, com `Shape = { kind: 'null'|'bool'|'int'|'float'|'string'|'any' } | { kind: 'array', of: Shape } | { kind: 'object', fields: { key: string, shape: Shape, optional: boolean, nullable: boolean }[] }`. Lista de objetos junta as chaves (campo ausente em algum item → `optional`; `null` em algum → `nullable`); `int` + `float` → `float`; tipos que não combinam → `any`; lista vazia → `array of any`. Ordem dos campos: a da primeira aparição.
  - `GlzShape.words(key: string): string[]` (quebra `user_id`, `userId`, `user-id`, `UserID` em palavras).
  - `GlzJsonGo.generate(json: string, root: string, inline: boolean): { out } | { error }`: `type Root struct` com campos exportados em PascalCase e siglas Go (`ID`, `URL`, `HTTP`, `API`, `JSON`, `UUID`, `IP`), tag `` `json:"chave"` `` (`,omitempty` se `optional`), `int64`/`float64`/`string`/`bool`/`any`, `*T` para `nullable` escalar, `[]T`; objeto aninhado vira tipo próprio com o nome do campo (singular simples para item de lista: tira `s` final), nomes repetidos ganham sufixo `2`; `inline`: struct anônima no lugar. Chave que não vira identificador (`1a`, `a b`, vazia) → campo `Field1`… com a tag certa. Raiz lista → `type Root []Item`. Saída passada pelo formato do gofmt (tabs, campos alinhados como o gofmt alinha).
  - `GlzJsonTs.generate(json, root, useType: boolean): { out } | { error }`: `export interface Root { … }` (ou `export type Root = { … }`), `campo?:` para `optional`, `| null` para `nullable`, `number`/`string`/`boolean`/`unknown`, `T[]`; chave que não é identificador vai entre aspas; indent 2.

Painéis: `#input`, `#root` (texto, padrão `Root`), `#inline` (Go) ou `#type` (TS), `#out`, `#err`, `#copy`, `#paste`. Erro de JSON: `"JSON, posição N: <motivo>"`.

- [ ] **Step 1: Testes que falham** (`jsonshape.test.ts`, os três globais): `infer` de `[{"a":1},{"a":1.5,"b":null}]` → `a: float`, `b: optional+nullable`; `words('userID')` = `['user','ID']`; Go de `{"user_id":1,"tags":["x"],"addr":{"zip":"1"},"items":[{"n":1},{}]}` igual a um texto esperado escrito no teste (com `UserID int64`, `Tags []string`, `Addr Addr`, `Items []Item` com `N int64 \`json:"n,omitempty"\``); chave `"1a"` vira `Field1`; TS do mesmo JSON com `n?: number`; JSON inválido → erro com posição.
- [ ] **Step 2: Rodar e ver falhar.** Run: `cd ui && npx vitest run src/catalog/jsonshape.test.ts` — Expected: FAIL.
- [ ] **Step 3: Implementar.** Para conferir a saída Go de verdade, rode o texto gerado do caso grande por `gofmt -l` uma vez à mão (não no teste) e deixe `gofmt` dizer que nada muda.
- [ ] **Step 4: Rodar e ver passar.** Run: `cd ui && npx vitest run src/catalog` — Expected: PASS.
- [ ] **Step 5: Commits** `feat(plugins): json-go` e `feat(plugins): json-ts`.

---

### Task 5: `base64`, `url-encode`, `html-entities`

**Files:**
- Create: `plugins/base64/…`, `plugins/url-encode/…`, `plugins/html-entities/…` (cada um com `plugin.toml`, `panel/index.html`, `panel/panel.js`, `panel/<nome>.js`)
- Test: `ui/src/catalog/encode.test.ts`

**Interfaces:**
- Consumes: `GlzBytes`.
- Produces:
  - `GlzB64.run(text: string, mode: 'enc'|'dec', url: boolean): { out: string, hex?: string } | { error: string }`. `dec` de bytes que não são UTF-8: `out` = `''`, `hex` = os bytes, e o painel mostra "não é texto UTF-8; bytes em hex:" com o hex.
  - `GlzUrl.run(text, mode: 'enc'|'dec', whole: boolean)`: `enc` com `encodeURIComponent` (ou `encodeURI` com `whole`); `dec` com `decodeURIComponent` e `+` → espaço; `%` ruim → erro `"sequência % inválida"`.
  - `GlzUrl.parts(text): { label: string, value: string }[] | null`: com `new URL` (null se não for URL absoluta): Esquema, Usuário, Senha (mostra `••••`), Host, Porta, Caminho, um item por parâmetro (`?nome` com valor decodificado, repetidos todos), Fragmento.
  - `GlzEntities.encode(text, nonAscii: boolean)`: `& < > " '` → `&amp; &lt; &gt; &quot; &#39;`; com `nonAscii`, todo code point acima de 127 → `&#xHEX;` (emoji como um só).
  - `GlzEntities.decode(text)`: com um `<textarea>` (`innerHTML` → `value`), que conhece todas as entidades nomeadas.

Painéis: `#input`, `#mode` (Codificar/Decodificar; abre em Decodificar quando a seleção já parece codificada: base64 válido de tamanho ≥ 8 / tem `%XX` / tem `&…;`), opções (`#url`, `#whole`, `#nonascii`), `#out`, `#err`, `#copy`, `#paste`; `url-encode` mostra a tabela `#parts` quando a entrada é URL.

- [ ] **Step 1: Testes que falham**: `'é😀'` ida e volta nos três; `GlzB64.run('/w==','dec')` → `hex: 'ff'`; base64url sem `=`; `GlzUrl.run('a%2','dec')` → erro; `parts('https://u:p@h.com:8080/x/y?a=1&a=2&b=%C3%A9#f')` com os dois `a`, `b = é`, Senha `••••`; `encode('<a href="x">é</a>', true)` = `'&lt;a href=&quot;x&quot;&gt;&#xe9;&lt;/a&gt;'`; `decode('&eacute;&#128512;&amp;')` = `'é😀&'`; painel do `base64` abre em Decodificar com `'aGVsbG8gbXVuZG8='`.
- [ ] **Step 2: Rodar e ver falhar.** Run: `cd ui && npx vitest run src/catalog/encode.test.ts` — Expected: FAIL.
- [ ] **Step 3: Implementar.**
- [ ] **Step 4: Rodar e ver passar.** Run: `cd ui && npx vitest run src/catalog` — Expected: PASS.
- [ ] **Step 5: Commits** um por plugin: `feat(plugins): base64`, `feat(plugins): url-encode`, `feat(plugins): html-entities`.

---

### Task 6: `hex`, `text-binary`, `jwt`

**Files:**
- Create: `plugins/hex/…`, `plugins/text-binary/…`, `plugins/jwt/…`
- Test: `ui/src/catalog/bytesplugins.test.ts`, `ui/src/catalog/jwt.test.ts`

**Interfaces:**
- Consumes: `GlzBytes`, `GlzHash.hmac`.
- Produces:
  - `GlzHex.run(text, mode: 'enc'|'dec', sep: ''|' '|':')`; `GlzHex.dump(b: Uint8Array): string` no formato do `xxd` (`00000000: 4865 6c6c …  Hello…`, 16 bytes por linha, `.` para não imprimível). `dec` sem UTF-8 → mesma regra do base64 (mostra o dump).
  - `GlzBin.run(text, mode: 'enc'|'dec')`: `enc` = bytes UTF-8 em grupos de 8 bits separados por espaço; `dec` aceita espaços/quebras, exige múltiplo de 8 (`"quantidade de bits não é múltipla de 8"`), só `0`/`1`.
  - `GlzJwt.decode(token): { header: object, payload: object, sig: Uint8Array, signed: string, times: { name: 'exp'|'iat'|'nbf', date: string, rel: string }[], expired: boolean } | { error }`: aceita `Bearer ` na frente e espaços; `rel` em português ("há 3 horas", "em 2 dias"); `date` em ISO local.
  - `GlzJwt.verify(d, secret: string, secretB64: boolean): 'ok' | 'bad' | 'unsupported'`: HS256/384/512 com `GlzHash.hmac`; outro `alg` → `unsupported`. Comparação em tempo constante.

Painel `jwt`: `#input`, `#header`/`#payload` (pre com JSON indentado), `#times` (lista com exp/iat/nbf, "expirado" em vermelho), `#secret` (password, nunca vai ao `storage`), `#b64` (checkbox "segredo em base64"), `#verdict` ("assinatura confere" / "assinatura não confere" / "só HS256/384/512"), `#copy` copia o payload.

- [ ] **Step 1: Testes que falham**: hex `'é😀'` → `'c3a9f09f9880'` e volta; dump de `'Hello, mundo! 0123456789'` igual ao `xxd` (texto esperado no teste); binário `'A'` → `'01000001'`, `'0100000'` → erro de múltiplo de 8; JWT HS256 de `jwt.io` (`eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c`, segredo `your-256-bit-secret`) → `ok`; outro segredo → `bad`; tokens HS384/HS512 gerados no teste com `createHmac` → `ok`; `alg: RS256` → `unsupported`; `exp` no passado → `expired`; `Bearer x.y` → erro claro; o painel nunca chama `glz.storage`.
- [ ] **Step 2: Rodar e ver falhar.** Run: `cd ui && npx vitest run src/catalog/bytesplugins.test.ts src/catalog/jwt.test.ts` — Expected: FAIL.
- [ ] **Step 3: Implementar.**
- [ ] **Step 4: Rodar e ver passar.** Run: `cd ui && npx vitest run src/catalog` — Expected: PASS.
- [ ] **Step 5: Commits** um por plugin.

---

### Task 7: `uuid`, `password`, `lorem`

**Files:**
- Create: `plugins/uuid/…`, `plugins/password/…` (com `panel/words.js`), `plugins/lorem/…`
- Test: `ui/src/catalog/gen.test.ts`

**Interfaces:**
- Produces:
  - `GlzUuid.v4(rand: (n) => Uint8Array): string`, `GlzUuid.v7(now: number, rand): string`, `GlzUuid.ulid(now, rand): string`, `GlzUuid.make(kind: 'v4'|'v7'|'ulid', count: number, upper: boolean): string[]` (usa `crypto.getRandomValues` e `Date.now`; `count` limitado a 1–1000). v7: 48 bits de ms + 74 aleatórios; dentro do mesmo `make`, ids do mesmo ms ficam em ordem crescente (incrementa a parte aleatória, RFC 9562 método 2).
  - `GlzPass.password(len: 4–128, sets: { lower, upper, digits, symbols }, noAmbiguous: boolean, rand): string` (pelo menos um de cada classe escolhida; sem viés: rejeição); `GlzPass.phrase(words: number 3–12, sep: string, rand): string`; `GlzPass.bits(...)`: entropia em bits.
  - `GlzWords`: lista de pelo menos 1024 palavras em português, minúsculas, 4 a 8 letras, sem acento e sem repetição.
  - `GlzLorem.make(kind: 'p'|'s'|'w', count, classic: boolean, rnd: () => number = Math.random): string` (`classic` começa com "Lorem ipsum dolor sit amet, consectetur adipiscing elit").

Painéis (sem `#input`): controles, `#out`, botão `#again` (gera de novo), `#copy`, `#paste`. Gera ao abrir e a cada mudança de controle. `password` mostra a entropia em `#note` ("~ 95 bits").

- [ ] **Step 1: Testes que falham**: v4 casa `/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/`; v7 com `now` fixo tem os 12 primeiros hex = `now` em hex e versão `7`; 1000 v7 do mesmo `make` com `Date.now` parado estão em ordem e sem repetição; ULID de `now = 1469918176385` começa com `01ARYZ6S41` e tem 26 caracteres Crockford; `password` com `rand` que devolve sempre 255 não trava (rejeição termina com um `rand` de teste que alterna); com `noAmbiguous` nunca tem `0O1lI`; contém um de cada classe pedida (1000 rodadas); `GlzWords` ≥ 1024, únicas, `/^[a-z]{4,8}$/`; `lorem` com `rnd` fixo e `classic` começa certo; 3 parágrafos → 2 `\n\n`.
- [ ] **Step 2: Rodar e ver falhar.** Run: `cd ui && npx vitest run src/catalog/gen.test.ts` — Expected: FAIL.
- [ ] **Step 3: Implementar.**
- [ ] **Step 4: Rodar e ver passar.** Run: `cd ui && npx vitest run src/catalog` — Expected: PASS.
- [ ] **Step 5: Commits** um por plugin.

---

### Task 8: `hash` e `now`

**Files:**
- Create: `plugins/hash/…`, `plugins/now/…`
- Test: `ui/src/catalog/hashnow.test.ts`

**Interfaces:**
- Consumes: `GlzBytes`, `GlzHash`.
- Produces:
  - `GlzHashView.all(text: string, key: string | null): { alg: string, hex: string }[]`: MD5, SHA-1, SHA-256, SHA-384, SHA-512 (HMAC de cada com `key`).
  - `GlzNow.parse(text: string, now: number): number | null`: epoch em s (≤ 11 dígitos), ms (12–14), µs (15–17), ns (18–19), com ou sem sinal; ISO 8601 e RFC 2822 pelo `Date.parse`; vazio → `now`; resto → `null`.
  - `GlzNow.formats(ms: number, tz?: string): { label: string, value: string }[]`: Epoch (s), Epoch (ms), ISO 8601 UTC, ISO 8601 local com offset (`2026-12-22T10:00:00-03:00`), RFC 2822, Local por extenso em pt-BR, Relativo ("há 2 minutos").

Painel `hash`: `#input`, `#key` (HMAC, opcional), tabela `#table` com um botão copiar por linha; `#paste` cola o SHA-256. Recalcula com debounce 200 ms.
Painel `now`: `#input` (vazio = agora, e então atualiza a cada segundo), tabela `#table` com copiar por linha, `#err` "não reconheço essa data". `#paste` cola o epoch em s.

- [ ] **Step 1: Testes que falham**: `all('abc', null)` bate com `node:crypto`; com chave bate com `createHmac`; 1 MiB calcula os cinco em menos de 1,5 s; `parse('1700000000')` = `1700000000000`, ms/µs/ns equivalentes, `'2023-11-14T22:13:20Z'` igual, `'ontem'` → `null`; `formats` com `tz = 'America/Sao_Paulo'` dá o ISO local com `-03:00`; painel `now` com seleção `'1700000000'` mostra `2023-11-14T22:13:20.000Z`.
- [ ] **Step 2: Rodar e ver falhar.** Run: `cd ui && npx vitest run src/catalog/hashnow.test.ts` — Expected: FAIL.
- [ ] **Step 3: Implementar.**
- [ ] **Step 4: Rodar e ver passar.** Run: `cd ui && npx vitest run src/catalog` — Expected: PASS.
- [ ] **Step 5: Commits** um por plugin.

---

### Task 9: Docs e conferência final

**Files:**
- Modify: `docs/plugins.md` (tabela do catálogo com os 17 novos, por categoria; `_lib` na seção do kit), `CHANGELOG.md` (`[Não lançado]`), `PLANO.md` (marca a parte 2), `README.md` (frase do catálogo).

- [ ] **Step 1:** Atualizar as docs.
- [ ] **Step 2:** `make build` e conferir o tamanho de `internal/catalog/dist` (`du -sb`) abaixo de 8 MB; anotar o tamanho do binário no ledger.
- [ ] **Step 3:** E2E pelo `tools/webrun` com XDG isolado: a paleta lista os 21 "Instalar plugin"; instalar `yaml-json`, `base64` e `uuid`; abrir cada um com seleção e ver o resultado; desinstalar um.
- [ ] **Step 4: Rodar tudo.** Run: `make test` — Expected: exit 0.
- [ ] **Step 5: Commit** `docs: plugins de JSON, codificação e geração no catálogo`.
