# Visualização rápida de imagens (`glz show`) — desenho

Primeiro dos três projetos da Fase 4 (mídia), nesta ordem: **visualização rápida de imagens** → player de música e rádio em janela flutuante → vídeo flutuante (PiP). Os protocolos padrão de imagem (Kitty, Sixel, iTerm2) ficam para depois.

## Intenção

O autor quer mídia "que nenhum terminal tem", começando por **ver uma imagem na hora, sem abrir um visualizador**. Não é mostrar miniaturas na saída do terminal: é uma visualização por cima da janela, como a barra de espaço do Finder, que some com Esc e não deixa nada na saída.

## Metas

- `glz show foto.png` (e `glz show <pasta>`) abre a visualização no painel onde foi digitado.
- Ctrl+clique num caminho de imagem e a letra dos hints num caminho de imagem abrem a visualização (hoje abrem no visualizador do sistema).
- Na visualização: imagem ajustada à janela; Espaço alterna tamanho real com rolagem; ←/→ passam pelas imagens da mesma pasta; **O** abre no visualizador do sistema; Esc ou clique fora fecha. Rodapé com nome, dimensões, tamanho do arquivo e "n de m".
- `glz` é o mesmo binário do Glazeminal, instalado também com o nome `glz`.

## Fora do escopo

- Miniaturas na saída do terminal; protocolos Kitty, Sixel e iTerm2 (projetos futuros).
- Imagens remotas (ssh, URLs http). Só arquivos locais.
- Zoom livre, rotação, edição, apresentação de slides.
- Formatos que o WebKitGTK não desenha (HEIC, TIFF, RAW): mostram erro e a dica do **O**.

## Anti-metas

- Escrever lixo na saída do terminal (o `glz` não pode sujar a tela nem quebrar um pipe).
- O servidor HTTP local passar a servir qualquer arquivo do disco: só serve o que o usuário pediu para ver.
- Um `cat` de arquivo malicioso abrir a visualização sozinho.
- Travar o terminal enquanto carrega uma imagem grande.

## Abordagens (como o `glz` avisa a janela)

1. **Sequência invisível pela saída do terminal, com senha por painel (escolhida).** O `glz` escreve no terminal um OSC próprio com o caminho; o painel que recebe abre a visualização. Já resolve "qual painel", não precisa de canal extra. O `glz` valida o arquivo antes e mostra o erro no próprio terminal.
2. **Socket local do app.** Permite resposta ao `glz`, mas é mais peça, um socket por janela, e o caminho se perde em `sudo` e tmux. Descartada.

O autor escolheu a 1, com a senha por painel.

## Como funciona

### Senha do `glz`

- Cada painel novo recebe `GLAZEMINAL_GLZ=<senha aleatória>` no ambiente (vale com ou sem shell integration, e com `-- comando`).
- É **outra** senha, separada da senha das marcas da shell integration (`GLAZEMINAL_TOKEN`), que os scripts tiram do ambiente de propósito para nenhum programa forjar marcas. A do `glz` fica exportada porque o `glz` é um programa filho e precisa lê-la.
- Senha errada ou ausente na sequência: ignorada em silêncio.

### O `glz` (CLI)

- O binário decide pelo nome com que foi chamado: `glz` → modo CLI. `glazeminal` continua abrindo a janela.
- `glz show <arquivo|pasta>`:
  - Sem `GLAZEMINAL_GLZ` no ambiente: `glz: só funciona dentro do Glazeminal` (stderr, saída 1).
  - Arquivo: precisa existir, ser regular e ter extensão de imagem conhecida (lista abaixo, sem diferenciar maiúsculas); senão `glz: não é uma imagem: <caminho>` / `glz: arquivo não encontrado: <caminho>`, saída 1.
  - Pasta: abre a primeira imagem da pasta em ordem de nome; sem imagens, `glz: nenhuma imagem em <pasta>`, saída 1.
  - Manda o caminho **absoluto** na sequência para `/dev/tty` (não para o stdout, para não sujar pipes nem `glz show x | cat`). Sem `/dev/tty`: erro curto, saída 1.
- `glz` sem argumentos ou com comando desconhecido: uso curto (`uso: glz show <arquivo|pasta>`), saída 2. `glz --version` como o `glazeminal`.
- Extensões: `png jpg jpeg gif webp svg bmp ico avif`.

### A sequência

- `OSC 7777 ; glz=<senha> ; show ; <caminho em base64> ST` (BEL também aceito). Base64 padrão do caminho absoluto, para `;` e bytes de controle não quebrarem nada. *(número e formato: chamada minha)*
- Cabe no limite de 1 MiB das strings do parser.
- Nada aparece na tela: o OSC é consumido pelo parser.

### Go: do painel à janela

- A tela (screen) reconhece o OSC 7777, confere a senha e emite um evento "mostrar imagem" com o caminho.
- A sessão valida de novo no Go (o `glz` pode ser imitado): caminho absoluto, arquivo regular existente, extensão da lista. Falha → aviso no canto ("Não foi possível abrir: …").
- Monta a **visualização**: lista as imagens da mesma pasta (extensões da lista, ordem de nome; arquivos ocultos só se a imagem aberta for oculta; no máximo 10 000), com o índice da aberta e o tamanho de cada arquivo.
- Cada visualização ganha um id aleatório; o servidor HTTP local passa a servir `/<senha da página>/media/<id>/<n>` **só** para os arquivos daquela lista, com o tipo MIME pela extensão, `X-Content-Type-Options: nosniff` e `Cache-Control: no-store`. SVG vai com `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'`.
- Controle para a tela: `{t:"quicklook", id, index, items:[{name, size}]}`.
- A tela avisa quando fecha (`{t:"quicklook-close", id}`) e o Go esquece a visualização. Só há uma aberta por vez: abrir outra substitui a anterior.

### Ctrl+clique e hints

- Caminho cuja extensão está na lista → visualização em vez do visualizador do sistema. Vale também para link `file://` local (OSC 8, como os do `ls --hyperlink=auto`; host vazio, `localhost` ou o nome da máquina; `%` decodificado) — é o caso mais comum de Ctrl+clique numa foto. *(chamada minha)*
- Os demais caminhos e as URLs `http(s)` continuam como hoje.
- Vale para o Ctrl+clique (`open-at`), o "Abrir link" do menu de contexto e a letra dos hints que abre.

### Visualização (tela)

```
┌──────────────────────────────────────────────┐
│               [ imagem ajustada ]            │
│                                              │
│  foto.png · 1920×1080 · 2,3 MB    3 de 12    │
│  ← →  outras da pasta · Espaço  tamanho real │
│  O  abrir no visualizador · Esc  fecha       │
└──────────────────────────────────────────────┘
```

- Fundo escurecido sobre a janela inteira (não só o painel). Imagem ajustada (`object-fit: contain`, nunca ampliada além do tamanho real).
- Espaço alterna ajustada ↔ tamanho real (com rolagem); trocar de imagem volta para ajustada.
- ←/→ andam pela lista, sem dar a volta; Home/End vão à primeira/última. A seguinte é pré-carregada.
- **O** abre o arquivo atual no visualizador do sistema (o `open` de caminho que já existe) e fecha a visualização.
- Esc ou clique fora fecham (não há atalho de teclado para abrir: abre pelo `glz`, Ctrl+clique e hints); o teclado não vai ao terminal enquanto ela está aberta.
- Dimensões vêm da própria imagem ao carregar; tamanho do arquivo vem do Go, em formato curto pt-BR (`2,3 MB`).
- Erro ao carregar: "Não foi possível mostrar esta imagem." + "O abre no visualizador do sistema".
- GIF animado anima.

### Instalação

- `install.sh` cria o link `~/.local/bin/glz → glazeminal` (e o remove no `--uninstall`); o `.deb` leva `/usr/bin/glz` como link. `make build` também cria `bin/glz`.
- README e `docs/config.md` (ou doc nova `docs/glz.md`) explicam o `glz show`, o Ctrl+clique e o limite com ssh/tmux.

### Limites conhecidos

- ssh: o `glz` remoto não tem a senha (nem o Glazeminal do outro lado) — não funciona, por desenho.
- tmux: o tmux engole OSC desconhecido; não funciona dentro do tmux nesta versão.

## Deixado ao construtor

- Nomes internos, divisão em arquivos, CSS.
- Formato exato do evento entre screen e session.
- Como testar o servidor de mídia (httptest) e a CLI (função `run(args, env, tty)` testável).
