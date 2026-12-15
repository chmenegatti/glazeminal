# Fase 3c-2 — Editor de cores de tema (#35, parte 2)

## Intenção

Ajustar umas cores de um tema existente e guardar o resultado como tema
próprio, vendo cada mudança no terminal antes de gravar. O original (de
fábrica) nunca muda.

## Abordagens

- **Editor dentro das preferências** — *escolhida*: botão na galeria de
  Aparência abre o editor no lugar dela; reaproveita a prévia da 3c-1 e a
  tela que já escolhe tema.
- Janela própria sobre o terminal: mais espaço, mas uma segunda tela de tema
  para manter. Descartada.
- Copiar o `.toml` e abrir no editor de texto: quase de graça, mas sem
  seletor nem prévia, contra o pedido. Descartada.

## Design

### Entrada

- Abaixo da galeria (Aparência): botão **"Editar cópia…"** com o tema em
  vigor como base. Se o tema em vigor é da pessoa (arquivo em `themes/`), o
  botão vira **"Editar"**.

### Editor

- Ocupa o lugar da galeria. Topo: **Nome** — padrão "<Nome do tema>
  (cópia)"; num tema próprio, o nome dele.
- 20 cores: Texto, Fundo, Cursor, Seleção e as 16 ANSI em duas fileiras
  (normais 0–7, claras 8–15).
- Cada cor: quadrado `<input type="color">` (seletor do sistema) e campo
  hex `#rrggbb` ao lado, sincronizados. Hex inválido fica marcado e não é
  aplicado.
- Cada mudança faz prévia no terminal, limitada a uma por quadro
  (`requestAnimationFrame`), porque o seletor dispara `input` ao arrastar.
- **Cancelar**, Esc ou fechar as preferências: volta ao tema anterior
  (`theme-preview ""`), nada gravado.

### Salvar

- Grava `themes/<arquivo>.toml`. Arquivo = nome em minúsculas, sem acento,
  só `[a-z0-9-]`, espaços e outros separadores viram um `-`, sem `-` nas
  pontas ("Dracula (cópia)" → `dracula-copia`). Nome vazio ou que vira
  arquivo vazio: recusa.
- Recusa se o arquivo coincide com tema de fábrica ("é nome de tema de
  fábrica") ou com outro tema próprio que não é o editado ("já existe").
  Editando um tema próprio, salvar com o mesmo arquivo sobrescreve.
- Formato igual ao dos embutidos (`name`, `foreground`, `background`,
  `cursor`, `selection`, `ansi` com 16), sempre com cursor e seleção.
  Gravação atômica (temporário + rename) em `themes/`, criando a pasta se
  preciso.
- Depois de gravar, ativa o tema com a regra da 3c-1 (`SetTheme`: no perfil
  ativo se ele define o tema, senão no `config.toml`). O watcher recarrega.
- Falha (recusa, disco): editor continua aberto, aviso na linha do nome,
  prévia continua com as cores editadas.

### Protocolo

- `theme-preview` aceita `colors` além de `name`: `{fg, bg, cursor,
  selection, ansi[16]}` em números 0xRRGGBB. Com `colors`, o Go monta o
  tema e aplica como na prévia por nome.
- Novo `theme-save` `{name, colors, text}` (`text` = arquivo do tema próprio
  editado, ou vazio): grava, ativa e responde o estado das preferências,
  com `warning` (chave `theme.edit`) se recusou ou falhou; resposta sem esse
  aviso = gravou, e o editor fecha sem `theme-preview ""` (o watcher aplica
  o tema novo, sem piscar o antigo). `selected` não é usado: é dos perfis.
- `ThemeInfo` (estado das preferências) ganha `cursor`, `selection`, `ansi`
  com 16 cores (a amostra usa as 8 primeiras), `title` (o `name` de dentro
  do arquivo, base do "(cópia)") e `user` (true se veio de `themes/`).
- O editor só aparece na linha de tema da base (Aparência / busca), não no
  editor de perfil.

## Fora do escopo

Apagar ou renomear tema, import/export (3c-3), editar tema de fábrica no
lugar, seletor de cor próprio, edição de tema pela lista Ctrl+Shift+..

## Riscos

- O seletor do sistema pode não abrir no WebView da janela; o campo hex
  cobre. Conferir no teste manual.
