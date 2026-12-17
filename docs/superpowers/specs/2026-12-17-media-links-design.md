# Nomes de imagem e vídeo clicáveis na saída — design curto

## Intenção

Depois de um `ls` (ou `ls -la`, `find`, `tree`, `git status`), os arquivos de
imagem e de vídeo aparecem sublinhados e um clique simples abre: imagem na
visualização rápida, vídeo no player. Hoje só o Ctrl+clique abre, nada indica
o que é clicável, e nome solto de vídeo (sem `/`) nem é reconhecido.

## Objetivos

- Nome de arquivo com extensão de imagem (`png jpg jpeg gif webp svg bmp ico
  avif`) ou de vídeo (`mp4 webm mkv mov m4v ogv`) — solto ou em caminho —
  ganha sublinhado pontilhado permanente, na cor do texto.
- Mouse em cima: mãozinha e sublinhado contínuo.
- Clique simples (botão esquerdo, sem modificador, sem arrastar, primeiro
  clique) abre ao soltar. Arrastar continua selecionando; Ctrl+clique segue
  igual.
- Nome resolvido na pasta atual do painel (como o Ctrl+clique). Arquivo que
  não existe: o clique não faz nada, sem aviso.

## Não objetivos

- Música (fica para depois).
- Detectar qual comando gerou a saída; resolver `ls ~/Vídeos` na pasta listada.
- Nomes com espaço (o `ls` os mostra entre aspas).
- Conferir existência para decidir o sublinhado (o sublinhado é pela extensão).

## Anti-objetivos

- Atrapalhar apps de tela cheia: na tela alternativa (vim, htop, less) e com o
  mouse pedido pelo app, nada sublinha e o clique vai ao app como hoje.
- Atrapalhar a seleção por arrasto.

## Abordagens

- **A — detecção no front (escolhida, minha chamada).** O front já tem o
  texto de cada linha (`rowText`) e desenha os sublinhados; uma regex de nomes
  de mídia no front acha os trechos por linha na hora de desenhar. O Go só
  valida e abre (já faz, pelo `open-at` → `hintAt`). Custo: a lista de
  extensões existe no Go e no TS.
- B — o Go manda os trechos por linha no frame. Uma fonte só da verdade, mas
  mexe no formato do frame e no caminho quente do envio. Não compensa.
- C — sublinhar só com o mouse em cima. Mais barato, mas não mostra o que é
  clicável — contra o pedido.

Clique: **simples** (escolha do usuário), não Ctrl+clique. Custo aceito:
duplo clique num nome de mídia abre o arquivo no primeiro clique.

## Como

- Go `internal/hints`: a regex de nome solto passa a aceitar também extensões
  de vídeo (o `hintAt` do clique usa isso para achar o alvo).
- Go `session.modesMsg` ganha `alt` (tela alternativa), mandado quando muda.
- Front: `mediaSpans(row)` em TS devolve as colunas `[start,end)` dos nomes de
  mídia da linha; o renderer guarda, por linha, os trechos e desenha o
  pontilhado (estilo 4), ligado/desligado por `setMediaLinks(on)`.
- Input: `hoverAt` passa a considerar o trecho de mídia sob o mouse (mãozinha
  sem Ctrl); `mousedown` simples num trecho de mídia vira `toOpen` ao soltar,
  e a seleção pendente continua igual (arrastar cancela a abertura).
