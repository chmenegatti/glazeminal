# Fase 3a — Tela de preferências (design)

Issues: #30 (estrutura, busca e preview ao vivo), #31 (Aparência), #23
(lista de fontes do sistema e ligaduras, que veio da Fase 2).

## Intenção

Hoje toda configuração do Glazeminal é feita editando
`~/.config/glazeminal/config.toml` à mão (o menu "Abrir configuração…" só
abre o arquivo no editor). A 3a dá uma tela dentro do terminal para mudar
as opções do dia a dia vendo o efeito na hora, sem decorar nomes de chave
e sem perder o arquivo como fonte da verdade: quem edita à mão continua
editando, com seus comentários intactos. É também a base que as partes
seguintes da Fase 3 usam (perfis na 3b, atalhos e temas na 3c).

## Objetivos

- Tela de preferências como camada sobre o terminal, com seções na
  lateral, busca no topo e preview ao vivo (o terminal atrás muda enquanto
  se mexe).
- Seção **Geral**: shell, scrollback, shell integration, aviso de comando
  longo (`notify_after`), restauração de sessão.
- Seção **Aparência**: tema, família da fonte (lista das fontes do sistema
  via `fc-list`, com amostra), tamanho, altura da linha, ligaduras,
  padding, forma do cursor, piscar.
- Gravação no `config.toml` editando só a linha da chave mudada.
- Ligaduras no renderer (desligadas por padrão).

## Não-objetivos

- Opacidade e blur da janela: a Glaze (v0.0.88) não tem janela
  transparente; exige chamar GTK direto e merece um spike próprio. Vira
  issue nova, fora da 3a.
- Estilo das abas: só existe um estilo hoje.
- Editor de atalhos e editor/galeria/import de temas (3c), perfis (3b),
  seções IA/MCP/Plugins (fases 5–7). A estrutura da tela deve aceitar
  seções novas sem retrabalho, mas elas não entram agora.
- Desfazer/refazer dentro da tela.

## Anti-objetivos (falha mesmo funcionando)

- Apagar ou reordenar comentários, linhas em branco ou chaves que a pessoa
  escreveu no `config.toml`.
- Tela e arquivo discordarem: o que a tela mostra é sempre o que está no
  arquivo (ou o padrão, quando a chave não está lá).
- Gravar um valor que o `config.Parse` rejeitaria: a tela não pode
  produzir um arquivo que gera aviso.
- Quebrar um `config.toml` que é symlink (dotfiles): gravar substituindo o
  link por um arquivo comum.

## Restrições

- Go 1.26, `CGO_ENABLED=0`; front em TypeScript + Vite; testes Vitest em
  ambiente node (sem DOM) — lógica da tela em funções puras testáveis.
- O hot reload existente (`config.Watch`) é o único caminho de aplicação:
  a tela grava o arquivo e o watcher aplica, igual a uma edição à mão. Não
  existe segundo caminho "aplica sem gravar".
- Validação única: as faixas e valores aceitos são os do `config.Parse`
  (scrollback 100–1 000 000, `notify_after` 0–86 400, `font.size` 6–72,
  `font.line_height` 0,8–3, `font.padding` 0–100, `cursor.style`
  block|underline|bar, tema existente). A tela não duplica regras que
  possam divergir; o Go valida antes de gravar.
- Mensagens e rótulos em pt-BR.

## Abordagens consideradas

| | Como | Custo |
|---|---|---|
| **A. Edição cirúrgica da linha** (escolhida) | Troca o valor da chave no lugar, ou insere na seção certa. Resto do arquivo intacto. | Editor de TOML pequeno, próprio, para o esquema raso do Glazeminal. |
| B. Arquivo `prefs.toml` separado | Tela grava no dela; `config.toml` manual vence. | Mudar algo na tela e nada acontecer (chave manual vence) é confuso. |
| C. Reescrever o arquivo inteiro | Simples. | Apaga comentários — viola um anti-objetivo. |

Cesar escolheu A.

## O que foi decidido

### Abrir e fechar

- Ação nova `preferences` em `config.Actions`, padrão `ctrl+comma` (exige
  `comma` em `namedKeys` e no `formatChord`/keymap do front). Aparece no
  F1 e no menu de contexto como "Preferências…", acima de "Abrir
  configuração…" (que continua, para quem quer o arquivo).
- Camada modal sobre o terminal, no mesmo esquema da ajuda F1: captura o
  teclado enquanto aberta (nada vaza ao shell), Esc fecha (com a busca
  vazia; com texto na busca, Esc limpa a busca primeiro), clique fora não
  fecha (evita perder o foco num arrasto de slider).
- A tela não cobre a janela inteira: o terminal fica visível ao lado ou
  atrás com a camada semitransparente na lateral direita, para o preview
  ao vivo ser visto. *(Layout fino é do builder; o requisito é ver o
  terminal mudar enquanto mexe.)*

### Estrutura

- Coluna de seções à esquerda (Geral, Aparência), conteúdo à direita,
  busca no topo.
- Cada campo: rótulo, controle, descrição curta, e "voltar ao padrão"
  visível só quando a chave está no arquivo. Campo com valor diferente do
  padrão fica marcado.
- Busca filtra campos por rótulo, descrição e nome da chave TOML (quem
  conhece `line_height` acha por ele), ignorando acentos e caixa; mostra
  resultados de todas as seções juntos, com o nome da seção.

### Campos

| Seção | Campo | Chave | Controle |
|---|---|---|---|
| Geral | Shell | `shell` | texto; vazio = `$SHELL -l`; nota "vale para painéis novos" |
| Geral | Linhas de histórico | `scrollback` | número; nota "vale para painéis novos" |
| Geral | Shell integration | `shell_integration` | liga/desliga; nota "vale para painéis novos" |
| Geral | Avisar comando longo após (s) | `notify_after` | número; 0 = nunca |
| Geral | Restaurar sessão ao abrir | `restore_session` | liga/desliga |
| Aparência | Tema | `theme.name` | lista com amostra das cores de cada tema (fundo, texto, 8 cores) |
| Aparência | Fonte | `font.family` | lista de fontes do sistema com amostra; texto livre se `fc-list` faltar |
| Aparência | Tamanho | `font.size` | número com passo 0,5 |
| Aparência | Altura da linha | `font.line_height` | slider 0,8–3 passo 0,05 |
| Aparência | Ligaduras | `font.ligatures` (nova) | liga/desliga |
| Aparência | Espaço interno | `font.padding` | número 0–100 |
| Aparência | Cursor | `cursor.style` | três opções |
| Aparência | Cursor piscando | `cursor.blink` | liga/desliga |

### Fontes

- O Go lista com `fc-list :spacing=mono family` (monoespaçadas) e
  `fc-list : family` (todas), sem duplicatas, ordenadas; a lista padrão
  mostra só as mono, com opção "mostrar todas".
- `fc-list` ausente ou com erro: o campo vira texto livre, sem aviso
  intrusivo.
- Amostra de cada fonte desenhada com a própria fonte no WebView.

### Ligaduras

- Chave nova `font.ligatures` (bool, padrão `false`), lida pelo
  `config.Parse` e mandada ao front no `{t:"config"}`.
- Ligada: o renderer desenha sequências de células vizinhas com o mesmo
  estilo como um texto só, para a fonte formar as ligaduras (`->`, `=>`,
  `!=` em Fira Code, JetBrains Mono etc.). A grade não pode desalinhar:
  cada célula continua ocupando exatamente uma largura de célula.
- O cursor, a seleção e os destaques da busca continuam por célula; uma
  ligadura sob o cursor ou cortada pela seleção é desenhada desfeita
  (caracteres separados) naquele trecho.
- Desligada: renderer exatamente como hoje (sem custo novo).

### Gravação (abordagem A)

- O front pede o estado com `{t:"prefs-get"}` e recebe
  `{t:"prefs", ...}` com: para cada campo, o valor escrito no arquivo (ou
  ausente) e o valor efetivo, o aviso daquela chave se houver, lista de
  temas (nome + cores para a amostra), lista de fontes, e erro de sintaxe
  atual, se houver. O `prefs-get` relê o disco; não usa a config já
  aplicada.
- *(Decisão minha)* Valor inválido no arquivo (ex.: `scrollback = 50`): o
  campo mostra o valor do arquivo (50), marcado com o aviso do `Parse`
  ("fora de 100–1000000; usando 10000") e o "voltar ao padrão" visível.
  Para isso o `Parse` passa a devolver avisos estruturados (chave + texto);
  as mensagens atuais continuam iguais para o aviso da janela. O tema
  inexistente é checado contra `Themes()` (hoje isso acontece no `Load`).
- Cada mudança manda `{t:"prefs-set", key, value}`; `value: null` =
  voltar ao padrão (remove a linha). Campos de texto e número mandam
  depois de uma pausa curta na digitação; botões, listas e
  liga/desliga mandam na hora.
- No Go, `prefs-set`:
  1. relê o `config.toml` do disco (edições à mão feitas com a tela aberta
     não se perdem);
  2. aplica a edição no texto com o editor cirúrgico;
  3. roda `config.Parse` no texto novo; se surgir aviso para aquela chave,
     não grava e responde com o aviso (a tela mostra no campo);
  4. grava atômico (temporário + rename no diretório do alvo real,
     seguindo symlink; permissão do arquivo existente preservada, 0600 se
     novo; cria o arquivo e o diretório se faltarem);
  5. o watcher aplica e o front recebe `{t:"config"}` como sempre; a tela
     reflete o novo estado.
- Editor cirúrgico — regras:
  - chave existente como `chave = valor` na tabela certa: troca só o
    valor, mantendo indentação, espaços em volta do `=` e comentário no
    fim da linha;
  - chave ausente, tabela existente: insere depois da última chave da
    tabela;
  - tabela ausente: acrescenta `[tabela]` e a chave no fim do arquivo,
    precedida de linha em branco;
  - chave de topo ausente: insere antes da primeira tabela (chave de topo
    depois de uma tabela mudaria de tabela);
  - remover: apaga a linha da chave (comentário próprio da linha vai junto;
    comentários em linhas acima ficam);
  - formas que o editor não reescreve com segurança — chave definida como
    chave pontilhada (`font.size = 14` no topo), tabela inline
    (`font = { size = 14 }`), string multilinha, chave repetida — fazem o
    `prefs-set` recusar com o aviso "esta chave está escrita de um jeito
    que a tela não edita; ajuste no arquivo" e o botão "Abrir
    configuração…";
  - valores serializados em TOML válido (strings com aspas e escape,
    números com ponto decimal, booleanos).
- Arquivo ausente *(decisão minha)*: o primeiro `prefs-set` cria o
  arquivo pelo `config.EnsureFile` (template comentado) e então edita, para
  quem abrir o arquivo depois achar a documentação das chaves.
- Template comentado *(decisão minha)*: o editor reconhece linhas
  comentadas no formato do template — `# chave = valor` dentro de um
  `# [tabela]` (ou de uma tabela ativa) — e, se a chave não existe ativa,
  descomenta a linha no lugar (e o `# [tabela]` acima dela, se a tabela
  não existe ativa) em vez de acrescentar no fim. Só o primeiro `#` seguido
  de espaço sai; comentários que não têm a forma `chave = valor` nunca são
  tocados. Sem linha comentada correspondente, valem as regras acima.
- `config.toml` com erro de sintaxe *(decisão minha)*: a tela mostra só o
  erro (linha e mensagem, como o aviso atual) e o botão "Abrir
  configuração…", sem campos — mostrar a última config boa divergiria do
  arquivo. Nada é gravado. Quando o arquivo é corrigido, a tela aberta
  volta a mostrar os campos sozinha.

### Zoom de fonte *(decisão minha)*

Ctrl+= / Ctrl+- continuam sendo zoom só da sessão. Um `{t:"config"}` que
não muda `font.size` preserva o zoom (hoje qualquer reload o zera); só uma
mudança de `font.size` (pela tela ou à mão) volta ao tamanho do arquivo. O
campo Tamanho mostra o valor do arquivo.

### Duas janelas

Cada janela (processo) grava pelo mesmo caminho e o watcher de todas
aplica; não há lock entre elas. Duas telas abertas mudando a mesma chave:
vale a última gravação, e as duas telas refletem o arquivo depois do
reload.

## O que fica para o builder

- Layout visual fino da camada (largura, cores — seguir a paleta da ajuda
  F1 e do menu de contexto), controles HTML usados.
- Atraso exato da pausa de digitação.
- Como o renderer agrupa e cacheia sequências para ligaduras, desde que a
  grade não desalinhe e o modo desligado não mude.
- Como o front reflete o estado depois do reload (pedir `prefs-get` de
  novo ou o Go empurrar `prefs` após aplicar).
- Testes: editor cirúrgico com casos de comentário, ausência de tabela,
  chave de topo, formas recusadas e symlink; filtro da busca e montagem
  dos campos como funções puras no front.
