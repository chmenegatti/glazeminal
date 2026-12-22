# Fase 4 parte 2 — HTML, vídeo e áudio na saída + mpv Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `glz video -i`, `glz audio -i` e `glz html` põem vídeo, barra de áudio e página HTML no meio da saída, presos às linhas como as imagens da parte 1; ⇱ manda o vídeo para a TV; vídeo que não toca oferece **Abrir no mpv**; `glz video --mpv` abre direto.

**Architecture:** reaproveita as fatias da parte 1: a posição é um `GfxDef` com `Kind` (imagem, vídeo, áudio, HTML), então rolagem, histórico, margens, dobras, tela alternativa e reflow já funcionam. O caminho do arquivo nunca vai ao front: o Go registra num `media.Inline` (chave aleatória → arquivo) servido numa rota aberta `inline/<chave>/…` (a chave é a credencial, como nos painéis de plugin), com Range para vídeo e pasta presa para HTML. No front, posições que não são imagem viram **um elemento por posição** (não faixas), mantido vivo entre quadros para não perder o ponto do vídeo; ele é posicionado pela primeira fatia visível e recortado pela camada.

**Tech Stack:** Go 1.27 (stdlib `net/http.ServeContent`, `os/exec`), TypeScript (vitest + happy-dom).

**Spec:** `docs/superpowers/specs/2026-12-22-fase4-midia-design.md` (seção "4. Vídeo na saída (#44) e HTML (#41)"; base na seção 1).

## Global Constraints

- Textos de interface e mensagens em pt-BR; erros do `glz` no padrão `glz: …`; commits em Conventional Commits, sem coautor.
- Verbos novos do OSC 7777 no formato existente `glz=<senha>;<verbo>;<base64>`: `inline-video`, `inline-audio`, `html`, `mpv`. O payload é JSON `{"target":"…","rows":N}` (`rows` 0 = padrão); `mpv` leva só o alvo (texto puro, como `video`). Sempre caminho absoluto ou link, nunca conteúdo; o OSC 7777 segue com 1 MiB.
- Alturas padrão: vídeo 12 linhas, áudio 1 linha, HTML 20 linhas; `--rows N` aceita 1–200. Largura: a tela inteira (a posição começa na coluna 0).
- HTML: arquivo ≤ 16 MiB; `<iframe sandbox="allow-scripts">` (sem `allow-same-origin`); CSP da resposta HTML: `default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; media-src 'self'; font-src 'self'; connect-src 'none'; form-action 'none'; frame-ancestors 'self'`. Arquivos relativos só se estiverem dentro da pasta do HTML (depois de resolver links simbólicos).
- Vídeo local pela rota `inline` (com Range); YouTube pelo player oficial (`YouTubeFrame`, a mesma regra da TV); link direto de vídeo no `<video>`.
- Só um vídeo/áudio da saída toca por vez na janela. Dar play num deles pausa o mini-player (música e vídeo da TV pausam; rádio para) e não retoma sozinho. Sair da tela pela rolagem pausa.
- ⇱ manda para a TV no mesmo ponto; a posição vira o quadro `tocando na TV`.
- Erro de formato/decodificação (`MediaError` 3 ou 4) mostra `não toca aqui`, e o botão **Abrir no mpv** só se o `mpv` estiver no PATH (checado no Go ao abrir a janela). Nada abre o mpv sozinho.
- `cat` de arquivo com os verbos novos sem a senha do painel não faz nada.

## Rulings do plano (divergências do spec)

- **Rota aberta `inline/<chave>/…` em vez da rota de mídia sob o token mestre**: o iframe HTML com scripts lê a própria URL; sob o token mestre ele aprenderia o token da janela. A chave aleatória por posição (`rand.Text()`) é a credencial, como nos painéis de plugin. Custo se errado: nenhum além de mais uma rota.
- **Payload JSON nos verbos inline**: o spec fixa `<base64>` mas não o conteúdo; JSON leva alvo e `rows` sem inventar separador. `mpv` segue texto puro (igual `video`).
- **Vídeo usa os controles nativos do `<video>`** (aparecem no hover: ▶⏸, barra, som, tela cheia) mais um botão ⇱ sobreposto; o áudio, com 1 linha de altura, tem barra própria (▶⏸, nome, barra, tempo, som). O spec deixa o layout fino ao construtor.
- **Elementos fora da tela ficam guardados destacados** (até 16 por painel, o mais antigo sai): voltar com a rolagem reencontra o mesmo `<video>` no mesmo ponto, pausado.

## Review Focus

1. HTML com caminho para fora da pasta (`../segredo`, `%2e%2e/`, link simbólico para fora, pasta-irmã com prefixo igual `/a/site` vs `/a/site2`) → 404, nunca o arquivo.
2. Vídeo tocando e o comando dá `clear`, a tela alternativa abre ou o bloco é recolhido → o vídeo para (nenhum som "fantasma" de elemento destacado).
3. Vídeo rolado para fora e de volta → mesmo elemento, mesmo ponto, pausado; recarregar a página → a posição volta (sem tocar sozinha).
4. Dois painéis, cada um com um vídeo: dar play no segundo pausa o primeiro; dar play no mini-player não pausa o inline (só o contrário é regra).
5. `cat` de arquivo com `OSC 7777;glz=errada;inline-video;…` ou payload JSON quebrado → nada aparece, nada é registrado.

Cada item tem teste na tarefa dona (marcado com **RF n**).

---

### Task 1: `media.Inline` — registro e rota aberta

**Files:**
- Create: `internal/media/inline.go`, `internal/media/inline_test.go`
- Modify: `internal/app/app.go` (cria `inline := &media.Inline{}`; monta em `open["inline"]` ao lado de `"p"`)

**Interfaces:**
- Produces:
  - `type Inline struct{}` (valor zero pronto), `func (in *Inline) Add(kind, path string) (string, error)` — `kind` ∈ `"video"|"audio"|"html"`; `path` absoluto de arquivo regular; HTML > 16 MiB → erro `arquivo grande demais (máx. 16 MiB)`; devolve a chave (`rand.Text()`). Guarda no máximo 256 entradas (a mais antiga sai).
  - `func (in *Inline) Path(key string) (string, bool)` — caminho registrado (para ⇱ e mpv).
  - `ServeHTTP` em `/inline/<chave>/<resto>` (o handler recebe o caminho inteiro, como os painéis): vídeo/áudio servem o arquivo por `http.ServeContent` (Range) em `/inline/<chave>/<nome-base>`; HTML serve `<resto>` limpo e resolvido dentro da pasta do HTML. Respostas: `Cache-Control: no-store`, `X-Content-Type-Options: nosniff`; respostas `text/html` levam o CSP das Global Constraints.
  - `func (in *Inline) URL(key string) string` → `/inline/<chave>/<nome-base url-escapado>`.

- [ ] **Step 1: testes que falham** (`inline_test.go`, servidor via `httptest.NewRecorder`):
  - `TestInlineVideoRange`: arquivo de 1000 bytes, `Range: bytes=10-19` → 206, 10 bytes certos.
  - `TestInlineHTMLRelative`: pasta com `index.html` e `css/a.css`; `GET URL(key)` → 200 com o CSP exato; `GET /inline/<k>/css/a.css` → 200.
  - `TestInlineHTMLEscapes` (**RF 1**): `../fora.txt`, `%2e%2e/fora.txt`, link `dentro/x -> ../../fora.txt`, pasta-irmã `site2/y.txt` quando o HTML está em `site/` → 404 cada.
  - `TestInlineHTMLTooBig`: HTML de 16 MiB + 1 → `Add` devolve erro com `16 MiB`.
  - `TestInlineUnknownKey`: chave inventada → 404; `Path` → false.
  - `TestInlineCap`: 257 `Add` → a primeira chave dá 404, a última serve.
- [ ] **Step 2:** `go test ./internal/media/ -run Inline` → FAIL (`undefined: Inline`).
- [ ] **Step 3:** implementar `inline.go`; caminho do HTML: `filepath.Clean("/"+resto)`, junta com a pasta, `filepath.EvalSymlinks`, confere `real == dir || strings.HasPrefix(real, dir+"/")` com `dir` também resolvido; só arquivo regular.
- [ ] **Step 4:** `go test -race ./internal/media/` → PASS. Montar a rota em `app.go`.
- [ ] **Step 5:** commit `feat(media): registro de mídia na saída com rota própria`.

### Task 2: posições de vídeo, áudio e HTML na tela

**Files:**
- Modify: `internal/screen/gfx.go` (`GfxDef.Kind`; `cutGfx` só corta `Kind == GfxImage` que não seja Kitty), `internal/screen/osc.go` (verbos novos), `internal/screen/screen.go` (`Options.Inline`), `internal/bridge/protocol.go` (kind nos bits 4–7 do byte de flags)
- Create: `internal/screen/inline.go`, `internal/screen/inline_test.go`
- Test: `internal/bridge/gfx_test.go`, `ui/src/frame.test.ts`, `ui/src/frame.ts` (`GfxDef.kind`)

**Interfaces:**
- Consumes: `placeGfx(key string, cols, rows int, z int32, offX, offY uint8, mode gfxCursor) uint32` (parte 1).
- Produces:
  - `const (GfxImage uint8 = iota; GfxVideo; GfxAudio; GfxHTML)`; `GfxDef.Kind uint8`.
  - `type InlineStore interface { Add(kind, path string) (string, error) }`; `Options.Inline InlineStore`.
  - Chave no `GfxDef.Key`: chave do `media.Inline` para arquivo; `yt:<id>:<início>` para YouTube; `url:<link>` para link direto.
  - `type EvMpv struct{ Target string }` (verbo `mpv`, alvo absoluto ou http/https).
  - `type EvInlineError struct{ Text string }` — falha do `Add` (vira toast na sessão).
  - Frame: byte de flags do def = `stretch | kind<<4`; TS `GfxDef.kind: number`.

- [ ] **Step 1: testes que falham** (`inline_test.go`, com `Options{GlzToken: "t", Inline: fake}`):
  - `TestInlineVideoPlacement`: cursor em (5,2); `OSC 7777;glz=t;inline-video;<b64 {"target":"/v.mp4"}>` → def `Kind GfxVideo`, `Cols` = largura da tela, `Rows` 12, fatias nas linhas 2–13 começando na coluna 0; cursor na linha seguinte, coluna 0; `fake` recebeu `("video", "/v.mp4")`.
  - `TestInlineRows`: `rows:3` → 3 linhas; `rows:0` em áudio → 1; HTML → 20; `rows:500` → 200.
  - `TestInlineYouTube`: target `https://youtu.be/dQw4w9WgXcQ?t=42` → `Key == "yt:dQw4w9WgXcQ:42"`, `fake` não chamado; link direto `.mp4` → `url:` + link; link de outro site → nada.
  - `TestInlineBadToken` (**RF 5**): senha errada, JSON quebrado, target relativo → nenhuma posição, `fake` não chamado.
  - `TestInlineAddError`: `fake` devolve erro → nenhuma posição, `EvInlineError` com o texto.
  - `TestInlineNotCutByText`: texto e `EL` por cima da posição de vídeo → fatias inteiras.
  - `TestMpvVerb`: `mpv` com `/x.mkv` → `EvMpv{"/x.mkv"}`; com `x.mkv` → nada.
  - `TestEncodeFrameGfxKind` (bridge): def `Kind GfxHTML, Stretch true` → byte de flags `0x31`.
  - `frame.test.ts`: flags `0x21` → `{ stretch: true, kind: 2 }`.
- [ ] **Step 2:** `go test ./internal/screen/ ./internal/bridge/ -run 'Inline|Mpv|GfxKind'` e `npx vitest run src/frame.test.ts` → FAIL.
- [ ] **Step 3:** implementar. O verbo carriage-returns (coluna 0) antes de `placeGfx(key, s.cols, rows, 0, 0, 0, gfxCursorBelow)` e marca o `Kind` no def (como `stretchGfx`). Sem `Options.Inline` (nil), verbos de arquivo não fazem nada.
- [ ] **Step 4:** `go test -race ./internal/...` e `(cd ui && npx vitest run)` → PASS.
- [ ] **Step 5:** commit `feat(screen): vídeo, áudio e HTML presos às linhas`.

### Task 3: `glz video -i`, `glz audio -i`, `glz html`, `glz video --mpv`

**Files:**
- Modify: `internal/glz/glz.go`, `internal/glz/glz_test.go`

**Interfaces:**
- Consumes: verbos e payload da Task 2.
- Produces: uso
  `glz show <arquivo|pasta> | glz play <pasta|arquivo> | glz radio [termo] | glz video [-i [--rows N] | --mpv] <arquivo|pasta|link> | glz audio -i <arquivo|link> | glz html [--rows N] <arquivo>`

- [ ] **Step 1: testes que falham** (no estilo dos existentes, lendo a sequência escrita no tty falso):
  - `TestVideoInline`: `video -i --rows 8 v.mp4` → verbo `inline-video`, JSON `{"target":"<abs>","rows":8}`.
  - `TestVideoInlineFolder`: `video -i <pasta>` → primeiro vídeo da pasta.
  - `TestVideoInlineLink`: `video -i https://youtu.be/dQw4w9WgXcQ` → target é o link; link não suportado → `glz: link não suportado: …`, saída 1.
  - `TestVideoMpv`: `video --mpv v.mkv` → verbo `mpv`, payload o caminho absoluto.
  - `TestAudioInline`: `audio -i a.mp3` → `inline-audio`; `audio -i x.txt` → `glz: não é uma música: x.txt`; `audio a.mp3` (sem `-i`) → uso, saída 2.
  - `TestHTML`: `html p.html` → verbo `html`, `rows` 0; `html --rows 30 p.html` → 30; arquivo sem `.html`/`.htm` → `glz: não é uma página HTML: …`; > 16 MiB → `glz: arquivo grande demais (máx. 16 MiB): …`.
  - `TestRowsInvalid`: `--rows 0`, `--rows 201`, `--rows x` → `glz: --rows vai de 1 a 200`, saída 2.
- [ ] **Step 2:** `go test ./internal/glz/` → FAIL.
- [ ] **Step 3:** implementar (parse simples dos flags antes do alvo; reaproveitar `kinds`).
- [ ] **Step 4:** `go test ./internal/glz/` → PASS.
- [ ] **Step 5:** commit `feat(glz): vídeo, áudio e HTML na saída e --mpv`.

### Task 4: ligações no Go — sessão, mpv, mini-player e TV

**Files:**
- Modify: `internal/session/session.go` (`Options.Inline`, `Options.OpenMpv func(target string) error`; `EvMpv` e `EvInlineError` viram ação/toast), `internal/workspace/workspace.go` (`Options.Inline *media.Inline`, `Options.HasMpv bool`, `configMsg.Mpv`; mensagens `inline-play`, `inline-tv`, `inline-mpv`), `internal/player/player.go`, `internal/app/app.go` (`exec.LookPath("mpv")`, `openMpv`), `internal/bridge/protocol.go` (`ClientMsg.At float64 json:"at,omitempty"`)
- Test: `internal/player/player_test.go`, `internal/workspace/*_test.go`, `internal/session/session_test.go`

**Interfaces:**
- Consumes: `media.Inline.Path` (Task 1); `EvMpv`, `EvInlineError` (Task 2).
- Produces:
  - `func (p *Player) PauseForInline()` — rádio: para (`stopLocked` + envia); música ou vídeo da TV tocando: `cmdLocked("pause")`; parado: nada.
  - `func (p *Player) PlayVideoAt(target string, at float64) error` — `PlayVideo` + início `at` (segundos, ≥0) em `vlink.Start` para todos os tipos (o retrato `video.start` já existe).
  - Mensagens do front: `{t:"inline-play"}`; `{t:"inline-tv", text:<chave do def>, at:<s>}`; `{t:"inline-mpv", text:<chave do def>}`. A chave pode ser do `media.Inline` (caminho via `Path`), `yt:<id>:<s>` (vira `https://youtu.be/<id>`) ou `url:<link>`.
  - `configMsg.Mpv bool json:"mpv,omitempty"` → TS `UIConfig.mpv?: boolean`.
  - `openMpv(target)`: `exec.Command("mpv", "--", target)`, `Start` + `Wait` numa goroutine; sem mpv → toast `mpv não encontrado no PATH`.

- [ ] **Step 1: testes que falham:**
  - `TestPauseForInlineRadio` / `...Music` / `...Stopped` (player): rádio → status `stopped`; música tocando → enviou `player-cmd pause`; parado → nada enviado.
  - `TestPlayVideoAt`: arquivo, `at=75.4` → retrato com `video.start == 75`.
  - Workspace: `inline-tv` com chave registrada → `PlayVideoAt(caminho, at)`; chave `yt:abc12345678:0` → link do YouTube; chave desconhecida → nada. `inline-mpv` chama `OpenMpv` com o caminho. `inline-play` chama `PauseForInline`.
  - Sessão: `EvMpv` chama `OpenMpv`; `EvInlineError` manda toast `Não foi possível mostrar: <texto>`.
- [ ] **Step 2:** rodar os testes → FAIL.
- [ ] **Step 3:** implementar; `Options.Inline` chega à tela só se não-nil (mesmo cuidado de `Gfx`).
- [ ] **Step 4:** `go test -race ./internal/...` → PASS.
- [ ] **Step 5:** commit `feat: mpv, pausa do mini-player e ⇱ para a TV`.

### Task 5: front — camada de mídia por posição

**Files:**
- Create: `ui/src/medialayer.ts`, `ui/src/medialayer.test.ts`
- Modify: `ui/src/gfxlayer.ts` (refs com `kind !== 0` não viram faixa; após aplicar as linhas chama `media.sync`), `ui/src/panes.ts` (uma `MediaLayer` por painel; `onPlay` manda `inline-play`), `ui/src/style.css`

**Interfaces:**
- Consumes: `GfxDef.kind` (Task 2), rota `/inline/…` (Task 1).
- Produces:
  - `class MediaLayer(host: HTMLElement, ctx: { send(m: object): void; mpv(): boolean })`
  - `sync(visible: Map<number, { def: GfxDef; y: number; row: number }>, cw: number, ch: number): void` — `y - row` é a linha do topo (pode ser negativa). Cria um elemento por id novo; reposiciona os existentes (`left 0`, `top (y-row)*ch`, `width cols*cw`, `height rows*ch`); id que sumiu → pausa e destaca (guarda até 16; o mais antigo é descartado).
  - `clear(): void` — pausa e descarta tudo (Reattach, painel fechado).
  - Elementos: vídeo `<video controls preload="metadata">` com `src` `/inline/…`, ou `url:` direto, ou `YouTubeFrame` para `yt:`; áudio: `.inline-audio` (Task 6); HTML: `<iframe sandbox="allow-scripts">` com `src` da rota.
  - Registro global `inlinePlaying` (módulo): play num elemento pausa o que tocava (qualquer painel) e chama `ctx.send({t:'inline-play'})`.

- [ ] **Step 1: testes que falham** (`medialayer.test.ts`, happy-dom):
  - `cria um <video> por posição e reposiciona`: `sync` com id 1 em y=3,row=1 → um `video`, `top` = `2*ch`; novo `sync` com y=2,row=1 → mesmo elemento (`===`), `top` = `ch`.
  - `fora da tela pausa e volta o mesmo elemento` (**RF 3**): espiar `pause`; `sync` sem o id → `pause` chamado, elemento fora do DOM; `sync` com o id → o mesmo elemento volta.
  - `guarda no máximo 16 destacados`.
  - `clear pausa tudo` (**RF 2**): elementos visíveis e destacados → `pause` em todos, nenhum no DOM.
  - `um por vez entre camadas` (**RF 4**): duas `MediaLayer`; disparar `play` no vídeo da segunda → `pause` no da primeira; `send` recebeu `{t:'inline-play'}`.
  - `html vira iframe sandbox`: `kind 3` → `iframe` com `sandbox === 'allow-scripts'` e `src` `/inline/K/…`.
  - `youtube`: chave `yt:dQw4w9WgXcQ:42` → iframe com `youtube-nocookie.com/embed/dQw4w9WgXcQ` e `start=42`.
  - `gfxlayer.test.ts`: ref de `kind 1` não cria `.gfx-strip`.
- [ ] **Step 2:** `npx vitest run src/medialayer.test.ts src/gfxlayer.test.ts` → FAIL.
- [ ] **Step 3:** implementar. A camada de mídia fica dentro da camada da frente (`.gfx-front`, `overflow:hidden`), com `pointer-events:auto` só nos elementos de mídia.
- [ ] **Step 4:** `(cd ui && npx vitest run && npx tsc --noEmit)` → PASS.
- [ ] **Step 5:** commit `feat(ui): vídeo e HTML na saída`.

### Task 6: front — controles: barra de áudio, ⇱, mpv e TV no ponto

**Files:**
- Modify: `ui/src/medialayer.ts`, `ui/src/medialayer.test.ts`, `ui/src/player.ts` (início do vídeo de arquivo/link direto), `ui/src/player.test.ts`, `ui/src/config.ts` (`mpv?: boolean`), `ui/src/panes.ts` (passa `mpv()` do config), `ui/src/style.css`

**Interfaces:**
- Consumes: mensagens `inline-tv`/`inline-mpv` (Task 4); `UIConfig.mpv`.
- Produces: barra de áudio `.inline-audio` com `button.ia-play` (▶/⏸), `span.ia-name`, `input.ia-seek` (range), `span.ia-time` (`m:ss / m:ss`), `input.ia-vol`; botão `.inline-tv` (⇱) sobre vídeos; quadro `.inline-msg`.

- [ ] **Step 1: testes que falham:**
  - `barra de áudio`: `kind 2` → `.inline-audio` com os 5 controles; clicar `.ia-play` chama `play()` do `<audio>` interno; `timeupdate` com 65 s de 200 → `ia-time` = `1:05 / 3:20`.
  - `⇱ manda para a TV`: vídeo com `currentTime = 30`; clicar `.inline-tv` → `send({t:'inline-tv', text:'K', at:30})`, vídeo pausado, posição mostra `tocando na TV`.
  - `erro de formato com mpv`: disparar `error` com `MediaError` código 4 e `mpv() === true` → `.inline-msg` com `não toca aqui` e botão `Abrir no mpv` que manda `{t:'inline-mpv', text:'K'}`; com `mpv() === false` → sem o botão.
  - `player.test.ts`: retrato de vídeo de arquivo com `video.start = 75` e `play` novo → depois de `loadedmetadata`, `currentTime === 75`; o mesmo `play` de novo não volta o ponto.
- [ ] **Step 2:** `npx vitest run src/medialayer.test.ts src/player.test.ts` → FAIL.
- [ ] **Step 3:** implementar.
- [ ] **Step 4:** `make test` → PASS.
- [ ] **Step 5:** commit `feat(ui): barra de áudio, ⇱ para a TV e Abrir no mpv`.

### Task 7: documentação e teste na janela

**Files:**
- Modify: `docs/glz.md` (verbos novos e `--rows`/`--mpv`), `docs/midia.md` (seção "Vídeo, áudio e HTML na saída": regra do um-por-vez, pausa do mini-player, sandbox do HTML, mpv), `CHANGELOG.md`, `PLANO.md` (itens #41 e #44), `README.md`

- [ ] **Step 1:** escrever a documentação.
- [ ] **Step 2:** `make build`; E2E no webrun (Chrome):
  - `glz video -i <mp4 curto>` → vídeo no meio da saída, `seq 40` rola junto; voltar → mesmo ponto, pausado.
  - play no inline com o mini-player tocando música → a música pausa.
  - ⇱ → TV abre no ponto; posição mostra `tocando na TV`.
  - `glz audio -i <mp3>` → barra de 1 linha toca.
  - `glz html <página com css e js locais>` → renderiza; um `fetch('https://example.com')` no script é bloqueado (console do painel).
  - `glz video -i <arquivo .mkv com codec que o WebKit não toca>` → `não toca aqui` (e **Abrir no mpv** se houver mpv).
  - `clear` com vídeo tocando → para.
- [ ] **Step 3:** `make test` → PASS.
- [ ] **Step 4:** commit `docs: vídeo, áudio e HTML na saída`.
