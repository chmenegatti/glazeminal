# Vídeo no player — desenho

Terceiro e último projeto da Fase 4 (mídia): imagens (PR #97) → rádio e música (PR #98) → **vídeo**. Depois dele, a v0.1.0-rc.2.

## Intenção

O autor quer ver vídeos sem sair do terminal: um arquivo do disco, um link direto ou um vídeo do YouTube numa janela que flutua por cima do terminal, como o player de rádio, lembrando a janela de vídeo dos players de mesa dos anos 90. É o "PiP" do pedido original da Fase 4 ("ver vídeos com PiP… algo que nenhum terminal tem").

## Metas

- **Moldura B, "empilhada"** (escolhida pelo autor): a tela de vídeo encaixa em cima do painel do player que já existe (visor, botões, volume, LISTA), como janelas grudadas. É **o mesmo player**: o vídeo é mais uma fonte dele, ao lado de rádio e pasta de música.
  - **Barra da tela de vídeo:** rótulo `GLAZEMINAL TV`, botões **1×**, **2×**, **⛶** (ocupar o terminal) e ✕. Arrasta o player por ela.
  - **Painel de baixo:** o do rádio, com o visor mostrando tempo (ou `AO VIVO`) e título; ⏮ ▶ ⏸ ⏹ ⏭; volume; LISTA com os vídeos da pasta.
  - **Faixa fina:** encolher esconde a tela e o painel como hoje; o som do vídeo continua.
- **Fontes de vídeo:**
  - arquivo do disco ou pasta (`.mp4`, `.webm`, `.mkv`, `.mov`, `.m4v`, `.ogv`), com ⏮ ⏭ e LISTA andando pelos vídeos da pasta;
  - link direto de vídeo (`http(s)://…` terminado em `.mp4`, `.webm`, `.m3u8`, `.mkv`, `.mov`), tocado pelo `<video>` da página — HLS (`.m3u8`) cobre muitos canais ao vivo;
  - **YouTube** pelo player oficial de incorporação, inclusive lives.
- **Como abre:** `glz video <arquivo|pasta|link>`; Ctrl+clique e hints num **caminho** de vídeo (como imagem hoje).
- **Teclas de mídia e GNOME** controlam o vídeo como controlam o rádio (mesmo MPRIS).
- **Um som por vez:** tocar um vídeo descarta a rádio/pasta carregada, e vice-versa (regra que o player já tem).

## Fora do escopo

- **Vimeo e outros sites.** O player do Vimeo não funciona no WebKitGTK (testado: fica numa imagem parada, sem erro). Fica só YouTube, por decisão do autor.
- Baixar ou extrair vídeo de sites (`yt-dlp` etc.): rejeitado pelo autor (termos do YouTube, dependência externa, quebra frequente).
- PiP de verdade (por cima de outros programas): o WebKitGTK não tem a API e o GNOME no Wayland não deixa janela sempre por cima. O vídeo flutua dentro da janela do Glazeminal.
- Legendas de arquivo (`.srt`), escolha de faixa de áudio, velocidade, listas do YouTube (`list=`), busca no YouTube.
- Tela cheia do sistema. O **⛶** ocupa a área do terminal dentro da janela.
- Espectro durante vídeo: a imagem é o visual. As barras ficam paradas.

## Anti-metas

- **Copiar o visual de outro player.** Inspiração de época; desenho, cores e nome próprios. Nada de logo, nome ou skin do Winamp.
- Ctrl+clique num **link** do YouTube mudar de comportamento: continua abrindo no navegador. Vídeo do YouTube dentro do terminal é só por `glz video <link>`.
- O Go virar repassador de URL de fora: links diretos e YouTube são buscados pela própria página, nunca pelo Go.
- Vídeo (ou som) começar sozinho ao abrir a janela, ao recarregar ou ao trocar de aba.
- O player roubar teclas do terminal (mesmas regras de foco do rádio).

## Abordagens

1. **Player oficial de incorporação do YouTube dentro da moldura (escolhida).** Um `<iframe>` de `youtube-nocookie.com/embed/<id>` na área do vídeo, comandado pela interface de mensagens oficial (`postMessage`: play, pause, volume) e lendo o estado pelos eventos que o próprio player manda (tempo, duração, título, estado). Testado no WebKitGTK 6.0 servido de `127.0.0.1`: toca. Uso permitido, sem dependência; pode ter anúncio; o dono pode bloquear a incorporação.
2. **Extrair o endereço real com `yt-dlp` e tocar no `<video>` próprio.** Milhares de sites, sem anúncio e com controles nossos, mas viola os termos do YouTube, exige `yt-dlp` instalado e quebra com frequência. Rejeitada pelo autor.

Para arquivos e links diretos não há escolha: o `<video>` do WebKit (GStreamer) toca.

## Como funciona

### O player com vídeo

- A fonte nova chama-se **vídeo**. Ela pode ser uma pasta/arquivo do disco, um link direto ou um vídeo do YouTube. Como hoje, a última fonte pedida vence.
- Com fonte vídeo, a tela de vídeo aparece em cima do painel; com rádio ou música, ela some e o player volta ao tamanho de antes.
- **Tamanhos:** 1× = largura do player (300 px de largura, área 16:9); 2× = 600 px (o painel acompanha a largura); ⛶ = a tela de vídeo ocupa a área do terminal na janela (o painel fica embaixo, por cima), e ⛶ de novo (ou Esc com o player em foco) volta ao tamanho anterior. Tamanho lembrado. *(chamada minha)*
- Barra de título da tela de vídeo arrasta o player inteiro; a alça `GLAZEMINAL FM` do painel some com fonte vídeo (uma alça só). *(chamada minha)*
- Recarregar a página com vídeo tocando: parado, item no visor (mesma regra do rádio).
- Erro ao tocar um arquivo ou link: visor mostra `Não foi possível tocar este vídeo.`; numa pasta, pula para o próximo como a música já faz.

### Arquivos do disco

- Servidos pela ponte local como as músicas: um registro próprio de vídeos em `/<token>/video/<id>/<n>`, só da lista atual. Nunca serve caminho que não veio de `glz video` ou do Ctrl+clique.
- Pasta: os vídeos da pasta (não recursivo), em ordem de nome; arquivo: a pasta dele, começando nele.
- Formatos que o GStreamer da máquina não decodifica caem no erro acima. O `.deb` passa a **recomendar** `gstreamer1.0-libav`, `gstreamer1.0-plugins-good` e `gstreamer1.0-plugins-bad` (Recommends, não Depends).

### Links diretos

- Tocados pelo `<video>` da página, direto do site. Só `http`/`https`. **Sem a guarda de rede local** das rádios: o link foi digitado por quem usa o terminal (não veio de um catálogo de terceiros), e um vídeo num NAS da casa (`http://192.168.x.x/…`) é um uso legítimo. *(chamada minha)*
- Título: o nome do arquivo no endereço (sem extensão, decodificado). `.m3u8` mostra `AO VIVO` enquanto a duração for infinita.

### YouTube

- Reconhecidos: `youtube.com/watch?v=<id>`, `youtu.be/<id>`, `youtube.com/shorts/<id>`, `youtube.com/live/<id>`, `youtube.com/embed/<id>`, com `www.`/`m.`/`music.` opcionais; `t=`/`start=` (segundos ou `1m30s`) vira o ponto de partida. O id tem 11 caracteres `[A-Za-z0-9_-]`; outro formato não é YouTube.
- A página monta `https://www.youtube-nocookie.com/embed/<id>?enablejsapi=1&playsinline=1&rel=0&start=<s>&origin=<origem da página>` com `allow="autoplay; encrypted-media"`.
- Comandos da moldura e do MPRIS vão por `postMessage` (`playVideo`, `pauseVideo`, `stopVideo`, `setVolume`, `seekTo`). A página manda `{"event":"listening"}` ao carregar e passa a receber `infoDelivery`/`onStateChange`; só aceita mensagens com origem `https://www.youtube-nocookie.com` vindas do próprio iframe.
- Título vem do próprio player (`videoData.title`); até chegar, o visor mostra `YouTube`. Live: `AO VIVO`.
- O player do YouTube desenha os controles dele por cima do vídeo; os da moldura continuam valendo.
- **Incorporação bloqueada pelo dono ou vídeo indisponível** (erros 100, 101, 150, 153 do player): visor mostra `Este vídeo não toca aqui.` e a tela de vídeo mostra um botão **Abrir no navegador** (abre o link original pelo abridor que já existe).
- O volume da moldura vale para o YouTube (0–100 por `setVolume`).

### `glz video`

- `glz video <arquivo|pasta|link>`, pelo OSC 7777 com a senha do painel (verbo `video`, argumento em base64: caminho absoluto ou o link como digitado).
- Caminho: precisa existir e ser vídeo (ou pasta com vídeo). Erros: `glz: nenhum vídeo em <pasta>`, `glz: não é um vídeo: <caminho>`.
- Link: aceito se for YouTube ou link direto de vídeo (extensões acima); senão `glz: link não suportado: <link> (só YouTube e links diretos de vídeo)`.
- O uso passa a `uso: glz show <arquivo|pasta> | glz play <pasta|arquivo> | glz radio [termo] | glz video <arquivo|pasta|link>`.
- `docs/glz.md` ganha a seção `glz video`.

### Ctrl+clique e hints

- Num caminho (ou `file://`) de vídeo: abre no player, como a imagem abre na visualização rápida. Num link `http(s)`: nada muda (abre no navegador).

### MPRIS

- Mesma lógica do rádio/música: título do vídeo, tempo para arquivos, `Playing`/`Paused`/`Stopped`; ⏮ ⏭ pela pasta.

### Teclado

- Com o player em foco valem as teclas do rádio (Espaço, ← →, ↑ ↓, Esc). Sem teclas novas.
- **Clique dentro do YouTube:** o iframe de outra origem leva o foco e a página para de receber teclas. Pela anti-meta, o foco volta ao terminal logo depois (a janela da página perde o foco → devolve ao terminal no próximo quadro). Os cliques no player do YouTube continuam funcionando (pular anúncio, aviso de restrição, botões dele); os atalhos de teclado do YouTube não. *(chamada minha)*

### Onde guardar

- O tamanho da tela de vídeo (`1x`, `2x`, `fill`) vai junto das outras preferências do player em `player.json`.

## Deixado ao builder

- Como o widget do player ganha a tela de vídeo (elemento de cima do mesmo componente ou componente irmão encaixado), desde que se mova, encolha e feche como um só.
- Proporção quando o vídeo não é 16:9 (letterbox com fundo preto é suficiente).
- Como a página detecta o fim de um arquivo/YouTube para andar na pasta (`ended`, estado 0 do YouTube).
- Nome da mensagem e campos novos no retrato do Go para a tela (`source:"video"`, `video:{kind,url|ytId,start}`), seguindo o padrão do player.

## Depois: v0.1.0-rc.2 (pedida pelo autor)

Faz parte do plano, como última tarefa, depois do merge do vídeo e do teste na janela real com o autor: `VERSION` → `0.1.0-rc.2`; o `[Não lançado]` do CHANGELOG vira `[0.1.0-rc.2] — <data>`; README e site atualizados se o projeto mantiver lista de recursos ou capturas; tag `v0.1.0-rc.2` (dispara o workflow de pré-lançamento) e conferência da release publicada no GitHub.
