# Plugins

Plugins são programas WebAssembly que o Glazeminal roda isolados, sem rede, sem acesso a arquivos e sem variáveis de ambiente. Eles só veem o que o terminal entrega a eles, e só depois que você permite. Por baixo é o [Extism](https://extism.org) sobre o wazero (Go puro). Dá para escrever plugin em qualquer linguagem com kit do Extism: Go, Rust, Zig, C, AssemblyScript, JavaScript.

Esta é a primeira parte (7a): instalação copiando a pasta, links na saída e comandos na paleta. Painel próprio, instalação pelo GitHub, tela de gerenciamento e assinatura vêm depois.

## Onde ficam

Cada plugin é uma pasta em `~/.local/share/glazeminal/plugins/<nome>/` (ou `$XDG_DATA_HOME/glazeminal/plugins`):

```
~/.local/share/glazeminal/plugins/links/
  plugin.toml
  plugin.wasm
```

Os plugins carregam ao abrir a janela. Depois de copiar ou trocar um plugin, use **Plugins: recarregar** na paleta (Ctrl+Shift+P).

## Permissão

Plugin novo, ou com o `plugin.wasm` trocado, não roda até você permitir. Aparece uma caixa no canto, "Plugin **links** 0.1.0 quer rodar", com o que ele pede:

- **Permitir** guarda a permissão para aquele `.wasm` exato (sha256) em `~/.local/state/glazeminal/plugins.json`. Vale para todas as janelas abertas.
- **Agora não** esconde o pedido até recarregar os plugins ou reabrir a janela.

Permissões existentes:

| Permissão | O que libera |
|---|---|
| `pane.read` | ler o texto da tela (para achar links) e a seleção (nos comandos) |

Cada chamada tem tempo máximo (100 ms para links, 2 s para comandos) e o plugin tem até 64 MiB de memória. Plugin que estoura para de ser chamado até recarregar, com um aviso.

## Os plugins do repositório

```sh
make install-plugins   # compila plugins/links e plugins/fmt e copia para a pasta acima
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
```

### Exports

O plugin exporta funções Extism que recebem e devolvem JSON:

- **`links`** (se tiver `[links]`): entrada `{"rows": ["linha 0", "linha 1", …]}` com as linhas visíveis (uma runa por coluna; a metade direita de um caractere largo vem como espaço). Saída `{"links": [{"row": 0, "col": 4, "len": 7, "url": "https://…"}]}`, colunas em runas.
- **`command`** (se tiver `[[commands]]`): entrada `{"id": "json", "selection": "…"}`; a seleção só vem com `pane.read`. Saída `{"copy": "…", "toast": "…"}`, os dois opcionais. Erro com `pdk.SetError` vira aviso "meu-plugin: mensagem".

A tabela `[plugin.<nome>]` do `config.toml` chega como config do Extism (`pdk.GetConfig`): strings como estão, o resto em JSON.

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
