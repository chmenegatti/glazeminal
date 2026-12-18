# Plugins 7b — painel em iframe isolado

Fase 7 do [PLANO](../../../PLANO.md), segunda parte. A 7a
([design](2026-12-17-plugins-7a-design.md)) entregou runtime WASM (Extism),
manifesto, consentimento, links na saída e comandos na paleta. A 7b dá ao
plugin uma **janela própria**: HTML/JS do plugin num iframe isolado, que só
fala com o terminal por uma API pequena e com permissão.

## Por quê

Na 7a o plugin só devolve trechos sublinhados ou texto copiado com toast.
Qualquer coisa visual (árvore, lista, formulário) precisa de tela. O PLANO
prevê "front opcional em HTML/JS dentro de iframe isolado". Os dois painéis
que validam a API são do dia a dia do Cesar:

1. **Visualizador de JSON/JWT** (estende o `fmt`): resposta de `curl`, log
   JSON, token de API, em árvore.
2. **Snippets** (plugin novo): comandos longos salvos (kubectl, gateway,
   docker), um clique cola no prompt sem Enter.

## Objetivos

- Ponto de extensão `[panel]` no manifesto; permissões novas `ui.panel`,
  `storage` e `pane.write`.
- Arquivos do painel servidos pelo Go com CSP dura; iframe `sandbox` sem
  `allow-same-origin`; navegação do iframe para fora bloqueada no WebKit.
- API do iframe por `postMessage`: `selection`, `storage`, `paste`, `copy`,
  `toast`, `call` (export do WASM), `close`; eventos `open` e `theme`.
- Moldura flutuante (arrasta, redimensiona, ×), como a do player.
- Comando de plugin pode abrir o painel com dados.
- `fmt` com "Ver JSON" e "Ver JWT"; plugin `snippets`.
- `docs/plugins.md` com a API do painel.

## Não objetivos (ficam para depois)

- Rede (`net`), rodar programas (`exec`), arquivos (`fs:`), IA — e o painel
  do Kubernetes que depende deles. Entram depois da 7c/7e (loja + assinatura).
- Painel encaixado como split ou aba; vários painéis do mesmo plugin.
- Instalação pelo GitHub e tela de gerenciamento (7c), SDK/template (7d).

## Anti-objetivos

- Painel que consegue mandar dado para fora (rede, navegação, popup).
- Painel que escreve no terminal sem você estar usando ele.
- Painel que lê a seleção ou o texto sem `pane.read`.
- Painel que trava ou rouba o teclado do terminal.

## Abordagens consideradas

- **A. Iframe isolado com API do terminal** — escolhida pelo Cesar. Plugin
  faz a UI que quiser; `call` reaproveita a lógica Go do WASM. Custo:
  segurança delicada (CSP, sandbox, navegação) e visual por conta do plugin
  (mitigado pelo evento `theme`).
- B. UI declarativa (WASM devolve JSON, terminal desenha). Mais segura e
  uniforme, mas limita o plugin e todo componente novo vira trabalho no
  núcleo; foge do PLANO.
- C. Iframe só JS, sem `call`. Mais simples, mas o plugin fica dividido em
  duas linguagens e o `fmt` não reaproveita o decodificador Go.

## Manifesto

```toml
permissions = ["pane.read", "ui.panel", "storage", "pane.write"]

[panel]
title  = "Snippets"          # título da moldura e item da paleta
entry  = "panel/index.html"  # relativo à pasta do plugin
width  = 420                 # tamanho inicial em px (opcional)
height = 360
```

- `[panel]` exige `ui.panel`; `entry` não sai da pasta do plugin (sem `..`,
  sem caminho absoluto) e precisa existir.
- Permissões conhecidas passam a ser `pane.read`, `ui.panel`, `storage`,
  `pane.write`. Desconhecida continua invalidando o manifesto.
- `storage` e `pane.write` só fazem sentido com `[panel]`; sem painel, o
  manifesto é inválido (evita pedir permissão inútil).
- **Pasta do painel** = o diretório do `entry` (ex.: `panel/`). Só os
  arquivos regulares dentro dela são servidos; o resto da pasta do plugin
  nunca é (arquivo velho deixado por `cp -r` fora de `panel/` não importa).
- O sha do consentimento passa a cobrir `plugin.wasm` + `plugin.toml` +
  arquivos da pasta do painel: trocar o JS do painel pede de novo. Hash:
  sha256 sobre a lista ordenada `caminho\0sha256` de cada arquivo (symlinks
  ignorados). *(decisão minha)*
- **Arquivos lidos uma vez, no load**, junto com o `.wasm`, e servidos da
  memória: o que foi permitido é exatamente o que roda; trocar no disco só
  vale depois de recarregar (e aí pede de novo). Teto de 8 MiB por pasta de
  painel. *(decisão minha)*
- `make install-plugins` passa a apagar a pasta de cada plugin antes de
  copiar.
- Textos da caixa de permissão:
  - `ui.panel`: "mostrar uma janela própria"
  - `storage`: "guardar dados próprios"
  - `pane.write`: **"escrever no terminal (colar comandos)"**, em destaque.

## Como abre

- Plugin com `[panel]` ganha item na paleta **"<title> — <plugin>"** que
  abre o painel vazio.
- Um comando (`command`) pode abrir o painel com dados: a saída ganha o campo
  opcional `"panel": <qualquer JSON>`. O host abre (ou traz para frente) o
  painel e entrega os dados no evento `open`. Só para plugin com `[panel]`
  e `ui.panel`; senão o campo é ignorado.
- Painel já aberto: o `open` novo chega ao mesmo iframe (sem recarregar).
- Fecha pelo ×, pela API `close()` ou, se o plugin não tratar, por Esc com o
  foco no painel (o script da API faz isso por padrão).
- Um painel por plugin; painéis de plugins diferentes convivem.
- Posição e tamanho lembrados por plugin (estado da UI, como o player).
- Recarregar plugins ou tirar a permissão fecha o painel do plugin.

## Isolamento

- **Rota própria, fora do token mestre** *(decisão minha)*: o JS do plugin lê
  a própria URL, então ela não pode conter o token que protege a ponte. Cada
  plugin carregado ganha um token aleatório próprio (128 bits, novo a cada
  carga) e a rota é `/p/<token-do-plugin>/<caminho>`, tratada antes do
  `checkToken` mestre. Serve só os arquivos da pasta do painel guardados em
  memória (sem `..`, sem listar). Token desconhecido, plugin pendente, negado
  ou quebrado: 404. Um painel não consegue chegar à ponte, à mídia nem ao
  painel de outro plugin (não conhece os tokens).
- **Cabeçalhos** em toda resposta dessa rota:
  - `Content-Security-Policy: default-src 'none'; script-src <base>;
    style-src <base> 'unsafe-inline'; img-src <base> data:; font-src <base>;
    connect-src 'none'; form-action 'none'; frame-src 'none';
    base-uri 'none'` (`<base>` = URL absoluta `/p/<token-do-plugin>/`).
  - `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`.
- **Iframe** `sandbox="allow-scripts"` (sem `allow-same-origin`,
  `allow-popups`, `allow-top-navigation`, `allow-forms`, `allow-modals`):
  origem opaca, sem acesso à página do terminal, sem `alert`.
- **Navegação**: o iframe pode navegar a si mesmo para fora (vazamento por
  URL). O Go liga o sinal `decide-policy` do WebKitGTK na webview (purego,
  como o Glaze já faz) e confere **toda** navegação de subframe, inclusive
  redirecionamentos. *(decisão minha)* Em ordem de preferência:
  1. Se o WebKit disser qual frame navega (nome do frame; o iframe do
     plugin tem `name="glz-plugin-<nome>"`): frame de plugin só navega
     dentro de `/p/<token-dele>/`; os outros subframes ficam como hoje.
  2. Se não disser: todo subframe só navega para o próprio servidor ou para
     a lista de hosts que o vídeo do YouTube precisa (levantada no spike).
     Aceitável porque nenhum desses hosts é do autor do plugin e os
     redirecionamentos também passam pela guarda.

  Primeira tarefa do plano é um spike no Glaze real. Passa se (1) ou (2)
  funcionar **e** o vídeo do YouTube seguir tocando. Não passa (para e volta
  ao Cesar) se não der para recusar navegação de subframe ou se a lista do
  vídeo precisar de domínio que aceite redirecionamento aberto sem a guarda
  conferir.
- WebRTC desligado na webview (confirmar o padrão do WebKitGTK; ligar a
  configuração `enable-webrtc = false` se precisar).
- No `webrun` (Chrome, só desenvolvimento) não há guarda de navegação.

## API do painel

A rota serve `glz.js` como arquivo virtual da própria pasta do plugin
(`/p/<token-do-plugin>/glz.js`, ganha de um arquivo real com esse nome),
porque o `script-src` só permite essa pasta. O HTML do plugin inclui
`<script src="glz.js"></script>`, que expõe `window.glz`:

| Chamada | Permissão | Retorno |
|---|---|---|
| `glz.selection()` | `pane.read` | texto selecionado no painel em foco (`""` se nada) |
| `glz.storage.get(chave)` | `storage` | valor JSON ou `null` |
| `glz.storage.set(chave, valor)` | `storage` | — (valor `null` apaga) |
| `glz.storage.keys()` | `storage` | lista de chaves |
| `glz.paste(texto)` | `pane.write` | — |
| `glz.copy(texto)` | nenhuma | — |
| `glz.toast(texto)` | nenhuma | — |
| `glz.call(export, entrada)` | nenhuma além do plugin rodar | saída do export (string) |
| `glz.close()` | nenhuma | — |
| `glz.on('open', fn)` | — | `fn(dados)` a cada abertura |
| `glz.on('theme', fn)` | — | `fn({bg, fg, accent, font, fontSize})` ao abrir e ao trocar tema |
| `glz.on('storage', fn)` | `storage` | `fn(chaves)` quando outra janela muda os dados |

- Tudo é `Promise`; erro vira rejeição com mensagem em português
  ("sem permissão: pane.write").
- `glz.js` também aplica o tema em variáveis CSS (`--glz-bg`, `--glz-fg`,
  `--glz-accent`, `--glz-font`, `--glz-font-size`) no `:root`.
- **Protocolo**: `postMessage` com `{id, op, args}` → `{id, ok, value|error}`.
  O host só aceita mensagens cujo `source` é o `contentWindow` do iframe
  daquele plugin (origem é `"null"`, não serve para conferir), e responde só
  para ele.
- O front não decide permissão: repassa ao Go
  (`{t:"plugin-api", name, id, op, args}`), que confere o manifesto + grant
  e responde (`{t:"plugin-api-res", name, id, ok, value|error}`).
- **Limites**: mensagem até 1 MiB (maior é recusada); `storage` até 1 MiB no
  total por plugin; `call` com o prazo de comando (2 s) e as regras de
  plugin quebrado da 7a; `toast` cortado em 300 caracteres, `copy` em 1 MiB.
- **`paste`**:
  - só aceito com o painel em foco no momento (o host confere
    `document.activeElement === iframe`); fora disso, erro "painel sem foco";
  - vai ao painel do terminal que estava em foco antes de o painel do plugin
    ganhar o foco;
  - passa pelo mesmo caminho do Colar (`input.EncodePaste`, respeita
    bracketed paste), sem `\r`/`\n` no fim; caracteres de controle exceto
    `\t` e `\n` removidos;
  - depois de colar, o foco volta ao terminal.
- **`selection`**: a seleção do painel do terminal em foco (o mesmo
  `SelectionText` da 7a).
- **`call`**: chama qualquer export do WASM exceto `links` e `command`,
  entrada e saída como string.

## Dados guardados

`$XDG_DATA_HOME/glazeminal/plugin-data/<nome>.json`, objeto
`{chave: valor}`. Sobrevive a atualizar o plugin; apagar fica para a tela de
gerenciamento (7c).

Várias janelas (um processo cada) usam o mesmo arquivo *(decisão minha)*:
- `set` relê o arquivo, troca só aquela chave e grava atômico (temp +
  rename), como o `plugins.json` da 7a: chaves diferentes nunca se apagam;
  a mesma chave, a última gravação vence.
- O Go observa o arquivo (fsnotify, como o `Watch` dos grants) e manda o
  evento `glz.on('storage', fn)` com as chaves que mudaram por fora, para o
  painel recarregar a lista.
- Por isso o snippets guarda **uma chave por snippet** (`s:<id>`), não um
  array numa chave só.

## Moldura

- Flutuante sobre o terminal, como o player: barra com título e ×, arrastar
  pela barra, redimensionar pelo canto, mínimo 240×160, não sai da janela.
- Foco: clicar no iframe dá foco a ele (teclado vai para o painel); clicar
  no terminal devolve. Nenhum atalho do terminal é engolido com o painel
  fora de foco.
- Tema da moldura segue o terminal.

## Plugins do repositório

### fmt

- Permissões viram `["pane.read", "ui.panel"]`; `[panel] title = "JSON"`.
- Comandos novos **Ver JSON** e **Ver JWT**: o WASM valida e devolve
  `{"panel": {"kind": "json"|"jwt", ...}}`. JWT decodificado no Go (header,
  payload, `exp`/`iat`/`nbf` como data local).
- Painel: árvore recolhível, busca que filtra chaves e valores, clique numa
  chave copia o caminho (`.items[3].name`), clique no valor copia o valor.
  Seleção inválida: toast de erro, painel não abre.

### snippets

- Permissões `["pane.read", "ui.panel", "storage", "pane.write"]`.
- Comandos: **Snippets** (abre) e **Salvar seleção como snippet** (abre com
  a seleção num formulário de novo snippet).
- Painel: lista com busca (nome, comando, tags); Enter ou clique cola no
  prompt; editar e apagar; snippet = `{name, cmd, tags[]}` em
  `storage`, uma chave `s:<id>` por snippet; a lista recarrega no evento
  `storage`.
- WASM mínimo (só `command`), JS faz o resto.

## Testes que importam

- Rota: `..`, symlink, arquivo fora da pasta do painel, token de outro
  plugin ou velho, plugin pendente/negado → 404; arquivo trocado no disco
  depois do load não muda o servido; CSP e `nosniff` presentes; `glz.js`
  servido; a URL do painel não contém o token mestre.
- Manifesto: `[panel]` sem `ui.panel`, `entry` fora da pasta, `storage` sem
  painel → inválido; sha muda quando muda um arquivo do painel.
- API no Go: cada op sem a permissão → erro; limites de tamanho;
  `storage` atômico e com teto; duas gravações de chaves diferentes por
  processos diferentes mantêm as duas; evento `storage` chega.
- Front: mensagem de outro `source` ignorada; `paste` sem foco recusado;
  painel fecha ao recarregar plugins.
- Navegação: spike no Glaze real (subframe para fora recusado; vídeo do
  YouTube continua tocando).

## Fica com o construtor

- Extrair a moldura do player para um componente comum ou fazer uma nova.
- Formato exato do estado de posição/tamanho.
- Visual interno dos dois painéis (seguindo o tema).
