# Mini-player de rádio e música — plano de implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Mini-player flutuante (modelo C) que toca rádios do Radio Browser e pastas de música, com espectro, "tocando agora", favoritas, `glz play`/`glz radio` e controle pelas teclas de mídia e pelo GNOME (MPRIS).

**Architecture:** O som toca na página (`<audio>` + Web Audio para o espectro); o Go guarda o estado do player (fonte, fila, favoritas), busca no Radio Browser, repassa o fluxo da rádio pela ponte local (mesma origem, ICY removido e lido) e fala MPRIS no D-Bus. A tela recebe um retrato completo do player a cada mudança (`{t:"player"}`) e devolve comandos e o estado real do áudio.

**Tech Stack:** Go 1.27 (net/http, godbus/dbus/v5 + `prop`/`introspect`, já no go.mod), TypeScript + Vite + vitest (happy-dom), WebKitGTK/GStreamer.

**Spec:** `docs/superpowers/specs/2026-12-16-player-radio-design.md`

## Global Constraints

- Nenhuma dependência nova em Go nem no front.
- Visual próprio, inspirado nos anos 90: **nada** de nome, logo, cores ou skin do Winamp. Rótulo da alça: `GLAZEMINAL FM`.
- Textos (pt-BR, exatos):
  - erro de rádio: `Rádio fora do ar`
  - erro de arquivo: `Não foi possível tocar este arquivo.`
  - busca sem rede/catálogo: `Sem conexão com o catálogo de rádios.`
  - busca vazia: `Nenhuma rádio encontrada.` · buscando: `Buscando…` · rádio no visor: `AO VIVO`
  - `glz`: `glz: nenhuma música em <pasta>`, `glz: não é uma música: <caminho>` (argumento como digitado); uso: `uso: glz show <arquivo|pasta> | glz play <pasta|arquivo> | glz radio [termo]`
  - menu ≡ e paleta: `Player`; ajuda: `Mostrar ou esconder o player`
- Extensões de música: `mp3 ogg oga opus flac m4a aac wav` (sem diferenciar maiúsculas).
- Atalho: ação `player`, padrão `ctrl+shift+m` (livre na tabela atual de `internal/config/config.go`).
- Radio Browser: User-Agent `Glazeminal/<versão>`; busca até 50, `hidebroken=true`, ordem por `clickcount` decrescente; busca vazia = mais ouvidas do Brasil (`countrycode=BR`); clique avisado em `/json/url/<uuid>`.
- Tabela de gêneros pt→en (busca e exibição; exibição mostra pt com o original entre parênteses quando diferem): `notícias→news, clássica→classical, eletrônica→electronic, esportes→sports, falada→talk, religiosa→religious, infantil→kids, sertanejo→sertanejo, gospel→gospel, rock→rock, jazz→jazz, pop→pop, samba→samba, mpb→mpb, forró→forro, pagode→pagode, funk→funk, reggae→reggae, blues→blues, country→country, lofi→lofi, ambiente→ambient, anos 80→80s, anos 90→90s, dance→dance, hip hop→hip hop, metal→metal, latina→latin, instrumental→instrumental, educativa→educational`.
- País: nome pt-BR por código ISO 3166-1 alfa-2 (tabela completa embutida), com o código junto: `Brasil (BR)`.
- Repasse recusa loopback, privado (RFC 1918, fc00::/7), link-local e não especificado — checado na hora de discar (vale para redirecionamentos e DNS).
- Estado em `<state.Dir()>/player.json`; volume padrão `0.8`; repetir: `off|all|one`.
- MPRIS: nome `org.mpris.MediaPlayer2.glazeminal.instance<pid>`; Identity `Glazeminal`; DesktopEntry `glazeminal`; CanQuit/CanRaise `false`; registrado só com algo carregado.
- Commits sem coautor; Conventional Commits.

### Protocolo da tela (fixo para todas as tarefas)

Go → tela, retrato completo a cada mudança:

```ts
{ t: 'player', visible: boolean, focusSearch: boolean, query: string,
  source: 'radio' | 'folder' | '', status: 'stopped' | 'loading' | 'playing' | 'paused' | 'error',
  error: string, play: number,            // play muda ⇒ a tela carrega url e toca
  url: string, analyse: boolean,          // url relativa (radio/<id>, music/<id>/<n>) ou absoluta (HLS); analyse=false em HLS
  title: string, sub: string, live: boolean,
  station: Station | null, tracks: { name: string }[], index: number,
  results: Station[], searching: boolean, searchError: string, favorites: Station[],
  ui: { volume: number, x: number | null, y: number | null, collapsed: boolean, drawer: boolean, shuffle: boolean, repeat: 'off' | 'all' | 'one' } }
// Station = { uuid, name, country, countryCode, codec, bitrate, favicon, tags: string[], hls, fav }
```

Go → tela, comando do MPRIS: `{ t: 'player-cmd', cmd: 'play' | 'pause' | 'toggle' | 'volume', value?: number }`.

Tela → Go (`bridge.ClientMsg`): `player-toggle`, `player-close`, `player-search {text}`, `player-play {text: uuid}`, `player-track {n}`, `player-fav {text: uuid}`, `player-next`, `player-prev`, `player-stop`, `player-status {text: 'playing'|'paused'|'ended'|'error', player: {position, duration}}`, `player-ui {player: {volume?, x?, y?, collapsed?, drawer?, shuffle?, repeat?}}`. `ClientMsg` ganha `Player *PlayerMsg \`json:"player,omitempty"\`` com campos ponteiro (`Volume, X, Y, Position, Duration *float64; Collapsed, Drawer, Shuffle *bool; Repeat *string`).

Regras da tela: `status==='stopped'` ⇒ pausa e tira o `src`; `play` diferente do último ⇒ `src=url`, `play()`; ▶/⏸ agem no `<audio>` e só informam (`player-status`); ⏹ ⏮ ⏭ e escolher item vão ao Go.

## Review Focus

1. `glz play` digitado no terminal precisa tocar sem clique na página (política de autoplay do WebKitGTK); conferir na janela real, não só no webrun.
2. Rádio cujo URL redireciona para `127.0.0.1`/rede privada, ou cujo nome resolve para lá: recusada (teste na Tarefa 2).
3. Metadados ICY partidos entre leituras, título com `';` dentro e título em Latin-1: visor legível e áudio sem bytes de metadado (testes na Tarefa 2).
4. Duas janelas mexendo nas favoritas: nenhuma apaga a da outra (teste na Tarefa 4).
5. Sem rede ou Radio Browser fora: a busca mostra `Sem conexão com o catálogo de rádios.` em até 10 s e as favoritas continuam tocando (testes nas Tarefas 1 e 4).

---

### Task 1: Catálogo do Radio Browser (`internal/radio`)

**Files:**
- Create: `internal/radio/catalog.go`, `internal/radio/names.go` (tabelas de país e gêneros), `internal/radio/catalog_test.go`

**Interfaces:**
- Produces:
  - `type Station struct { UUID, Name, URL, Country, CountryCode, Codec, Favicon string; Bitrate int; Tags []string; HLS bool; Clicks int }` com tags JSON `uuid,name,url,country,countryCode,codec,favicon,bitrate,tags,hls` (`Clicks` fora do JSON; `URL` vai no JSON só para guardar favoritas — a tela não usa).
  - `type Catalog struct { Base string; HTTP *http.Client; UA string }` — `Base` vazio = descobrir servidor.
  - `func (c *Catalog) Search(ctx context.Context, q string) ([]Station, error)`
  - `func (c *Catalog) Click(ctx context.Context, uuid string)` (erro ignorado)
  - `func CountryName(code string) string` (`"BR"` → `"Brasil"`; desconhecido → o código)
  - `func TagsPT(tags []string) []string` (`"news"` → `"notícias (news)"`; sem tradução → igual)

- [ ] **Step 1: Testes** (servidor `httptest` falso com o JSON do Radio Browser: `stationuuid,name,url,url_resolved,countrycode,codec,bitrate,favicon,tags,hls,clickcount`)
  - `TestSearchMergesNameAndTag`: `Search("notícias")` faz duas chamadas, `name=notícias` e `tag=news` (ambas com `limit=50&hidebroken=true&order=clickcount&reverse=true`); resultado sem uuid repetido, ordenado por `clickcount` desc, no máximo 50; `URL` vem de `url_resolved` (cai para `url` se vazio); `Country == "Brasil"`, `CountryCode == "BR"` (a tela mostra `Brasil (BR)`); `Tags` traduzidas por `TagsPT`; `HLS` de `hls==1`.
  - `TestSearchEmptyIsPopularBrazil`: `Search("")` chama `countrycode=BR` (uma chamada).
  - `TestSearchSendsUserAgent`: cabeçalho `User-Agent == c.UA`.
  - `TestSearchTimeout`: servidor que não responde → erro em até 10 s (use `HTTP` com timeout próprio do Catalog; padrão 10 s quando `HTTP` é nil).
  - `TestCountryAndTags`: `CountryName("PT") == "Portugal"`, `CountryName("XX") == "XX"`; `TagsPT([]string{"news","rock","weird"}) == []string{"notícias (news)","rock","weird"}`.
- [ ] **Step 2:** `go test ./internal/radio/` → FAIL (pacote não existe).
- [ ] **Step 3:** Implementar. Descoberta (quando `Base==""`): `net.DefaultResolver.LookupIPAddr("all.api.radio-browser.info")`, `LookupAddr` de um IP ao acaso → `https://<nome sem ponto final>`; falhando, `https://de1.api.radio-browser.info`; guardar o escolhido no Catalog (com mutex). `names.go`: mapa completo ISO alfa-2 → nome pt-BR e a tabela de gêneros das Global Constraints (pt→en para a busca, en→pt para exibir).
- [ ] **Step 4:** `go test -race ./internal/radio/` → PASS.
- [ ] **Step 5:** `git add internal/radio && git commit -m "feat(radio): busca no Radio Browser com país e gêneros em português"`

### Task 2: Repasse do fluxo (`internal/radio`)

**Files:**
- Create: `internal/radio/relay.go`, `internal/radio/icy.go`, `internal/radio/guard.go`, `internal/radio/relay_test.go`, `internal/radio/icy_test.go`

**Interfaces:**
- Consumes: `Station` (Task 1).
- Produces:
  - `type Relay struct { HTTP *http.Client; UA string; OnTitle func(title string); AllowPrivate bool }` — `HTTP` nil ⇒ cliente com o discador guardado (sem timeout total; 10 s para conectar e para os cabeçalhos).
  - `func (r *Relay) Set(st Station) string` (id aleatório `rand.Text()`; troca invalida o anterior e fecha a conexão aberta), `func (r *Relay) Clear()`, `ServeHTTP` em `/<id>` (id errado → 404).
  - `func NewICYReader(r io.Reader, metaint int, onTitle func(string)) io.Reader`
  - `func guardedDialer(allowPrivate bool) *net.Dialer` (usa `Control` para checar o IP já resolvido)

- [ ] **Step 1: Testes**
  - `TestICYStripsMetadata`: fluxo com `metaint=16`, áudio `0..47` e blocos de metadados `StreamTitle='Artista - Música';` entre eles; lendo com um leitor que devolve 1 byte por vez (`iotest.OneByteReader`), a saída é exatamente o áudio e `onTitle` recebe `Artista - Música` uma vez (título repetido não repete o aviso).
  - `TestICYTitleWithQuoteAndLatin1`: `StreamTitle='Rock 'n' Roll';StreamUrl='';` → `Rock 'n' Roll`; título em bytes Latin-1 (`"Canção"` em ISO-8859-1) → `Canção`.
  - `TestRelayServesAudioAndTitle`: servidor falso com `icy-metaint: 16` que confere `Icy-MetaData: 1`; GET `/<id>` devolve só o áudio, `Content-Type` da rádio, `Cache-Control: no-store`; `OnTitle` chamado. (`AllowPrivate: true` porque o httptest é loopback.)
  - `TestRelayResolvesPLSAndM3U`: estação com URL `.pls` (`File1=<fluxo>`) e outra `.m3u` (primeira linha sem `#`) tocam o fluxo de verdade; profundidade máxima 3.
  - `TestRelayUnknownIDAndSwitch`: id desconhecido → 404; depois de `Set(outra)`, o id antigo → 404.
  - `TestRelayRefusesPrivate`: `AllowPrivate: false`, estação em `http://127.0.0.1:<porta>/` → resposta 502 e nenhuma conexão chega ao servidor falso.
  - `TestGuardedDialer`: `guardedDialer(false).DialContext` recusa `127.0.0.1`, `10.0.0.1`, `192.168.1.1`, `169.254.1.1`, `[::1]`, `[fc00::1]`, `0.0.0.0`. (Redirecionamentos e DNS passam pelo mesmo discador, então ficam cobertos.)
- [ ] **Step 2:** `go test ./internal/radio/ -run 'ICY|Relay'` → FAIL.
- [ ] **Step 3:** Implementar. Sem `icy-metaint` na resposta, repassar como veio. Erro de conexão/estado ≠ 2xx → 502 com `Rádio fora do ar`. Título: se não for UTF-8 válido, decodificar como Latin-1.
- [ ] **Step 4:** `go test -race ./internal/radio/` → PASS.
- [ ] **Step 5:** `git add internal/radio && git commit -m "feat(radio): repasse do fluxo com ICY e sem acesso à rede local"`

### Task 3: MPRIS (`internal/mpris`)

**Files:**
- Create: `internal/mpris/mpris.go`, `internal/mpris/mpris_test.go`
- Modify: `internal/notify/notify.go` (exportar `SessionAddress()`; `Send` passa a usá-la)

**Interfaces:**
- Produces:
  - `type Controller interface { Play(); Pause(); PlayPause(); Stop(); Next(); Previous(); SetVolume(v float64) }`
  - `type State struct { Status string /* Playing|Paused|Stopped */; Title, Artist, ArtURL string; Track int; Volume float64; CanNext, CanPrev bool; Length time.Duration /* 0 = ao vivo */ }`
  - `func Start(addr string, c Controller) (*Server, error)` — conecta em `addr`, exporta `/org/mpris/MediaPlayer2` (interfaces `org.mpris.MediaPlayer2` e `.Player`, propriedades via `prop`, introspecção) e pede o nome `org.mpris.MediaPlayer2.glazeminal.instance<pid>`.
  - `func (s *Server) Update(st State)` (emite `PropertiesChanged` só do que mudou), `func (s *Server) Close()`.
  - `mpris:trackid` = `/org/glazeminal/track/<Track>`.

- [ ] **Step 1: Testes** (barramento privado: `exec.Command("dbus-daemon", "--session", "--nofork", "--print-address=1")`, ler o endereço da 1ª linha; sem `dbus-daemon`, `t.Skip`)
  - `TestMPRISCallsController`: outra conexão chama `org.mpris.MediaPlayer2.Player.PlayPause`, `Next`, `Previous`, `Stop`, `Play`, `Pause` → controlador falso registra a sequência; `Set` de `Volume` = 0.5 → `SetVolume(0.5)`.
  - `TestMPRISMetadataAndSignal`: após `Update(State{Status:"Playing", Title:"Música", Artist:"Rádio X", Track:3, CanNext:true})`, `Get` de `PlaybackStatus == "Playing"`, `Metadata["xesam:title"] == "Música"`, `xesam:artist == []string{"Rádio X"}`, `mpris:trackid == "/org/glazeminal/track/3"`, `CanGoNext == true`; um `PropertiesChanged` chega ao assinante.
  - `TestMPRISCloseReleasesName`: depois de `Close()`, `NameHasOwner(nome)` é falso.
  - `TestNotifySessionAddress` (em notify): `SessionAddress()` com `DBUS_SESSION_BUS_ADDRESS` definido devolve o valor.
- [ ] **Step 2:** `go test ./internal/mpris/ ./internal/notify/` → FAIL.
- [ ] **Step 3:** Implementar (métodos D-Bus chamam o Controller numa goroutine para não segurar o barramento).
- [ ] **Step 4:** `go test -race ./internal/mpris/ ./internal/notify/` → PASS.
- [ ] **Step 5:** `git add internal/mpris internal/notify && git commit -m "feat(mpris): player no D-Bus para teclas de mídia e GNOME"`

### Task 4: Estado do player (`internal/player`)

**Files:**
- Create: `internal/player/player.go`, `internal/player/store.go`, `internal/player/player_test.go`, `internal/player/store_test.go`
- Modify: `internal/media/media.go` (música: `IsAudio`, `ListAudio`, `FirstAudio`), `internal/media/media_test.go`
- Modify: `internal/bridge/protocol.go` (`PlayerMsg` e o campo `Player` de `ClientMsg`, conforme o Protocolo)

**Interfaces:**
- Consumes: `radio.Station`, `radio.Catalog` (via interface), `radio.Relay` (via interface), `mpris` (via interface), `media.Registry`.
- Produces:
  - media: `func IsAudio(p string) bool`, `func ListAudio(abs string) (View, error)` (mesmas regras de `List`, filtro de música), `func FirstAudio(dir string) (string, bool)`.
  - `type Saved struct { Favorites []radio.Station; Last *radio.Station; Volume float64; X, Y *float64; Collapsed, Drawer, Shuffle bool; Repeat string }`
  - `type Store struct{ Path string }`, `func (s Store) Load() Saved` (faltando ou quebrado → padrão, volume 0.8, repeat `off`), `func (s Store) Update(fn func(*Saved)) error` (relê, aplica, grava atômico com arquivo temporário + rename; `flock` em `player.json.lock`).
  - `type Options struct { Send func(v any); Search func(ctx context.Context, q string) ([]radio.Station, error); Click func(uuid string); Relay interface{ Set(radio.Station) string; Clear() }; Music *media.Registry; Store Store; MPRIS func(c mpris.Controller) (MPRISServer, error) /* nil = sem MPRIS */ }` com `type MPRISServer interface{ Update(mpris.State); Close() }`.
  - `func New(o Options) *Player`; `func (p *Player) Handle(m bridge.ClientMsg)`; `func (p *Player) PlayFolder(abs string) error`; `func (p *Player) OpenSearch(q string)`; `func (p *Player) Title(t string)` (StreamTitle do repasse); `func (p *Player) Reattach()`; `*Player` implementa `mpris.Controller`.
  - Send recebe o retrato `{t:"player",…}` e os `{t:"player-cmd",…}` como `map[string]any`.

- [ ] **Step 1: Testes** (fakes para Search, Relay, MPRIS e Send; `t.TempDir()` para o Store)
  - `TestStoreConcurrentFavorites`: dois `Store` no mesmo caminho, 20 goroutines cada adicionando favoritas diferentes via `Update` → `Load` tem as 40.
  - `TestStoreDefaults`: arquivo ausente e arquivo com lixo → `Volume == 0.8`, `Repeat == "off"`.
  - `TestPlayRadioSnapshot`: `player-search{text:"jazz"}` → retrato com `searching:true`, depois `results` (pt), `searching:false`; `player-play{text:uuid}` → `source:"radio"`, `status:"loading"`, `play` incrementado, `url:"radio/<id do Relay>"`, `analyse:true`, `live:true`, `title` = nome da rádio; `Click(uuid)` chamado; `Saved.Last` gravado; MPRIS iniciado e atualizado.
  - `TestHLSPlaysDirect`: estação `HLS:true` → `url` = URL da estação, `analyse:false`, Relay não chamado.
  - `TestSearchErrorKeepsFavorites`: Search devolve erro → `searchError == "Sem conexão com o catálogo de rádios."`; `player-play` de uma favorita continua funcionando.
  - `TestStreamTitleUpdates`: `Title("Artista - Música")` → retrato com `title:"Artista - Música"`, `sub` = nome da rádio; MPRIS `Title`/`Artist` iguais.
  - `TestFolderQueue`: `PlayFolder(<b.mp3>)` numa pasta com `a.mp3 b.mp3 c.ogg capa.jpg` → `source:"folder"`, `tracks` = `a b c` (sem extensão), `index:1`, `url:"music/<id>/1"`; `player-status{text:"ended"}` → index 2; no fim com `repeat:"off"` → `stopped`; `repeat:"all"` volta a 0; `repeat:"one"` repete o mesmo (`play` incrementa); `shuffle` nunca repete a atual quando há mais de uma.
  - `TestFolderErrorSkips` e `TestRadioErrorStops`: `player-status{text:"error"}` em pasta avança para a próxima; em rádio → `status:"error"`, `error:"Rádio fora do ar"`, nada mais toca.
  - `TestOneSourceAtATime`: pasta carregada, `player-play` de rádio → `tracks` vazio, registro de músicas limpo (URL antiga 404); e o inverso limpa o Relay.
  - `TestNextPrevRadio`: rádio favorita tocando → ⏭ vai à próxima favorita; rádio vinda da busca → ⏭ anda nos resultados.
  - `TestReattachStops`: tocando → `Reattach()` → `status:"stopped"`, Relay `Clear`, MPRIS `Stopped`, `station` mantida.
  - `TestCloseUnregisters`: `player-close` → `visible:false`, `stopped`, MPRIS `Close()`; `player-toggle` só alterna `visible` sem mexer no som.
  - `TestMPRISCommands`: `p.PlayPause()` → Send recebe `{t:"player-cmd", cmd:"toggle"}`; `SetVolume(0.3)` → `cmd:"volume", value:0.3`; `Stop()` → retrato `stopped`.
  - `TestOpenSearch`: `OpenSearch("rock")` → `visible:true`, `focusSearch:true`, `query:"rock"`, `drawer:true` e busca disparada; `OpenSearch("")` sem favoritas busca vazio (populares).
  - `TestUIPersists`: `player-ui{player:{volume:0.4, x:10, y:20, collapsed:true}}` → `Store.Load()` reflete.
  - media: `TestIsAudioAndListAudio` (extensões das Global Constraints; `FirstAudio` em ordem de nome).
- [ ] **Step 2:** `go test ./internal/player/ ./internal/media/` → FAIL.
- [ ] **Step 3:** Implementar. Um mutex no Player; Search roda em goroutine com `context.WithTimeout(10s)` e só aplica o resultado da busca mais recente. `Track` do MPRIS incrementa a cada item tocado.
- [ ] **Step 4:** `go test -race ./internal/player/ ./internal/media/ ./internal/bridge/` → PASS.
- [ ] **Step 5:** `git add internal/player internal/media internal/bridge/protocol.go && git commit -m "feat(player): estado do player, fila, favoritas e MPRIS"`

### Task 5: `glz play` e `glz radio`

**Files:**
- Modify: `internal/glz/glz.go`, `internal/glz/glz_test.go`, `internal/screen/osc.go`, `internal/screen/osc_test.go`, `internal/session/session.go`, `internal/session/glz_test.go`, `docs/glz.md`

**Interfaces:**
- Consumes: `media.IsAudio`, `media.FirstAudio` (Task 4).
- Produces:
  - screen: `EvPlay{Path string}`, `EvRadio{Query string}` (com `isEvent`); verbos OSC 7777 `play` (base64 de caminho absoluto) e `radio` (base64 do termo, pode ser vazio).
  - session: `Options.PlayMusic func(path string) error`, `Options.RadioSearch func(q string)`; `EvPlay` → `go PlayMusic` (erro vira toast `Não foi possível abrir: <motivo>`), `EvRadio` → `go RadioSearch`.

- [ ] **Step 1: Testes**
  - glz: `TestPlayFolderAndFile` (pasta → sequência `play` com o caminho absoluto do 1º arquivo de música em ordem de nome; arquivo → o próprio caminho absoluto), `TestPlayErrors` (`glz: nenhuma música em vazio`, `glz: não é uma música: x.txt`, `glz: arquivo não encontrado: nada.mp3`), `TestRadio` (`glz radio` → termo vazio; `glz radio rock anos 80` → termo `rock anos 80`, juntado com espaço), `TestUsage` (comando desconhecido → uso novo, saída 2).
  - screen: `TestOSC7777PlayAndRadio` (senha certa → eventos; senha errada → nada; `play` com caminho relativo → nada).
  - session: `TestGlzPlayReachesPlayMusic`, `TestGlzRadioReachesRadioSearch` (sequência impressa por `sh -c printf` no painel, como `TestGlzSequenceReachesShowImage`).
- [ ] **Step 2:** `go test ./internal/glz/ ./internal/screen/ ./internal/session/` → FAIL.
- [ ] **Step 3:** Implementar; `docs/glz.md` ganha as seções `glz play` e `glz radio` (teclas do player, erros novos, limites: tmux/ssh como no `show`).
- [ ] **Step 4:** `go test -race ./internal/glz/ ./internal/screen/ ./internal/session/` → PASS.
- [ ] **Step 5:** `git add internal/glz internal/screen internal/session docs/glz.md && git commit -m "feat(glz): glz play e glz radio"`

### Task 6: Ligação no workspace, ponte e app

**Files:**
- Modify: `internal/bridge/server.go`, `internal/bridge/bridge_test.go`, `internal/workspace/workspace.go`, `internal/workspace/player_test.go` (novo), `internal/app/app.go`, `internal/config/config.go`, `internal/config/config_test.go` (e testes que contam ações/atalhos)

**Interfaces:**
- Consumes: `player.New/Options`, `radio.Catalog`, `radio.Relay`, `mpris.Start`, `notify.SessionAddress`.
- Produces:
  - `bridge.NewServer(assets fs.FS, routes map[string]http.Handler, onConn func(c *Conn))` — prefixos `media`, `music`, `radio` em `/<token>/<prefixo>/…`; prefixo ausente ou handler nil → 404.
  - `workspace.Options.Player *player.Player`; `Handle` manda `player-*` a `Player.Handle`; `startPane` liga `PlayMusic`/`RadioSearch`; `Reattach` chama `Player.Reattach()`; `func (w *Workspace) SendControl(v any)` (envia `bridge.EncodeControl(v)`).
  - config: ação `player` em `Actions` com padrão `{"ctrl+shift+m"}`.

- [ ] **Step 1: Testes**
  - `TestRoutesBehindToken` (bridge): `/<tok>/music/x` e `/<tok>/radio/x` chegam aos handlers certos; sem token → 403; prefixo desconhecido cai nos arquivos do front.
  - `TestWorkspaceRoutesPlayerMsgs`: `Handle(ClientMsg{T:"player-toggle"})` chega ao Player (retrato com `visible:true` sai pelo `Out`).
  - `TestReattachStopsPlayer`: com o Player tocando, `Reattach` → retrato `stopped`.
  - `TestPaneGlzPlay`: painel com `PlayMusic` ligado ao Player.
  - config: `TestDefaultPlayerKey` (`Default().Keys["player"] == {"ctrl+shift+m"}`), e atualizar contagens fixas de ações nos testes existentes (Go e `ui/src/*.test.ts`) que quebrarem.
- [ ] **Step 2:** `go test ./internal/bridge/ ./internal/workspace/ ./internal/config/` → FAIL.
- [ ] **Step 3:** Implementar. Em `app.Serve`: `musicReg := &media.Registry{}`; `relay := &radio.Relay{UA: "Glazeminal/"+ver, OnTitle: …}`; `cat := &radio.Catalog{UA: …}`; `st := player.Store{Path: filepath.Join(state.Dir(), "player.json")}`; MPRIS com `notify.SessionAddress()` (erro → sem MPRIS); `p := player.New(…Send: ws.SendControl…)`; `relay.OnTitle = p.Title`; rotas `{"media": reg, "music": musicReg, "radio": relay}`. O Player é criado antes de qualquer painel (antes do primeiro resize).
- [ ] **Step 4:** `go vet ./... && go test -race ./...` → PASS.
- [ ] **Step 5:** `git add internal/bridge internal/workspace internal/app internal/config && git commit -m "feat(workspace): player ligado à ponte, ao glz e ao atalho"`

### Task 7: Espectro e componente do player (tela)

**Files:**
- Create: `ui/src/spectrum.ts`, `ui/src/spectrum.test.ts`, `ui/src/player.ts`, `ui/src/player.test.ts`
- Modify: `ui/src/style.css`

**Interfaces:**
- Consumes: Protocolo (retrato, `player-cmd`, mensagens tela → Go).
- Produces:
  - `export function bars(data: Uint8Array, n: number): number[]` — `n` alturas 0..1, faixas de frequência em escala logarítmica (média dos bins de cada faixa ÷ 255).
  - `export class PlayerWidget { constructor(send: (m: object) => void, onFocusTerminal: () => void); update(s: PlayerState): void; command(c: { cmd: string; value?: number }): void; key(e: KeyboardEvent): boolean; get hasFocus(): boolean; destroy(): void }` e `export interface PlayerState` (o retrato).

- [ ] **Step 1: Testes** (`// @vitest-environment happy-dom`; `HTMLMediaElement.prototype.play/pause` substituídos por espiões; Web Audio ausente no happy-dom ⇒ espectro parado sem erro)
  - spectrum: `bars(new Uint8Array(1024).fill(255), 12)` → 12 valores 1; zeros → 0; `n` maior que os bins não quebra.
  - `mostra o visor`: `update(rádio tocando)` → `.pl-title` com o título, `AO VIVO`, codec/bitrate, rótulo `GLAZEMINAL FM`.
  - `toca quando play muda`: `update({play:1,url:'radio/x'})` → `audio.src` termina em `radio/x` e `play()` chamado; mesmo `play` de novo → não chama de novo; `status:'stopped'` → `pause()` e sem `src`.
  - `botões`: ⏭ → `{t:'player-next'}`; ⏮ → `{t:'player-prev'}`; ⏹ → `{t:'player-stop'}`; ▶/⏸ agem no áudio e mandam `player-status`.
  - `eventos do áudio`: `playing` → `{t:'player-status',text:'playing'}`; `ended` → `'ended'`; `error` → `'error'`.
  - `gaveta`: LISTA abre (`player-ui {drawer:true}`); digitar na busca + Enter → `{t:'player-search',text}`; clique numa rádio → `{t:'player-play',text:uuid}`; ★ → `{t:'player-fav',text:uuid}`; faixa → `{t:'player-track',n}`; `searching` mostra `Buscando…`; `searchError` e lista vazia mostram os textos das Global Constraints.
  - `encolher`: botão encolher → faixa fina (`.player.collapsed`) e `player-ui {collapsed:true}`.
  - `foco`: `mousedown` em qualquer botão tem `defaultPrevented`; com foco no visor: Espaço alterna, `ArrowRight` → `player-next`, `ArrowUp` sobe o volume 0.05 e manda `player-ui {volume}`, `Escape` chama `onFocusTerminal`.
  - `player-cmd`: `command({cmd:'toggle'})` alterna; `{cmd:'volume',value:0.3}` → `audio.volume == 0.3`.
  - `arrastar`: arrastar a alça manda `player-ui {x,y}` presos à janela.
- [ ] **Step 2:** `cd ui && pnpm test --run player spectrum` → FAIL.
- [ ] **Step 3:** Implementar. Web Audio: um `AudioContext` + `MediaElementAudioSourceNode` criado no primeiro `play` só quando `analyse` (com `analyse:false` o áudio não passa pelo contexto); `AnalyserNode` `fftSize 2048`, 16 barras em `requestAnimationFrame` só com o player visível e tocando. Estilo próprio em `style.css` (visor escuro com texto verde-fósforo, alça cinza, botões em relevo), sem imitar nenhum player.
- [ ] **Step 4:** `cd ui && pnpm test --run && pnpm build` → PASS.
- [ ] **Step 5:** `git add ui/src/spectrum.ts ui/src/spectrum.test.ts ui/src/player.ts ui/src/player.test.ts ui/src/style.css && git commit -m "feat(ui): mini-player com visor, espectro e gaveta"`

### Task 8: Player na janela (menu, atalho, paleta, ajuda) e documentação

**Files:**
- Modify: `ui/src/panes.ts`, `ui/src/keys.ts`, `ui/src/contextmenu.ts`, `ui/src/commands.ts`, `ui/src/help.ts` (e seus testes), `README.md`, `CHANGELOG.md`

**Interfaces:**
- Consumes: `PlayerWidget` (Task 7), ação `player` (Task 6).

- [ ] **Step 1: Testes**
  - panes/keys: `ctrl+shift+m` executa a ação `player` → `{t:'player-toggle'}`; `control({t:'player',visible:true,…})` cria o widget uma vez e o atualiza depois; `player-cmd` chega ao widget; com o widget com foco, as teclas vão ao `widget.key` e não ao terminal; sem foco, vão ao terminal.
  - contextmenu: item `Player` no menu ≡; commands: `Player` na paleta; help: linha `Mostrar ou esconder o player` com o atalho.
- [ ] **Step 2:** `cd ui && pnpm test --run` → FAIL nos novos.
- [ ] **Step 3:** Implementar. O widget fica fora das sobreposições modais (não fecha com Ajuda/Sobre/visualização e não as fecha). README: linha em "E também"; CHANGELOG [Não lançado]: entrada do mini-player.
- [ ] **Step 4:** `make test && (cd ui && pnpm build)` → PASS.
- [ ] **Step 5:** `git add ui/src README.md CHANGELOG.md && git commit -m "feat(ui): player no menu, na paleta e no atalho Ctrl+Shift+M"`

### Task 9: Verificação ponta a ponta

**Files:** nenhum novo (correções que surgirem entram com teste na tarefa dona).

- [ ] **Step 1:** webrun (Chrome com `--autoplay-policy=no-user-gesture-required`): `glz play <pasta com 3 mp3 gerados por ffmpeg>` → player aparece, toca, ⏭ troca, encolher/abrir, arrastar, Esc devolve o foco; `glz radio jazz` → gaveta aberta com resultados reais; tocar uma rádio → espectro mexe e o título ICY aparece (se a rádio manda).
- [ ] **Step 2:** MPRIS no barramento real: `gdbus call --session --dest org.mpris.MediaPlayer2.glazeminal.instance<pid> --object-path /org/mpris/MediaPlayer2 --method org.mpris.MediaPlayer2.Player.PlayPause` pausa; `gdbus introspect` mostra Metadata.
- [ ] **Step 3:** Janela real (com o autor): teclas de mídia, controle do GNOME, `glz play` sem clique (Review Focus 1).
- [ ] **Step 4:** `make test && make dist && scripts/dist_test.sh` → PASS.
