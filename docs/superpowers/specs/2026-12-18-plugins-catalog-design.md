# Plugins 7c — catálogo embutido e ferramentas de dev

Fase 7 do [PLANO](../../../PLANO.md), terceira parte. A 7a deu runtime WASM,
manifesto, consentimento, links e comandos; a 7b deu o painel em iframe
isolado com a API `glz`. A 7c põe **uma coleção de plugins dentro do
Glazeminal**, instaláveis e desinstaláveis pela paleta, e enche essa coleção
com ~30 ferramentas de dev no estilo DevToys / IT-Tools, com destaque para um
**jq embutido**.

## Por quê

O Cesar quer facilitar o manuseio de JSON (e de texto técnico em geral) sem
sair do terminal: selecionar a saída de um `curl` ou de um log e filtrar,
converter, decodificar, comparar ali mesmo. Hoje cada plugin precisa de
`make install-plugins`; quem instala pelo `.deb` não tem plugin nenhum. O
catálogo resolve as duas coisas: os plugins vêm no pacote e a paleta instala.

## Objetivos

- **Plugin só de painel**: `plugin.toml` + pasta do painel, sem
  `plugin.wasm`. Fica leve (KB) e não sobe instância Extism.
- **Catálogo embutido no binário**: os plugins de `plugins/` vão para dentro
  do executável no build. Funciona igual no `.deb`, no tarball e no `make`.
- **Paleta**: "Instalar plugin: …", "Desinstalar plugin: …" e "Atualizar
  plugin: …".
- **Plugin `jq`**: filtros jq de verdade (gojq) sobre a seleção, com saída
  colorida no estilo do jq.
- **30 plugins de ferramentas** (lista abaixo), mais `links`, `fmt` e
  `snippets` no catálogo.
- `docs/plugins.md` com o catálogo e o plugin só de painel.

## Não objetivos

- Instalar do GitHub ou de URL, loja, assinatura (fica para depois).
- Permissões novas (rede, arquivos, rodar comandos). Nada aqui pede mais que
  `pane.read`, `ui.panel`, `storage`, `pane.write`.
- Tela de gerenciamento própria: a paleta basta.
- Atualizar plugin sozinho.

## Antiobjetivos

- Binário inchado: o catálogo inteiro não pode somar mais de ~8 MB ao
  executável.
- Plugin do catálogo com rede ou dado saindo da máquina: hash de senha, JWT,
  certificado ficam todos locais.
- Desinstalar apagar plugin que o usuário escreveu.

## Abordagens consideradas

1. **Plugins só de painel + catálogo embutido** (escolhida). A maioria das
   ferramentas é JS puro no painel; `.wasm` só onde Go faz falta (jq).
   Catálogo pequeno o bastante para ir dentro do binário.
2. **30 plugins `.wasm` em Go padrão**. Cada `.wasm` tem ~3,4 MB (runtime Go
   inteiro): ~100 MB instalados, `.deb` de ~30 MB. Descartada pelo peso.
3. **Um plugin `devtools` único**. Leve, mas instalar/desinstalar vira
   ligar/desligar dentro dele; não é o catálogo pedido. Descartada.

## Desenho

### Plugin só de painel

- `plugin.wasm` passa a ser opcional **só** quando o manifesto não tem
  `[links]` nem `[[commands]]` (essas precisam de exports). Com `[links]` ou
  comandos e sem `.wasm`: erro "falta o plugin.wasm", como hoje.
- Sem `.wasm`, o Manager não sobe runtime; `glz.call` responde
  "plugin sem wasm".
- O consentimento continua pelo sha de `plugin.toml` + arquivos do painel
  (sem o `.wasm`, que não existe).
- O item da paleta é o do painel, que já existe: "**título** — **plugin**".
  O painel lê a seleção ao abrir com `glz.selection()` (precisa de
  `pane.read`) e já chega preenchido; sem seleção, chega vazio para colar.

### Manifesto

- Campo novo opcional `category` (texto, ex. "JSON e dados"). Serve só para
  o rótulo da paleta e para a doc. Versões antigas ignoram.
- `description` vira o texto que aparece no item de instalar; deve ser curta
  (até ~60 caracteres) e em português.

### Catálogo no build

- Fonte continua em `plugins/<nome>/`. Plugin com `main.go` compila para
  `plugin.wasm` (wasip1, Go padrão, como hoje); sem `main.go` é só de
  painel.
- `plugins/_kit/` guarda CSS e JS comuns aos painéis (tema, botões, caixa
  de resultado com copiar/colar, leitura da seleção). O build copia o kit
  para dentro de cada painel; no plugin instalado ele é um arquivo como
  outro qualquer (e entra no sha).
- `make plugins` monta `internal/catalog/dist/<nome>/`; o pacote
  `internal/catalog` embute `dist` com `//go:embed all:dist`. O `.wasm` vai
  **comprimido** (gzip) para caber no limite de tamanho; descomprime ao
  instalar. Sem `dist` montado (ex. `go test ./...` limpo), o catálogo fica
  vazio e nada quebra.
- `make build` depende de `make plugins`. `make install-plugins` continua
  existindo para desenvolvimento.
- `PLUGINS` no Makefile passa a ser a lista de pastas de `plugins/` (menos
  `_kit`, `dist` e `testplug`).

### Paleta

Itens planos, como os temas:

- **"Instalar plugin: <nome> — <descrição>"** para cada plugin do catálogo
  que não está na pasta de plugins.
- **"Desinstalar plugin: <nome>"** para cada plugin instalado **com a
  marca do catálogo**: o arquivo `.catalog` na pasta do plugin, escrito ao
  instalar (pela paleta ou pelo `make install-plugins`). Plugin sem a marca
  não aparece, mesmo com nome igual a um do catálogo (`hash`, `diff`…):
  assim nunca se apaga plugin escrito pelo usuário. Ele se remove à mão.
- **"Atualizar plugin: <nome> (<versão instalada> → <versão do
  catálogo>)"** quando o instalado tem a marca e a versão do catálogo é
  **mais nova** (semver, `update.ParseVersion`). Versão igual ou mais velha
  no catálogo (binário antigo, plugin de desenvolvimento): nada aparece.
- Nome do catálogo já ocupado por plugin sem a marca: o item de instalar
  não aparece (a pasta é do usuário).

Comportamento:

- **Instalar**: escreve numa pasta temporária ao lado
  (`<dir>/.<nome>.tmp`) e renomeia para `<dir>/<nome>` (atômico). Recarrega;
  a caixa de permissão de sempre aparece. Toast "Plugin <nome> instalado".
- **Atualizar**: igual a instalar, trocando a pasta inteira (o arquivo velho
  do painel não fica). Como o sha muda, a caixa de permissão volta: é o
  momento de ver se as permissões mudaram.
- **Desinstalar**: apaga `<dir>/<nome>` e a permissão gravada dele. **Os
  dados do plugin (`plugin-data/<nome>.json`) ficam**: reinstalar o
  `snippets` traz os snippets de volta. Toast "Plugin <nome> desinstalado".
- Outra janela aberta percebe pela vigia da pasta, que já existe.
- Instalação limpa não instala nada sozinha: o usuário escolhe.

### Plugin `jq`

- `.wasm` com [gojq](https://github.com/itchyny/gojq) (MIT). Export
  `run`: entrada `{filter, input, raw, compact, slurp}`; saída
  `{ok, out}` ou `{ok:false, error}`. Mensagem de erro do gojq em inglês
  passa como veio, com prefixo "filtro: " ou "entrada: ".
- Painel: campo de filtro no topo (padrão `.`), entrada (seleção ao abrir,
  editável), saída embaixo. Atualiza enquanto digita (com espera curta).
- Saída **colorida no estilo do jq**: indentação de 2 espaços; chaves, textos,
  números, `true`/`false` e `null` cada um com sua cor, tiradas do tema do
  terminal (ANSI) para combinar com ele.
- Para isso o evento `theme` da API `glz` ganha `ansi` (as 16 cores do
  tema), e o `glz.js` aplica as variáveis `--glz-ansi-0` … `--glz-ansi-15`.
  Mudança compatível (campo novo), documentada em `docs/plugins.md`, e entra
  na parte 1: o `_kit` e os outros painéis usam também.
- Opções: `-r` (texto cru), `-c` (compacto), `-s` (várias entradas viram
  uma lista). Entrada com vários JSON seguidos (log JSON por linha) funciona
  como no jq.
- Botões: copiar resultado, colar no prompt, copiar o comando `jq`
  equivalente (`jq -r '.items[].name'`).
- Filtros usados ficam no `storage` (últimos 20), com ↑/↓ no campo.
- Limite: entrada até 1 MiB (limite de mensagem da 7b); tempo pelo
  `CommandTimeout` de hoje.
- O `fmt` ganha, no painel "Ver JSON", um botão "Abrir no jq" se o `jq`
  estiver instalado? **Não**: plugins não sabem uns dos outros. Fica só o
  caminho `.a.b` copiado ao clicar, que já existe e serve de filtro.

### Os 30 plugins

Todos só de painel, menos o `jq`. Cada um com `pane.read` + `ui.panel`; quem
cola no prompt pede também `pane.write`. Nome da pasta em kebab-case.

**JSON e dados**
1. `jq` — filtros jq sobre JSON (acima).
2. `yaml-json` — YAML ↔ JSON, nos dois sentidos.
3. `csv-table` — CSV/TSV em tabela, com ordenação por coluna; copiar como
   JSON ou Markdown.
4. `toml-json` — TOML ↔ JSON.
5. `xml-fmt` — formata e valida XML.
6. `json-go` — JSON → struct Go com tags `json`.
7. `json-ts` — JSON → tipo TypeScript.

**Codificação**
8. `base64` — codifica e decodifica (texto e base64url).
9. `url-encode` — codifica/decodifica URL e mostra as partes de uma URL
   (esquema, host, caminho, parâmetros).
10. `html-entities` — codifica/decodifica entidades HTML.
11. `hex` — texto ↔ hex (e dump em colunas).
12. `jwt` — decodifica e confere assinatura HS256/384/512 com o segredo
    digitado (o segredo não é guardado).
13. `text-binary` — texto ↔ binário.

**Gerar**
14. `uuid` — UUID v4 e v7, ULID; vários de uma vez.
15. `password` — senha com tamanho e classes de caractere; frase-senha.
16. `hash` — MD5, SHA-1, SHA-256, SHA-512 (e HMAC) do texto.
17. `lorem` — lorem ipsum em parágrafos, frases ou palavras.
18. `now` — agora em epoch (s/ms), ISO 8601, RFC 2822, UTC e local.

**Analisar**
19. `regex` — testa expressão com destaque dos casamentos e dos grupos
    (sintaxe JS; aviso de que difere do RE2 do Go em detalhes).
20. `cron` — explica expressão cron em português e mostra as próximas 5
    execuções.
21. `cidr` — rede, máscara, broadcast, primeiro/último host, quantidade;
    IPv4 e IPv6.
22. `chmod` — octal ↔ `rwx`, com caixas de marcar.
23. `http-status` — código HTTP → nome e significado (tabela embutida).
24. `semver` — compara versões e testa faixa (`^1.2`, `~1.2.3`, `>=1 <2`).

**Texto**
25. `diff` — compara dois textos por linha, com destaque.
26. `case` — camelCase, snake_case, kebab-case, PascalCase, CONSTANTE, Título.
27. `count` — caracteres, palavras, linhas, bytes UTF-8.
28. `lines` — ordenar, tirar repetidas, inverter, embaralhar, tirar linhas
    vazias.

**Outros**
29. `color` — hex ↔ rgb ↔ hsl, com amostra.
30. `base-conv` — números em binário, octal, decimal e hex.

`links`, `fmt` e `snippets` entram no catálogo como estão (o `fmt` continua
com os comandos rápidos de JSON/JWT/timestamp/base64; os plugins `base64` e
`jwt` são as versões em painel, mais completas).

### Bibliotecas de terceiros

- Go: `gojq` (MIT) só no `.wasm` do `jq`.
- JS: `js-yaml` (MIT) no `yaml-json`; `smol-toml` (BSD-3) no `toml-json`.
  Copiadas para dentro do painel, com o aviso de licença no topo do arquivo.
  Nada de CDN (a CSP nem deixa).
- O resto (diff, cron, CIDR, MD5, semver, UUID v7, ULID…) é código nosso,
  pequeno e testado. SHA vem do `crypto.subtle` se o WebKit o der na origem
  opaca do iframe; se não der, código nosso.

### Testes

- Go: manifesto sem `.wasm` (válido só de painel; inválido com
  links/comandos); Manager com plugin só de painel (sem runtime, `call`
  recusado); pacote `catalog` (listar, instalar atômico, atualizar,
  desinstalar mantendo dados, recusar nome fora do catálogo, ignorar pasta sem a marca `.catalog`, atualizar só para versão mais nova, `.wasm.gz`
  descomprimido), com `fstest.MapFS`; export `run` do jq (filtros, `-r`,
  `-c`, `-s`, vários JSON seguidos, erro de filtro).
- UI: itens da paleta (instalar/desinstalar/atualizar aparecem certos);
  lógica pura de cada plugin em vitest, no estilo de `fmtpanel.test.ts` e
  `snippetspanel.test.ts` (o JS do plugin carregado com `new Function`).
- Teste manual na janela real: instalar, usar, atualizar, desinstalar,
  reinstalar `snippets` com os dados de volta.

### Entrega em partes

É grande; o plano sai em três partes, cada uma mergeável:

1. **Mecanismo + jq**: plugin só de painel, `_kit`, catálogo embutido,
   paleta instalar/desinstalar/atualizar, `links`/`fmt`/`snippets` no
   catálogo, plugin `jq`, docs.
2. **JSON e dados, codificação, gerar** (itens 2–18).
3. **Analisar, texto, outros** (itens 19–30).

## Decisões minhas (o Cesar pode mudar)

- Itens planos na paleta, sem tela de catálogo.
- "Desinstalar" e "Atualizar" só com a marca `.catalog`; atualizar só para versão mais nova.
- Evento `theme` com as 16 cores ANSI.
- Dados do plugin sobrevivem à desinstalação.
- Sem atualização automática; item "Atualizar plugin" na paleta.
- `.wasm` comprimido dentro do binário.
- `base64` e `jwt` duplicam parte do `fmt` de propósito (rápido × completo).
- Regex na sintaxe do JS.

## Fica com quem constrói

- Visual de cada painel (seguindo o `_kit` e o tema).
- Cores exatas do jq a partir das ANSI do tema.
- Estrutura interna do `_kit`, desde que cada painel continue autocontido
  depois de instalado.
- Ordem dos plugins dentro de cada parte.
