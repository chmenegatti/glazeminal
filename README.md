# terminal-glaze (nome provisório)

**Ideia** — Emulador de terminal desktop em Go + [Glaze](https://github.com/crgimenes/glaze) (WebView sem CGo), parser VT próprio, splits estilo Tilix + abas, configuração 100% visual, mídia rica (imagem, vídeo, música), chat de IA multi-provedor embutido, servidor MCP e plugins instaláveis do GitHub.

**Problema** — Terminais rápidos (Ghostty, Alacritty, Kitty) se configuram por arquivo e não têm mídia nem IA de verdade; os que têm UI amigável (Tilix) param no texto. Nenhum junta desempenho, configuração por clique, mídia, IA e extensão num só lugar.

**Status** — `explorando`. Plano em [PLANO.md](PLANO.md). Fase 0 concluída: [spike-fase0/RESULTADO.md](spike-fase0/RESULTADO.md). Repo privado [chmenegatti/terminal-glaze](https://github.com/chmenegatti/terminal-glaze): milestones por fase e issues #1–#73.

**Notas**
- Glaze: pure-Go port do webview/webview via purego; WKWebView (macOS), WebKitGTK (Linux), WebView2 (Windows). Projeto de fev/2026, 1 mantenedor.
- Maior risco: vazão/latência da ponte Go↔WebView e desempenho de canvas no WebKitGTK. Fase 0 é spike go/no-go disso.
- Núcleo VT isolado do renderizador: se o WebView não aguentar, troca o front sem jogar fora o parser.
- Referências: Tilix (splits, perfis, UI de config), Ghostty (conformidade VT, shell integration), Alacritty (render rápido, simplicidade), Kitty (graphics protocol, kittens), WezTerm (multiplexador, Lua), Warp (blocos por comando).
