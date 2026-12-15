# Blocos por comando (#37, parte 1) — design

## Intenção

Com a shell integration ligada, cada comando vira um bloco reconhecível:
dá para ver de relance se deu certo, copiar só a saída dele e pular entre
comandos. Recolher a saída fica para uma segunda parte (Cesar decidiu:
"status, copiar saída e navegação agora; recolher depois").

## Objetivos

- **Status de saída:** barra fina na margem esquerda da linha do prompt de
  cada comando — verde (saiu 0), vermelha (≠ 0), cinza (rodando). Passar o
  mouse na barra mostra "Saiu com N" / "Rodando".
- **Copiar saída:** botão direito dentro de um bloco → "Copiar saída do
  comando" (só a saída, sem o prompt nem o comando digitado). Ação nova
  `copy_output` (paleta e seção Atalhos, sem atalho padrão) copia a saída do
  último comando terminado.
- **Navegação:** a que existe (Ctrl+Shift+↑/↓, `prompt_prev`/`prompt_next`)
  continua igual.

## Não-objetivos

- Recolher a saída (parte 2; mexe em rolagem, seleção, busca, hints e
  reflow).
- Duração do comando, menu próprio do bloco, compartilhar bloco.
- Blocos na tela alternativa (vim, less): lá não há marcas.

## Anti-objetivos

- A barra não pode cobrir texto nem mudar a conta de colunas de forma que
  apps percebam diferença além de um painel 4 px mais estreito.
- Sem shell integration (ou shell sem marcas), nada muda: sem barra, sem
  item de menu.
- A marca não pode parar na linha errada ao rolar, ao o histórico descartar
  linhas antigas, nem ao redimensionar (reflow).

## Abordagens

1. **Marca em cada linha, no frame (escolhida).** Cada `screen.Line` guarda
   o papel dela no bloco; o frame leva a marca de cada linha visível; a tela
   desenha. Rolagem, descarte e reflow carregam a marca como já fazem com
   `Prompt`.
2. Lista de blocos numa mensagem à parte, desenhada por cima. Exige manter
   duas fontes em sincronia (rolagem, descarte, reflow): risco de barra na
   linha errada.

Cesar escolheu a 1.

## O que está decidido

- **Go, `internal/screen`:** `Line` ganha o estado do comando na linha do
  prompt (nenhum / rodando / terminou com código N, 0–255) e a marca de
  início de saída.
  - OSC 133;A marca o prompt (como hoje).
  - OSC 133;C marca a linha do cursor como início da saída e põe o prompt
    mais recente (acima) em "rodando".
  - OSC 133;D;N põe esse prompt em "terminou com N" (sem N = 0).
  - Linha marcada que muda de estado fica suja (redesenha se visível).
  - Reflow e descarte de linhas preservam as marcas como fazem com
    `Prompt`; limpar a linha (ED/EL de linha inteira, clear) apaga as marcas
    junto com o texto.
- **Texto da saída:** da linha de início da saída até a linha antes do
  próximo prompt (ou até a linha do cursor, se ainda roda), linhas com wrap
  juntadas como na seleção, brancos finais cortados. Saída vazia → aviso
  "Comando sem saída", nada copiado.
- **Protocolo:** frame v3 — cada linha leva 2 bytes a mais (estado e
  código). `ProtocolVersion` e `PROTOCOL_VERSION` vão para 3.
- **Tela:** margem esquerda fixa de 4 px no canvas de cada painel (a conta
  de colunas desconta); a barra (3 px) é desenhada nessa margem, na altura
  da linha do prompt. Cores: verde/vermelha/cinza da paleta do tema
  (ANSI 2 / ANSI 1 / ANSI 8). Mouse na margem da linha marcada → `title`
  com "Saiu com N" ou "Rodando".
- **Menu do botão direito:** "Copiar saída do comando" aparece quando o
  clique cai num bloco (prompt, comando ou saída) que tem início de saída;
  manda `{t:"copy-output", pane, row}` (linha absoluta ou visível, a quem
  construir). `copy_output` sem linha = último comando terminado.
- **Ação nova:** `copy_output` em `config.Actions`, sem atalho padrão
  (`[]`), rótulo "Copiar saída do último comando" na ajuda e na paleta.

## Fica com quem constrói

- Codificação exata dos 2 bytes por linha.
- Se a linha do `copy-output` vai absoluta ou visível.
- Como o front descobre que o clique caiu num bloco (marca no frame já
  basta para achar o prompt acima na tela; fora da tela, o Go decide).
