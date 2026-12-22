# Plano: catálogo de plugins, parte 3 (itens 19–30)

Arquivo final: `docs/superpowers/plans/2026-12-22-plugins-catalog-3.md`, branch `feat/plugins-catalog-3`.
12 plugins só de painel, mesmo molde da parte 2: kit, `_lib`, `converter`, sem rede, código nosso.
Execução: native + revisor final Opus, TDD em cada tarefa, testes em `ui/src/catalog/`.

## Tarefa 1: Analisar, parte A (`regex`, `http-status`, `chmod`)
- regex: expressão + flags, casamentos destacados na amostra, lista de grupos (numerados e nomeados).
- regex: aviso fixo de que a sintaxe é JS e difere do RE2 do Go; erro da expressão com a mensagem do motor.
- regex: trava de tempo/quantidade (para em 1000 casamentos; casamento vazio não trava o laço).
- http-status: tabela embutida com 1xx–5xx (nome em inglês + significado em pt-BR), busca por código ou texto.
- chmod: octal ↔ `rwx` com 9 caixas, mais setuid/setgid/sticky (4 dígitos); aceita `755`, `0755`, `rwxr-xr-x`, `-rwxr-xr-x`.
- chmod: colar no prompt manda `chmod 755 `.

## Tarefa 2: Analisar, parte B (`cron`, `cidr`, `semver`)
- cron: 5 campos, listas, faixas, passos, nomes (jan, seg/mon), `@daily` e amigos; explica em português.
- cron: próximas 5 execuções no fuso local, com a regra do dia do mês OU dia da semana do cron clássico.
- cidr: IPv4 e IPv6 com BigInt; rede, máscara, broadcast (só v4), primeiro/último host, quantidade; /31 e /32 tratados.
- cidr: IPv6 na forma curta (`::`) na saída; aceita IP sem prefixo (vira /32 ou /128).
- semver: compara duas versões pela regra da semver 2.0 (pré-release, build ignorado).
- semver: testa faixa `^`, `~`, `>=`, `<`, `x`/`*`, hífen e `||`, como o npm.

## Tarefa 3: Texto (`diff`, `case`, `count`, `lines`)
- diff: duas caixas, diff por linha (LCS/Myers nosso), destaque de linhas, saída unificada para copiar; limite de tamanho com aviso.
- case: as 6 formas do spec a partir de qualquer entrada (divide em palavras por espaço, `_`, `-` e troca de caixa).
- count: caracteres (por grafema), palavras, linhas, bytes UTF-8; atualiza enquanto digita.
- lines: ordenar (natural, pt-BR), tirar repetidas, inverter, embaralhar, tirar vazias, aparar espaços.
- lines: embaralhar usa `crypto.getRandomValues` (o teste geral proíbe `Math.random` fora do lorem).

## Tarefa 4: Outros (`color`, `base-conv`)
- color: hex (3/4/6/8 dígitos), `rgb()`/`rgba()`, `hsl()` e nomes CSS básicos; amostra com a cor; tabela de formatos com copiar.
- base-conv: binário, octal, decimal, hex com BigInt; aceita prefixos `0b`/`0o`/`0x` e `_`; negativos com sinal.

## Tarefa 5: documentação e fechamento
- `docs/plugins.md` (tabela com os 12), `CHANGELOG.md`, `PLANO.md` (parte 3 feita, catálogo completo), README.
- Conferir tamanho do catálogo (limite 8 MB), `make build` e `make test`; teste no Chrome do regex e do cron.

## Foco da revisão
- regex com casamento vazio ou catastrófico não pode travar o painel.
- cron em virada de mês, ano bissexto e horário de verão (fuso local).
- cidr com IPv6 de zeros comprimidos e prefixos nas bordas (/0, /31, /127, /128).
- semver com pré-release em faixa (`^1.2.3-beta` não casa `1.3.0-beta`).
- diff com textos grandes (tempo) e linha final sem `\n`.
