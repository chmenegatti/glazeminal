# Editor de atalhos (#34) — design

**Status:** aprovado em 2026-12-15.

## Intenção

Hoje os atalhos só mudam editando `[keys]` no `config.toml` à mão, e um conflito
vira só um aviso no arquivo. Quem usa o Glazeminal (o autor e colegas de
trabalho no Linux, desde a v0.1.0-rc.1) deve conseguir trocar atalhos pela tela
de preferências, apertando a combinação, sem conhecer o formato do TOML e sem
criar conflito por engano.

## Objetivos

- Seção **Atalhos** nas preferências (depois de Perfis): uma linha por ação
  configurável (as 25 de `config.Actions`), agrupadas e rotuladas como na ajuda
  (F1, `help.ts` `SECTIONS`), com os atalhos em vigor como etiquetas
  (`Ctrl+Alt+R ×`).
- A busca das preferências também acha ações pelo rótulo e pela tecla.
- **"+"** numa ação entra em modo de captura: "Pressione o atalho… (Esc
  cancela)". A próxima combinação com tecla não-modificadora vira o atalho
  (`chordOf`). Esc cancela; só modificadores não terminam a captura.
- **"×"** numa etiqueta remove aquele atalho da ação. Ação pode ficar sem atalho.
- **Conflito:** se a combinação já é de outra ação, a captura mostra "Já usado
  em *Buscar no histórico*. Substituir?" com Substituir / Cancelar. Substituir
  tira a tecla da outra ação e a põe nesta, numa gravação só.
- **Combinação que o terminal usa:** sem modificador, só Shift, ou Ctrl (sem
  Alt/Shift/Super) com letra, dígito ou tecla de símbolo — aviso "Os programas
  no terminal deixam de receber Ctrl+C", sem bloquear. A captura mostra o aviso
  junto com o botão de confirmar.
- **Restaurar padrão:** "↺" em cada ação modificada (só aparece se ela está no
  arquivo) e "Restaurar todos" no topo da seção (remove a seção `[keys]` inteira
  do arquivo, chave a chave).
- Cada mudança grava na hora, como o resto das preferências; o watcher recarrega
  e o Keymap, a ajuda e o menu de contexto passam a usar os novos atalhos.
- Avisos do Parse sobre `[keys]` (tecla inválida escrita à mão, conflito no
  arquivo) aparecem na linha da ação.

## Fora do escopo

- Atalhos por perfil; atalhos globais (fora da janela); sequências (chords de
  duas etapas); atalhos para ações não configuráveis hoje (Shift+PageUp, mouse).

## Anti-objetivos

- Não perder comentários nem a ordem do `config.toml` (mesma regra do `Set`).
- Não deixar a tecla capturada disparar a ação (ex.: capturar Ctrl+Shift+F não
  pode abrir a busca) nem ir para o terminal.
- Nunca gravar um estado em que duas ações têm a mesma tecla.

## Abordagem

Uma só, por seguir o que já existe:

- **Go (`internal/config`)**
  - `SetKey` passa a aceitar `[]string` e grava array TOML (`["ctrl+a", "f2"]`;
    lista vazia vira `[]`).
  - Nova `SetKeys(dir string, keys map[string][]string) (warning string, err
    error)`: para cada ação, lista = grava `keys.<ação>`, `nil` = remove a linha
    (volta ao padrão). Tudo num arquivo só, uma escrita, com a mesma rede de
    segurança do `Set` (relê, edita, valida com `ParseDetailed`; se a validação
    gerar aviso novo em `[keys]`, nada é gravado e o aviso volta). Valida nomes
    de ação e normaliza teclas com `NormalizeKey`.
  - `PrefsState` ganha `Keys []KeyState` com `{Action, Keys, Default, InFile,
    Warning}` na ordem de `Actions`.
- **Workspace:** nova mensagem `keys-set` com `{keys: {ação: [...] | null}}` na
  fila de preferências, respondendo com o estado relido (igual a `prefs-set`).
- **UI:**
  - `prefs.ts`: `SECTIONS` ganha `['atalhos', 'Atalhos']`.
  - Novo `keyseditor.ts` (lógica pura e testável): grupos/rótulos a partir do
    `SECTIONS` da ajuda, `conflictOf(keys, chord, action)`, `reservedForTerminal
    (chord)`, `withChord(keys, action, chord)` → mapa a enviar (a ação e,
    no conflito, a outra), `withoutChord`, filtro da busca.
  - `prefsview.ts` desenha a seção e a captura. A captura escuta `keydown` em
    fase de captura no documento com `preventDefault` + `stopPropagation`, para
    o Keymap da janela e o terminal não verem a tecla.
- O cálculo do "substituir" é no front (ele tem o estado efetivo); o Go garante
  que o resultado gravado não tem conflito.

Alternativas descartadas: gravar uma ação por mensagem (`prefs-set` por ação)
deixaria o "substituir" em duas escritas, com uma janela em que o arquivo tem a
mesma tecla em duas ações; editor de texto do `[keys]` não resolve o problema de
quem não quer conhecer o formato.

## Deixado ao implementador

Estilo visual das etiquetas e do modo de captura (seguir o das preferências);
texto exato dos avisos; onde o "Restaurar todos" pede confirmação (pedir, pois
apaga todas as personalizações).
