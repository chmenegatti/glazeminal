# Resultado — Fase 0 (2026-12-13)

**Decisão: seguir.** Arquitetura escolhida: **parser VT em Go + renderer canvas 2D + WebSocket binário em loopback**, na pilha padrão do Glaze (GTK4).

Máquina: i7-1255U, Linux, Wayland, tela de 60 Hz. Janela 1200×800, fonte 14 px. 300 amostras de latência por configuração; flood com 100 MB (cores + UTF-8).

## Achados

1. **A ponte não é gargalo.** O eco chega ao JS em ~1 ms (p99 2–3 ms) em todas as combinações. WebSocket e `Eval` empatam na latência.
2. **A latência é ditada pelo ciclo de frames do WebKit, não pelo nosso código.** xterm.js e nosso canvas dão os mesmos números: ~10 ms até desenhar (espera do próximo rAF) e ~27 ms (p99 35) até o rAF seguinte, que é a aproximação de "apareceu na tela". Nenhuma escolha de arquitetura muda isso.
3. **Parser em Go + canvas ganha com folga na enxurrada.** Em 100 MB: 0,8–1,0 s contra 1,7–2,7 s do xterm.js, usando 3× menos CPU e 2,5× menos memória, e a UI fica fluida (rAF máx. 17–25 ms, nenhum travamento > 50 ms). O xterm.js trava a UI (até 96 ms). Ghostty, nativo com GPU: 0,63 s. Ficamos a 1,3–1,5× dele.
4. **GTK3 e GTK4 empatam.** Fica a pilha padrão (GTK4).
5. **Ocioso: 0,2 % de CPU.** Memória: ~190–210 MB de PSS, praticamente o piso do WebKit (processos web + rede). Um terminal nativo usa 30–80 MB, e esse é o preço do WebView.

## Contra o critério do plano

| Critério | Medido (canvas + ws, GTK4) | Situação |
|---|---|---|
| Latência mediana < 15 ms | 10 ms até desenhar · 27 ms até o próximo frame | ✅ até desenhar / ⚠️ até a tela |
| Latência p99 < 30 ms | 18 ms até desenhar · 34 ms até o próximo frame | ✅ / ⚠️ |
| 100 MB não travam a UI | rAF máx. 19 ms, 0 travamentos | ✅ |
| CPU ociosa sem saída | 0,2 % | ✅ |

O ⚠️ vem do ciclo de composição do WebKit (~1 frame a mais), igual para qualquer front no WebView. O critério do plano não dizia qual dos dois pontos valia. Terminais nativos também esperam o vsync, então a diferença real contra eles **não dá para saber sem medir de ponta a ponta**. Isso precisa de câmera lenta (celular a 240 fps filmando tecla + tela, Ghostty × spike), porque o typometer não funciona no Wayland.

## Pendências levadas para a Fase 1

- Medição com câmera (Ghostty × spike) para fechar a questão da latência.
- Testar `getContext('2d', { desynchronized: true })` e desenhar direto ao receber o frame, fora do rAF, para tentar cortar o frame extra.
- Frame mais enxuto (hoje são 13 bytes por célula, sem compressão), embora a ponte já não seja gargalo.
- Parser a 217 MB/s em um núcleo (`go test -bench .`). Otimizar o caminho ASCII se o flood virar prioridade.

## Números completos


### latency

| gtk | modo | transporte | ponte p50 ms | ponte p99 | desenho p50 | desenho p99 | tela p50 | tela p99 | perdidas |
|---|---|---|---|---|---|---|---|---|---|
| gtk3 | canvas | eval | 1 | 2 | 10 | 19 | 27 | 35 | 0 |
| gtk3 | canvas | ws | 1 | 2 | 11 | 18 | 28 | 35 | 0 |
| gtk3 | xterm-dom | eval | 1 | 2 | 11 | 19 | 27 | 35 | 0 |
| gtk3 | xterm-dom | ws | 1 | 2 | 11 | 18 | 27 | 35 | 0 |
| gtk3 | xterm-webgl | eval | 1 | 3 | 11 | 19 | 28 | 35 | 0 |
| gtk3 | xterm-webgl | ws | 1 | 2 | 10 | 19 | 27 | 35 | 0 |
| gtk4 | canvas | eval | 1 | 2 | 10 | 18 | 27 | 35 | 0 |
| gtk4 | canvas | ws | 1 | 2 | 10 | 18 | 27 | 34 | 0 |
| gtk4 | xterm-dom | eval | 1 | 2 | 11 | 18 | 28 | 35 | 0 |
| gtk4 | xterm-dom | ws | 1 | 2 | 10 | 18 | 26 | 35 | 0 |
| gtk4 | xterm-webgl | eval | 1 | 3 | 11 | 19 | 28 | 35 | 0 |
| gtk4 | xterm-webgl | ws | 1 | 2 | 11 | 18 | 27 | 35 | 0 |

### flood

| gtk | modo | transporte | cat 100MB ms | até a tela final ms | CPU s | frames desenhados | rAF p99 ms | rAF máx ms | >50ms | PSS MB |
|---|---|---|---|---|---|---|---|---|---|---|
| - | ghostty | - | 635 | — | — | — | — | — | — | — |
| gtk3 | canvas | eval | 870.6 | 895.3 | 1.9 | 53 | 20 | 20 | 0 | 210.2 |
| gtk3 | canvas | ws | 811.5 | 834.3 | 1.7 | 50 | 17 | 17 | 0 | 209.4 |
| gtk3 | xterm-dom | eval | 2645.9 | 2666.5 | 8.4 | 128 | 45 | 47 | 0 | 556.1 |
| gtk3 | xterm-dom | ws | 2515.8 | 2536.4 | 6.4 | 138 | 40 | 43 | 0 | 522.8 |
| gtk3 | xterm-webgl | eval | 2515.7 | 2537.7 | 8.2 | 91 | 96 | 96 | 2 | 517.6 |
| gtk3 | xterm-webgl | ws | 1753.2 | 1774.0 | 5.5 | 89 | 51 | 51 | 1 | 456.0 |
| gtk4 | canvas | eval | 857.6 | 877.2 | 1.8 | 53 | 25 | 25 | 0 | 205.3 |
| gtk4 | canvas | ws | 981.3 | 1006.0 | 1.9 | 61 | 19 | 19 | 0 | 205.7 |
| gtk4 | xterm-dom | eval | 2713.2 | 2739.3 | 8.2 | 131 | 47 | 49 | 0 | 560.5 |
| gtk4 | xterm-dom | ws | 1987.2 | 2021.1 | 5.8 | 106 | 37 | 45 | 0 | 508.9 |
| gtk4 | xterm-webgl | eval | 2583.7 | 2608.1 | 8.3 | 91 | 68 | 68 | 1 | 510.6 |
| gtk4 | xterm-webgl | ws | 1681.3 | 1692.9 | 5.4 | 84 | 52 | 52 | 2 | 472.9 |

### idle

| gtk | modo | transporte | CPU ocioso % | PSS MB |
|---|---|---|---|---|
| gtk3 | canvas | eval | 0.3 | 190.4 |
| gtk3 | canvas | ws | 0.2 | 191.5 |
| gtk3 | xterm-dom | eval | 0.9 | 204.6 |
| gtk3 | xterm-dom | ws | 0.8 | 203.8 |
| gtk3 | xterm-webgl | eval | 0.8 | 228.7 |
| gtk3 | xterm-webgl | ws | 0.8 | 227.1 |
| gtk4 | canvas | eval | 0.2 | 193.6 |
| gtk4 | canvas | ws | 0.2 | 192.9 |
| gtk4 | xterm-dom | eval | 0.9 | 205.4 |
| gtk4 | xterm-dom | ws | 0.7 | 205.5 |
| gtk4 | xterm-webgl | eval | 0.8 | 226.6 |
| gtk4 | xterm-webgl | ws | 0.7 | 225.8 |
