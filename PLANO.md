# Plano — Glazeminal

Princípio: **terminal usável no dia a dia antes de mídia e IA.** Cada fase termina com critério de **seguir / parar**. Linux primeiro (ambiente principal), macOS e Windows depois.

## 1. Visão

Terminal moderno que pega o melhor de cada um:

| De quem | O que pegar |
|---|---|
| Tilix | Splits em mosaico (horizontal/vertical, arrastar, redimensionar), abas, perfis, tela de preferências completa, sincronizar input entre painéis |
| Ghostty | Conformidade VT séria, shell integration (OSC 133/7), temas embutidos, defaults bons |
| Alacritty | Render rápido, baixa latência, scrollback eficiente, vi-mode de seleção |
| Kitty | Graphics protocol, hints (clicar/copiar URLs, caminhos, hashes), kittens → vira nosso sistema de plugins |
| WezTerm | Multiplexador embutido, layouts salvos |
| Warp | Blocos por comando (saída agrupada, copiar/compartilhar bloco), paleta de comandos |

Diferenciais próprios:
- **Configuração 100% visual**: tudo editável por clique; arquivo existe, mas é detalhe.
- **Mídia de verdade**: imagem, vídeo e áudio inline ou em painel, player de música.
- **IA**: chat lateral com Claude, GPT, Gemini e modelos abertos (Ollama/LM Studio/vLLM/OpenRouter), usando o contexto do terminal.
- **Servidor MCP**: agentes (Claude Code, Codex, etc.) controlam o terminal com permissão.
- **Plugins do GitHub**: `owner/repo` → instala, sandbox, permissões.

### Não-objetivos (v1)
- Ser mais rápido que Alacritty/Ghostty. Meta é "rápido o bastante para não perceber".
- Multiplexador remoto (attach em servidor estilo tmux/WezTerm SSH domains).
- Executar comando sugerido pela IA sem confirmação.
- Loja de plugins com servidor próprio (GitHub é o registro).

### Anti-objetivos (falha mesmo funcionando)
- Digitar e sentir atraso.
- `vim`, `htop`, `tmux`, `less`, `fzf` quebrando a tela.
- IA ou plugin lendo/rodando coisa sem o usuário saber.
- Chave de API em texto puro no disco.

## 2. Arquitetura

```
┌──────────────────────── Processo Go ─────────────────────────┐
│                                                              │
│  pty/         PTY por painel (creack/pty; ConPTY no Windows) │
│    │ bytes                                                   │
│  vt/          parser (máquina de estados DEC/vt100.net)      │
│    │ ações                                                   │
│  screen/      grade de células, atributos, scrollback,       │
│               tela alternativa, modos, reflow, damage track  │
│    │ diffs por frame                                         │
│  session/     árvore de layout (abas → splits → painéis)     │
│  config/      perfis, temas, fontes, atalhos (TOML + watch)  │
│  media/       kitty graphics, sixel, iTerm2, OSC próprio     │
│  ai/          provedores, chat, contexto, cliente MCP        │
│  mcpserver/   servidor MCP (stdio + HTTP local com token)    │
│  plugins/     wazero (WASM), manifestos, permissões, GitHub  │
│  bridge/      WebSocket binário loopback + Bind do Glaze     │
│                                                              │
└────────────────────────────┬─────────────────────────────────┘
                             │ frames binários / eventos
┌────────────────────────────┴─────────────────────────────────┐
│ WebView (Glaze)                                              │
│  renderer/   canvas por painel, atlas de glifos, cursor,     │
│              seleção, camada de mídia (<img>/<video>/<audio>) │
│  ui/         abas, splits, preferências, chat, paleta,       │
│              gerenciador de plugins (React + TypeScript)     │
└──────────────────────────────────────────────────────────────┘
```

Decisões (minhas, para revisar):

1. **Parser VT em Go, front só desenha.** Toda a lógica de terminal fica testável em Go puro, sem WebView. `vt/` + `screen/` viram um pacote independente que dá para publicar sozinho.
2. **Ponte por WebSocket binário em loopback**, não `Bind`/`Eval`. Formato de frame próprio (linhas alteradas + células compactas). Agrupado por frame (~16 ms) ou na hora quando for só eco de tecla. `Bind` fica só para comandos de UI. Token aleatório por sessão no handshake.
3. **Renderer canvas 2D primeiro**, WebGL opcional depois. Canvas 2D é mais previsível no WebKitGTK.
4. **UI em React + TypeScript + Vite**, empacotado no binário (`embed`) e servido pelo `app://` do Glaze.
5. **Config em TOML** em `~/.config/glazeminal/`. A UI lê e grava esse arquivo; mudança no arquivo recarrega ao vivo.
6. **Plugins em WASM via wazero** (pure Go, sem CGo, sandbox) mais um front opcional em HTML/JS dentro de iframe isolado.
7. **Segredos no keyring do sistema** (`zalando/go-keyring`, Secret Service via D-Bus no Linux).
8. **MCP com SDK oficial Go** (`modelcontextprotocol/go-sdk`) para servidor e cliente.

## 3. Funcionalidades por área

### 3.1 Núcleo VT
- Parser: C0/C1, ESC, CSI, OSC, DCS, APC (para o kitty graphics), UTF-8, caracteres largos (East Asian Width, emoji, ZWJ) e combinantes.
- Tela: SGR completo (16/256/truecolor, sublinhado estilizado e colorido), DECSTBM, origin mode, tabs, insert/delete, tela alternativa (1049), bracketed paste, focus events, mouse (1000/1002/1003/1006), sync output (2026), modo de teclado do kitty (CSI u).
- OSC: 0/2 (título), 4/10/11/12 (cores), 7 (cwd), 8 (hyperlinks), 52 (clipboard com permissão), 133 (shell integration), 1337 (iTerm2).
- Scrollback em ring buffer com limite configurável. Reflow no redimensionamento.
- Testes: tabelas golden por sequência, `vttest`, `esctest2` e fuzzing do parser com `go test -fuzz`.

### 3.2 Janela, abas e splits (Tilix)
- Árvore: janela → abas → splits (H/V, aninhados) → painel.
- Arrastar painel para reorganizar, arrastar a borda para redimensionar, maximizar o painel temporariamente.
- Novo split herda o cwd do painel atual (via OSC 7).
- Sincronizar input entre painéis selecionados (o "sync" do Tilix).
- Layouts salvos e restauração da sessão ao reabrir.
- Modo quake/dropdown (atalho global) numa fase posterior.

### 3.3 Configuração visual
Tela de preferências com seções:
- **Geral**: shell padrão, comportamento ao fechar, restauração de sessão.
- **Aparência**: tema, fonte (lista das fontes do sistema via `fc-list`, preview ao vivo), tamanho, ligaduras, line-height, padding, opacidade/blur, cursor (forma e piscar), estilo das abas.
- **Perfis**: cada perfil com comando, cwd, env, tema, fonte, scrollback e cor da aba. Botão "duplicar perfil". Regras automáticas: troca de perfil por host SSH ou por diretório (igual ao Tilix).
- **Atalhos**: editor com captura da tecla e detecção de conflito.
- **Temas**: galeria com preview, editor de cores com seletor, import (iTerm2 `.itermcolors`, Ghostty, Alacritty TOML, base16, Windows Terminal JSON) e export.
- **IA**, **MCP**, **Plugins**: seções próprias (abaixo).
- Busca dentro das preferências.

**Perfis por usuário**: os perfis seguem o modelo do Tilix/Windows Terminal (vários perfis por pessoa) e a config fica por usuário do SO, em `~/.config`. Multiusuário dentro do mesmo login fica fora. *(Minha interpretação; confirmar.)*

### 3.4 Produtividade
- Paleta de comandos (Ctrl+Shift+P) com todas as ações.
- Busca no scrollback (regex, destacar todas as ocorrências).
- Hints: URLs, caminhos, hashes git e IPs clicáveis/copiáveis pelo teclado.
- Blocos por comando (precisa da shell integration): recolher a saída, copiar só a saída, pular para o comando anterior/próximo, status de saída colorido.
- Notificação quando um comando longo termina num painel em segundo plano.
- Scripts de shell integration para bash, zsh e fish, injetados automaticamente.

### 3.5 Mídia
- **Protocolos padrão** (compatibilidade com yazi, chafa, timg, ranger, neovim image.nvim): Kitty graphics protocol, Sixel e iTerm2 inline images (OSC 1337).
- **OSC próprio** para o que não existe em protocolo padrão: vídeo, áudio, HTML e gráficos. O Go valida o payload e o front renderiza na camada de mídia ancorada nas células.
- **CLI auxiliar** `glz` no mesmo binário: `glz show foto.png`, `glz play video.mp4`, `glz music ~/Música`, `glz chart dados.csv`.
- **Player de música**: painel lateral ou split com playlist, fila, controles, capa e atalhos globais de mídia (MPRIS no Linux via D-Bus).
- Vídeo: `<video>` no painel ou em popout; o que o WebView não decodificar cai no mpv externo.
- Imagem em `cat`/`ls`: o plugin de preview mostra miniatura ao passar o mouse sobre um caminho.

### 3.6 Chat de IA embutido
- Painel lateral recolhível, com uma conversa por aba ou global.
- **Provedores**: Anthropic, OpenAI, Gemini e "compatível com OpenAI" (Ollama, LM Studio, vLLM, OpenRouter, Groq, DeepSeek…) com URL e modelo configuráveis. Lista de modelos buscada do provedor quando a API permitir.
- **Contexto** anexável por clique: seleção, scrollback do painel, último bloco de comando (saída + exit code), cwd, `git status`.
- **Ações**: "explicar erro" no bloco que falhou, "gerar comando" (insere na linha sem executar), "resumir saída".
- **Cliente MCP**: o chat se conecta a servidores MCP configurados na tela (stdio ou HTTP), igual ao Claude Desktop.
- Streaming, markdown, blocos de código com botão "inserir no terminal".
- Chaves no keyring. Nenhum contexto sai sem ação explícita do usuário.

### 3.7 Servidor MCP
Expõe o terminal para agentes externos.
- Transportes: stdio (`glz mcp`, que conecta ao terminal em execução por socket unix) e HTTP local com token.
- Ferramentas: `list_tabs`, `list_panes`, `read_pane` (scrollback/último bloco), `send_input`, `run_command` (num painel novo ou existente, esperando o fim do bloco via OSC 133), `split_pane`, `open_tab`, `show_media`, `notify`.
- **Permissões** por ferramenta e por cliente: permitir sempre, perguntar ou negar. Escrita/execução vem com "perguntar" por padrão, com um prompt visual no painel alvo.
- Log de auditoria de toda chamada, visível na UI.
- Botão "copiar config" para Claude Code, Codex, Cursor etc.

### 3.8 Plugins
- **Manifesto** `plugin.toml`: nome, versão, autor, permissões (`pane.read`, `pane.write`, `net`, `fs:~/x`, `ui.panel`, `ai`), pontos de extensão e versão mínima do terminal.
- **Backend** em WASM (wazero) com API host restrita às permissões. Qualquer linguagem que compile para WASI serve (Go/TinyGo, Rust, Zig).
- **Frontend** opcional: HTML/JS num iframe sandbox, conversando por `postMessage` com uma API tipada.
- **Pontos de extensão**: comandos da paleta, painéis laterais, decoradores de hint, handlers de OSC, temas, provedores de IA, ferramentas MCP extras.
- **Instalação pelo GitHub**: colar `owner/repo` ou buscar na tela (busca pela topic `glazeminal-plugin`). Baixa o asset do release, confere o checksum, mostra as permissões pedidas e instala. Atualização avisada na UI. Assinatura (sigstore/minisign) numa fase posterior.
- Plugins de exemplo para validar a API: player de música (se não ficar no núcleo), preview de imagem, cliente de status do Kubernetes e o tema "importar do Ghostty".

## 4. Fases

### Fase 0 — Spike go/no-go (1–2 semanas)
Descartável. Responde: o WebView aguenta?
- [x] Janela Glaze + PTY + parser mínimo + canvas 2D ([spike-fase0/](spike-fase0/)).
- [x] Medir latência e vazão (`cat` de 100 MB) no WebKitGTK, GTK3 e GTK4.
- [x] Comparar com xterm.js (DOM e WebGL) no mesmo WebView e com o Ghostty (só vazão).
- [x] WebSocket binário × `Eval`/`Bind`. (`app://` não foi testado: a ponte já custa ~1 ms.)
- [ ] Latência de ponta a ponta com câmera, Ghostty × spike (vai para a Fase 1).

**Decisão (2026-12-13): seguir.** Parser em Go + canvas 2D + WebSocket, GTK4. Detalhes em [spike-fase0/RESULTADO.md](spike-fase0/RESULTADO.md).

**Seguir se:** latência mediana < 15 ms e p99 < 30 ms, o `cat` de 100 MB não trava a UI (a tela pode pular frames) e a CPU fica ociosa sem output.
**Parar/pivotar se não:** manter `vt/` + `screen/` e trocar o render por um nativo (Gio ou ebiten) com UI de config em WebView separado.

### Fase 1 — Núcleo VT (4–6 semanas)
- [x] Parser completo (§3.1), tela, scrollback, reflow e tela alternativa.
- [x] Renderer: atlas de glifos, cores, estilos, cursor, seleção e caracteres largos/emoji.
- [x] Teclado (incluindo o protocolo do kitty), mouse, clipboard, bracketed paste.
- [x] Suite: golden + fuzz + `vttest` (menus 1, 2, 3, 6, 8, 11.6) + `esctest2` (526/640 na Fase 1; 613/640 na 2d) — [docs/conformidade.md](docs/conformidade.md).

**Seguir se:** vim, neovim, tmux, htop, less, fzf, mc e lazygit funcionam sem artefatos.

**Estado (2026-12-13):** núcleo implementado na branch `fase1-nucleo-vt`. vim, neovim, less, fzf, tmux, htop, mc e lazygit passam. vttest ok em 80 colunas; esctest2 com 526/640. Parser a 792 MB/s; flood de 100 MB drena em ~1 s, sem desenho acima de 18 ms. **Critério atendido**; a latência por câmera (#16) fica como medição de acompanhamento. Detalhes em [docs/conformidade.md](docs/conformidade.md).

### Fase 2 — Uso diário (3–4 semanas)
- [x] Abas, splits estilo Tilix, arrastar/redimensionar, herdar o cwd. Input sincronizado. Plano 2a ([docs/superpowers/plans/2026-12-13-fase2a-paineis.md](docs/superpowers/plans/2026-12-13-fase2a-paineis.md)); aviso de comando longo (#29) foi para o 2c, junto da shell integration.
- [x] Config TOML com hot reload, temas embutidos, fontes, atalhos. Plano 2b ([docs/superpowers/plans/2026-12-14-fase2b-config.md](docs/superpowers/plans/2026-12-14-fase2b-config.md)); referência em [docs/config.md](docs/config.md). Ligaduras e lista de fontes (`fc-list`) ficam para a Fase 3.
- [x] Shell integration (bash/zsh/fish), busca no scrollback, hints, hyperlinks. Plano 2c ([docs/superpowers/plans/2026-12-14-fase2c-produtividade.md](docs/superpowers/plans/2026-12-14-fase2c-produtividade.md)), com o aviso de comando longo (#29).
- [x] Restauração de sessão, conformidade restante (#75, esctest2 613/640) e menores da Fase 1 (#76). Plano 2d ([docs/superpowers/plans/2026-12-14-fase2d.md](docs/superpowers/plans/2026-12-14-fase2d.md)), com o menu de contexto no botão direito.

**Seguir se:** você usa como terminal principal por 2 semanas sem voltar para outro.

### Fase 3 — Configuração visual e perfis (3–4 semanas)
- [x] Tela de preferências (estrutura, busca, preview ao vivo) com Geral e Aparência, lista de fontes e ligaduras (Fase 3a, [plano](docs/superpowers/plans/2026-12-14-fase3a.md)). Opacidade/blur ficou para um spike (#82; a Glaze não tem janela transparente); estilo das abas fica de fora enquanto houver um só.
- [x] Perfis com troca rápida da janela (Ctrl+Shift+,) e seção Perfis nas preferências (Fase 3b, [plano](docs/superpowers/plans/2026-12-14-fase3b.md)). Regras automáticas por diretório/SSH e cor da aba esperam o perfil por painel (#33).
- [x] Troca rápida de tema com prévia ao vivo (Ctrl+Shift+.), 3c-1 ([plano](docs/superpowers/plans/2026-12-15-fase3c1-troca-tema.md)).
- [x] Editor de cores de tema com prévia, salvando cópia em `themes/`, 3c-2 ([plano](docs/superpowers/plans/2026-12-15-fase3c2-editor-cores.md)).
- [x] Importar temas (iTerm2, Ghostty, Alacritty, Windows Terminal, Gogh, base16) e exportar no nosso `.toml`, 3c-3 ([plano](docs/superpowers/plans/2026-12-15-fase3c3-import-export.md)). Fecha a #35.
- [x] Editor de atalhos com captura de tecla, conflito e restaurar padrão, seção Atalhos das preferências ([plano](docs/superpowers/plans/2026-12-15-editor-atalhos.md)). Fecha a #34.
- [x] Paleta de comandos (Ctrl+Shift+P) com ações, temas, perfis e seções das preferências ([plano](docs/superpowers/plans/2026-12-15-paleta-comandos.md)). Fecha a #36.
- [x] Blocos por comando, parte 1: status de saída na margem, copiar saída e navegação ([plano](docs/superpowers/plans/2026-12-15-blocos-comando.md)).
- [x] Blocos por comando, parte 2: recolher a saída ([plano](docs/superpowers/plans/2026-12-15-recolher-saida.md)).

### Fase 4 — Mídia (3–4 semanas)
- [x] Kitty graphics, Sixel e iTerm2, com imagem presa às linhas (testados com yazi, chafa, timg e image.nvim) ([design](docs/superpowers/specs/2026-12-22-fase4-midia-design.md), [plano](docs/superpowers/plans/2026-12-22-fase4-imagens.md)).
- [x] OSC próprio + CLI `glz`: HTML, vídeo e áudio na saída e mpv ([plano](docs/superpowers/plans/2026-12-22-fase4-html-video.md)).
- [ ] Vídeo, áudio, player de música e MPRIS.

### Fase 5 — Chat de IA (3 semanas)
- [ ] Provedores, keyring, streaming, contexto por clique, ações nos blocos.
- [ ] Cliente MCP.

### Fase 6 — Servidor MCP (2 semanas)
- [ ] Ferramentas da §3.7, permissões, prompt visual e auditoria.
- [ ] Testado com Claude Code e Codex.

### Fase 7 — Plugins (4–5 semanas)
- [x] 7a: runtime Extism (wazero), manifesto, consentimento, links na saída e comandos na paleta; plugins `links` e `fmt` ([plano](docs/superpowers/plans/2026-12-17-plugins-7a.md)).
- [x] 7b: painel em iframe sandbox com API `glz` (storage, colar, copiar, aviso, chamar o wasm), guarda de navegação da janela; `fmt` com árvore de JSON/JWT e plugin `snippets` ([plano](docs/superpowers/plans/2026-12-17-plugins-7b.md)).
- [x] 7c parte 1: catálogo embutido (instalar/atualizar/desinstalar pela paleta), plugin só de painel, cores ANSI no painel e plugin `jq` ([design](docs/superpowers/specs/2026-12-18-plugins-catalog-design.md), [plano](docs/superpowers/plans/2026-12-21-plugins-catalog-1.md)).
- [x] 7c parte 2: 17 plugins de JSON e dados, codificação e geração, base comum `_lib` ([plano](docs/superpowers/plans/2026-12-22-plugins-catalog-2.md)).
- [x] 7c parte 3: 12 plugins de analisar, texto e outros (regex, cron, cidr, chmod, http-status, semver, diff, case, count, lines, color, base-conv) ([plano](docs/superpowers/plans/2026-12-22-plugins-catalog-3.md)).
- [ ] Instalação/atualização pelo GitHub e tela de gerenciamento.
- [ ] SDK Go/TinyGo + template de repositório + 3 plugins de exemplo.

### Fase 8 — Distribuição (2–3 semanas, em paralelo a partir da Fase 2)
- [x] Primeira prerelease, v0.1.0-rc.1: tarball com `install.sh` e `.deb`, `--version`, release por tag com notas do CHANGELOG (#67) ([plano](docs/superpowers/plans/2026-12-15-release-rc1.md)).
- [ ] Linux: DEB, RPM, AppImage e Flatpak (Flathub). Atualização automática igual ao ETCD Studio.
- [ ] macOS (WKWebView) e Windows (WebView2 + ConPTY).
- [ ] Site no GitHub Pages com capturas.

**Total estimado:** ~7–9 meses em tempo parcial até a v1.0. Uma v0.1 usável (Fases 0–2) em ~2,5 meses.

## 5. Riscos

| Risco | Impacto | Mitigação |
|---|---|---|
| Ponte Go↔WebView lenta | Mata o projeto | Fase 0 com critério numérico; núcleo isolado permite trocar o render |
| Canvas/WebGL fraco no WebKitGTK | Lag, tearing | Canvas 2D + damage por linha; testar GTK3 e GTK4 |
| Glaze novo, 1 mantenedor; WebView2 usa export não documentado | Quebra em update | Fixar a versão; contribuir upstream; camada `window/` fina para trocar por Wails se preciso |
| Conformidade VT é um poço sem fundo | Apps quebrando | Suites automáticas desde o dia 1; priorizar os apps da lista da Fase 1 |
| Plugin malicioso | Segurança | WASM sandbox, permissões explícitas, checksum e depois assinatura |
| IA/MCP executando coisa errada | Segurança | Confirmação por padrão, auditoria, nunca executar sem clique |
| Escopo | Nunca termina | Fases com seguir/parar; mídia, IA e plugins só depois da v0.1 usável |

## 6. Em aberto
- ~~Nome definitivo~~ → **Glazeminal** (decidido em 2026-12-13; sem colisão no GitHub, Flathub e domínio ainda não verificados).
- Player de música no núcleo ou como plugin de referência?
- Licença (MIT, igual ao Glaze?).
- Repositório: `chmenegatti/<nome>`, público desde o início ou só depois da v0.1?
