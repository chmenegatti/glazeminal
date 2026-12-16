# Configuração

O Glazeminal lê `~/.config/glazeminal/config.toml` (ou `$XDG_CONFIG_HOME/glazeminal/config.toml`). O arquivo é opcional: sem ele, vale o padrão de cada opção.

Salvar o arquivo aplica na hora, sem reiniciar nada:
- **Tema, fonte, cursor e atalhos** mudam em todas as abas e painéis abertos.
- **Shell e scrollback** valem para painéis novos.

Quase tudo também muda pela tela de preferências (**Ctrl+,** ou "Preferências…" no menu do botão direito): ver [Tela de preferências](#tela-de-preferências). Para trocar tema e fonte de uma vez, ver [Perfis](#perfis).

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

# Marcas de prompt/comando em bash, zsh e fish (ver "Shell integration").
shell_integration = true

# Comando que dura pelo menos isso (segundos) e termina num painel sem foco,
# ou com a janela sem foco, gera notificação. 0 desliga (0–86 400).
notify_after = 10

# Reabre abas, splits e o diretório de cada painel da última vez (ver
# "Restauração de sessão").
restore_session = true

# Consulta o GitHub ao abrir, no máximo uma vez por dia, e avisa se houver
# versão nova. Não baixa nada (ver "Atualizações").
check_updates = true

[font]
family = "JetBrains Mono"  # vazio = pilha padrão (JetBrains Mono, Nerd Fonts, DejaVu Sans Mono…)
size = 14                  # 6–72; Ctrl+= / Ctrl+- / Ctrl+0 partem daqui
line_height = 1.2          # 0,8–3
padding = 0                # margem em px em volta da área dos painéis (0–100)
ligatures = false          # ligaduras da fonte (->, =>, !=), em fontes que têm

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

**Trocar tema:** **Ctrl+Shift+.** (ou "Tema…" no menu do botão direito ou no ☰) abre a lista de temas com filtro. As setas e o mouse mostram cada tema no terminal na hora, sem gravar nada; Enter grava e Esc (ou o próprio atalho) volta ao tema de antes. Se o perfil ativo define `theme.name`, a escolha vai para o perfil; senão, para o `config.toml`. Na tela de preferências, passar o mouse num tema da galeria também mostra a prévia.

**Editar cores:** na tela de preferências (Aparência), "Editar cópia…" abaixo da galeria abre um editor das 20 cores do tema em uso (texto, fundo, cursor, seleção e as 16 ANSI), cada uma com o seletor de cor do sistema e um campo hex. Cada mudança aparece no terminal na hora; Cancelar ou Esc voltam ao tema de antes. "Salvar como" grava `~/.config/glazeminal/themes/<arquivo>.toml`, onde o arquivo vem do nome digitado em minúsculas, sem acento e com `-` no lugar de espaços ("Dracula (cópia)" → `dracula-copia.toml`), e ativa o tema (no perfil ativo se ele define o tema, como na troca rápida). Nome de tema de fábrica ou de outro tema seu é recusado. Num tema seu, o botão é "Editar" e salvar com o mesmo nome sobrescreve o arquivo.

**Importar e exportar:** abaixo da galeria, "Importar arquivo…" abre o diálogo do sistema e "Colar tema…" aceita o texto copiado de um site (iterm2colorschemes.com, Gogh e afins). O formato é reconhecido pelo conteúdo: iTerm2 (`.itermcolors`), Ghostty, Alacritty (TOML), Windows Terminal (JSON, solto ou dentro do `settings.json`), Gogh (YAML, JSON ou `.sh`), base16 e o nosso `.toml`. O tema importado abre no editor de cores, com a prévia no terminal, e só é gravado ao clicar "Salvar como". "Exportar…" grava o tema em uso no nosso `.toml` (sem o diálogo, copia o texto para a área de transferência).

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
- símbolos: `equal`, `minus`, `plus` (`plus` é o + do teclado numérico), `comma`.

Se duas ações usam a mesma tecla, vence a que você escreveu no `[keys]` (o padrão da outra perde a tecla). Se as duas foram escritas por você, fica a primeira em ordem alfabética. Nos dois casos a janela mostra um aviso.

**Pela tela:** a seção **Atalhos** das preferências (Ctrl+,) lista as ações agrupadas como na ajuda (F1), com os atalhos de cada uma:
- **+** espera a combinação: aperte-a (Esc cancela; só modificadores não contam). Ela entra na hora.
- Se a combinação já é de outra ação, a tela pergunta "Já usado em … Substituir?"; substituir tira a tecla da outra ação na mesma gravação.
- Combinação que os programas do terminal usam (letra sem modificador, Shift+letra, Ctrl+letra) pede confirmação: depois dela, o programa deixa de receber a tecla.
- **×** numa etiqueta remove aquele atalho; a ação pode ficar sem nenhum (grava `[]`).
- **↺ Padrão** apaga a linha da ação do `[keys]`; **Restaurar todos** apaga todas, depois de confirmar. Se o padrão de uma ação está hoje em outra, nada é gravado e o aviso aparece na linha.
- A busca das preferências também acha ações pelo nome ou pela tecla (`ctrl+shift+f`).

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
| `search` | Ctrl+Shift+F |
| `prompt_prev` / `prompt_next` | Ctrl+Shift+↑ / Ctrl+Shift+↓ |
| `hints` | Ctrl+Shift+H |
| `help` | F1 (janela com todos os atalhos em vigor) |
| `preferences` | Ctrl+, (tela de preferências) |
| `profile_switch` | Ctrl+Shift+, (lista de troca de perfil) |
| `theme_switch` | Ctrl+Shift+. (lista de troca de tema com prévia) |
| `copy_output` | sem atalho (saída do último comando; ver Shell integration) |
| `command_palette` | Ctrl+Shift+P (paleta de comandos: ações, temas, perfis e seções das preferências) |

No GNOME/Ubuntu, Ctrl+Alt+D é "mostrar área de trabalho" e não chega ao terminal; use Ctrl+Shift+O. Shift+PageUp e Shift+PageDown rolam o histórico e não são configuráveis.

Ctrl+clique (abrir link) não é configurável: abre ao soltar, se o mouse não andou (Ctrl+arrastar seleciona normalmente). Passar o mouse sobre um link o sublinha; com Ctrl, o cursor vira a mãozinha. Com um programa que usa o mouse (vim, htop), o Ctrl+clique só abre links OSC 8; nos outros casos o clique vai ao programa. Na tela alternativa (vim, micro, less) Ctrl+Shift+↑/↓ vão para o programa.

O padrão dos hints é Ctrl+Shift+H porque no GNOME com IBus o Ctrl+Shift+U abre a digitação de caractere Unicode.

## Shell integration

Com `shell_integration = true` (padrão), o Glazeminal carrega um script pequeno no bash, no zsh e no fish **sem alterar os seus arquivos**:
- **bash:** roda com `--rcfile` apontando para um script que carrega o `~/.bashrc` e depois instala os ganchos. Com `-l`, é um login de verdade (`--posix` com `ENV` apontando para o script, que sai do modo POSIX e carrega `/etc/profile` e `~/.bash_profile`/`~/.profile`; `logout` e `~/.bash_logout` funcionam). O seu `PROMPT_COMMAND` continua valendo.
- **zsh:** um `ZDOTDIR` temporário cujo `.zshenv` devolve o seu `ZDOTDIR`, carrega o seu `.zshenv` e registra os ganchos; o `.zshrc` é lido normalmente. Funciona com temas que redesenham o prompt (oh-my-posh, starship, powerlevel10k).
- **fish:** um diretório extra em `XDG_DATA_DIRS` com um script em `vendor_conf.d`.

Os scripts emitem OSC 133 (início do prompt, início e fim de cada comando, com o código de saída) e OSC 7 (diretório atual). Com isso:
- Ctrl+Shift+↑/↓ pulam entre prompts;
- uma barra fina à esquerda de cada prompt mostra o status do comando: verde (saiu com 0), vermelha (outro código), cinza (rodando); com o mouse em cima, "Saiu com N" ou "Rodando". As cores vêm do tema (cores 2, 1 e 8). Para caber a barra, cada painel tem uma margem de 4 px à esquerda;
- botão direito dentro de um comando → **Copiar saída do comando** copia só a saída (sem o prompt e o comando digitado). A ação `copy_output` (sem atalho padrão; pela paleta ou com um atalho em `[keys]`) copia a saída do último comando terminado;
- clicar na barra de um comando terminado (ou botão direito → **Recolher saída**) recolhe a saída: fica só a linha do comando, com um aviso "▸ N linhas" à direita; clicar no aviso (ou **Mostrar saída**) abre de novo. A saída recolhida some também da rolagem, da busca visual e dos hints, mas continua no histórico: copiar a saída e selecionar por cima dela pegam o texto escondido. Ela abre sozinha quando um programa escreve nela, quando a busca acha algo lá dentro ou quando um programa liga o mouse; `clear`, redimensionar a janela, o reset do terminal e a tela alternativa (vim, less) abrem tudo;
- um comando longo que termina fora de vista gera aviso (`notify_after`);
- painel novo abre no diretório certo mesmo com SSH ou subshell.

Não há injeção quando o comando vem de `glazeminal -- comando`, para outros shells (sh, dash, nu…) nem quando `shell` tem argumentos além de `-l`, `--login` e `-i` (por exemplo `bash -c 'tmux new -A'` ou `zsh -f`): eles rodam como estão.

As marcas de comando levam um código aleatório de cada painel, que o script tira do ambiente; uma sequência OSC 133 vinda de outro lugar (um `cat` de arquivo) não conta como comando nem gera aviso.

## Restauração de sessão

Com `restore_session = true` (padrão), fechar a janela e abrir de novo traz de volta as abas, os splits (direção e proporção), a aba ativa, o painel em foco, o zoom, o sync e o diretório de cada painel, cada um com um shell novo. O histórico, os títulos e os programas que estavam rodando não voltam.

- O estado fica em `$XDG_STATE_HOME/glazeminal/session.json` (padrão `~/.local/state/glazeminal/session.json`, permissão 0600) e é gravado a cada mudança e ao fechar a janela. Ele guarda só caminhos de diretório.
- Sair do último shell (`exit` e uma tecla, ou Ctrl+Shift+W no último painel) apaga o arquivo: a próxima abertura começa limpa.
- Diretório que não existe mais abre no `$HOME`. Arquivo ilegível ou com mais de 32 painéis é ignorado (abre uma aba normal).
- `glazeminal -- comando` não lê, não grava e não apaga a sessão. Com uma janela já aberta, a segunda abre sem restaurar e sem gravar.
- `restore_session = false` desliga a leitura e a gravação (o arquivo antigo fica onde está).

## Atualizações

Com `check_updates = true` (padrão), ao abrir o Glazeminal consulta as [releases no GitHub](https://github.com/chmenegatti/glazeminal/releases), no máximo uma vez por dia. Achando versão nova, mostra um aviso no canto e o item do menu ☰ vira "Sobre · nova versão"; o painel **Sobre** mostra a versão, as notas e um botão para abrir a release no navegador.

- **Só avisa:** nada é baixado nem instalado. Para atualizar, baixe o pacote da release (ou rode o `install.sh` de novo).
- **Uma janela só:** com várias janelas, só a que guarda a sessão consulta. Abrir com `glazeminal -- comando` não consulta.
- **Botão "Verificar atualizações"** no Sobre consulta na hora, mesmo com a opção desligada.
- **O que é enviado:** só o pedido à API pública do GitHub, com `User-Agent: glazeminal/<versão>`. Nenhum identificador seu ou da máquina.
- Versão de desenvolvimento (compilada sem `make`) nunca consulta.
- O horário da última consulta fica em `~/.local/state/glazeminal/update.json`.

## Busca, hints e links

- **Busca (Ctrl+Shift+F):** regex RE2 no histórico inteiro, juntando linhas quebradas. Sem letra maiúscula na busca, ignora maiúsculas/minúsculas. Enter vai para a ocorrência mais antiga, Shift+Enter para a mais nova, Esc fecha.
- **Hints (Ctrl+Shift+H):** rótulos sobre URLs, caminhos, hashes git e IPs da tela. A letra abre (URL ou caminho que existe), Shift+letra copia, Esc cancela.
- **Abrir:** só abre `http`, `https`, `mailto`, `file` e caminhos que existem (relativos ao diretório do painel), com o programa padrão do desktop (`xdg-open`). Um link com outro esquema (por exemplo `javascript:` vindo de um arquivo exibido com `cat`) não abre e mostra um aviso.

## Paleta de comandos

Ctrl+Shift+P (ação `command_palette`) abre uma lista com filtro de tudo que o terminal faz: as ações (com o atalho ao lado), `Tema: …`, `Perfil: …` e `Preferências: …` (abre a tela na seção). A busca ignora acento e maiúsculas e aceita letras faltando ("nva aba" acha "Nova aba"). Com o filtro vazio, as últimas ações escolhidas ficam no topo enquanto a janela estiver aberta. Escolher um tema grava direto (a prévia fica na lista do Ctrl+Shift+.). Enter escolhe; Esc ou o próprio atalho fecham.

## Tela de preferências

**Ctrl+,** (ou "Preferências…" no menu do botão direito) abre um painel à direita com as seções Geral, Aparência, Perfis e Atalhos (esta descrita em [Atalhos](#atalhos)):
- **Geral:** shell, linhas de histórico, shell integration, aviso de comando longo, restauração de sessão.
- **Aparência:** tema (com amostra das cores), fonte (lista das fontes do sistema pelo `fc-list`; sem ele, texto livre), tamanho, altura da linha, ligaduras, espaço interno e cursor.

A busca no topo acha campos pelo nome, pela descrição ou pela chave do TOML (`line_height`).

**Como grava:**
- Cada mudança vai direto ao `config.toml`, alterando só a linha daquela chave. Comentários, linhas em branco e a ordem do resto ficam como estão.
- No arquivo criado por "Abrir configuração…", tudo vem comentado; a tela descomenta a linha da chave no lugar.
- O hot reload aplica na hora, com o terminal visível ao lado do painel.
- Um `config.toml` que é symlink (dotfiles) continua symlink; o alvo é que muda.
- "Padrão" ao lado de um campo apaga a linha dele do arquivo.
- Valor fora da faixa não é gravado: o aviso aparece no próprio campo.

**O que a tela não edita:**
- Chave escrita como chave pontilhada (`font.size = 14` no topo), dentro de tabela inline (`font = { size = 14 }`), repetida ou em string multilinha: a tela recusa e pede para ajustar no arquivo.
- Arquivo com erro de sintaxe: a tela mostra só o erro e o botão "Abrir configuração…" até o arquivo ser corrigido.

O zoom de Ctrl+= / Ctrl+- vale só para a sessão e sobrevive a outras mudanças da tela; só uma mudança de tamanho da fonte volta ao valor do arquivo.

**Ligaduras** (`font.ligatures`, desligadas por padrão): com uma fonte que tem ligaduras (Fira Code, JetBrains Mono, Cascadia Code…), sequências como `->`, `=>` e `!=` viram um símbolo. A grade não muda: cada caractere continua ocupando uma célula. Sob o cursor, na borda da seleção e nos destaques da busca a ligadura aparece desfeita.

## Perfis

Um perfil é um conjunto nomeado de tema, fonte, shell e outras opções que troca de uma vez. Cada perfil é um arquivo em `~/.config/glazeminal/profiles/<nome>.toml`, com as mesmas chaves do `config.toml`, só as que você quiser mudar:

```toml
shell = "fish"
cwd = "~/projetos"                     # abas novas abrem aqui
env = ["EDITOR=nvim", "LANG=pt_BR.UTF-8"]
scrollback = 50000

[theme]
name = "dracula"

[font]
family = "JetBrains Mono"
size = 15.0
line_height = 1.2
ligatures = true
```

- **Chaves aceitas:** `shell`, `cwd`, `env`, `scrollback`, `theme.name`, `font.family`, `font.size`, `font.line_height` e `font.ligatures`. Outra chave vira aviso e é ignorada.
- **Precedência:** padrões ← `config.toml` ← perfil ativo. O que o perfil não define vem do `config.toml`.
- **Perfil ativo:** `profile = "noite"` no topo do `config.toml`; vazio ou ausente = sem perfil. Perfil que não existe ou com erro de sintaxe vira aviso, e vale a config sem perfil.
- **Nome:** letras (com acento), dígitos, espaço, `-`, `_`, `(` e `)`, até 40 caracteres. "Noite" e "noite" são o mesmo perfil.

**Trocar:** **Ctrl+Shift+,** (ou "Perfil…" no menu do botão direito) abre uma lista com filtro. Setas e Enter trocam, Esc fecha. A troca vale para a janela inteira (e para outras janelas abertas, que leem o mesmo `config.toml`):
- **Tema e fonte** mudam na hora em todos os painéis. O zoom de Ctrl+= cai se o tamanho da fonte mudar.
- **Shell, `env` e scrollback** valem para os painéis abertos depois da troca. Os que já estão abertos não mudam.
- **`cwd`:** aba nova abre nele; dividir um painel continua herdando o diretório do painel focado; o primeiro painel de uma partida sem sessão restaurada também abre nele. Diretório que não existe é ignorado.
- **`env`** se soma ao ambiente normal. `glazeminal -- comando` na linha de comando continua vencendo o `shell` do perfil.

**Na tela de preferências**, a seção **Perfis** lista os perfis (● marca o ativo) com os botões Novo, Duplicar, Renomear, Apagar e Usar este. O perfil aberto se edita com os mesmos controles de Geral e Aparência; "Herdar" ao lado de um campo apaga a linha do perfil, e vale o `config.toml`. Apagar remove o arquivo (sem lixeira); se era o ativo, a janela volta à config sem perfil.

Em Geral e Aparência, um campo que o perfil ativo define mostra o valor do perfil e a linha "Definido pelo perfil *X*". Editar ali grava no `config.toml`, mas o perfil continua vencendo.

Regras automáticas (trocar de perfil por diretório ou host SSH) e cor da aba por perfil ficam para quando houver perfil por painel (#33).
