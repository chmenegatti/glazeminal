# Fase 3c-1 — Troca rápida de tema com prévia ao vivo (#35, parte 1)

## Intenção

Trocar de tema com agilidade (mesmo motivo dos perfis na 3b): ver o tema no
terminal real antes de decidir, sem abrir arquivo nem a tela de
preferências.

## Divisão da #35 (aprovada)

1. **Troca rápida com prévia** — este documento.
2. Editor de cores (duplicar tema, seletor por cor, grava `themes/<nome>.toml`).
3. Import/export (iTerm2, Ghostty, Alacritty, base16, Windows Terminal).

A #34 (editor de atalhos) vem depois da #35.

## Abordagens

- **Prévia só no front** (trocar a paleta do Renderer): rápido, mas o Go
  continua mandando a paleta dele nos frames e cores de cursor/seleção/
  fundo ficam inconsistentes. Descartada.
- **Prévia pelo Go** — *escolhida*: o front pede `theme-preview`, o Go
  aplica a paleta do tema em todas as sessões (`SetBase`, mantendo cores
  que apps definiram) e manda o `config` com fundo e seleção do tema. Nada
  é gravado. Mesmo caminho do `Apply`, então o que se vê é o que fica.

## Design

- **Atalho** `theme_switch`, padrão `ctrl+shift+period` (Ctrl+Shift+.),
  vizinho do de perfil (Ctrl+Shift+,). Nome de tecla novo `period`.
  Também no menu de contexto e no ☰ como "Tema…", e na ajuda
  ("Trocar tema").
- **Lista** igual à de perfis: caixa no topo, filtro sem acento nem
  maiúsculas, cada linha com amostra (fundo, texto e 8 cores) e ● no tema
  em vigor. Abre com o tema em vigor selecionado.
- **Prévia**: mudar a seleção (setas, mouse) manda
  `{t:"theme-preview", name}`. Esc, o próprio atalho ou fechar sem
  escolher manda `{t:"theme-preview", name:""}`, que volta ao tema da
  config.
- **Confirmar** (Enter/clique): `{t:"theme-set", value}`. O Go grava no
  **perfil ativo se ele define `theme.name`**, senão no `config.toml`. O
  watcher aplica como sempre.
- **Galeria das preferências**: passar o mouse num cartão faz prévia; sair
  da grade volta. O clique continua como na 3a/3b.
- Tema inexistente na prévia: ignorado (nada muda).

## Decisões minhas

- Prévia pelo Go, não no front.
- Ctrl+Shift+. como atalho.
- Lista de perfis e de temas passam a dividir um componente base
  (`SwitchList`) para não duplicar teclado, filtro e foco.
- Clique na galeria não muda de destino (segue a regra da 3b).
