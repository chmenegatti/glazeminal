# Configuração

O Glazeminal lê `~/.config/glazeminal/config.toml` (ou `$XDG_CONFIG_HOME/glazeminal/config.toml`). O arquivo é opcional: sem ele, vale o padrão de cada opção.

Salvar o arquivo aplica na hora, sem reiniciar nada:
- **Tema, fonte, cursor e atalhos** mudam em todas as abas e painéis abertos.
- **Shell e scrollback** valem para painéis novos.

**Erros:**
- **Erro de sintaxe:** a janela mostra um aviso no canto com a linha e mantém a última configuração boa.
- **Valor inválido** (tamanho fora da faixa, tecla desconhecida, tema que não existe): vira aviso, e só aquele campo volta ao padrão.

## Exemplo completo

```toml
# Comando de cada painel novo. Vazio = $SHELL -l.
# `glazeminal -- comando` na linha de comando tem prioridade.
shell = "/bin/zsh -l"      # dividido por espaços, sem aspas: para algo complexo, aponte um script

# Linhas de histórico por painel (100–1 000 000).
scrollback = 10000

[font]
family = "JetBrains Mono"  # vazio = pilha padrão (JetBrains Mono, Nerd Fonts, DejaVu Sans Mono…)
size = 14                  # 6–72; Ctrl+= / Ctrl+- / Ctrl+0 partem daqui
line_height = 1.2          # 0,8–3
padding = 0                # margem em px em volta da área dos painéis (0–100)

[theme]
name = "glazeminal"        # ver lista abaixo

[cursor]
style = "block"            # block | underline | bar
blink = true

[keys]
# ação = "tecla" ou ["tecla", "outra"]; "" desliga
split_right = ["ctrl+alt+r", "ctrl+shift+e"]
split_down = ["ctrl+alt+d", "ctrl+shift+o"]
```

Um programa que muda o cursor (`DECSCUSR`) ou as cores (OSC 4/10/11) prevalece sobre a config enquanto estiver rodando. Quando ele reseta, volta o que está aqui.

## Temas

Temas embutidos:
- `glazeminal` (padrão) e `glazeminal-claro`;
- `dracula`, `nord`, `gruvbox-escuro`;
- `solarized-escuro` e `solarized-claro`;
- `catppuccin-mocha`, `tokyo-night`, `one-dark`.

Para criar um tema, salve um arquivo em `~/.config/glazeminal/themes/<nome>.toml` e use `name = "<nome>"` em `[theme]`. Um arquivo com o nome de um tema embutido o substitui. Editar o tema em uso também aplica na hora.

```toml
name = "Meu tema"            # opcional; padrão = nome do arquivo
foreground = "#d4d4d4"
background = "#1e1e1e"
cursor = "#d4d4d4"           # opcional; padrão = foreground
selection = "#264f78"        # opcional; padrão = mistura de fundo e frente
ansi = [                     # 16 cores: 0–7 normais, 8–15 brilhantes
  "#000000", "#cd3131", "#0dbc79", "#e5e510", "#2472c8", "#bc3fbc", "#11a8cd", "#e5e5e5",
  "#666666", "#f14c4c", "#23d18b", "#f5f543", "#3b8eea", "#d670d6", "#29b8db", "#ffffff",
]
```

## Atalhos

Formato: modificadores `ctrl`, `alt`, `shift`, `meta` mais uma tecla, separados por `+`, sem diferenciar maiúsculas.

Teclas aceitas:
- letras e dígitos, `f1`–`f12`;
- setas: `left`, `right`, `up`, `down`;
- navegação: `pageup`, `pagedown`, `home`, `end`;
- edição: `tab`, `enter`, `space`, `insert`, `delete`, `escape`, `backspace`;
- símbolos: `equal`, `minus`, `plus` (`plus` é o + do teclado numérico).

Se duas ações usam a mesma tecla, vence a que você escreveu no `[keys]` (o padrão da outra perde a tecla). Se as duas foram escritas por você, fica a primeira em ordem alfabética. Nos dois casos a janela mostra um aviso.

| Ação | Padrão |
|---|---|
| `new_tab` | Ctrl+Shift+T |
| `close` | Ctrl+Shift+W |
| `split_right` | Ctrl+Alt+R, Ctrl+Shift+E |
| `split_down` | Ctrl+Alt+D, Ctrl+Shift+O |
| `focus_left` / `focus_right` / `focus_up` / `focus_down` | Alt+setas |
| `zoom` | Ctrl+Shift+X |
| `tab_prev` / `tab_next` | Ctrl+PageUp / Ctrl+PageDown |
| `sync` | Ctrl+Alt+S |
| `copy` / `paste` | Ctrl+Shift+C / Ctrl+Shift+V |
| `font_up` / `font_down` / `font_reset` | Ctrl+= (ou Ctrl+Shift+=, Ctrl++ do numérico) / Ctrl+- / Ctrl+0 |

No GNOME/Ubuntu, Ctrl+Alt+D é "mostrar área de trabalho" e não chega ao terminal; use Ctrl+Shift+O. Shift+PageUp e Shift+PageDown rolam o histórico e não são configuráveis.
