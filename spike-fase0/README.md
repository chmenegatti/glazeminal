# Spike Fase 0 — o WebView aguenta um terminal?

Código descartável. Responde uma pergunta só: a ponte Go ↔ WebView (Glaze) e o desenho no WebKitGTK têm latência e vazão aceitáveis para um terminal?

## O que tem aqui

| Arquivo | Papel |
|---|---|
| `vt.go` | Parser VT mínimo (C0, CSI, SGR 16/256/truecolor, scroll region, tela alternativa, UTF-8, caracteres largos) |
| `frame.go` | Codifica linhas sujas em frame binário (13 bytes/célula) |
| `main.go` | Janela Glaze, PTY, servidor loopback, controle de fluxo, cenários |
| `procstat.go` | CPU e PSS da árvore de processos (inclui os processos do WebKit) |
| `web/app.js` | Renderer canvas 2D, modo xterm.js, teclado, medições |
| `bench.sh` / `report.py` | Matriz completa e tabelas |

## Variáveis comparadas

- **Modo**: `canvas` (parser em Go, front só desenha) × `xterm-dom` / `xterm-webgl` (Go só repassa bytes, xterm.js 6 faz tudo).
- **Transporte**: `ws` (WebSocket binário em `127.0.0.1` com token) × `eval` (base64 via `Eval`, teclas via `Bind`).
- **Pilha**: GTK4 + webkitgtk-6.0 × GTK3 + webkit2gtk-4.1 (forçada com uma janela oculta descartável, porque o Glaze não expõe essa escolha).

## Cenários

- **latency**: `cat` em modo canônico (o kernel faz o eco). O JS manda uma tecla e mede três tempos: até o eco chegar (**ponte**), até ser desenhado (**desenho**) e até o próximo rAF (**tela**, aproximação de quando aparece). Não inclui a entrada do SO nem o compositor; medir de ponta a ponta exige câmera/typometer, e o typometer não funciona no Wayland.
- **flood**: `cat` de 100 MB com cores e UTF-8. Mede o tempo do `cat`, o tempo até a tela final, a CPU total e os intervalos entre rAFs (se a UI trava).
- **idle**: `sleep`; mede a CPU da árvore em repouso por 10 s.

## Rodar

```bash
go test -bench .                       # vazão do parser
go run . -mode canvas                  # interativo (seu $SHELL)
./bench.sh results.jsonl               # matriz completa (~15 min, abre janelas)
python3 report.py results.jsonl
```

## Resultado

Ver [RESULTADO.md](RESULTADO.md).
