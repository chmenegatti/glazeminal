# Glazeminal

**Ideia** — Emulador de terminal desktop em Go + [Glaze](https://github.com/crgimenes/glaze) (WebView sem CGo), parser VT próprio, splits estilo Tilix + abas, configuração 100% visual, mídia rica (imagem, vídeo, música), chat de IA multi-provedor embutido, servidor MCP e plugins instaláveis do GitHub.

**Problema** — Terminais rápidos (Ghostty, Alacritty, Kitty) se configuram por arquivo e não têm mídia nem IA de verdade; os que têm UI amigável (Tilix) param no texto. Nenhum junta desempenho, configuração por clique, mídia, IA e extensão num só lugar.

**Status** — `em-andamento`. Fases 0 e 1 concluídas; Fases 2a (abas e splits), 2b (configuração) e 2c (shell integration, busca, hints, links) e 2d (restauração de sessão, conformidade) prontas; Fases 3a (tela de preferências) e 3b (perfis) prontas. Plano em [PLANO.md](PLANO.md). Fase 0 concluída: [spike-fase0/RESULTADO.md](spike-fase0/RESULTADO.md). Repo privado [chmenegatti/glazeminal](https://github.com/chmenegatti/glazeminal): milestones por fase e issues #1–#73.

**Atalhos padrão** (todos configuráveis; ver [docs/config.md](docs/config.md))

| Atalho | Ação |
|---|---|
| F1 | Ajuda: todos os atalhos (com os da sua config) e onde configurar |
| Ctrl+, | Preferências: tema, fonte, cursor, shell e mais, com preview ao vivo |
| Ctrl+Shift+, | Trocar de perfil (tema, fonte e shell de uma vez) |
| Ctrl+Shift+. | Trocar de tema, com prévia ao vivo |
| Ctrl+Shift+T | Nova aba |
| Ctrl+Shift+W | Fechar painel |
| Ctrl+Alt+R ou Ctrl+Shift+E | Dividir lado a lado |
| Ctrl+Alt+D ou Ctrl+Shift+O | Dividir em cima e embaixo (no GNOME, Ctrl+Alt+D mostra a área de trabalho) |
| Alt+setas | Foco no painel vizinho |
| Ctrl+Shift+X | Maximizar/restaurar o painel |
| Ctrl+PageUp / Ctrl+PageDown | Aba anterior / próxima |
| Ctrl+Alt+S | Sincronizar a digitação entre os painéis da aba |
| Ctrl+Shift+arrastar | Mover o painel para um lado de outro |
| Ctrl+Shift+F | Buscar no histórico (regex; Enter/Shift+Enter navegam, Esc fecha) |
| Ctrl+Shift+↑ / Ctrl+Shift+↓ | Prompt anterior / próximo |
| Ctrl+Shift+H | Hints: letra abre URL/caminho, Shift+letra copia (também hashes e IPs) |
| Ctrl+clique | Abrir link (OSC 8 ou URL no texto) |
| Botão direito | Menu: copiar, colar, selecionar tudo, abrir/copiar link, dividir, nova aba, fechar, buscar, hints, preferências, abrir a configuração, ajuda (Shift+botão direito em vim/htop) |
| Barra de abas | Botões de nova aba, dividir à direita/abaixo e buscar; ☰ abre perfil, tema, preferências, configuração, hints e ajuda |

Configuração pela tela de preferências (Ctrl+,) ou em `~/.config/glazeminal/config.toml`, aplicada ao salvar: tema (10 embutidos + os seus, com editor de cores que salva uma cópia e importação de iTerm2, Ghostty, Alacritty, Windows Terminal, Gogh e base16), fonte, cursor, scrollback, shell e atalhos. Referência em [docs/config.md](docs/config.md).

Instalar no menu do usuário, com ícone: `make install-desktop` (binário em `~/.local/bin`, ícones no tema hicolor e `glazeminal.desktop`). O ícone fica em `assets/icons/glazeminal.svg`; `make icons` regera os PNGs.

Shell integration automática para bash, zsh e fish (sem mexer nos seus arquivos): marca onde cada prompt e comando começa, e um comando que demora 10 s ou mais e termina fora de vista gera notificação do desktop e um ponto na aba.

Novo painel ou aba abre no diretório do painel em foco (OSC 7 ou o processo em primeiro plano).

Fechar a janela e abrir de novo restaura as abas, os splits e o diretório de cada painel (`restore_session`); sair do último shell começa limpo na próxima vez.

**Notas**
- Glaze: pure-Go port do webview/webview via purego; WKWebView (macOS), WebKitGTK (Linux), WebView2 (Windows). Projeto de fev/2026, 1 mantenedor.
- Maior risco: vazão/latência da ponte Go↔WebView e desempenho de canvas no WebKitGTK. Fase 0 é spike go/no-go disso.
- Núcleo VT isolado do renderizador: se o WebView não aguentar, troca o front sem jogar fora o parser.
- Referências: Tilix (splits, perfis, UI de config), Ghostty (conformidade VT, shell integration), Alacritty (render rápido, simplicidade), Kitty (graphics protocol, kittens), WezTerm (multiplexador, Lua), Warp (blocos por comando).
