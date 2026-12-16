# Sobre e verificação de atualizações — desenho

## Intenção

O Glazeminal ganhou release pública (v0.1.0-rc.1, repo público) e quem usa não tem, dentro do app, como saber o que é o projeto, quem fez, onde fica o código, nem se já saiu versão nova. Este item põe um **Sobre** no menu ☰ com essas informações e uma **verificação de atualizações** que só avisa: nunca baixa nem instala nada.

Vem antes da Fase 4 (mídia) por pedido do autor.

## Metas

- Item **Sobre** no menu ☰ abre um painel com: nome, versão em uso, uma frase sobre o projeto, autor, link do GitHub e link para reportar problema.
- Botão **Verificar atualizações** no Sobre consulta o GitHub na hora e mostra o resultado no próprio painel.
- Ao abrir o app, verificação automática em segundo plano, **no máximo uma por dia**; achando versão nova, aviso discreto no canto.
- Opção para desligar a verificação automática (config + Preferências).

## Fora do escopo

- Baixar, instalar ou reiniciar (decidido: "só avisar").
- Renderizar Markdown das notas da release; mostra texto simples, cortado.
- Notificação de desktop (o aviso é o do canto da janela).
- Licença no Sobre: o repo não tem arquivo de licença.

## Anti-metas (falha mesmo funcionando)

- Atrasar a abertura do app ou travar qualquer coisa esperando a rede.
- Insistir: aviso repetido a cada abertura, ou consulta a cada abertura.
- Mandar ao GitHub qualquer dado além do necessário (nada de identificador da máquina ou do usuário).
- Avisar "versão nova" que na verdade é mais velha ou igual (comparação errada de versões, rc vs final).

## Abordagens

1. **O Go consulta (escolhida).** Pacote novo `internal/update` faz o GET na API de releases, compara versões, guarda o horário da última consulta na pasta de estado e manda o resultado à tela por mensagem de controle. Testável com servidor HTTP falso; sem risco de o WebView bloquear o acesso a outra origem; fica junto de quem já cuida de estado e config.
2. **A tela consulta** (fetch do WebView direto no GitHub). Menos Go, mas o WebView pode recusar a origem externa, o horário teria de ir ao Go de qualquer forma e o teste fica mais fraco. Descartada.

O autor escolheu a 1.

## Como funciona

### Consulta (`internal/update`)

- `GET https://api.github.com/repos/chmenegatti/glazeminal/releases?per_page=20`, cabeçalhos `Accept: application/vnd.github+json` e `User-Agent: glazeminal/<versão>`, sem token, timeout de 10 s. A URL base é injetável para teste.
- Ignora drafts. **Pré-releases** (tag com `-`, ou `prerelease: true`) só contam se a versão em uso também for pré-release; numa versão estável, só estáveis. *(chamada minha, confirmada na conversa)*
- Escolhe a maior versão da lista; é "nova" só se for estritamente maior que a em uso.
- Comparação de versões: `vMAJOR.MINOR.PATCH[-pre]`, `v` opcional. Numérica nos três números; sem `-pre` vence com `-pre` (`0.1.0-rc.2 < 0.1.0`); entre pré-releases, compara os campos separados por `.` (numérico quando os dois são números, senão texto), como no semver. Tag que não se lê é ignorada. Sem dependência nova.
- Resultado: `{state, version, url, notes}`:
  - `latest` — está na mais recente;
  - `available` — `version` (sem `v`), `url` (`html_url` da release) e `notes` (corpo da release em texto, até 600 caracteres, cortado com "…");
  - `error` — sem rede, status ≠ 200, JSON inválido; texto curto para a tela ("Não foi possível verificar agora.").
  - `dev` — versão em uso é `dev` ou não se lê: não consulta.

### Verificação automática

- No início, em goroutine, sem bloquear nada: se `check_updates` ligado, versão em uso válida e a última consulta **bem-sucedida** foi há mais de 24 h (ou nunca), consulta.
- Horário guardado em `$XDG_STATE_HOME/glazeminal/update.json` (`{"checked_at": "<RFC3339>"}`), mesma pasta de `state.Dir()`. Grava só em consulta bem-sucedida (`latest` ou `available`); falha não grava, e a próxima abertura tenta de novo. Arquivo ilegível = nunca consultou.
- Achou `available`: aviso no canto "Glazeminal X disponível — veja em Sobre (menu ☰)". Erro na automática: só log, nada na tela.
- Como só consulta uma vez por dia, o aviso aparece no máximo uma vez por dia.
- **Só a instância dona da sessão verifica** (a que pegou o lock de `state.Open`); janelas extras e `glazeminal -- comando` não consultam nem gravam `update.json`. Isso evita várias janelas abertas juntas consultando ao mesmo tempo. `update.json` é gravado de forma atômica (arquivo temporário + rename). *(chamada minha)*
- **O aviso não se perde:** o aviso do canto é um só e some em 8 s, e na abertura pode ser trocado por um aviso da config. Por isso, enquanto houver versão nova conhecida nesta execução, o item do menu ☰ vira **"Sobre · nova versão"**. *(chamada minha)*
- Desligar `check_updates` com o app aberto vale para a próxima abertura (a automática só roda no início).

### Botão no Sobre

- Sempre consulta, ignorando o limite diário e a opção `check_updates` (pedido explícito). Grava o horário se der certo.
- Enquanto espera: "Verificando…" com o botão desabilitado. Depois, o resultado no painel:
  - `latest`: "Você está na versão mais recente."
  - `available`: "Versão X disponível", as notas em texto e botão **Ver release** (abre `url` no navegador).
  - `error`: a mensagem de erro, botão volta a funcionar.
  - `dev`: "Versão de desenvolvimento: sem verificação."
- Se a automática já achou algo nesta execução, o Sobre abre mostrando esse resultado.

### Protocolo

- Tela → Go: `{t:"update-check"}`.
- Go → tela: `{t:"update", state, version?, url?, notes?, error?, toast?}`; `state` também pode ser `checking`.
- `toast: true` só no resultado `available` da verificação **automática**; é ele que dispara o aviso do canto. O resultado do botão não tem `toast` (quem clicou já vê no painel). *(chamada minha)*
- O workspace guarda o último resultado e o reenvia no `Reattach` (recarga da página) **sem** `toast`: recarregar não repete o aviso, mas o Sobre e o menu continuam sabendo da versão nova.

### Painel Sobre (UI)

- Ação `about`, item **"Sobre"** no menu ☰ logo depois de "Ajuda" (só no ☰, não no menu do botão direito). Sem atalho padrão.
- Overlay no estilo da Ajuda (mesma caixa, fecha com Esc ou clique fora):

```
 Glazeminal                       0.1.0-rc.1
 Terminal para Linux com abas e splits, configurado por clique.
 Feito em Go, com o desenho num WebView (Glaze).

 Autor    Cesar Menegatti
 Código   github.com/chmenegatti/glazeminal
 Problemas  github.com/chmenegatti/glazeminal/issues

 [ Verificar atualizações ]   Você está na versão mais recente.
```

- Links abrem no navegador pelo `{t:"open", kind:"url"}` que já existe (opener/xdg-open).
- Versão vem de `appVersion(location.search)` (já existe em `help.ts`); vazia → "versão de desenvolvimento".

### Config e Preferências

- `check_updates = true` (bool, raiz da config, ao lado de `restore_session`), no template comentado, em `config.Set`/prefs, e na tela de Preferências seção **Geral**: "Verificar atualizações ao abrir" — "Consulta o GitHub no máximo uma vez por dia e avisa se houver versão nova. Não baixa nada."
- `docs/config.md`: opção nova + seção curta dizendo o que é enviado (só o pedido à API pública do GitHub com `User-Agent` com a versão).

### Versão no Go

- Hoje só `cmd/glazeminal/main.go` conhece `version`. Passa a ir também para o workspace/updater (campo em `app.Serve`/`workspace.Options`). O `tools/webrun` passa vazio (= `dev`), salvo variável de ambiente para teste manual, a critério do construtor.

## Deixado ao construtor

- Nomes internos, divisão em arquivos, layout CSS do painel.
- Como injetar relógio e cliente HTTP nos testes.
- Como o webrun simula uma versão para verificação manual.
