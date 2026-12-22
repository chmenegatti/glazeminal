# Conformidade e desempenho — Fase 1

Medições de 2026-12-13, Linux (GNOME, Wayland com XWayland), WebKitGTK 6 (GTK4), Go 1.26.1.

## Como testar sem janela: `vtrun`

`tools/vtrun` roda um programa num PTY ligado ao mesmo núcleo do terminal (`internal/vt` + `internal/screen`). Ele segue um roteiro de teclas e imprime a tela em texto. Serve para suítes interativas e para conferir apps sem depender de foco de janela.

```sh
go build -o bin/vtrun ./tools/vtrun
printf 'wait 800ms\nsend "77"\nwait 300ms\ndump\nsend "\\r"\n' > roteiro
bin/vtrun -cols 50 -rows 8 -script roteiro -- sh -c 'seq 200 | fzf'
```

Instruções do roteiro:
- `wait <duração>`
- `send "<string Go>"`
- `key <code DOM>`, codificada como o front codifica.
- `dump` mostra o texto; `attrs` mostra o texto com atributos.

## vttest e esctest2

Os dois rodaram sem janela pelo `vtrun`: vttest 2.7 (20251205), compilado dos fontes, e esctest2 do repositório do Thomas Dickey.

### vttest

| Menu | Resultado |
|------|-----------|
| 1. Movimentos de cursor | ok, exceto a moldura em 132 colunas (a largura é a da janela) |
| 2. Recursos de tela | ok: wrap, tabs, regiões de scroll, origin mode, SGR, DECSC/DECRC com DEC Special Graphics. As telas "132 column mode" ficam com 80 colunas |
| 3. Conjuntos de caracteres | DEC Special Graphics, British (`ESC ( A`, `#`→`£`) e Latin-1 suplementar via SO (`ESC - A`) mapeados; os dois últimos conferidos por teste unitário na Fase 2d |
| 6. Relatórios | DSR 5/6, DA1, DA2, DA3 e DECREQTPARM ok. O vttest marca o `52` (clipboard) do DA1 como desconhecido |
| 8. VT102 (inserir/apagar) | ok em 80 colunas; a segunda passada presume 132 colunas |
| 11.6. Cores ISO 6429 | ok: SGR 0, BCE em ED/EL/ECH |

O vttest ajudou a achar e corrigir estes problemas:
- faltavam os charsets G0..G3 com DEC Special Graphics (SI/SO e DECSC), e as bordas de ncurses saíam como `qqqq`;
- faltava o DECCOLM com `?40`, que limpa a tela, zera as margens e leva o cursor ao início;
- não havia resposta ao DECREQTPARM.

### esctest2

Comando:

```sh
bin/vtrun -cols 80 -rows 25 -script <(printf 'waitexit 20m\n') -- \
  python3 esctest.py --expected-terminal=xterm --xterm-checksum=400 --timeout=0.3 --force --logfile=esctest.log
```

**613 de 640 passam (96%)** na rodada da Fase 2d (2026-12-14); 8 são bugs conhecidos do próprio esctest e 19 falham. Na Fase 1 eram 526; a primeira rodada deu 275 (sem DECRQCRA o esctest não lê a tela, e sem `CSI 18 t` nem começa).

| Falhas | Categoria | Destino |
|--------|-----------|---------|
| 18 | XtermWinops (mover, redimensionar, iconificar, ler título) | fora do escopo; ler o título fica desligado de propósito (vetor de ataque) |
| 1 | RIS do modo de título (`test_RIS_ResetTitleMode`) | fora do escopo: o teste lê o título da janela |

Entraram na Fase 2d: DECRQSS (SGR, DECSTBM, DECSCUSR, DECSCA, DECSCL, DECSACE, linha de status), XTREPORTSGR, DECDSR (variantes `?xx n` do VT420), cores especiais em OSC 5/105 e em OSC 4 a partir do índice 256, e XTGETTCAP só para `Co` (o esctest acha as cores especiais por ele).

Os 44 testes de DECCARA/DECRARA passaram a passar com o XTREPORTSGR, mas as duas sequências **não** foram implementadas (o teste só confere o SGR lido de volta). Ficam para quando algum app pedir. DECSLRM no DECRQSS responde "desconhecido": não há margens laterais (DECLRMM).

Corrigido durante a rodada da Fase 1: DECRQCRA, XTWINOPS 18/19/22/23, DECID.

Fase 4 (imagens): o DA1 anuncia sixel (atributo 4); XTSMGRAPHICS (`CSI ? Pi ; Pa ; Pv S`) responde 256 cores e 4096 × 4096; XTWINOPS 14 e 16 informam a área e a célula em pixels; DECSDM (modo 80). Ver [midia.md](midia.md).

## Apps

Capturas da janela real em `docs/img/`, tiradas com `GDK_BACKEND=x11` e `import -window`. Os roteiros interativos rodaram no `vtrun`.

| App | Resultado | Como |
|-----|-----------|------|
| vim 9 | ok: syntax, status line, acentos (`-- INSERÇÃO --`), inserir texto | [captura](img/vim.png) + vtrun |
| neovim | ok: `:set number`, `50G`, tema escuro via OSC 11, régua | [captura](img/nvim.png) + vtrun |
| less | ok: `-N`, PageDown, busca `/150` | [captura](img/less.png) + vtrun |
| fzf | ok: lista, filtro `77`, marcador, contador, linha divisória | [captura](img/fzf.png) + vtrun |
| tmux | ok: barra de status, painéis (validado pelo dono na janela) | janela |
| htop | ok: barras de CPU/memória, cores, abas, rodapé F1–F10 (validado pelo dono) | janela |
| mc | ok: painéis, bordas DEC, menus, rodapé (validado pelo dono) | janela |
| lazygit | ok: painéis, bordas, diff colorido, pop-up (validado pelo dono) | janela |

Achado e corrigido durante o checklist: o `_` sumia porque o glifo descia abaixo da altura da célula e era cortado no atlas. A linha de base agora sobe o bastante para o `_` caber (`ui/src/metrics.ts`).

Digitação com IME e dead keys (`ação`, `é`, `ç`, `ñ`), colar no vim e mouse no htop/mc: validados à mão pelo dono do projeto (o GNOME no Wayland não aceita injeção de teclas por XTest). Achados e corrigidos: clique do meio colava duas vezes; ícones Nerd Font saíam como quadrados.

## Desempenho

### Benchmarks (`go test -bench . ./internal/vt/ ./internal/screen/`)

| Benchmark | Resultado | Meta |
|-----------|-----------|------|
| `BenchmarkParser` | **792 MB/s**, 0 alocações | ≥ 200 MB/s ✔ |
| `BenchmarkScrollFlood` (tela + scrollback) | **152 MB/s** | 150 MB/s ✔ |

### Flood de 100 MB na janela

Comando: `glazeminal -perf -- bash -c 'cat flood100.txt'`, com o mesmo arquivo do spike (cores + UTF-8). Foram 3 execuções.

| Execução | Drenagem | Maior desenho | Maior espera frame → desenho |
|----------|----------|---------------|------------------------------|
| 1 | 950 ms | 17 ms | 15 ms |
| 2 | 1039 ms | 18 ms | 14 ms |
| 3 | 1080 ms | 16 ms | 17 ms |

Critério "nenhum rAF > 50 ms": ✔. Drenagem dentro da faixa do spike (canvas 0,8–1,0 s; xterm.js 1,7–2,7 s; Ghostty 0,63 s).

`-perf` registra no stderr, a cada segundo, o maior tempo de desenho e a maior espera entre um frame chegar e ser desenhado.

### Flood com vários painéis (Fase 2a)

Arquivo de 100 MB (base64), `time cat`.

| Ambiente | Drenagem |
|----------|----------|
| Janela Glaze 1000×700, painel único (3 execuções) | 0,92 / 0,92 / 0,94 s |
| Chrome via `tools/webrun`, 2560 px, painel único | 1,42 / 1,49 s |
| Chrome via `tools/webrun`, 2560 px, 3 painéis (flood num deles) | 1,62 / 1,64 s |

Sem regressão na janela em relação à Fase 1. Com outros painéis abertos o flood fica ~10% mais lento.

`tools/webrun` sobe o Glazeminal sem janela e imprime a URL; serve para testar o front num navegador comum (DevTools, automação), já que o Wayland bloqueia injeção de teclado na janela.

## Latência por câmera (#16)

Procedimento para o dono do projeto:

1. Celular em câmera lenta a 240 fps, enquadrando o teclado e a tela.
2. Rodar três cenários, um por vez, cada um com `cat` esperando entrada (`cat > /dev/null` não serve; use `cat`, que ecoa):
   - Ghostty
   - `glazeminal`
   - `glazeminal -desync`, que usa canvas `desynchronized` e desenha sem esperar o rAF.
3. Em cada cenário, tocar 30 teclas espaçadas.
4. No vídeo, contar os frames entre a tecla chegar ao fundo e o caractere aparecer. Latência = frames × 4,17 ms.
5. Anotar mediana e p99 de cada cenário na #16.

Meta da Fase 0: mediana < 15 ms e p99 < 30 ms acima do Ghostty.
