# `glz` — linha de comando do Glazeminal

`glz` é o próprio Glazeminal chamado por outro nome: o `install.sh`, o `.deb` e o `make build` criam o link `glz → glazeminal`. Só funciona dentro de um painel do Glazeminal.

## `glz show`

```sh
glz show foto.png      # abre a visualização rápida
glz show .             # abre a primeira imagem da pasta
glz show ~/Imagens
```

A imagem abre por cima da janela, ajustada ao tamanho dela. Nada fica na saída do terminal.

| Tecla | O que faz |
|---|---|
| ← → | imagem anterior / seguinte da mesma pasta (ordem de nome) |
| Home / End | primeira / última |
| Espaço | alterna entre ajustada e tamanho real (com rolagem) |
| O | abre no visualizador do sistema e fecha |
| Esc ou clique fora | fecha |

Formatos: PNG, JPEG, GIF (animado), WebP, SVG, BMP, ICO e AVIF. Os que o WebView não desenha (HEIC, TIFF, RAW) mostram um aviso; **O** abre no visualizador do sistema.

**Sem o `glz`:** Ctrl+clique num caminho de imagem (ou num link `file://`, como os do `ls --hyperlink=auto`), "Abrir link" no menu do botão direito e a letra dos hints também abrem a visualização. Outros arquivos e links continuam abrindo no programa padrão.

## Erros

| Mensagem | Quando |
|---|---|
| `glz: só funciona dentro do Glazeminal` | fora de um painel do Glazeminal (falta `GLAZEMINAL_GLZ`) |
| `glz: arquivo não encontrado: …` | o caminho não existe |
| `glz: não é uma imagem: …` | extensão fora da lista acima |
| `glz: nenhuma imagem em …` | pasta sem imagens |

## Como funciona e limites

- O `glz` escreve no terminal (`/dev/tty`, nunca no stdout) uma sequência invisível `OSC 7777` com o caminho e a senha do painel (`GLAZEMINAL_GLZ`, aleatória por painel). Sem a senha certa a sequência é ignorada: dar `cat` num arquivo com ela não abre nada.
- O Glazeminal só entrega à janela as imagens da pasta que você abriu, e só enquanto a visualização está aberta.
- **ssh:** não funciona (o arquivo está em outra máquina).
- **tmux:** não funciona nesta versão (o tmux não repassa a sequência).
