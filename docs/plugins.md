# Plugins

Plugins são programas WebAssembly que o Glazeminal roda isolados, sem rede, sem acesso a arquivos e sem variáveis de ambiente. Eles só veem o que o terminal entrega a eles, e só depois que você permite. Por baixo é o [Extism](https://extism.org) sobre o wazero (Go puro). Dá para escrever plugin em qualquer linguagem com kit do Extism: Go, Rust, Zig, C, AssemblyScript, JavaScript.

Já existem: um catálogo de plugins que vem dentro do Glazeminal (instala e desinstala pela paleta), links na saída, comandos na paleta e painel próprio (uma janelinha HTML isolada por cima do terminal). Instalação pelo GitHub e assinatura vêm depois.

## Começo rápido

1. **Instale pelo catálogo.** Abra a paleta (Ctrl+Shift+P), digite `instalar` e escolha, por exemplo, **Instalar plugin: jq — Filtros jq sobre JSON, com saída colorida**. Aparece "Plugin jq instalado".

2. **Permita.** No canto aparece a caixa "Plugin **jq** 0.1.0 quer rodar", com o que ele pede. Clique **Permitir**. Vale para todas as janelas e não pergunta de novo enquanto os arquivos do plugin não mudarem.

3. **Use.** Rode `echo '{"items":[{"nome":"Ana","ativo":true}]}'`, selecione o JSON com o mouse e escolha **jq — jq** na paleta. O painel abre com a seleção; digite `.items[] | select(.ativo) | .nome` no filtro e o resultado aparece enquanto você digita.

4. **Configure o `links`** (se instalou). Sem regras ele não faz nada. No `~/.config/glazeminal/config.toml`:

   ```toml
   [plugin.links]
   rules = [
     { pattern = 'PROJ-\d+', url = 'https://jira.suaempresa.com/browse/$0' },
     { pattern = '#(\d+)',   url = 'https://github.com/dono/repo/pull/$1' },
   ]
   ```

   Ao salvar, o terminal recarrega sozinho. Teste com `echo "fecha PROJ-12 e #99"`: os trechos sublinham ao passar o mouse, Ctrl+clique abre, e aparecem nos hints (Ctrl+Shift+H) e no menu do botão direito.

**Nada aconteceu?** Plugin com problema mostra um aviso "Plugins com problema:" com o motivo (manifesto inválido, versão mínima, estourou tempo ou memória). Sem caixa e sem aviso: confira se a pasta tem `plugin.toml` (e `plugin.wasm`, se o plugin tiver links ou comandos) e se o nome da pasta é igual ao `name` do manifesto.

## Catálogo

Os plugins de [`plugins/`](../plugins) vão dentro do executável. Na paleta:

- **Instalar plugin: <nome> — <descrição>**: para cada plugin do catálogo que ainda não está na sua pasta de plugins.
- **Atualizar plugin: <nome> (<versão instalada> → <versão nova>)**: quando o Glazeminal traz uma versão **mais nova** de um plugin que você instalou. Como os arquivos mudam, a caixa de permissão volta: é a hora de ver se ele pede algo novo. Nada atualiza sozinho.
- **Desinstalar plugin: <nome>**: apaga a pasta do plugin e a permissão dele. **Os dados ficam** (`plugin-data/<nome>.json`): reinstalar o `snippets` traz seus snippets de volta.

Plugin instalado pelo catálogo leva o arquivo `.catalog` na pasta. Pasta sem ele é sua: o catálogo não instala por cima, não atualiza e não desinstala, mesmo com o mesmo nome. Instalou plugins com `make install-plugins` antes desta versão? Rode de novo: agora ele grava a marca.

Outras janelas abertas percebem a instalação sozinhas (o terminal vigia a pasta de plugins).

| Plugin | Categoria | O que faz |
|---|---|---|
| `jq` | JSON e dados | filtros jq sobre JSON, com saída colorida |
| `fmt` | JSON e dados | JSON, JWT, timestamp e base64 da seleção |
| `yaml-json` | JSON e dados | YAML ↔ JSON (vários documentos viram lista) |
| `toml-json` | JSON e dados | TOML ↔ JSON (inteiros grandes exatos) |
| `csv-table` | JSON e dados | CSV/TSV em tabela ordenável; copia em JSON ou Markdown |
| `xml-fmt` | JSON e dados | formata, compacta e confere XML (erro com a linha) |
| `json-go` | JSON e dados | JSON de exemplo vira struct Go com tags `json` |
| `json-ts` | JSON e dados | JSON de exemplo vira interface ou type TypeScript |
| `base64` | Codificação | base64 e base64url (bytes que não são texto saem em hex) |
| `url-encode` | Codificação | codifica e decodifica URL e mostra as partes dela |
| `html-entities` | Codificação | entidades HTML nos dois sentidos |
| `hex` | Codificação | texto ↔ hex, com dump no estilo do `xxd` |
| `jwt` | Codificação | decodifica JWT, datas, confere HS256/384/512 (o segredo não é guardado) |
| `text-binary` | Codificação | texto ↔ binário |
| `uuid` | Gerar | UUID v4 e v7 e ULID, um ou mil |
| `password` | Gerar | senha ou frase-senha em português, com a entropia |
| `hash` | Gerar | MD5, SHA-1, SHA-256, SHA-384, SHA-512 e HMAC |
| `lorem` | Gerar | lorem ipsum |
| `now` | Gerar | agora (ou a data selecionada) em epoch, ISO 8601 e RFC 2822 |
| `regex` | Analisar | testa expressão regular: casamentos destacados e grupos |
| `cron` | Analisar | explica expressão cron em português e mostra as próximas 5 |
| `cidr` | Analisar | rede, máscara, broadcast, hosts; IPv4 e IPv6 |
| `chmod` | Analisar | permissões octal ↔ `rwx`, com caixas de marcar |
| `http-status` | Analisar | código HTTP: nome e significado |
| `semver` | Analisar | compara versões e testa faixas do npm (`^1.2`, `~1.2.3`) |
| `diff` | Texto | compara dois textos por linha; copia no formato `diff -u` |
| `case` | Texto | camelCase, PascalCase, snake_case, kebab-case, CONSTANTE, Título |
| `count` | Texto | caracteres, palavras, linhas e bytes UTF-8 |
| `lines` | Texto | ordena, tira repetidas ou vazias, inverte, embaralha linhas |
| `color` | Outros | cor em hex, rgb e hsl, com amostra |
| `base-conv` | Outros | inteiros em binário, octal, decimal e hex (sem limite) |
| `links` | Links | tickets, PRs e commits da saída viram links |
| `snippets` | Texto | comandos salvos: busque e cole no prompt sem Enter |

Os plugins de painel abrem com o texto selecionado no terminal (ou vazios, para colar) e têm **Copiar** e **Colar no prompt** (sem Enter). Tudo roda dentro do painel: nada sai da máquina. Os geradores usam o sorteio seguro do navegador (`crypto.getRandomValues`).

## Onde ficam

Cada plugin é uma pasta em `~/.local/share/glazeminal/plugins/<nome>/` (ou `$XDG_DATA_HOME/glazeminal/plugins`):

```
~/.local/share/glazeminal/plugins/links/
  plugin.toml
  plugin.wasm
```

Os plugins carregam ao abrir a janela. Depois de copiar ou trocar um plugin, use **Plugins: recarregar** na paleta (Ctrl+Shift+P).

## Permissão

Plugin novo, ou com algum arquivo trocado, não roda até você permitir. Aparece uma caixa no canto, "Plugin **links** 0.1.0 quer rodar", com o que ele pede:

- **Permitir** guarda a permissão para aqueles arquivos exatos (sha256 do `plugin.wasm`, do `plugin.toml` e dos arquivos do painel) em `~/.local/state/glazeminal/plugins.json`. Vale para todas as janelas abertas.
- **Agora não** esconde o pedido até recarregar os plugins ou reabrir a janela.

Permissões existentes:

| Permissão | O que libera |
|---|---|
| `pane.read` | ler o texto da tela (para achar links) e a seleção (nos comandos) |
| `ui.panel` | mostrar uma janela própria (o painel) |
| `storage` | guardar dados próprios (até 1 MiB, em `~/.local/share/glazeminal/plugin-data/<nome>.json`) |
| `pane.write` | escrever no terminal (colar comandos). Aparece em destaque na caixa: é a mais forte |

Cada chamada tem tempo máximo (100 ms para links, 2 s para comandos) e o plugin tem até 64 MiB de memória. Se a busca de links estoura, o plugin para de ser chamado até recarregar, com um aviso. Se um comando ou o painel estoura, o plugin é reiniciado na hora e o aviso diz "(o plugin foi reiniciado)".

## Os plugins do repositório

```sh
make plugins           # monta o catálogo em internal/catalog/dist (o make build já faz)
make install-plugins   # para desenvolver: instala todos na pasta acima, com a marca do catálogo (cada um é trocado inteiro)
```

Depois de `make install-plugins`, use **Plugins: recarregar** na paleta (ou espere: a pasta é vigiada).

### links

Transforma padrões da saída em links: sublinham ao passar o mouse, abrem com Ctrl+clique, aparecem nos hints (Ctrl+Shift+H) e no menu do botão direito. As regras ficam no `config.toml`:

```toml
[plugin.links]
rules = [
  { pattern = 'PROJ-\d+', url = 'https://jira.exemplo.com/browse/$0' },
  { pattern = '#(\d+)',   url = 'https://github.com/dono/repo/pull/$1' },
  { pattern = '\b[0-9a-f]{7,40}\b', url = 'https://github.com/dono/repo/commit/$0' },
]
```

`pattern` é uma regex do Go; no `url`, `$0` é o trecho todo e `$1`, `$2`… os grupos. Só valem links `http`, `https` e `mailto`. URLs, links OSC 8, nomes de imagem/vídeo e caminhos que existem ganham dos trechos de plugin.

### jq

Filtros [jq](https://jqlang.org) de verdade (pelo [gojq](https://github.com/itchyny/gojq)), sem precisar do jq instalado. **jq — jq** na paleta abre o painel com o texto selecionado no terminal (ou cole o JSON na caixa de entrada). O resultado sai colorido nas cores do tema e muda enquanto você digita o filtro.

- `-r` (texto cru), `-c` (compacto) e `-s` (várias entradas viram uma lista). Vários JSON seguidos, como um log com um JSON por linha, funcionam como no jq.
- Enter no filtro guarda no histórico (últimos 20); ↑ e ↓ navegam.
- **Copiar**, **Colar no prompt** (sem Enter) e **Copiar comando** (o `jq -r '…'` equivalente, para usar num script).
- Números inteiros grandes saem com todos os dígitos.
- Diferença do jq: as chaves dos objetos saem em ordem alfabética (o gojq não guarda a ordem original).
- Filtro que não termina (`repeat(1)`) ou saída enorme não trava nada: o filtro para em 1 s com o aviso "passou do tempo", e a saída é cortada em 1 MiB (ou em 10 mil resultados).
- JSON muito grande (centenas de milhares de itens) pode não caber no tempo: o WebAssembly é bem mais lento que o jq nativo. Aparece o aviso e o plugin é reiniciado; para esses, use o `jq` do sistema (**Copiar comando** ajuda).

Pede `pane.read` (seleção), `ui.panel`, `storage` (histórico) e `pane.write` (colar).

### fmt

Comandos na paleta que agem sobre a seleção e copiam o resultado:

- **Formatar JSON** — JSON indentado.
- **Decodificar JWT** — cabeçalho e payload (a assinatura não é conferida).
- **Converter timestamp** — epoch em segundos ou milissegundos vira data ISO local; data ISO vira epoch.
- **Decodificar base64** — padrão ou URL-safe, com ou sem `=`.
- **Ver JSON** — abre o painel com o JSON em árvore: recolhe e abre nós, busca por chave ou valor (sem acento e sem caixa), clique na chave copia o caminho no estilo do `jq` (`.itens[3].nome`) e clique no valor copia o valor.
- **Ver JWT** — o mesmo painel com cabeçalho e payload, e `exp`, `iat` e `nbf` em hora local (vencido em vermelho). A assinatura não é conferida.

### snippets

Comandos que você guarda para colar no prompt. **Salvar seleção como snippet** (paleta) abre o formulário com o texto selecionado; dê nome e tags (separadas por espaço). **Snippets — snippets** na paleta abre a lista: busca por nome, comando ou tags; ↑/↓ escolhem, Enter ou clique cola no terminal em foco, **sem Enter** — você confere e roda. Editar e apagar (dois cliques) ficam em cada item. Comando de várias linhas só cola em shell que protege a colagem (bash, zsh, fish); o formulário avisa. Pede `pane.write` para colar e `storage` para guardar.

## Escrever um plugin

### plugin.toml

```toml
api = 1                       # versão da API de plugins
name = "meu-plugin"           # igual ao nome da pasta; [a-z0-9-]
version = "0.1.0"
description = "O que ele faz"   # curta (até ~60 caracteres): aparece em "Instalar plugin"
category = "JSON e dados"     # opcional: grupo no catálogo
author = "Você"
min_glazeminal = "0.1.0"      # opcional
permissions = ["pane.read"]

[links]                       # opcional: o plugin acha links (exige pane.read)

[[commands]]                  # zero ou mais: itens da paleta
id = "json"
title = "Formatar JSON"

[panel]                       # opcional: janela própria (exige ui.panel)
title = "JSON"                # título da moldura e do item da paleta
entry = "panel/index.html"    # dentro da pasta do plugin
width = 460                   # opcional (padrão 420 × 360; mínimo 240 × 160)
height = 420
```

### Exports

O plugin exporta funções Extism que recebem e devolvem JSON:

- **`links`** (se tiver `[links]`): entrada `{"rows": ["linha 0", "linha 1", …]}` com as linhas visíveis (uma runa por coluna; a metade direita de um caractere largo vem como espaço). Saída `{"links": [{"row": 0, "col": 4, "len": 7, "url": "https://…"}]}`, colunas em runas.
Plugin com `[panel]` e sem `[links]` nem `[[commands]]` pode ser **só de painel**: sem `plugin.wasm`, só HTML, CSS e JS. Nesse caso `glz.call` responde "plugin sem wasm".

- **`command`** (se tiver `[[commands]]`): entrada `{"id": "json", "selection": "…"}`; a seleção só vem com `pane.read`. Saída `{"copy": "…", "toast": "…", "panel": …}`, todos opcionais; com `panel` (e `[panel]` + `ui.panel`) o painel abre e recebe esse valor no evento `open`. Erro com `pdk.SetError` vira aviso "meu-plugin: mensagem".

A tabela `[plugin.<nome>]` do `config.toml` chega como config do Extism (`pdk.GetConfig`): strings como estão, o resto em JSON.

Qualquer outro export pode ser chamado do painel com `glz.call` (texto entra, texto sai), menos `links`, `command` e nomes começados por `_`.

Ao carregar, o terminal chama `command` uma vez com `{"id": ""}` para iniciar o runtime do plugin (o Go no guest demora na primeira chamada). Plugin com `.wasm` e sem `[[commands]]` (como o `jq`) pode exportar um `command` que não faz nada, só para isso.

O plugin vê o relógio de verdade. Em Go padrão, o timer do `context.WithTimeout` não dispara enquanto o seu código ocupa a única thread do `wasip1`: para cortar um laço por tempo, confira `time.Now()` no próprio laço (o `jq` faz assim).

### Em Go padrão

Não precisa de TinyGo. Use o [go-pdk](https://github.com/extism/go-pdk) e `//go:wasmexport`:

```go
//go:build wasip1

package main

import "github.com/extism/go-pdk"

//go:wasmexport command
func command() int32 {
	pdk.OutputString(`{"toast":"olá"}`)
	return 0
}

func main() {}
```

```sh
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm .
```

Os plugins `links` e `fmt` em [`plugins/`](../plugins) são bons pontos de partida: a lógica fica em arquivos comuns (testáveis com `go test`) e só o `main.go` é `wasip1`.

## Painel

Com `[panel]` e a permissão `ui.panel`, o plugin ganha uma janela própria: HTML, CSS e JS da pasta do plugin, numa moldura que se arrasta pela barra, muda de tamanho pela alça ◢ e fecha com × ou Esc. Posição e tamanho ficam guardados por plugin. Abre pelo item "**título** — **plugin**" da paleta ou quando um comando devolve `panel`.

O painel roda num iframe isolado:

- `sandbox="allow-scripts"`: origem própria e opaca. Sem acesso ao terminal, a cookies, a `localStorage`, a janelas novas, a formulários (`<form>` não envia: trate o clique ou o Enter no JS) e sem navegar a janela.
- CSP: só carrega arquivos da própria pasta do painel; sem `fetch`, WebSocket, imagens ou fontes de fora (`data:` vale para imagens).
- Fala com o terminal só pela API `glz` abaixo, e cada chamada passa pelas permissões.
- A janela só navega para o próprio terminal e para o player do YouTube (`youtube-nocookie.com`). Se essa guarda não puder ser instalada, os painéis ficam desligados, com um aviso.

O isolamento tem limites. Instale só plugins de quem você confia:

- A guarda de navegação vale para a janela toda (o WebKit não diz de qual iframe veio o pedido), então um painel pode navegar a si mesmo para `youtube-nocookie.com` e levar dados no endereço. O YouTube veria esses dados.
- Dicas de conexão (`<link rel="preconnect">` e `dns-prefetch`) podem escapar da CSP em alguns navegadores e fazer uma consulta de DNS a um nome escolhido pelo painel, o que vaza pouca coisa, mas vaza.

Inclua o `glz.js` (o terminal serve esse arquivo junto com os do painel) antes do seu script:

```html
<script src="glz.js"></script>
<script src="painel.js"></script>
```

Todas as funções devolvem Promise; erro vira rejeição com a mensagem. `paste` e `copy` só valem com o painel em foco dado por você (abriu o painel, ou está com o mouse sobre ele): painel que tenta se focar sozinho devolve o foco ao terminal, e as duas chamadas são recusadas com "painel sem foco".

| Chamada | Permissão | O que faz |
|---|---|---|
| `glz.selection()` | `pane.read` | texto selecionado no terminal em foco |
| `glz.storage.get(chave)` | `storage` | valor guardado (ou `null`) |
| `glz.storage.set(chave, valor)` | `storage` | guarda qualquer JSON; `null` apaga. Total até 1 MiB |
| `glz.storage.keys()` | `storage` | chaves guardadas |
| `glz.paste(texto)` | `pane.write` | cola no terminal em foco (como colar com o mouse: sem Enter). Tira caracteres de controle e o `\n` do fim; várias linhas só quando o programa no terminal usa colagem marcada (bracketed paste, como bash e zsh), senão a quebra de linha rodaria comandos |
| `glz.copy(texto)` | — | copia para a área de transferência (até 1 MiB) |
| `glz.toast(texto)` | — | aviso no canto (até 300 caracteres) |
| `glz.call(export, entrada)` | — | chama um export do próprio `.wasm`; entrada texto ou JSON, saída texto |
| `glz.close()` | — | fecha o painel |

Eventos, com `glz.on(evento, fn)`:

- **`open`**: o painel abriu (ou foi reaberto); recebe o `panel` do comando, se houver. Quem se inscreve depois recebe o último.
- **`theme`**: cores e fonte do terminal (`bg`, `fg`, `accent`, `font`, `fontSize` e `ansi`, as 16 cores do tema). O `glz.js` já aplica nas variáveis CSS `--glz-bg`, `--glz-fg`, `--glz-accent`, `--glz-font`, `--glz-font-size` e `--glz-ansi-0` … `--glz-ansi-15`.

Os plugins do catálogo usam um kit comum (`plugins/_kit/kit.css` e `kit.js`, copiados para cada painel no build): base visual com as variáveis acima e `GlzKit.el`, `GlzKit.debounce`, `GlzKit.onOpenSelection` (entrega a seleção a cada abertura do painel), `GlzKit.bindOutput` (botões `#copy` e `#paste`), `GlzKit.showError` e `GlzKit.converter` (o painel "entrada → saída" inteiro: converte ao abrir, ao digitar e ao trocar opção; erro limpa a saída).

Código que só alguns painéis usam fica em `plugins/_lib/` (`bytes.js`, `hash.js`, `jsonshape.js`, `time.js`, `rows.js`): o build copia para o painel cada arquivo que o `index.html` dele carrega. Bibliotecas de terceiros (`js-yaml`, `smol-toml`) vão copiadas para dentro do painel, com a licença no topo, por `tools/vendor-panel-libs.sh`; nada de CDN (a CSP do painel nem deixa).
- **`storage`**: os dados do plugin mudaram (em outra janela, por exemplo); recebe as chaves.

Mensagens têm até 1 MiB e cada arquivo do painel até 8 MiB. Plugins do repositório com painel: `fmt` (árvore de JSON) e `snippets`.

