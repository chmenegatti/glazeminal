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

**Pendente.** O `vttest` não está instalado nesta máquina e o download do código-fonte foi bloqueado durante a execução da fase. Para rodar:

```sh
sudo apt install vttest
glazeminal -- vttest        # menus 1, 2, 3, 6, 8 e 11.6, à mão
# ou sem janela, por roteiro: bin/vtrun -script vttest.roteiro -- vttest

git clone https://github.com/ThomasDickey/esctest2
glazeminal -- python3 esctest2/esctest/esctest.py --expected-terminal=xterm \
  --logfile=esctest.log --stop-on-failure=false
```

Registrar aqui a taxa de aprovação e as falhas por categoria. Falha que bloqueia o critério da fase vira issue no milestone da Fase 1; as demais vão para a Fase 2.

## Apps

Capturas da janela real em `docs/img/`, tiradas com `GDK_BACKEND=x11` e `import -window`. Os roteiros interativos rodaram no `vtrun`.

| App | Resultado | Como |
|-----|-----------|------|
| vim 9 | ok: syntax, status line, acentos (`-- INSERÇÃO --`), inserir texto | [captura](img/vim.png) + vtrun |
| neovim | ok: `:set number`, `50G`, tema escuro via OSC 11, régua | [captura](img/nvim.png) + vtrun |
| less | ok: `-N`, PageDown, busca `/150` | [captura](img/less.png) + vtrun |
| fzf | ok: lista, filtro `77`, marcador, contador, linha divisória | [captura](img/fzf.png) + vtrun |
| tmux | **pendente** (não instalado) | — |
| htop | **pendente** (não instalado) | — |
| mc | **pendente** (não instalado) | — |
| lazygit | **pendente** (não instalado) | — |

Achado e corrigido durante o checklist: o `_` sumia porque o glifo descia abaixo da altura da célula e era cortado no atlas. A linha de base agora sobe o bastante para o `_` caber (`ui/src/metrics.ts`).

Também é manual a digitação com IME e dead keys (`ação`, `é`, `ç`, `ñ`), colar no vim e o mouse no htop/mc. O GNOME no Wayland não aceita injeção de teclas por XTest na janela, então só dá para testar na mão.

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
