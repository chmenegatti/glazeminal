# Fase 3b — Perfis

Issues: #32 (perfis). A #33 (regras automáticas) fica fora desta fase — ver Não-objetivos.

## Intenção

O Cesar quer perfis para **trocar tema e fonte rápido**, com um nome, sem abrir
a tela de preferências e mexer campo a campo. "Agilidade" é o critério: trocar
de perfil tem de ser um atalho, setas e Enter.

O perfil também carrega comando, cwd, env e scrollback (pedidos na #32), que
valem para os painéis abertos depois da troca.

## Objetivos

- Vários perfis nomeados, cada um com: tema, fonte (família, tamanho, altura da
  linha, ligaduras), comando, cwd, env e scrollback. Todo campo é opcional: o
  que o perfil não define vem do `config.toml`.
- Troca rápida: um atalho abre uma lista curta com filtro; setas e Enter trocam
  o perfil da **janela inteira** na hora.
- O perfil ativo persiste (volta ao reabrir o Glazeminal).
- Na tela de preferências, uma seção **Perfis**: criar, duplicar, editar,
  renomear e apagar.
- Editar à mão continua valendo: o arquivo do perfil é TOML legível e o watcher
  aplica a mudança.

## Não-objetivos

- **Perfil por painel** (modelo Tilix completo). A troca vale para a janela.
- **Regras automáticas por diretório ou host SSH (#33)**: com troca da janela
  inteira, entrar num diretório mudaria o visual de todos os painéis. A #33 sai
  do milestone da Fase 3 e espera o perfil por painel.
- **Cor da aba**: pede estilo de aba por perfil e só faz sentido com perfil por
  painel. Vai junto com a #33.
- Atalhos e cursor por perfil (ficam no `config.toml`).

## Anti-objetivos

- Trocar de perfil não pode reiniciar, fechar ou mexer nos shells abertos.
- Trocar de perfil não pode reescrever nem bagunçar o `config.toml` além da
  linha `profile = "…"`.
- A troca não pode passar de ~300 ms entre o Enter e a tela com o tema novo.

## Abordagens consideradas

- **A. Perfil da janela (escolhida pelo Cesar).** Troca vale para a janela
  inteira; comando/cwd/env para os próximos painéis; regras automáticas ficam
  para depois. Custo médio, reaproveita gravar → watcher → aplicar da 3a.
- **B. Perfil por painel (Tilix).** Cada painel com o seu perfil; regras por
  diretório/SSH encaixam. Custo alto (fonte por painel com células de tamanhos
  diferentes, paleta ao vivo por sessão, estilo de aba) e mais lento para a
  troca da janela inteira, que é o uso real.
- **C. Só presets de tema + fonte.** Barato, mas não atende comando/cwd/env/
  scrollback da #32.

## Decisões de como (minhas, a confirmar lendo)

### Onde ficam os perfis

Um arquivo por perfil: `~/.config/glazeminal/profiles/<nome>.toml`, igual a
`themes/`. O nome do perfil é o nome do arquivo sem `.toml`.

- Motivo: o editor cirúrgico da 3a recusa tabelas aninhadas; `[profiles.x]` no
  `config.toml` exigiria ensiná-lo a criar, renomear e apagar tabelas. Arquivo
  por perfil torna duplicar = copiar, renomear = renomear e apagar = remover.
- Nome válido: letras (com acento), dígitos, espaço, `-`, `_`, `(` e `)`, 1 a 40
  caracteres, sem começar por espaço ou ponto. Comparação sem diferenciar
  maiúsculas (dois perfis "Noite" e "noite" não coexistem).

Formato (as chaves do `config.toml` permitidas no perfil, mais `cwd` e `env`):

```toml
shell = "fish"
cwd = "~/projetos"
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

- Chave fora dessa lista ou valor inválido: aviso (como no `config.toml`) e a
  chave é ignorada; o resto do perfil vale.
- Erro de sintaxe no perfil ativo: aviso e a janela fica com a config sem
  perfil (não mantém "o último bom" do perfil — mais simples e visível).
- `cwd` aceita `~`. Diretório inexistente na hora de abrir o painel: abre no
  `$HOME`, como a restauração de sessão já faz.
- `env` é uma lista `"NOME=valor"`; entradas sem `=` geram aviso.

### Perfil ativo

`profile = "noite"` no topo do `config.toml`, gravado pelo `config.Set` da 3a
(nova chave em `PrefKeys`). Ausente ou `""` = sem perfil.

Config efetiva = padrões ← `config.toml` ← perfil ativo (o perfil vence). Perfil
inexistente: aviso e config sem perfil.

O watcher passa a vigiar também `profiles/` (e alvos de symlink, como já faz).

Várias janelas do Glazeminal abertas ao mesmo tempo compartilham o
`config.toml`: trocar o perfil numa troca em todas, igual a editar a config.
*(Minha decisão: perfil por janela exigiria guardar o ativo fora do arquivo e
fica junto com o perfil por painel.)*

A opção `--`/comando da linha de comando continua vencendo o `shell` do perfil.

### Como cada campo se aplica

- Tema, fonte: na hora, em todos os painéis (caminho de `applyConfig` da 3a; o
  zoom da sessão cai se `font.size` mudar, mesma regra da 3a).
- Comando, cwd, env, scrollback: só em painéis abertos depois da troca.
  Painéis abertos não mudam.
- Restauração de sessão: painéis restaurados abrem com o perfil ativo no
  momento (o cwd salvo do painel vence o `cwd` do perfil).
- Split e nova aba: usam o perfil ativo. Se o perfil define `cwd`, **nova aba**
  abre nele; **split** continua herdando o cwd do painel focado (dividir é
  "mais um aqui"). Sem `cwd` no perfil, nada muda em relação a hoje. O
  primeiro painel de uma partida sem sessão restaurada também usa o `cwd` do
  perfil. *(Minha decisão.)*
- `cwd` e `env` existem só no perfil, não no `config.toml`: "Herdar" nesses
  dois campos significa não definir (`$HOME`/cwd herdado e o ambiente normal).
  O `env` do perfil se soma ao ambiente do processo; a shell integration é
  injetada por cima. Isso exige que `tomlValue`/`SetKey` aprendam a gravar
  lista de textos.

### Troca rápida

- Ação `profile_switch`, padrão `ctrl+shift+comma`. Também no menu do botão
  direito ("Perfil…") e na ajuda (F1).
- Abre uma lista pequena sobre o terminal: "Sem perfil" + perfis em ordem
  alfabética, com o ativo marcado, campo de filtro com foco. Setas movem,
  Enter troca e fecha, Esc fecha sem trocar. Digitar filtra.
- Sem pré-visualização ao mover a seleção (cada passo gravaria o arquivo).
- Nenhum perfil criado: a lista mostra "Sem perfil" e um item "Criar perfil…"
  que abre as preferências na seção Perfis.

### Seção Perfis nas preferências

- Lista de perfis à esquerda da seção (ativo marcado), botões **Novo**,
  **Duplicar**, **Renomear**, **Apagar**, **Usar este**.
- **Novo**: pede nome; cria arquivo vazio com comentário de cabeçalho.
- **Duplicar**: copia o arquivo como `<nome> (cópia)` (sufixo numérico se já
  existir) e seleciona.
- **Renomear**: renomeia o arquivo; se for o ativo, atualiza `profile` no
  `config.toml`.
- **Apagar**: confirma na própria linha ("Apagar? Sim / Não"); se era o ativo,
  `profile` volta a `""`. O arquivo é removido, não vai para a lixeira (é
  pequeno e recriável). *(Minha decisão.)*
- Editor do perfil selecionado: os mesmos controles da 3a (tema em grade,
  fonte com lista do `fc-list`, números, toggle) mais campo de texto para
  comando e cwd e uma área de texto para env (uma variável por linha). Cada
  campo tem "Herdar" (remove a chave do perfil = vale o `config.toml`), no
  lugar do "Padrão".
- A gravação usa o mesmo editor cirúrgico (`SetKey`) e a mesma escrita atômica
  (`writeFile`) da 3a, apontados para o arquivo do perfil, com a mesma rede de
  segurança.

### Aparência e Geral com perfil ativo

Os campos que o perfil ativo define aparecem com o valor efetivo e uma linha
"definido pelo perfil *noite*" com link para editá-lo. Continuam editáveis: a
edição grava no `config.toml` (base), e a linha deixa claro que o perfil vence.

## Restrições

- Mesmas da 3a: Go 1.26, `CGO_ENABLED=0`, BurntSushi/toml, fsnotify; front
  TypeScript + Vite, testes Vitest em node (sem DOM).
- Tudo que grava passa pela fila única de `prefs` da 3a (ordem garantida).
- A aplicação continua só pelo watcher (gravar → reler → aplicar).

## O que fica para quem constrói

- Forma exata das mensagens `profiles-*` entre front e Go.
- Layout fino da lista de troca e da seção Perfis (seguir o estilo `.prefs`).
- Como o `PrefsState` passa a carregar a origem de cada valor efetivo.
