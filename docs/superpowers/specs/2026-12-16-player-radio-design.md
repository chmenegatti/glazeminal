# Mini-player de rádio e música — desenho

Segundo dos três projetos da Fase 4 (mídia): visualização rápida de imagens (feito, PR #97) → **mini-player de rádio e música** → vídeo flutuante (PiP).

## Intenção

O autor quer ouvir rádio (e as músicas de uma pasta) enquanto trabalha no terminal, sem abrir outro programa: um mini-player que fica flutuando por cima do terminal, dá para trocar de rádio ali mesmo, e que lembra os players de mesa dos anos 90. Também quer controlar pelas teclas de mídia do teclado e pelo controle de mídia do GNOME, como qualquer player do sistema. É uma das coisas "que nenhum terminal tem".

## Metas

- Mini-player flutuante (modelo **C** escolhido pelo autor):
  - **Topo:** visor estilo cristal líquido com o título rolando, o tempo (ou "AO VIVO") e codec/bitrate; barras de espectro; botões ⏮ ▶ ⏸ ⏹ ⏭; volume.
  - **Gaveta LISTA:** busca no Radio Browser, rádios favoritas (★) e faixas da pasta tocando.
  - **Faixa fina:** um botão encolhe o player numa faixa com o título rolando e ⏮ ⏸ ⏭; outro volta ao player inteiro.
- Rádio pelo **Radio Browser** (catálogo aberto, sem chave). Busca por nome ou gênero; ★ marca favoritas.
- Música de uma **pasta**: `glz play <pasta|arquivo>`.
- **Teclas de mídia e controle do GNOME (MPRIS):** play/pausa, próxima, anterior, parar; título e rádio aparecem no GNOME.
- Controle dentro do Glazeminal pelo mouse e pelo teclado (atalho para mostrar/esconder; teclas próprias com o player em foco).
- O visor mostra a música que está tocando na rádio quando a rádio informa ("tocando agora" do fluxo ICY).

## Fora do escopo

- Tocar com a janela fechada. O som é da janela: fechou, parou.
- Ficar por cima de outros programas (o GNOME no Wayland não deixa); o player flutua dentro da janela.
- Equalizador, skins, gravação, podcasts, serviços de streaming (Spotify etc.).
- Ler tags e capas dos arquivos locais: o título é o nome do arquivo sem extensão.
- Pastas recursivas e listas de reprodução salvas.

## Anti-metas

- **Copiar o visual de outro player.** A inspiração é a época (visor de cristal líquido, espectro, botões de fita); o desenho, as cores e o nome são próprios. Nada de logo, nome ou skin do Winamp.
- O player roubar teclas do terminal: só recebe teclado quando o usuário clica nele.
- O Go virar um repassador de qualquer URL: só toca o que veio do Radio Browser ou das favoritas.
- Som começar sozinho (ao abrir a janela, ao trocar de aba).
- Sujar a saída do terminal.

## Abordagens

1. **O som toca na própria janela (`<audio>` do WebKit/GStreamer) e o Go faz o resto (escolhida).** O Go busca no Radio Browser, monta a lista da pasta, repassa o fluxo da rádio pela ponte local e fala MPRIS no D-Bus. Repassar pelo Go deixa o som na mesma origem da página (o espectro com Web Audio só funciona assim; com som de outro site o navegador entrega silêncio ao analisador) e permite ler o "tocando agora" do fluxo. O GStreamer da máquina já tem mp3, aac, ogg/opus, flac e HLS.
2. **O som toca no Go, ligando o GStreamer direto.** Toca sem página, mas o espectro teria de ser calculado no Go e mandado à tela, e o trecho de GStreamer é caro de manter. Descartada.
3. **Chamar o mpv por fora.** Pouco código, mas exige o mpv instalado, o espectro fica falso e o controle passa por outro programa. Descartada.

O autor escolheu a 1.

## Como funciona

### Onde vive

- Um player por janela, valendo para todas as abas e painéis dela. O estado (o que toca, lista, posição na lista) fica no Go; a tela desenha e toca.
- **Uma fonte por vez** (como qualquer player): rádio **ou** pasta. O último pedido vence; tocar uma rádio com uma pasta carregada descarta a lista da pasta, e vice-versa. ⏮ ⏭ e o MPRIS andam sempre na fila da fonte atual. Na gaveta, a seção "faixas da pasta" só existe enquanto a fonte é uma pasta. *(chamada minha)*
- **Recarregar a página** (ou a janela se reconectar à sessão) com algo tocando: o `<audio>` novo nasce mudo, então o Go passa a **parado** (e avisa o MPRIS), mantém o item carregado no visor e invalida o `id` do repasse. Nada volta a tocar sozinho. *(chamada minha, pela anti-meta)*
- O player não aparece ao abrir a janela. Aparece com `glz play`, `glz radio`, o atalho, o menu ≡ "Player" ou a paleta de comandos. O × fecha: para o som e some do GNOME.
- Arrastável pela faixa de cima (a "alça"); fica dentro da janela (preso às bordas ao redimensionar). Posição, encolhido/aberto, volume, embaralhar e repetir são lembrados.
- Começa no canto inferior direito, por cima do terminal, sem empurrar nada. *(chamada minha)*

### Teclado e mouse

- O player **nunca** tira o foco do terminal ao clicar em botões (o clique não leva o foco; lição da visualização de imagens).
- Clicar no visor ou na lista dá foco ao player; aí: Espaço play/pausa, ← → anterior/próxima, ↑ ↓ volume, Enter toca o item escolhido na lista, Esc devolve o foco ao terminal. Clicar no campo de busca dá foco à busca. *(chamada minha)*
- Atalho configurável `player` (mostra/esconde o player; não para o som ao esconder): padrão **Ctrl+Shift+M**, se estiver livre na tabela de atalhos (o builder confere). *(chamada minha)*
- Esconder ≠ fechar: escondido, continua tocando e continua no GNOME.

### Rádio (Radio Browser)

- **Servidor:** resolver `all.api.radio-browser.info` e escolher um dos endereços ao acaso; se falhar, tentar outro. User-Agent `Glazeminal/<versão>` (pedido do Radio Browser).
- **Busca** (campo da gaveta): por nome e por gênero (tag), resultados juntados sem repetição, ordenados por popularidade, até 50, só rádios marcadas como funcionando. Cada item: nome, país, codec, bitrate, ★.
- **Em português** (regra do autor para dados importados): país mostrado em pt-BR (código ISO junto) e gêneros comuns traduzidos, com o original em inglês como secundário. A busca aceita os gêneros comuns em português por uma tabela curta pt→en (notícias→news, clássica→classical, rock, jazz, sertanejo, gospel, eletrônica→electronic, esportes→sports, falada→talk…), além do termo como digitado. *(chamada minha)*
- Ao tocar uma rádio, avisar o Radio Browser do clique (`/json/url/<uuid>`), como a API pede.
- **Favoritas:** guardadas com uuid, nome, URL do fluxo, país, codec, bitrate e favicon, para tocarem mesmo sem o Radio Browser no ar. ⏮ ⏭ com rádio tocando passam pelas favoritas (se a rádio atual é favorita) ou pelos resultados da busca de onde ela veio.
- Sem favoritas, a gaveta abre na busca.

### Repasse do fluxo

- A tela toca `/<token da página>/radio/<id>`; o `id` é aleatório e vale só para a rádio atual (trocar de rádio invalida o anterior). Nunca recebe URL da tela.
- O Go abre a URL da rádio (segue redirecionamentos; resolve `.pls` e `.m3u` até o primeiro endereço de fluxo), pede `Icy-MetaData: 1`, tira os blocos de metadados do áudio e repassa só o áudio com o Content-Type da rádio. Cada `StreamTitle` novo vai à tela e ao MPRIS.
- Endereços de loopback, rede privada e link-local são recusados (uma entrada maliciosa no catálogo não alcança a rede da casa). *(chamada minha)*
- Rádio HLS (`.m3u8`, campo `hls` do Radio Browser): toca direto, sem repasse e sem espectro (as barras ficam paradas). *(chamada minha: repassar HLS exige reescrever a lista de segmentos)*
- Rádio fora do ar ou fluxo que cai: o visor mostra **Rádio fora do ar** e o player para; não tenta a próxima sozinho. *(chamada minha)*
- Uma conexão de fluxo por vez por janela; trocar de rádio ou parar fecha a anterior.

### Pasta de música

- `glz play <pasta>`: as faixas da pasta, sem subpastas, em ordem de nome. `glz play <arquivo>`: a pasta dele, começando nele.
- Formatos: `mp3 ogg oga opus flac m4a aac wav` (sem diferenciar maiúsculas). Pasta sem nenhum: `glz: nenhuma música em <pasta>`. Arquivo de outro tipo: `glz: não é uma música: <caminho>`.
- Servidas como as imagens: um registro próprio do player (independente do da visualização de imagens), `/<token>/music/<id>/<n>`, só os arquivos da lista atual.
- Embaralhar e repetir (tudo / uma) como botões na gaveta. No fim da lista sem repetir, para.
- Título no visor: nome do arquivo sem extensão; tempo decorrido / total.

### `glz`

- `glz play <pasta|arquivo>` — toca a pasta e mostra o player.
- `glz radio [termo]` — mostra o player com a gaveta aberta na busca; com termo, já busca.
- Mesma sequência da visualização: `OSC 7777 ; glz=<senha> ; <verbo> ; <base64> ST`, com verbos `play` (caminho absoluto) e `radio` (termo, pode ser vazio). Erros do `glz` como no `show`. `docs/glz.md` ganha as duas seções.

### MPRIS (teclas de mídia e controle do GNOME)

- No barramento de sessão, com o mesmo achador de endereço do `internal/notify`. Sem barramento: segue sem MPRIS, em silêncio.
- Nome `org.mpris.MediaPlayer2.glazeminal.instance<pid>` (cada janela é um processo). Registrado só enquanto o player tem algo carregado; ao fechar o player, sai.
- `org.mpris.MediaPlayer2`: Identity `Glazeminal`, DesktopEntry `glazeminal`, CanQuit/CanRaise `false`.
- `org.mpris.MediaPlayer2.Player`: PlayPause, Play, Pause, Stop, Next, Previous; PlaybackStatus, Metadata, Volume, CanPlay/CanPause/CanGoNext/CanGoPrevious/CanControl; `PropertiesChanged` a cada mudança. Seek e posição: só para arquivos locais (rádio informa sem posição).
- Metadata: `xesam:title` (StreamTitle ou nome da faixa), `xesam:artist` (nome da rádio, ou vazio), `mpris:artUrl` (favicon da rádio quando houver), `mpris:trackid` único por item.
- Comando vindo do GNOME vai ao Go, que manda à tela; a tela confirma o estado de volta (é ela que toca).

### Tela

- Componente novo do player (estilo próprio dos anos 90, sem copiar nenhum player): visor, espectro com `AnalyserNode` (Web Audio) ligado ao `<audio>`, botões, volume, gaveta, faixa fina.
- Se o Web Audio ou o analisador falhar, as barras ficam paradas e o som segue.

### Onde guardar

- `player.json` no diretório de estado (`state.Dir()`): favoritas, última rádio, volume, posição, encolhido, embaralhar, repetir. Gravação atômica; cada mudança relê o arquivo e aplica só a mudança, para duas janelas não apagarem as favoritas uma da outra. *(chamada minha: são dados, não preferências escritas à mão no config.toml)*
- Ao abrir o player de novo, mostra a última rádio parada (não toca sozinha).

## Deixado ao builder

- Desenho exato (tamanhos, cores dentro do tema, fonte do visor), desde que no espírito do modelo C e próprio.
- Como juntar e ordenar os resultados de nome e gênero; tempo limite das chamadas ao Radio Browser.
- Escolha do formato do `id` do repasse e do registro de músicas (pode reaproveitar `media.Registry`).
- Testes: repasse com servidor HTTP falso mandando ICY; MPRIS testável com barramento de sessão privado (`dbus-daemon --session --print-address`) quando houver, pulando sem ele.
