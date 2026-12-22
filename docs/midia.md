# Imagens na saída do terminal

O Glazeminal mostra imagens que os programas mandam pela saída, nos três protocolos mais usados. A imagem fica presa às linhas onde apareceu. Texto ou apagamento por cima tira a imagem Sixel ou iTerm2 daquelas células (é assim que yazi e chafa limpam uma prévia); a do Kitty fica, como manda o protocolo. A imagem rola com o texto e com o histórico, acompanha a rolagem de uma região (como no neovim), some com `clear` e com a saída da tela alternativa, e sobrevive ao redimensionar a janela.

Testado com yazi, chafa, timg e image.nvim.

## Protocolos

| Protocolo | Sequência | O que funciona |
|---|---|---|
| iTerm2 | `OSC 1337 ; File=… : <base64>` | `inline=1` (sem ele nada é mostrado: o Glazeminal não baixa arquivos), `width`/`height` em células, `px`, `%` ou `auto`, `preserveAspectRatio`, `MultipartFile`/`FilePart`/`FileEnd`. PNG, JPEG, GIF, WebP e BMP. |
| Sixel | `DCS P1;P2 q … ST` | Raster, cores RGB e HLS, repetição, fundo transparente com `P2=1`, DECSDM (`CSI ? 80 h`: imagem no canto, sem rolar). Responde ao DA1 (atributo 4) e ao XTSMGRAPHICS (256 cores, até 4096 × 4096). |
| Kitty | `APC G … ST` | Transmitir direto (`t=d`, em pedaços com `m=1`), de arquivo (`t=f`) e de arquivo temporário (`t=t`); RGB, RGBA e PNG; zlib (`o=z`); posicionar (`a=p`) com recorte, deslocamento, `c`/`r`, `z` (negativo = atrás do texto) e `C=1`; apagar (`a=d` com `a i c p x y z`, maiúscula libera os dados); consultar (`a=q`); ids com `i` e `I`; placeholders Unicode (`U=1`). |

O terminal também informa o tamanho da área em pixels (`CSI 14 t`, `CSI 16 t` e o tamanho do PTY), que é como chafa, timg e yazi escolhem a resolução.

## Limites

- Sequência de imagem: até 32 MiB. Acima disso é descartada inteira.
- Imagem: até 10 000 px de lado e 64 MiB descomprimida (Sixel: 4096 × 4096). Acima disso aparece um quadro com **imagem grande demais**.
- Formato que o Glazeminal não reconhece: quadro com **formato não suportado**.
- A janela guarda até 256 MiB de imagens. Passou disso, as mais antigas saem; se uma delas voltar à tela pela rolagem, aparece **imagem descartada**.
- A sessão restaurada ao reabrir traz só o texto.

## Vídeo, áudio e HTML na saída

`glz video -i`, `glz audio -i` e `glz html` (ver [glz.md](glz.md)) põem mídia no meio da saída do mesmo jeito: presa às linhas, com a largura do terminal, rolando com o texto, sumindo com `clear` e com blocos recolhidos.

- Só um vídeo ou áudio da saída toca por vez. Dar play pausa o mini-player (rádio para); não volta sozinho.
- Rolou para fora, pausa; voltou, continua no mesmo ponto (o YouTube recarrega no ponto em que estava).
- A página HTML roda num iframe isolado, sem rede e só com os arquivos da própria pasta; a janela recusa navegação para outro site.
- A janela guarda os 256 últimos itens de vídeo, áudio e HTML; um item mais antigo no histórico deixa de tocar.
- Vídeo que o WebView não toca oferece **Abrir no mpv**, se o mpv estiver instalado.

## O que não funciona

- **tmux**: o passthrough (`DCS tmux;`) ainda não é tratado. Fora do tmux, inclusive por ssh, as imagens funcionam (os bytes vão na própria sequência).
- **Kitty**: animação (`a=f`, `a=a`, `a=c`) responde `ENOTSUP`; memória compartilhada (`t=s`) responde `EBADF` (o programa cai para o envio direto).
- Arquivos do Kitty (`t=f`, `t=t`) precisam ser arquivos comuns com até 64 MiB. Com `t=t`, o arquivo só é apagado se estiver numa pasta temporária e o nome contiver `tty-graphics-protocol`, como o protocolo manda.
