# Plugins 7a — runtime, manifesto, links e comandos — design

## Intenção

Primeira parte da Fase 7 (plugins). Entregar o runtime de plugins WASM e os
dois pontos de extensão mais simples, validados por dois plugins reais que o
Cesar usa no dia a dia:

- **links** — padrões configuráveis na saída viram links (ex.: `PROJ-1234` →
  Jira, `#99` → PR do GitHub, hash → commit). Pede `pane.read` (lê o texto
  visível para achar os padrões).
- **fmt** — comandos da paleta que pegam a seleção e formatam/decodificam
  (JSON, JWT, timestamp, base64). Pede `pane.read`.

Por que agora: as Fases 5 (IA) e 6 (MCP) foram para o fim; plugins vêm antes.
A Fase 7 inteira (issues #57–#65, 4–5 semanas) é dividida em partes com PR
próprio: **7a** (este), 7b painel em iframe, 7c instalação pelo GitHub e tela
de gerenciamento, 7d SDK/template/exemplos, 7e assinatura.

Sucesso: o Cesar configura uma regra `PROJ-\d+ → https://jira…/browse/$0`,
roda `git log` e Ctrl+clica num ticket; seleciona um JSON numa linha de log e
roda "Formatar JSON" pela paleta.

## Objetivos

- Carregar plugins de `~/.local/share/glazeminal/plugins/<nome>/` (respeita
  `XDG_DATA_HOME`): pasta com `plugin.toml` e `plugin.wasm`.
- Runtime Extism (`github.com/extism/go-sdk`, Go puro sobre wazero), sem
  rede, sem sistema de arquivos, com limite de memória e de tempo por chamada.
- Manifesto `plugin.toml` com versão da API e permissões.
- Consentimento: plugin novo ou com `.wasm` mudado só roda depois que o
  usuário permite, numa caixa na janela que lista as permissões pedidas.
- Ponto de extensão **links**: trechos clicáveis vindos do plugin, com o mesmo
  comportamento dos links de URL de hoje (sublinham ao passar o mouse; Ctrl+clique
  abre; entram nos hints; "Abrir link"/"Copiar link" no menu do botão direito).
- Ponto de extensão **comandos**: itens na paleta (Ctrl+Shift+P); o resultado
  vai para a área de transferência com um aviso.
- Configuração do plugin no `config.toml`, numa tabela `[plugin.<nome>]`.
- Comando "Recarregar plugins" na paleta.
- Os dois plugins (links e fmt) no repositório, escritos em Go padrão
  (`GOOS=wasip1 -buildmode=c-shared` + `github.com/extism/go-pdk`), compilados
  pelo `make`.

## Não objetivos (ficam para 7b–7e ou para depois)

- Painel/iframe de plugin, `ui.panel` (7b).
- Instalação pelo GitHub, busca por topic, tela de gerenciamento,
  atualização (7c). Na 7a instala-se copiando a pasta.
- SDK com ajudantes, template de repositório, TinyGo/Rust documentados (7d).
- Assinatura (7e).
- Permissões `pane.write`, `net`, `fs:*`, `ai`; pontos de extensão de OSC,
  temas, decoradores além de links, provedor de IA e ferramenta MCP (estas
  duas esperam as Fases 5/6).
- Visualizador de texto para o resultado dos comandos (o resultado vai para o
  clipboard; um visualizador entra com o painel da 7b).

## Anti-objetivos

- Plugin travar ou atrasar o terminal: toda chamada tem tempo limite e roda
  fora do caminho de desenho e de leitura do PTY.
- Plugin ler a tela sem permissão, ou rodar sem o usuário ter permitido.
- Plugin ver rede, arquivos ou variáveis de ambiente.
- Formato preso a detalhes nossos que a 7c/7d tenham de quebrar: o manifesto
  já nasce com `api = 1`.

## Abordagens consideradas

- **A — Extism sobre wazero (escolhida pelo Cesar).** Framework de plugins
  WASM com SDK host em Go puro (usa o wazero) e PDKs prontos em Go/TinyGo,
  Rust, Zig, C, AssemblyScript e JavaScript. Resolve passagem de dados, host
  functions, limite de memória e tempo. Custo: dependência e formato do Extism.
- B — ABI própria direto no wazero (`alloc` + `call` com JSON). Sem
  dependência extra, mas o kit de escrita de plugin seria nosso e só Go.
- Descartada — WASI "comando" por chamada (stdin/stdout): instância nova a cada
  chamada, lento demais para links consultados ao mexer o mouse.

Spike (scratch, descartado): plugin em Go padrão com `//go:wasmexport` e
go-pdk v1.1.3 roda no go-sdk v1.7.1; `.wasm` de 2,3 MB, compilação 0,5 s,
instância 1 ms, chamada ~50 µs.

## Como

### Pasta e manifesto

```
~/.local/share/glazeminal/plugins/links/
  plugin.toml
  plugin.wasm
```

```toml
api = 1                       # versão da API de plugins; só 1 existe
name = "links"                # igual ao nome da pasta; [a-z0-9-]+
version = "0.1.0"
description = "Transforma tickets e referências em links"
author = "…"
min_glazeminal = "0.1.0"      # opcional
permissions = ["pane.read"]   # 7a conhece só "pane.read"

[links]                       # ponto de extensão links (opcional)

[[commands]]                  # ponto de extensão comandos (zero ou mais)
id = "json"
title = "Formatar JSON"
```

`[links]` exige `pane.read` (o plugin recebe o texto da tela); manifesto com
`[links]` sem ela é inválido. `min_glazeminal` compara só a versão base
(`0.1.0-rc.2` conta como `0.1.0`); a versão `dev` (build local) aceita tudo.

Manifesto inválido, `api` diferente de 1, nome diferente da pasta, permissão
desconhecida ou ainda não suportada, `min_glazeminal` maior que a versão: o
plugin não carrega e o motivo aparece num aviso e em "Recarregar plugins".

### Runtime (`internal/plugins`)

- **Toda janela** (dona da sessão ou não) tem seu `Manager`, que carrega os
  plugins na partida e em "Recarregar plugins"; compila cada `.wasm` uma vez (cache de compilação
  do wazero em `~/.cache/glazeminal/wasm`) e mantém **uma instância por
  plugin**, com mutex (instância Extism não é concorrente).
- Extism: `EnableWasi: true` (o Go padrão precisa), sem `AllowedHosts`, sem
  `AllowedPaths`, sem env; memória máx. 64 MiB; tempo: 100 ms para `links`,
  2 s para comandos. Estourou: a chamada falha, o plugin é marcado com erro
  (sem novas chamadas até recarregar) e aparece um aviso uma vez.
- Configuração: a tabela `[plugin.<nome>]` do `config.toml` vira o
  `Config map[string]string` do Extism (valores não-string serializados em
  JSON). Mudou o config: recarrega aquele plugin.

### Consentimento

- Estado em `~/.local/state/glazeminal/plugins.json`:
  `{nome: {sha256 do .wasm, permissões concedidas}}`. Várias janelas (processos)
  usam o arquivo: gravação atômica (temp + rename) que relê o arquivo e mescla
  antes de gravar; cada janela observa o arquivo (fsnotify, como o
  `config.toml`) e, se um consentimento pendente foi dado em outra janela,
  carrega o plugin sem perguntar de novo. A caixa aparece em toda janela que
  tem o plugin pendente; responder numa resolve nas outras.
- Plugin sem entrada, com hash diferente ou pedindo permissão a mais: não
  roda; o front mostra uma caixa "Plugin **links** 0.1.0 quer rodar. Pede:
  ler o texto da tela e a seleção (`pane.read`) / nada.
  [Permitir] [Agora não]". "Agora não" vale até reiniciar ou recarregar.
- Mensagens novas: `plugin-consent` (Go→front, lista pendente) e
  `plugin-allow {name, sha}` (front→Go).

### Ponto de extensão links

- Export do plugin: `links`. Entrada JSON `{"rows":["…","…"]}` (texto de
  linhas, uma runa por coluna como `hints` já monta); saída
  `{"links":[{"row":0,"col":4,"len":9,"url":"https://…"}]}`. Colunas em runas.
- O Go chama `links` com as linhas visíveis do painel **depois que a saída
  sossega** (debounce de 150 ms após um frame com linhas mudadas, em cada
  painel; ~50 µs por chamada, não compensa filtrar por visibilidade), junta os trechos de todos os plugins de
  links (o primeiro carregado ganha em sobreposição; URL/OSC 8 existentes
  ganham dos plugins) e manda ao front `{"t":"plinks","pane":N,"links":[…]}`
  com os trechos da tela atual.
- Prioridade sob o mouse, no clique e nos hints (a mesma nos três lugares:
  `hoverAt` no front, `openAt`/`linkAt` no Go, hints): link OSC 8 > URL solta >
  nome de mídia > trecho de plugin > caminho. Trecho de plugin que se sobrepõe
  a uma URL, a um nome de mídia ou a um caminho existente é descartado; trecho
  de plugin nunca abre com clique simples (só Ctrl+clique).
- Front: trata os trechos como as URLs soltas — sublinha ao passar o mouse,
  mãozinha com Ctrl, Ctrl+clique manda `open-at` com o `url`; menu do botão
  direito "Abrir link"/"Copiar link". Scroll/novo frame invalida os trechos
  até chegar o `plinks` novo.
- Hints (Ctrl+Shift+H): os trechos de plugin entram como `kind:"url"` com o
  `url` do plugin.
- O `url` só pode ser `http`, `https` ou `mailto`; o resto é descartado.

### Ponto de extensão comandos

- Cada `[[commands]]` vira item da paleta "**título** — plugin".
- Export do plugin: `command`. Entrada `{"id":"json","selection":"…"}` —
  `selection` só vai com `pane.read` concedido (sem ela, string vazia).
  Saída `{"copy":"…","toast":"…"}`, ambos opcionais; erro do plugin
  (`pdk.SetError`) vira aviso "fmt: <mensagem>".
- O comando roda numa goroutine; a paleta fecha na hora.

### Plugins do repositório

- `plugins/links/` e `plugins/fmt/`, cada um com `plugin.toml` e `main.go`
  (`//go:build wasip1`), num módulo Go próprio (`plugins/go.mod`) para o
  go-pdk não entrar no módulo do terminal.
- **links**: regras em `[plugin.links]`, chave `rules` = lista de
  `{pattern, url}` (regex Go; `$0`, `$1`… no url). Sem regras, não acha nada.
  Exemplo na doc: Jira, `#N` do GitHub com `repo` configurável, hash de commit.
- **fmt**: comandos `json` (indentado), `jwt` (cabeçalho e payload
  decodificados, sem validar assinatura), `time` (epoch s/ms → data local
  ISO e o contrário), `base64` (decodifica; padrão e URL-safe).
- `make plugins` compila para `plugins/dist/<nome>/`; `make install-plugins`
  copia para a pasta de plugins do usuário. O `.deb` e o tarball **não**
  levam plugins na 7a.

### Docs

`docs/plugins.md`: o que é, onde ficam, manifesto, permissões, consentimento,
os dois pontos de extensão com o JSON de entrada/saída, como compilar um
plugin em Go padrão. README "E também" e CHANGELOG.

## Decisões depois da revisão do documento (chamadas minhas)

- Plugins em toda janela, não só na dona da sessão; consentimento
  compartilhado por arquivo com gravação atômica e fsnotify.
- `[links]` exige `pane.read`, para o manifesto `api = 1` não nascer com uma
  porta para ler a tela sem permissão (importa quando `net` chegar).
- Ordem: OSC 8 > URL > mídia > plugin > caminho; plugin só com Ctrl+clique.
- `min_glazeminal` pela versão base; `dev` aceita tudo.

## Fica para o construtor

- Forma exata dos tipos Go e TS, nomes de mensagens além das citadas.
- Visual da caixa de consentimento (seguir o estilo dos avisos/Sobre).
- Como os testes obtêm um `.wasm` (compilar os exemplos em `TestMain` para um
  temp dir é aceitável; não versionar `.wasm` de 2 MB).
