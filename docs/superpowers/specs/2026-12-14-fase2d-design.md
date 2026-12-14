# Fase 2d — Restauração de sessão, conformidade e pendências (design)

**Intenção.** Última parte da Fase 2 (PLANO §6): o terminal precisa aguentar uso diário como principal. Fechar a janela e reabrir deve trazer de volta as abas e splits onde estavam; os bugs menores adiados da Fase 1 e as falhas restantes do esctest2 saem do caminho antes da Fase 3.

**Escopo (aprovado em 2026-12-14).** Quatro partes independentes, nesta ordem, num PR só:
1. **#76** — pendências menores da revisão da Fase 1.
2. **#75** — conformidade restante.
3. **#28** — restauração de sessão, só a estrutura.
4. **Menu de contexto** no botão direito (pedido em 2026-12-14).

## Abordagens (#28)

1. **Só a estrutura (escolhida).** Salva abas, splits, proporções, foco, zoom, sync e o cwd de cada painel; ao reabrir, cada painel ganha um shell novo no cwd salvo. Arquivo pequeno, nada sensível no disco além de caminhos.
2. **Estrutura + texto do scrollback.** A saída antiga reaparece acima do prompt novo. Grava no disco tudo o que passou na tela (senhas, tokens impressos); exigiria limite e talvez criptografia. Fica para depois, se fizer falta.
3. **Layouts com nome** (`salvar layout "dev"`). É outra funcionalidade; vai para a Fase 3 com a paleta de comandos.

## Objetivos

- Reabrir o Glazeminal depois de fechar a janela recria abas, árvore de splits (direção e proporção), aba ativa, painel em foco, zoom e sync, com cada shell no cwd que o painel tinha.
- Queda do processo (kill, crash, logout) também restaura o último estado salvo.
- Todos os itens de #76 corrigidos com teste.
- #75: DECRQSS, XTREPORTSGR, DECDSR, OSC 5/105 e os charsets British e Latin-1 via SO; esctest2 rodado de novo e `docs/conformidade.md` atualizado com o novo placar.

## Não-objetivos

- Scrollback, títulos e processos em execução (vim, ssh) não voltam: o painel volta como shell novo.
- Layouts com nome (Fase 3).
- DECCARA/DECRARA (44 falhas do esctest): continuam fora, como a #75 já diz ("só se algum app pedir"). Fecham a #75 como adiados, com nota na issue.
- XTWINOPS de janela e leitura de título: fora, de propósito (vetor de ataque).
- Várias janelas/instâncias coordenadas: o último processo a gravar vence.

## Anti-objetivos

- Restaurar algo que o usuário fechou de propósito: se ele sai do último shell (`exit`), a próxima abertura começa limpa.
- Atrasar a abertura: restaurar não pode esperar nada além de criar os PTYs.
- Arquivo de estado corrompido ou de versão antiga impedir o terminal de abrir.

## Decisões (#28)

- **Onde:** `$XDG_STATE_HOME/glazeminal/session.json` (padrão `~/.local/state/glazeminal/session.json`). Gravação atômica (arquivo temporário + rename), permissão 0600, diretório 0700.
- **Formato:** JSON com campo `version: 1`, a lista de abas (árvore de nós: folha com `cwd`, split com `dir`, `ratio`, `a`, `b`), `active`, e por aba o índice do painel em foco na ordem das folhas, `zoomed` e `sync`. IDs de painel não são persistidos (são renumerados ao restaurar).
- **Quando grava:** a cada mudança de layout (abrir/fechar aba ou painel, split, resize de divisória, foco, zoom, sync) e a cada OSC 7 novo, com debounce de ~1 s; e uma gravação síncrona em `Workspace.Close()` antes de matar as sessões (o cwd por `/proc` precisa do processo vivo). Cwd vem de `Session.Cwd()`.
- **Último painel fechado pelo usuário** (`closePane` com `last`): apaga o arquivo. Fechar a janela (`Close`) mantém.
- **Quando restaura:** na criação da primeira aba (primeiro resize do front), se `restore_session` estiver ligado, não houver `-- cmd` na linha de comando e o arquivo existir e for válido. Os painéis nascem com o tamanho da área inteira; o front manda o resize de cada um assim que recebe o layout, como já acontece num split.
- **Cwd que não existe mais:** cai para `$HOME`, sem aviso.
- **Arquivo inválido** (JSON quebrado, versão desconhecida, árvore vazia, ratio fora de 0.1–0.9 vira o limite): ignora, loga, abre uma aba normal. Nunca bloqueia a abertura.
- **Instância com `-- cmd`** *(decisão minha)*: não lê, não grava e não apaga o arquivo; a sessão salva do uso normal fica intacta.
- **Segunda instância** *(decisão minha)*: a primeira a abrir pega um lock (`flock` em `session.lock` no diretório de estado) e é a dona do arquivo. Quem não consegue o lock abre uma aba normal e não lê, não grava nem apaga. Substitui o "último a gravar vence".
- **Cwd conhecido por painel** *(decisão minha)*: o workspace guarda o último cwd de cada painel (atualizado a cada OSC 7 e a cada gravação, enquanto o processo vive). Painel cujo shell já terminou ("pressione uma tecla") continua no arquivo com esse cwd; assim o logout (SIGHUP mata os shells antes do `Close`) não troca um estado bom por `$HOME`. Só fechar de fato o último painel apaga o arquivo; `exit` no último painel seguido de fechar a janela sem apertar tecla restaura (aceitável).
- **Sem shell integration** *(decisão minha)*: sem polling de `/proc`. O cwd é lido quando há gravação; num crash, um `cd` feito depois da última gravação se perde.
- **Config:** `restore_session = true` (padrão) em `config.toml`; documentado em `docs/config.md`. Com `false`, não lê nem grava (e não apaga um arquivo existente).
- **Camadas:** `layout` ganha a conversão árvore ↔ forma persistível (sem I/O); um pacote novo `internal/state` faz leitura/gravação atômica do arquivo; o `workspace` decide quando gravar e restaurar.

## Decisões (#76)

Cada item vira teste que falha antes e passa depois:
- `altCursor` atualizado no resize dentro da tela alternativa de 47/1047.
- Entrar ou sair da tela alternativa limpa a seleção.
- Timeout do sync output (modo 2026) força um frame mesmo com o app quieto.
- `Reattach`: frame delta nunca sai antes do frame cheio da conexão nova.
- Recarregar a página: o 409 deixa de acontecer (a conexão nova substitui a antiga) ou o transport reconecta com backoff; quem implementa escolhe a causa raiz depois de reproduzir.
- Resize com limite superior: `cols` ≤ 1000 e `rows` ≤ 500 (cabem em u16 e evitam alocação gigante), aplicado no Go ao receber o resize.
- Caractere largo não vira largura 1 depois de resize para 1 coluna e de volta (célula larga que não cabe vira espaço na coluna única, sem perder a largura das outras linhas no reflow de volta, até onde o reflow permitir).
- Seleção por palavra: `selRange` calculado uma vez por frame, não por célula.
- Reflow: não realocar o histórico inteiro a cada resize (reaproveitar linhas que não mudaram de largura efetiva ou reflow incremental; quem implementa escolhe, com benchmark antes/depois).

## Decisões (#75)

- **DECRQSS** (`DCS $ q Pt ST`): responde SGR (`m`), DECSTBM (`r`), DECSLRM (`s`), DECSCUSR (` q`), DECSCA (`"q`), DECSCL (`"p`) e o que mais o esctest consultar; desconhecido → `DCS 0 $ r ST`.
- **XTREPORTSGR** (`CSI # |`) usando a mesma serialização de SGR do DECRQSS.
- **DECDSR** `CSI ? Ps n`: as variantes que o esctest testa (impressora, UDK, teclado, locator, macro space, checksum, data integrity, multi-session), com respostas de "não há/não suportado" do VT420.
- **OSC 5 / 105**: cores especiais (bold, underline…) aceitas e consultáveis; sem efeito de render além do que já existe.
- **Critério de pronto** *(decisão minha)*: passam no esctest2 as categorias DECRQSS (11), XTREPORTSGR (15), DECDSR (9) e OSC 5/105 (3), ou seja, de 526 para pelo menos 564 de 640, sem regressão; o que não passar por bug do próprio esctest vai documentado. vttest 3 mostra £ e Latin-1 corretos.
- **Charsets:** British (`ESC ( A`, `#` → `£`) e Latin-1 como G1 via SO (vttest 3).

## Menu de contexto (botão direito, aprovado em 2026-12-14)

- Botão direito no painel abre um menu HTML próprio no ponto do clique (o menu nativo do WebKit continua suprimido). Se o app pediu mouse (vim, htop), o clique direito vai para o app e **Shift+botão direito** força o menu.
- Itens, nesta ordem: Copiar (desabilitado sem seleção), Colar, Selecionar tudo · Abrir link / Copiar link (só sobre link OSC 8 ou URL solta) · Dividir à direita, Dividir abaixo, Nova aba, Fechar painel · Buscar…, Hints, Abrir configuração…, Ajuda.
- Cada item mostra o primeiro atalho configurado da ação (o mesmo `formatChord` da ajuda F1); item sem atalho não mostra nada.
- Fecha com Esc, clique fora, rolagem, perda de foco da janela ou ao executar. Navegável por teclado (↑/↓, Enter); enquanto aberto, teclas não vão ao terminal.
- Ações reaproveitam o que os atalhos já fazem. Novidades no Go: **Selecionar tudo** (histórico + tela) e **Abrir configuração** (ação `open-config`: cria `config.toml` com os padrões comentados se não existir e abre pelo `opener`).
- Sem "Recortar" (a saída do terminal não é editável). "Abrir configuração" vira a tela de preferências na Fase 3.

## Fica com quem implementa

Nome exato dos campos do JSON, tempo de debounce, mensagens de log, estrutura interna do `internal/state`, escolha de causa raiz nos itens de #76 marcados como tal, e a ordem dos commits dentro de cada parte.
