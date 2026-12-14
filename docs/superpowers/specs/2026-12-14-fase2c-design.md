# Fase 2c — Produtividade (design curto)

**Intenção.** Fechar o que falta para o Glazeminal virar terminal principal (critério da Fase 2 no PLANO: duas semanas sem voltar a outro): saber onde cada comando começa e termina, achar coisas no histórico, abrir e copiar URLs/caminhos sem mouse, e ser avisado quando um comando demorado termina fora de vista.

**Escopo (aprovado em 2026-12-14).** A Fase 2 restante foi dividida:
- **2c (este):** shell integration (#25), aviso de comando longo (#29), busca no scrollback (#26), hints (#27), hyperlinks, mensagem de erro de tema clara.
- **2d:** restauração de sessão (#28), conformidade restante (#75), menores da Fase 1 (#76).

**Não-objetivos.** Blocos por comando (recolher saída, copiar só a saída) ficam para a Fase 3 (PLANO §3.4), mas as marcas OSC 133 guardadas aqui são a base deles. Sem hints configuráveis por regex do usuário (vem com plugins).

## Abordagens

1. **Lógica no Go, front só desenha (escolhida).** Busca, detecção de hints e resolução de links rodam no Go, que tem o histórico inteiro; o front recebe ranges e desenha. Mesmo padrão das fases anteriores (layout e config no Go).
2. **Lógica no front.** O front só tem as linhas visíveis: a busca no histórico exigiria mandar o scrollback inteiro ao front. Descartada.
3. **Reaproveitar xterm.js addons.** Fora da arquitetura (renderer próprio em canvas). Descartada.

## Decisões

- **Shell integration:** scripts embutidos (`internal/shellint`), injetados sem tocar nos dotfiles. bash: `--rcfile` com wrapper que carrega `~/.bashrc` (ou o perfil de login, já que o padrão é `-l`); zsh: `ZDOTDIR` temporário cujos `.zshenv`/`.zshrc` carregam os originais; fish: `XDG_DATA_DIRS` com `vendor_conf.d`. Outros shells ou `-- cmd` explícito: sem injeção. Config `shell_integration = true` (padrão). Os scripts emitem OSC 133 A/B/C/D(;exit) e OSC 7.
- **Marcas:** o screen guarda por linha a marca de prompt (133 A) e emite eventos de início (C) e fim (D, com código de saída). Ctrl+Shift+↑/↓ (`prompt_prev`/`prompt_next`) rolam o viewport até o prompt anterior/próximo.
- **#29:** comando que durou ≥ `notify_after` segundos (padrão 10; 0 desliga) e terminou num painel sem foco, ou com a janela sem foco → notificação do desktop via D-Bus (`org.freedesktop.Notifications`, godbus, sem CGo) e marca de atividade na aba até ela ganhar foco.
- **Busca:** Ctrl+Shift+F (`search`) abre barra no topo do painel; regex RE2 do Go, sem diferenciar maiúsculas a menos que a busca tenha maiúscula (smart case); todas as ocorrências visíveis destacadas, a atual em destaque forte; Enter/Shift+Enter navegam e rolam; Esc fecha e limpa. Destaque vai no frame (bits livres de `Attr`), sem mudar o protocolo de células.
- **Hints:** Ctrl+Shift+U (`hints`; Ctrl+Shift+E do kitty já é split) rotula URLs, caminhos, hashes git e IPs da tela visível com letras; letra abre, Shift+letra copia, Esc cancela.
- **Hyperlinks:** Ctrl+clique abre o link OSC 8 da célula ou a URL solta sob o mouse; com Ctrl pressionado, célula com link OSC 8 sublinha e o cursor vira mãozinha. Abrir passa por um único `opener` no Go que só aceita `http`, `https`, `mailto`, `file` e caminhos existentes, e chama `xdg-open`.
- **Mensagem de tema:** erro de tema vira "tema <arquivo>: <motivo em pt-BR>"; `themes/config.toml` ganha aviso próprio: "config.toml está em themes/; mova para ~/.config/glazeminal/".

## Fica com quem implementa

Formato exato das mensagens de controle, regexes de hint, cores de destaque da busca (derivadas do tema), alfabeto dos rótulos.
