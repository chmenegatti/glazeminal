# Recolher a saída de um comando (#37, parte 2) — design

## Intenção

Tirar do caminho uma saída grande específica: recolher a saída de um
comando já terminado, deixando só a linha do prompt (com o comando) à vista,
e abrir de novo quando quiser. Um bloco de cada vez (Cesar: "um de cada vez,
pelo clique na barra ou menu"). Continua a parte 1 (barras de status e
copiar saída, PR #94).

## Objetivos

- Clicar na barra de status de um comando terminado alterna recolher/abrir.
- Botão direito dentro de um bloco terminado: "Recolher saída"; numa linha de
  prompt recolhida: "Mostrar saída".
- Bloco recolhido: a linha do prompt continua; à direita dela, um aviso
  clicável "▸ N linhas" (N = linhas escondidas) que abre o bloco.
- Rolagem, desenho, busca, hints, copiar saída e o pulo entre prompts
  (Ctrl+Shift+↑/↓) enxergam só o que está à mostra.

## Não-objetivos

- Recolher todos / recolhido por padrão / atalho de teclado.
- Recolher comando que ainda roda.
- Recolher na tela alternativa (vim, less).
- Manter o que está recolhido depois de redimensionar a janela.

## Anti-objetivos

- Programa escrevendo numa linha escondida e o texto sumindo sem a pessoa
  saber: escrever numa linha escondida abre o bloco.
- Resultado da busca dentro de uma saída recolhida e a busca "pulando" para
  lugar nenhum: a busca abre o bloco da ocorrência atual.
- Linha errada recebendo clique, seleção ou mouse do app por causa do
  deslocamento.

## Abordagens

1. **O Go esconde intervalos e só mostra o resto (escolhida).** Cada bloco
   recolhido é um intervalo de linhas absolutas escondido. As traduções
   "linha da tela ↔ linha absoluta" (`absOfVisible`, `visibleLine`) pulam
   os intervalos; seleção, busca e marcas já guardam linha absoluta e não
   mudam.
2. Esconder só no front: impossível, o front só tem as linhas visíveis.
3. Tirar as linhas do histórico e guardar à parte: renumera tudo, quebra
   seleção, busca, marcas e copiar saída; não serve para a tela atual.

Cesar escolheu a 1.

## O que está decidido

- **Intervalo escondido:** do início da saída (linha com `Output`) até a
  linha antes do próximo prompt — exatamente o texto do "copiar saída". Só
  bloco com `Cmd == CmdDone` e saída não vazia. Guardado em `Screen` como
  lista ordenada de intervalos `[start, end]` absolutos (poucos).
- **Tradução:** linhas exibidas = todas as linhas absolutas (histórico +
  tela) menos os intervalos escondidos, terminando na última linha da tela.
  `viewport` passa a contar linhas exibidas. Linha visível y = a
  `(viewport + rows - 1 - y)`-ésima linha exibida contando de baixo; antes
  da primeira linha guardada → linha vazia.
- **Cursor:** com `viewport == 0`, a linha do cursor na tela é a posição da
  linha absoluta do cursor entre as exibidas.
- **Rolagem:** máximo do viewport = linhas exibidas − `rows`. O frame manda
  esse máximo em `ScrollbackLen` (hoje o front só guarda o valor; não há
  barra de rolagem).
- **O que fica parado ao recolher/abrir (decisão do Claude):** com a visão
  rolada (`viewport > 0`), a linha do prompt clicado fica na mesma linha da
  tela (o `viewport` é corrigido); com `viewport == 0`, a base fica presa ao
  cursor.
- **Abrir sozinho:**
  - escrita (mudança de célula) numa linha escondida abre o bloco dela;
  - a busca acha também o texto escondido (conta no "3/10"); quando uma
    ocorrência escondida vira a atual — inclusive a inicial, ao digitar — o
    bloco dela abre (decisão do Claude: buscar algo é querer ver);
  - intervalo que sai do histórico (descartado) some da lista.
- **Desfazer tudo:** redimensionar (reflow renumera), `clear` (ED 2/3),
  RIS e entrar na tela alternativa abrem todos os blocos. Na tela
  alternativa não há escondidos.
- **Pulo entre prompts e "copiar saída":** continuam por linha absoluta; o
  pulo para no prompt recolhido normalmente (o prompt está à mostra).
- **Seleção que atravessa um bloco recolhido** copia também o texto
  escondido (como editor com código dobrado).
- **Mouse do app na tela principal** (modo de mouse ligado fora da tela
  alternativa): ligar o modo de mouse abre os blocos recolhidos que estão na
  tela atual, para a linha clicada bater com a do app.
- **Protocolo:** frame v4 — por linha, além de marca e código, um u32 com
  as linhas escondidas logo abaixo dela (0 = nada recolhido ali). A marca
  ganha o bit 3 = "há linhas escondidas logo abaixo desta". Bit 3, u32 e o
  aviso ficam na **linha imediatamente acima do trecho escondido** — a do
  prompt no caso comum; com prompt ou comando de várias linhas (starship,
  `\`), a última linha do comando (decisão do Claude).
- **Mensagens:** `{t:"fold", pane, sel:{row}}` alterna o bloco que contém a
  linha visível `row` (prompt ou saída). Bloco que não pode ser recolhido
  (rodando, sem saída, fora de bloco): nada acontece.
- **Tela:**
  - barra de comando terminado ganha cursor de mão e clique → `fold`;
  - aviso "▸ N linhas" (div na camada da margem/painel) alinhado à direita da
    linha do prompt recolhido, clique → `fold`; `title` "Mostrar saída";
  - menu do botão direito: "Mostrar saída" se, subindo da linha clicada até
    o prompt mais próximo (marca com estado ≠ 0), alguma linha tem o bit 3;
    senão "Recolher saída". Só com `blocks`. Quem decide de verdade é o Go
    (`fold` alterna).

- **Casos de borda (decisão do Claude):** `fold` é recusado em bloco que
  cai na tela atual com o modo de mouse do app ligado; IL/DL, região de
  rolagem e ED/EL sobre linha escondida contam como escrita (abrem o
  bloco); intervalo cujo prompt saiu do histórico é descartado inteiro.

## Fica com quem constrói

- Estrutura exata dos intervalos e dos helpers de tradução (eficiência: poucos
  intervalos; não materializar a lista de linhas exibidas).
- Estilo do aviso "▸ N linhas" (cor apagada do tema, fonte da interface).
- Formatação de N grande ("12 345 linhas").
