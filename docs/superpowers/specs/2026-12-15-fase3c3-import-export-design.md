# Fase 3c-3 — Importar e exportar temas (#35, parte 3)

## Intenção

Trazer temas de coleções como iterm2colorschemes.com e Gogh para o
Glazeminal, conferindo e ajustando antes de gravar; e exportar um tema no
nosso `.toml` para passar a outra pessoa. Exportar para outros formatos não
é objetivo.

## Abordagens

- **Arquivo + colar texto, ambos abrindo o editor da 3c-2** — *escolhida*:
  o mesmo conversor atende às duas entradas; colar dispensa baixar e
  funciona no webrun (sem diálogo nativo).
- Só arquivo: mais óbvio para quem baixou, mas não testável no webrun e
  obriga a baixar.
- URL do site: cômodo, mas rede, formatos por site e quebra quando o site
  muda. Descartada.

## Design

### Entrada

Abaixo da galeria (Aparência, linha do tema da base), junto de "Editar
cópia…": **"Importar arquivo…"**, **"Colar tema…"**, **"Exportar…"**.
Com o editor aberto, os botões somem junto com a galeria.

### Importar

- **Arquivo:** diálogo nativo do Glaze (`OpenFile`, filtro "Temas" com
  `itermcolors, toml, json, yaml, yml, sh, conf` mais "Todos"). O Go lê o
  arquivo (máximo 1 MiB), converte e responde. Cancelar o diálogo não faz
  nada.
- **Colar:** "Colar tema…" mostra um campo de texto com "Importar" e
  "Cancelar"; o texto vai ao mesmo conversor.
- Sucesso: abre o editor da 3c-2 com as cores convertidas e o nome do tema
  (do arquivo; sem nome, o nome do arquivo sem extensão; colado sem nome,
  "Importado"), sem "(cópia)". Daí em diante tudo como na 3c-2 (prévia,
  ajuste, "Salvar como", recusas de nome).
- Falha: aviso na linha do tema, nada abre.

### Formatos (detecção pelo conteúdo)

| Formato | Reconhecido por | Leitura |
|---|---|---|
| iTerm2 `.itermcolors` | `<plist` | `Ansi N Color`, `Background/Foreground/Cursor/Selection Color`, componentes reais 0–1 |
| Windows Terminal | JSON com `black`…`brightWhite` (objeto ou primeiro de `schemes`) | `purple` = magenta; `cursorColor`, `selectionBackground` |
| Gogh JSON | JSON com `color_01` | ver Gogh |
| Alacritty | `[colors.primary]` | `normal`/`bright` black…white; `cursor.cursor`, `selection.background`; `#` ou `0x` |
| Nosso `.toml` | `ansi = [` com `foreground` | `parseTheme` existente |
| Ghostty | linha `palette = N=…` | `palette = N=#rrggbb` (0–15), `background`, `foreground`, `cursor-color`, `selection-background`; hex com ou sem `#` |
| base16 | chave `base00` | ANSI 0..15 = base00, 08, 0B, 0A, 0D, 0E, 0C, 05, 03, 08, 0B, 0A, 0D, 0E, 0C, 07; fundo base00, texto base05, cursor base05, seleção base02 |
| Gogh YAML / `.sh` | chave `color_01` (maiúsculas ou não, `:`/`=`, `export`) | `color_01..16` = ANSI 0..15, `background`, `foreground`, `cursor` |

- Gogh YAML e base16 sem biblioteca YAML: leitura linha a linha de
  `chave: valor` / `chave=valor`, aspas opcionais, chaves aninhadas (base16
  novo com `palette:`) aceitas pelo nome da chave.
- Sem cursor/seleção: padrão de `parseTheme` (cursor = texto, seleção =
  mistura de fundo e texto a 25%).
- Faltando fundo, texto ou alguma ANSI: erro nomeando o que falta ("faltam
  as cores: ansi 9–15", "falta o fundo"). Nada reconhecido: "formato não
  reconhecido".

### Exportar

- Exporta o tema em vigor no formato da 3c-2 (`formatTheme`).
- Com diálogo: `SaveFile` com nome sugerido `<chave>.toml`; aviso no canto
  "Tema exportado em <caminho>". Cancelar não faz nada. Erro de escrita:
  aviso na linha do tema.
- Sem diálogo (webrun): a resposta traz o texto; o front copia para a área
  de transferência e avisa "Tema copiado".

### Por baixo

- `workspace.Options.Files` (interface com `OpenFile(title string,
  filters)` e `SaveFile(title, filename string)`), nil = sem diálogo. O app
  liga à janela Glaze; o webrun deixa nil. O estado das preferências ganha
  `files: bool`.
- Diálogos bloqueiam a goroutine que chama e não podem rodar na thread de
  UI: `theme-import` e `theme-export` rodam numa goroutine própria, fora da
  `prefsQueue` (não gravam config; só a exportação grava o arquivo
  escolhido).
- `theme-import {text?}` → resposta `{t:"theme-import", name, colors}` ou
  `{t:"theme-import", error}`; sem texto e com `Files`, abre o diálogo.
  Cancelado → `{t:"theme-import", cancelled:true}`.
- `theme-export` → `{t:"theme-export", path}` ou `{text}` (sem diálogo) ou
  `{error}`; cancelado → `{cancelled:true}`.
- Conversores em `internal/config` (pacote de temas), um por formato, e
  `ImportTheme(data []byte, filename string) (name string, t Theme, err
  error)`.

## Fora do escopo

URL do site, exportar para outros formatos, importar vários temas de uma
vez (o `themes.json` inteiro do Gogh: só o primeiro), YAML antigo do
Alacritty, arrastar e soltar arquivo.
