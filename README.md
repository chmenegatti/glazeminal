# Glazeminal

**Ideia** — Emulador de terminal desktop em Go + [Glaze](https://github.com/crgimenes/glaze) (WebView sem CGo), parser VT próprio, splits estilo Tilix + abas, configuração 100% visual, mídia rica (imagem, vídeo, música), chat de IA multi-provedor embutido, servidor MCP e plugins instaláveis do GitHub.

**Problema** — Terminais rápidos (Ghostty, Alacritty, Kitty) se configuram por arquivo e não têm mídia nem IA de verdade; os que têm UI amigável (Tilix) param no texto. Nenhum junta desempenho, configuração por clique, mídia, IA e extensão num só lugar.

**Status** — `em-andamento`. Fases 0 e 1 concluídas; Fase 2a (abas e splits) pronta. Plano em [PLANO.md](PLANO.md). Fase 0 concluída: [spike-fase0/RESULTADO.md](spike-fase0/RESULTADO.md). Repo privado [chmenegatti/glazeminal](https://github.com/chmenegatti/glazeminal): milestones por fase e issues #1–#73.

**Atalhos (padrão do Tilix)**

| Atalho | Ação |
|---|---|
| Ctrl+Shift+T | Nova aba |
| Ctrl+Shift+W | Fechar painel |
| Ctrl+Alt+R / Ctrl+Alt+D | Dividir lado a lado / em cima e embaixo |
| Alt+setas | Foco no painel vizinho |
| Ctrl+Shift+X | Maximizar/restaurar o painel |
| Ctrl+PageUp / Ctrl+PageDown | Aba anterior / próxima |
| Ctrl+Alt+S | Sincronizar a digitação entre os painéis da aba |
| Ctrl+Shift+arrastar | Mover o painel para um lado de outro |

Instalar no menu do usuário, com ícone: `make install-desktop` (binário em `~/.local/bin`, ícones no tema hicolor e `glazeminal.desktop`). O ícone fica em `assets/icons/glazeminal.svg`; `make icons` regera os PNGs.

Novo painel ou aba abre no diretório do painel em foco (OSC 7 ou o processo em primeiro plano).

**Notas**
- Glaze: pure-Go port do webview/webview via purego; WKWebView (macOS), WebKitGTK (Linux), WebView2 (Windows). Projeto de fev/2026, 1 mantenedor.
- Maior risco: vazão/latência da ponte Go↔WebView e desempenho de canvas no WebKitGTK. Fase 0 é spike go/no-go disso.
- Núcleo VT isolado do renderizador: se o WebView não aguentar, troca o front sem jogar fora o parser.
- Referências: Tilix (splits, perfis, UI de config), Ghostty (conformidade VT, shell integration), Alacritty (render rápido, simplicidade), Kitty (graphics protocol, kittens), WezTerm (multiplexador, Lua), Warp (blocos por comando).
