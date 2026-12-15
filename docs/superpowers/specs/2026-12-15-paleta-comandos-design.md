# Paleta de comandos (#36) — design

## Intenção

Uma porta de entrada única para tudo que o terminal sabe fazer: Ctrl+Shift+P
abre uma lista com filtro onde se acha qualquer ação, tema, perfil ou seção
das preferências digitando parte do nome. Serve para quem não lembra o atalho
e para chegar a destinos sem passar por menus. É o ponto de extensão que os
plugins (Fase 7) vão usar para registrar comandos.

## Objetivos

- Ctrl+Shift+P abre e fecha a paleta (ação nova `command_palette` em `[keys]`,
  editável na seção Atalhos como as outras).
- Itens, nesta ordem de grupos:
  1. **Ações**: as do `[keys]` (menos `command_palette`) mais as do menu sem
     atalho (`select_all`, `open_config`). Rótulo igual ao da ajuda (F1) e o
     primeiro atalho configurado à direita.
  2. **Tema: <nome>** — escolher grava o tema (`theme-set`, mesma regra da
     lista de temas: no perfil se ele define o tema). Sem prévia ao passar.
  3. **Perfil: <nome>** e "Perfil: nenhum" — escolher troca o perfil da janela
     (`prefs-set profile`, igual à lista de perfis).
  4. **Preferências: <seção>** — abre a tela Ctrl+, na seção (Geral, Aparência,
     Perfis, Atalhos).
- Busca tolerante: subsequência sem acento e sem caixa ("nva aba" acha "Nova
  aba"; "drac" acha "Tema: Dracula"). Ordem: casamento contíguo/no início de
  palavra antes de subsequência espalhada; empate mantém a ordem dos grupos.
- Recentes no topo com filtro vazio: as últimas ações escolhidas (até 5), só
  na memória da janela.
- Ação escolhida roda no painel em foco, como se o atalho tivesse sido
  apertado.

## Não-objetivos

- Histórico de comandos do shell (depende dos blocos, #37).
- Prévia de tema dentro da paleta (continua na lista do Ctrl+Shift+.).
- Recentes gravados em disco.
- Registro de comandos no Go / mensagem para plugins (vem com a Fase 7).

## Anti-objetivos

- A paleta não pode roubar teclas do terminal fora do próprio atalho.
- Ação vinda da paleta não pode se comportar diferente da mesma ação pelo
  atalho ou pelo menu.

## Abordagens

1. **Lista montada na tela (escolhida).** A paleta é mais uma `SwitchList`;
   ações vêm de `help.ts`/`contextmenu.ts`, temas e perfis do estado
   `{t:"prefs"}` que as listas de troca já pedem. Toda ação passa por um
   executor único que o teclado e o menu também passam a usar. Pouco código e
   tira a duplicação atual entre `input.ts` (runShortcut) e `panes.ts`
   (runMenu).
2. Registro de comandos no Go, enviado à tela. Pronto para plugins e MCP, mas
   mensagem nova e sincronização com a config para algo que está longe.

Cesar escolheu a 1.

## O que está decidido

- Executor único `runAction(id, pane)` no front: copy, paste, select_all,
  search, hints, help, preferences, profile_switch, theme_switch,
  open_config, fontes, prompt_prev/next e as ações de janela
  (`windowAction`). O teclado, o menu do botão direito e a paleta chamam ele.
  prompt_prev/next pela paleta vão sem tecla (`key` indefinida).
- A paleta reaproveita `SwitchList` (caixa no topo, setas, Enter, Esc, o
  próprio atalho fecha) e o estilo `.pswitch`. Linha: rótulo à esquerda,
  atalho (`formatChord`) à direita, prefixo do grupo em tom apagado.
- Ao abrir, pede `prefs-get`; até a resposta chegar, mostra só ações (temas,
  perfis e seções entram quando o estado chega).
- Ao fechar, o foco volta ao terminal (como nas outras listas); ações que
  abrem outra camada (busca, preferências, listas) abrem depois de fechar.
- Go: `command_palette` em `Actions` e em `Default()` com `ctrl+shift+p`;
  `DEFAULT_KEYS` no front igual (TestDefaultKeysMatchUI). Rótulo "Paleta de
  comandos" na ajuda, grupo das janelas/configuração.

## Fica com quem constrói

- Pontuação exata da busca, desde que os exemplos acima valham.
- Nome dos arquivos (sugestão: `palette.ts` já existe para cores — usar
  `commands.ts` para itens/busca e `commandview.ts` para a lista).
- Texto do placeholder e de "nada encontrado".
