# Visualização rápida de imagens — plano de implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `glz show`, Ctrl+clique e hints em caminho de imagem abrem uma visualização por cima da janela, com navegação pela pasta.

**Architecture:** Pacote novo `internal/media` (o que é imagem, lista da pasta, `file://` local, registro de visualizações e handler HTTP que só serve o registrado). A tela reconhece `OSC 7777` com a senha `GLAZEMINAL_GLZ` do painel; a sessão desvia caminhos de imagem do xdg-open para a visualização; o workspace monta a visualização e manda `{t:"quicklook"}`. CLI `glz` no mesmo binário (pacote `internal/glz`). Front: `ui/src/quicklook.ts`.

**Tech Stack:** Go (net/http, encoding/base64, httptest), TypeScript + vitest (happy-dom), bash (scripts de pacote).

**Spec:** `docs/superpowers/specs/2026-12-16-visualizacao-rapida-design.md`

## Global Constraints

- Extensões de imagem (sem diferenciar maiúsculas): `png jpg jpeg gif webp svg bmp ico avif`.
- Sequência: `OSC 7777 ; glz=<senha> ; show ; <base64 padrão do caminho absoluto> ST` (BEL aceito). Senha errada/ausente: ignorada em silêncio.
- Senha do `glz`: env `GLAZEMINAL_GLZ`, aleatória por painel, em todo painel (com ou sem shell integration, com `-- comando`); separada de `GLAZEMINAL_TOKEN`.
- Servidor serve só `/<senha da página>/media/<id>/<n>` de arquivos registrados; cabeçalhos `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`; SVG com `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'`.
- Lista da pasta: só extensões da lista, ordem de nome, ocultos só se a aberta for oculta, máximo 10 000.
- Uma visualização por vez: abrir outra substitui (as URLs da antiga deixam de servir).
- Mensagens do `glz` (stderr): `glz: só funciona dentro do Glazeminal`, `glz: arquivo não encontrado: <caminho>`, `glz: não é uma imagem: <caminho>`, `glz: nenhuma imagem em <pasta>`; uso `uso: glz show <arquivo|pasta>` com saída 2; erros com saída 1. Escreve a sequência em `/dev/tty`, nunca no stdout.
- Textos da tela: rodapé `nome · L×A · tamanho    n de m`; ajuda `← →  outras da pasta · Espaço  tamanho real` / `O  abrir no visualizador · Esc  fecha`; erro `Não foi possível mostrar esta imagem.` + `O abre no visualizador do sistema`; aviso do Go `Não foi possível abrir: <motivo>`.
- Tamanho em pt-BR curto: `120 B`, `850 KB`, `2,3 MB`, `1,2 GB` (base 1024, uma casa decimal a partir de MB, KB sem decimal).
- Sem dependência nova.

## Review Focus

1. Nome de arquivo com espaço, acento, `;`, `%`, `#` e emoji: ida e volta intacta pelo `glz` (base64) e pelo `file://` (decodificado). → testes na Task 1 e Task 3.
2. URL de mídia forjada: `n` fora da faixa, negativo, não numérico, id desconhecido, `..` no caminho → 404 sem servir nada. → teste na Task 2.
3. Arquivo apagado entre listar e ver → 404, sem pânico; tela mostra o erro de carga. → teste na Task 2.
4. `glz show` duas vezes seguidas → a segunda substitui a primeira e as URLs antigas dão 404. → teste na Task 4.
5. `cat` de arquivo com `OSC 7777` sem senha certa → nada abre. → teste na Task 3.

---

### Task 1: `internal/media` — o que é imagem, lista da pasta e `file://`

**Files:**
- Create: `internal/media/media.go`
- Test: `internal/media/media_test.go`

**Interfaces:**
- Produces:
  - `func IsImage(name string) bool`
  - `type Item struct{ Path, Name string; Size int64 }`
  - `type View struct{ Items []Item; Index int }`
  - `func List(abs string) (View, error)` — `abs` é um arquivo de imagem existente; devolve as imagens da pasta dele (regra dos Global Constraints) e o índice dele. Erro se `abs` não é arquivo regular ou não é imagem.
  - `func FirstImage(dir string) (string, bool)` — primeira imagem da pasta em ordem de nome (sem ocultos).
  - `func LocalFilePath(uri string) (string, bool)` — `file://` com host vazio, `localhost` ou `os.Hostname()`; devolve o caminho decodificado.
  - `const MaxItems = 10000`

- [ ] **Step 1: Testes que falham**

```go
func TestIsImage(t *testing.T) {
	for _, n := range []string{"a.png", "B.JPG", "c.jpeg", "d.gif", "e.webp", "f.svg", "g.bmp", "h.ico", "i.avif"} {
		if !IsImage(n) { t.Fatalf("%s", n) }
	}
	for _, n := range []string{"a.txt", "png", "a.png.bak", "a.tiff", "a.heic", ""} {
		if IsImage(n) { t.Fatalf("%s", n) }
	}
}

func TestList(t *testing.T) {
	d := t.TempDir()
	for _, n := range []string{"b.png", "a.jpg", "c.txt", ".oculta.png", "z ç;%#😀.gif"} {
		os.WriteFile(filepath.Join(d, n), []byte("12345"), 0o644)
	}
	os.Mkdir(filepath.Join(d, "sub.png"), 0o755) // pasta com cara de imagem não entra
	v, err := List(filepath.Join(d, "b.png"))
	if err != nil { t.Fatal(err) }
	names := []string{}
	for _, it := range v.Items { names = append(names, it.Name) }
	if strings.Join(names, "|") != "a.jpg|b.png|z ç;%#😀.gif" || v.Index != 1 || v.Items[0].Size != 5 {
		t.Fatalf("%v %d", names, v.Index)
	}
	v, _ = List(filepath.Join(d, ".oculta.png")) // aberta oculta: ocultos entram
	if len(v.Items) != 4 || v.Items[v.Index].Name != ".oculta.png" { t.Fatalf("%+v", v) }
	if _, err := List(filepath.Join(d, "c.txt")); err == nil { t.Fatal("txt") }
	if _, err := List(filepath.Join(d, "nao.png")); err == nil { t.Fatal("inexistente") }
	if _, err := List(filepath.Join(d, "sub.png")); err == nil { t.Fatal("pasta") }
}

func TestListCap(t *testing.T) {
	d := t.TempDir()
	for i := 0; i < MaxItems+5; i++ { os.WriteFile(filepath.Join(d, fmt.Sprintf("%05d.png", i)), nil, 0o644) }
	v, _ := List(filepath.Join(d, fmt.Sprintf("%05d.png", MaxItems+3)))
	if len(v.Items) != MaxItems || v.Items[v.Index].Name != fmt.Sprintf("%05d.png", MaxItems+3) {
		t.Fatalf("len %d idx %d", len(v.Items), v.Index) // a aberta sempre entra
	}
}

func TestFirstImage(t *testing.T) {
	d := t.TempDir()
	if _, ok := FirstImage(d); ok { t.Fatal("vazia") }
	os.WriteFile(filepath.Join(d, "b.png"), nil, 0o644)
	os.WriteFile(filepath.Join(d, ".a.png"), nil, 0o644)
	if p, ok := FirstImage(d); !ok || filepath.Base(p) != "b.png" { t.Fatal(p) }
}

func TestLocalFilePath(t *testing.T) {
	host, _ := os.Hostname()
	cases := map[string]string{
		"file:///home/x/a%20b.png": "/home/x/a b.png",
		"file://localhost/tmp/c%23.png": "/tmp/c#.png",
		"file://" + host + "/tmp/d.png": "/tmp/d.png",
	}
	for in, want := range cases {
		if got, ok := LocalFilePath(in); !ok || got != want { t.Fatalf("%s → %q %v", in, got, ok) }
	}
	for _, in := range []string{"file://outra-maquina/tmp/a.png", "https://x/a.png", "file:relativo.png"} {
		if _, ok := LocalFilePath(in); ok { t.Fatalf("%s aceito", in) }
	}
}
```

- [ ] **Step 2: Rodar e ver falhar** — `go test ./internal/media/` → FAIL (pacote não existe).
- [ ] **Step 3: Implementar** em `internal/media/media.go`. Ordem de nome = `sort.Strings` sobre o nome. Cap: se passar de `MaxItems`, manter uma janela de `MaxItems` itens que contenha a aberta (a partir de `max(0, idx-MaxItems/2)`).
- [ ] **Step 4: Rodar e ver passar** — `go test ./internal/media/` → PASS.
- [ ] **Step 5: Commit** — `git add internal/media && git commit -m "feat(media): imagens da pasta e caminho de link file:// local"`

### Task 2: registro de visualizações e servidor de mídia

**Files:**
- Create: `internal/media/registry.go`
- Modify: `internal/bridge/server.go` (`NewServer(assets fs.FS, media http.Handler, onConn func(c *Conn))`; caminho `rest` começando com `/media/` vai para `media` com `rest` sem o prefixo `/media`; `media == nil` → 404), `internal/bridge/bridge_test.go` (chamadas com `nil`), `internal/app/app.go` (passa o registro — ligado de fato na Task 4)
- Test: `internal/media/registry_test.go`, `internal/bridge/bridge_test.go`

**Interfaces:**
- Consumes: `View`, `Item` (Task 1).
- Produces:
  - `type Registry struct` (zero value pronto; seguro para goroutines)
  - `func (r *Registry) Set(v View) string` — substitui a visualização atual; devolve id aleatório novo.
  - `func (r *Registry) Clear(id string)` — esquece se for a atual.
  - `func (r *Registry) Item(id string, n int) (Item, bool)`
  - `func (r *Registry) ServeHTTP(w http.ResponseWriter, req *http.Request)` — caminho `/<id>/<n>`; MIME pela extensão (`mime.TypeByExtension`, com `image/svg+xml`, `image/avif`, `image/x-icon` garantidos); cabeçalhos dos Global Constraints; arquivo via `http.ServeContent` (abre na hora; sumiu → 404).

- [ ] **Step 1: Testes que falham**

```go
func TestRegistryServes(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "a.svg"), []byte("<svg/>"), 0o644)
	os.WriteFile(filepath.Join(d, "b.png"), []byte("png"), 0o644)
	var r Registry
	id := r.Set(View{Items: []Item{{Path: filepath.Join(d, "a.svg"), Name: "a.svg"}, {Path: filepath.Join(d, "b.png"), Name: "b.png"}}})
	srv := httptest.NewServer(&r); defer srv.Close()
	res, _ := http.Get(srv.URL + "/" + id + "/0")
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/svg+xml" ||
		res.Header.Get("X-Content-Type-Options") != "nosniff" || res.Header.Get("Cache-Control") != "no-store" ||
		!strings.Contains(res.Header.Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatalf("%d %v", res.StatusCode, res.Header)
	}
	res, _ = http.Get(srv.URL + "/" + id + "/1")
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/png" { t.Fatalf("%v", res.Header) }
}

func TestRegistryRejects(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "a.png"); os.WriteFile(p, []byte("x"), 0o644)
	var r Registry
	id := r.Set(View{Items: []Item{{Path: p, Name: "a.png"}}})
	srv := httptest.NewServer(&r); defer srv.Close()
	for _, path := range []string{"/" + id + "/1", "/" + id + "/-1", "/" + id + "/x", "/outro/0", "/" + id + "/0/..", "/" + id, "/"} {
		if res, _ := http.Get(srv.URL + path); res.StatusCode != 404 { t.Fatalf("%s → %d", path, res.StatusCode) }
	}
	os.Remove(p) // apagado depois de listar
	if res, _ := http.Get(srv.URL + "/" + id + "/0"); res.StatusCode != 404 { t.Fatal("apagado") }
	id2 := r.Set(View{Items: []Item{{Path: p, Name: "a.png"}}})
	if id2 == id { t.Fatal("id repetido") }
	if _, ok := r.Item(id, 0); ok { t.Fatal("antiga continua") }
	r.Clear(id2)
	if _, ok := r.Item(id2, 0); ok { t.Fatal("Clear") }
}
```

Em `bridge_test.go`: `TestMediaBehindToken` — `NewServer(assets, http.HandlerFunc(func(w, r){ w.Write([]byte(r.URL.Path)) }), …)`: `GET /<token>/media/abc/0` → 200 com corpo `/abc/0`; `GET /errado/media/abc/0` → 403; com `media == nil` → 404.

- [ ] **Step 2: Rodar e ver falhar** — `go test ./internal/media/ ./internal/bridge/` → FAIL (compilação).
- [ ] **Step 3: Implementar** `registry.go` e a rota no `server.go`; atualizar chamadas de `NewServer` (`app.go` passa `nil` por ora).
- [ ] **Step 4: Rodar e ver passar** — `go test -race ./internal/media/ ./internal/bridge/ ./internal/app/` → PASS.
- [ ] **Step 5: Commit** — `git commit -m "feat(media): registro de visualizações servido pela ponte"`

### Task 3: tela e sessão — OSC 7777, senha do painel e desvio de imagens

**Files:**
- Modify: `internal/screen/osc.go` (caso 7777), `internal/screen/screen.go` (`Options.GlzToken string`), `internal/session/session.go` (`Options.GlzToken`, `Options.ShowImage func(path string) error`; `childEnv` acrescenta `GLAZEMINAL_GLZ=<token>` quando não vazio; `onEvent` trata `EvShowImage`; `open` desvia imagem)
- Test: `internal/screen/osc_test.go` (ou arquivo de testes de OSC existente), `internal/session/session_test.go`

**Interfaces:**
- Consumes: `media.IsImage`, `media.LocalFilePath` (Task 1).
- Produces:
  - `type EvShowImage struct{ Path string }` em `screen` — emitido só com `glz=` igual a `Options.GlzToken` (não vazio), verbo `show`, base64 válido, caminho absoluto.
  - `session.Options.GlzToken string`, `session.Options.ShowImage func(path string) error` (nil = imagem segue o caminho antigo, xdg-open).
  - Desvio em `Session.open(text, kind)`: `kind=="path"` resolvido por `opener.Target` e `media.IsImage` → `ShowImage(abs)`; `kind=="url"` com `media.LocalFilePath` ok e `IsImage` → `ShowImage(p)`. Erro de `ShowImage` → toast `Não foi possível abrir: <erro>`.
  - `EvShowImage` → `ShowImage(path)` (fora do lock da tela: `go`), erro → mesmo toast.

- [ ] **Step 1: Testes que falham**

```go
// screen
func TestOSC7777Show(t *testing.T) {
	path := "/tmp/z ç;%#😀.png"
	b64 := base64.StdEncoding.EncodeToString([]byte(path))
	var got []string
	s := New(80, 24, Options{GlzToken: "seg", Event: func(e Event) { if ev, ok := e.(EvShowImage); ok { got = append(got, ev.Path) } }})
	s.Write([]byte("\x1b]7777;glz=seg;show;" + b64 + "\x07"))
	s.Write([]byte("\x1b]7777;glz=errada;show;" + b64 + "\x1b\\")) // cat de arquivo
	s.Write([]byte("\x1b]7777;show;" + b64 + "\x07"))
	s.Write([]byte("\x1b]7777;glz=seg;show;%%%\x07"))                                                      // base64 ruim
	s.Write([]byte("\x1b]7777;glz=seg;show;" + base64.StdEncoding.EncodeToString([]byte("rel.png")) + "\x07")) // relativo
	if len(got) != 1 || got[0] != path { t.Fatalf("%q", got) }
	s2 := New(80, 24, Options{Event: func(e Event) { if _, ok := e.(EvShowImage); ok { t.Fatal("sem senha configurada") } }})
	s2.Write([]byte("\x1b]7777;glz=;show;" + b64 + "\x07"))
}
```

```go
// session
func TestGlzEnv(t *testing.T) {
	env := childEnv(nil, "abc")
	if !slices.Contains(env, "GLAZEMINAL_GLZ=abc") { t.Fatal("sem GLAZEMINAL_GLZ") }
	if slices.ContainsFunc(childEnv(nil, ""), func(e string) bool { return strings.HasPrefix(e, "GLAZEMINAL_GLZ=") }) { t.Fatal("vazio") }
}

func TestOpenImageGoesToShowImage(t *testing.T) {
	// sessão de teste (helper existente) com Options.ShowImage gravando o caminho e Open gravando o alvo;
	// dir com "a b.png" e "x.txt":
	//  open("a b.png","path") → ShowImage(dir+"/a b.png"), Open não chamado
	//  open("file://"+url.PathEscape-style(dir+"/a b.png"),"url") → ShowImage(dir+"/a b.png")
	//  open("x.txt","path") → Open chamado, ShowImage não
	//  open("https://x/a.png","url") → Open chamado
	//  ShowImage devolvendo errors.New("sumiu") → toast com "Não foi possível abrir: sumiu"
}

func TestGlzSequenceReachesShowImage(t *testing.T) {
	// sessão com GlzToken "k" rodando `sh -c 'printf "\033]7777;glz=k;show;<b64>\007"; sleep 1'`
	// → ShowImage recebe o caminho (waitFor)
}
```

- [ ] **Step 2: Rodar e ver falhar** — `go test ./internal/screen/ ./internal/session/ -run 'OSC7777|Glz|OpenImage'` → FAIL.
- [ ] **Step 3: Implementar.** `childEnv(base []string, glz string) []string`. Caso 7777 no `osc()`: separar por `;` em `glz=…`, verbo, payload; comparação da senha em tempo constante (`subtle.ConstantTimeCompare`).
- [ ] **Step 4: Rodar e ver passar** — `go test -race ./internal/screen/ ./internal/session/` → PASS.
- [ ] **Step 5: Commit** — `git commit -m "feat(session): OSC 7777 do glz com senha do painel e imagens na visualização rápida"`

### Task 4: workspace — monta a visualização e liga tudo no app

**Files:**
- Create: `internal/workspace/quicklook.go`
- Modify: `internal/workspace/workspace.go` (`Options.Media *media.Registry`; `startPane` gera `GlzToken: rand.Text()` e passa `ShowImage`; `Handle`: `quicklook-close`, `quicklook-open`), `internal/app/app.go` (cria `&media.Registry{}`, passa ao workspace e ao `NewServer`)
- Test: `internal/workspace/quicklook_test.go`

**Interfaces:**
- Consumes: `media.List`, `media.Registry` (Tasks 1–2); `session.Options.GlzToken/ShowImage` (Task 3).
- Produces:
  - `func (w *Workspace) showImage(pane layout.PaneID, abs string) error` — `media.List`; `Media.Set`; guarda `{id, view}` atual; envia `{t:"quicklook", id, index, items:[{name,size}]}`. `Options.Media == nil` → erro `visualização indisponível`.
  - Mensagens da tela: `{t:"quicklook-close", text:id}` → `Media.Clear(id)`; `{t:"quicklook-open", text:id, n}` → `Options.Open(item.Path)` (o xdg-open de hoje) se `id` é o atual e `n` válido.
  - Campo usado de `bridge.ClientMsg`: `Text` para o id e `N` para o índice (já existem).

- [ ] **Step 1: Testes que falham** (`quicklook_test.go`, com `New(Options{Out: log, Media: &media.Registry{}, Open: grava})`, chamando `w.showImage` direto)

```go
func TestShowImageSendsQuicklook(t *testing.T) {
	// dir com a.png (3 bytes) e b.png; showImage(1, dir+"/b.png")
	// controle contém `"t":"quicklook"`, `"index":1`, `"name":"a.png"`, `"size":3`, e um "id" que Media.Item(id,1) resolve para b.png
}
func TestShowImageReplacesPrevious(t *testing.T) {
	// duas chamadas: Media.Item(id1,0) falha, Media.Item(id2,0) ok
}
func TestQuicklookCloseAndOpen(t *testing.T) {
	// Handle quicklook-open {Text:id, N:1} → Open recebeu dir+"/b.png"
	// Handle quicklook-open com id antigo ou N:9 → Open não chamado
	// Handle quicklook-close {Text:id} → Media.Item(id,0) falha
}
func TestShowImageNoRegistry(t *testing.T) {
	// Options sem Media → erro "visualização indisponível"
}
func TestPaneEnvHasGlz(t *testing.T) {
	// newWS(t, "sh", "-c", "echo G=${GLAZEMINAL_GLZ}") → saída do painel tem "G=" seguido de não vazio (waitFor no texto da tela)
}
```

- [ ] **Step 2: Rodar e ver falhar** — `go test ./internal/workspace/ -run 'Quicklook|ShowImage|PaneEnvHasGlz'` → FAIL.
- [ ] **Step 3: Implementar** e ligar no `app.go`.
- [ ] **Step 4: Rodar e ver passar** — `go vet ./... && go test -race ./internal/workspace/ ./internal/app/ ./internal/bridge/` → PASS.
- [ ] **Step 5: Commit** — `git commit -m "feat(workspace): visualização rápida das imagens da pasta"`

### Task 5: CLI `glz` e instalação do link

**Files:**
- Create: `internal/glz/glz.go`
- Modify: `cmd/glazeminal/main.go` (se `filepath.Base(os.Args[0]) == "glz"`: `os.Exit(glz.Run(os.Args[1:], os.Getenv, openTTY, os.Stdout, os.Stderr, versionLine()))` antes do `flag.Parse`), `Makefile` (`build` cria `bin/glz` como link para `glazeminal`), `scripts/install.sh` (link `glz` em `$bin`; remove no `--uninstall`), `scripts/dist.sh` (tarball leva o link `glz`; `.deb` leva `/usr/bin/glz → glazeminal`), `scripts/dist_test.sh` (confere os dois), docs (`docs/glz.md` novo + link no README)
- Test: `internal/glz/glz_test.go`

**Interfaces:**
- Consumes: `media.IsImage`, `media.FirstImage` (Task 1); formato da sequência (Task 3).
- Produces: `func Run(args []string, getenv func(string) string, tty func() (io.WriteCloser, error), stdout, stderr io.Writer, version string) int`.

- [ ] **Step 1: Testes que falham**

```go
func TestShowWritesSequenceToTTY(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "z ç;%#😀.png"); os.WriteFile(p, nil, 0o644)
	var tty, out, errb bytes.Buffer
	code := Run([]string{"show", p}, env("k"), ttyTo(&tty), &out, &errb, "glazeminal 1")
	want := "\x1b]7777;glz=k;show;" + base64.StdEncoding.EncodeToString([]byte(p)) + "\x1b\\"
	if code != 0 || tty.String() != want || out.Len() != 0 { t.Fatalf("%d %q %q", code, tty.String(), errb.String()) }
}
func TestShowRelativeAndDir(t *testing.T) {
	// t.Chdir(d) com b.png e a.png: Run(show, "b.png") manda o caminho absoluto de b.png;
	// Run(show, ".") e Run(show, d) mandam a.png
}
func TestShowErrors(t *testing.T) {
	// sem GLAZEMINAL_GLZ → 1, stderr "glz: só funciona dentro do Glazeminal\n", tty vazio
	// inexistente → 1, "glz: arquivo não encontrado: x.png\n"
	// x.txt existente → 1, "glz: não é uma imagem: x.txt\n"
	// pasta sem imagem → 1, "glz: nenhuma imagem em <pasta>\n"
	// tty que falha → 1, stderr começa com "glz: "
}
func TestUsage(t *testing.T) {
	// Run(nil) e Run({"tocar"}) → 2, stderr "uso: glz show <arquivo|pasta>\n"
	// Run({"--version"}) → 0, stdout "glazeminal 1\n"
}
```

(`env(tok)` devolve `getenv` com `GLAZEMINAL_GLZ=tok`; `ttyTo(buf)` devolve um `io.WriteCloser` sobre o buffer.)

- [ ] **Step 2: Rodar e ver falhar** — `go test ./internal/glz/` → FAIL.
- [ ] **Step 3: Implementar** `glz.go`, o desvio no `main.go` (`openTTY` = `os.OpenFile("/dev/tty", os.O_WRONLY, 0)`), Makefile, scripts e docs (`docs/glz.md`: `glz show`, Ctrl+clique/hints em imagem, teclas da visualização, limites ssh/tmux, a senha `GLAZEMINAL_GLZ`).
- [ ] **Step 4: Rodar e ver passar** — `go test ./internal/glz/ && make build && bin/glz; echo $?` → testes PASS; `bin/glz` imprime o uso e sai com 2. `make dist && scripts/dist_test.sh` → OK.
- [ ] **Step 5: Commit** — `git commit -m "feat(glz): glz show e o link glz nos pacotes"`

### Task 6: tela — a visualização

**Files:**
- Create: `ui/src/quicklook.ts`
- Modify: `ui/src/panes.ts` (campo `quicklook?: QuickLookOverlay`; `control` trata `quicklook`; captura de teclado como a Ajuda, com as teclas da visualização; abrir fecha Ajuda/Sobre/hints e vice-versa), `ui/src/style.css`, `README.md` (recurso + `glz show`), `CHANGELOG.md` ([Não lançado])
- Test: `ui/src/quicklook.test.ts`

**Interfaces:**
- Consumes: `{t:"quicklook", id, index, items:[{name,size}]}`; envia `{t:"quicklook-close", text:id}` ao fechar e `{t:"quicklook-open", text:id, n}` no **O** (Task 4). URL da imagem: `media/<id>/<n>` relativa à página.
- Produces:
  - `export interface QuickLookMsg { id: string; index: number; items: { name: string; size: number }[] }`
  - `export function formatSize(bytes: number): string` (regra dos Global Constraints)
  - `export class QuickLookOverlay { constructor(msg: QuickLookMsg, send: (m: object) => void, onClose: () => void); key(e: KeyboardEvent): boolean; destroy(): void }` — `key` trata ←/→/Home/End/Espaço/o/O/Esc; devolve true (consome) para tudo enquanto aberta. `destroy` envia `quicklook-close`.

- [ ] **Step 1: Testes que falham** (`// @vitest-environment happy-dom`)

```ts
describe('formatSize', () => {
  it('pt-BR curto', () => {
    expect(formatSize(120)).toBe('120 B');
    expect(formatSize(850 * 1024)).toBe('850 KB');
    expect(formatSize(2.3 * 1024 * 1024)).toBe('2,3 MB');
    expect(formatSize(1.2 * 1024 ** 3)).toBe('1,2 GB');
  });
});
const msg = { id: 'v1', index: 1, items: [{ name: 'a.png', size: 10 }, { name: 'b.png', size: 2_411_725 }, { name: 'c.png', size: 5 }] };
const k = (key: string) => new KeyboardEvent('keydown', { key });
describe('QuickLookOverlay', () => {
  it('mostra a imagem atual e o rodapé', () => {
    const o = new QuickLookOverlay(msg, () => {}, () => {});
    expect(document.querySelector('img')!.getAttribute('src')).toBe('media/v1/1');
    expect(document.body.textContent).toContain('b.png');
    expect(document.body.textContent).toContain('2,3 MB');
    expect(document.body.textContent).toContain('2 de 3');
    o.destroy();
  });
  it('setas e Home/End andam sem dar a volta', () => {
    const o = new QuickLookOverlay(msg, () => {}, () => {});
    const src = () => document.querySelector('img')!.getAttribute('src');
    o.key(k('ArrowRight')); expect(src()).toBe('media/v1/2');
    o.key(k('ArrowRight')); expect(src()).toBe('media/v1/2');
    o.key(k('Home')); expect(src()).toBe('media/v1/0');
    o.key(k('ArrowLeft')); expect(src()).toBe('media/v1/0');
    o.key(k('End')); expect(src()).toBe('media/v1/2');
    o.destroy();
  });
  it('Espaço alterna tamanho real e trocar de imagem volta a ajustar', () => {
    const o = new QuickLookOverlay(msg, () => {}, () => {});
    const box = document.querySelector('.quicklook')!;
    o.key(k(' ')); expect(box.classList.contains('actual')).toBe(true);
    o.key(k('ArrowRight')); expect(box.classList.contains('actual')).toBe(false);
    o.destroy();
  });
  it('O abre no visualizador e fecha; Esc fecha; destroy avisa o Go', () => {
    const sent: object[] = []; let closed = 0;
    const o = new QuickLookOverlay(msg, (m) => sent.push(m), () => closed++);
    o.key(k('o'));
    expect(sent).toContainEqual({ t: 'quicklook-open', text: 'v1', n: 1 });
    expect(closed).toBe(1);
    o.key(k('Escape')); expect(closed).toBe(2);
    o.destroy();
    expect(sent).toContainEqual({ t: 'quicklook-close', text: 'v1' });
    expect(document.querySelector('.quicklook')).toBeNull();
  });
  it('erro de carga mostra a mensagem', () => {
    const o = new QuickLookOverlay(msg, () => {}, () => {});
    document.querySelector('img')!.dispatchEvent(new Event('error'));
    expect(document.body.textContent).toContain('Não foi possível mostrar esta imagem.');
    o.destroy();
  });
  it('carga mostra as dimensões', () => {
    const o = new QuickLookOverlay(msg, () => {}, () => {});
    const img = document.querySelector('img')!;
    Object.defineProperty(img, 'naturalWidth', { value: 1920 }); Object.defineProperty(img, 'naturalHeight', { value: 1080 });
    img.dispatchEvent(new Event('load'));
    expect(document.body.textContent).toContain('1920×1080');
    o.destroy();
  });
});
```

- [ ] **Step 2: Rodar e ver falhar** — `cd ui && pnpm test --run quicklook` → FAIL (módulo não existe).
- [ ] **Step 3: Implementar** `quicklook.ts` (pré-carrega a seguinte com `new Image()`), Panes, CSS, README, CHANGELOG.
- [ ] **Step 4: Rodar e ver passar** — `make test` → exit 0; `cd ui && pnpm build` sem erro de tipo.
- [ ] **Step 5: Verificação no webrun** — `make build`; webrun com shell; no painel: `GLAZEMINAL_GLZ` presente; `bin/glz show <pasta de teste com 3 PNGs gerados>` (o glz do webrun precisa da senha do painel: rodar dentro do painel); conferir pelo cdp: overlay aparece, setas trocam `src`, Esc fecha; `printf` de `OSC 7777` com senha errada não abre; Ctrl+clique num caminho `.png` listado por `ls` abre a visualização. Capturas no scratchpad.
- [ ] **Step 6: Commit** — `git commit -m "feat(ui): visualização rápida de imagens"`
