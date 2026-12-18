# Plugins

Plugins são programas WebAssembly que o Glazeminal roda isolados, sem rede, sem acesso a arquivos e sem variáveis de ambiente. Eles só veem o que o terminal entrega a eles, e só depois que você permite. Por baixo é o [Extism](https://extism.org) sobre o wazero (Go puro). Dá para escrever plugin em qualquer linguagem com kit do Extism: Go, Rust, Zig, C, AssemblyScript, JavaScript.

Já existem: instalação copiando a pasta, links na saída, comandos na paleta e painel próprio (uma janelinha HTML isolada por cima do terminal). Instalação pelo GitHub, tela de gerenciamento e assinatura vêm depois.

## Começo rápido

1. **Instale** os plugins do repositório (compila e copia para `~/.local/share/glazeminal/plugins/`):

   ```sh
   make install-plugins
   ```

2. **Abra o Glazeminal de novo.** Feche todas as janelas antes: janela aberta com binário antigo não conhece plugins.

3. **Permita.** No canto aparece uma caixa por plugin, "Plugin **fmt** 0.1.0 quer rodar". Clique **Permitir** em cada uma. Vale para todas as janelas e não pergunta de novo enquanto o `.wasm` não mudar.

4. **Teste o `fmt`** (não precisa de configuração):

   ```sh
   echo '{"a":1,"b":[1,2]}'
   ```

   Selecione o JSON com o mouse, abra a paleta (Ctrl+Shift+P), digite `formatar` e escolha **Formatar JSON — fmt**. Aparece "JSON formatado copiado"; cole com Ctrl+Shift+V.

5. **Configure o `links`.** Sem regras ele não faz nada. No `~/.config/glazeminal/config.toml`:

   ```toml
   [plugin.links]
   rules = [
     { pattern = 'PROJ-\d+', url = 'https://jira.suaempresa.com/browse/$0' },
     { pattern = '#(\d+)',   url = 'https://github.com/dono/repo/pull/$1' },
   ]
   ```

   Ao salvar, o terminal recarrega sozinho. Teste com `echo "fecha PROJ-12 e #99"`: os trechos sublinham ao passar o mouse, Ctrl+clique abre, e aparecem nos hints (Ctrl+Shift+H) e no menu do botão direito.

**Atualizou um plugin?** `make install-plugins` de novo e **Plugins: recarregar** na paleta. Como o `.wasm` mudou, a caixa de permissão volta.

**Nada aconteceu?** Plugin com problema mostra um aviso "Plugins com problema:" com o motivo (manifesto inválido, versão mínima, estourou tempo ou memória). Sem caixa e sem aviso: confira se a pasta tem `plugin.toml` e `plugin.wasm` e se o nome da pasta é igual ao `name` do manifesto.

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

Cada chamada tem tempo máximo (100 ms para links, 2 s para comandos) e o plugin tem até 64 MiB de memória. Plugin que estoura para de ser chamado até recarregar, com um aviso.

## Os plugins do repositório

```sh
make install-plugins   # compila plugins/links, fmt e snippets e copia para a pasta acima (cada um é trocado inteiro)
```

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
description = "O que ele faz"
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
- **`command`** (se tiver `[[commands]]`): entrada `{"id": "json", "selection": "…"}`; a seleção só vem com `pane.read`. Saída `{"copy": "…", "toast": "…", "panel": …}`, todos opcionais; com `panel` (e `[panel]` + `ui.panel`) o painel abre e recebe esse valor no evento `open`. Erro com `pdk.SetError` vira aviso "meu-plugin: mensagem".

A tabela `[plugin.<nome>]` do `config.toml` chega como config do Extism (`pdk.GetConfig`): strings como estão, o resto em JSON.

Qualquer outro export pode ser chamado do painel com `glz.call` (texto entra, texto sai), menos `links`, `command` e nomes começados por `_`.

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
- **`theme`**: cores e fonte do terminal. O `glz.js` já aplica nas variáveis CSS `--glz-bg`, `--glz-fg`, `--glz-accent`, `--glz-font` e `--glz-font-size`.
- **`storage`**: os dados do plugin mudaram (em outra janela, por exemplo); recebe as chaves.

Mensagens têm até 1 MiB e cada arquivo do painel até 8 MiB. Plugins do repositório com painel: `fmt` (árvore de JSON) e `snippets`.

