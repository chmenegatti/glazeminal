# Barra de abas estilo Tilix — design curto

## Intenção

Trazer para a barra de abas os controles que o Tilix põe na header bar:
botões de split, lupa de busca e um menu ☰ com as opções do Glazeminal.
Agilidade com o mouse, sem decorar atalho.

## Abordagens

1. **Fiel ao Tilix** — seletor "2/2 ˅" no lugar da faixa de abas, título no
   centro. Esconde as abas e repete o título que a barra nativa já mostra.
2. **Uma linha só, abas visíveis** — *escolhida pelo usuário.* Mesma altura
   de hoje, sem título repetido.
3. **Duas linhas** — barra do Tilix em cima, abas embaixo. Come ~28 px.

Fora de escopo: fundir com a barra de título nativa (Glaze não tem janela
sem moldura; exigiria arrastar/minimizar/fechar à mão via GTK).

## Design

```
[+] [⫿] [⊟] │ aba 1 × │ aba 2 × │ …                       [🔍] [☰]
```

- `#tabs` continua sendo uma linha de 28 px. Grupo esquerdo: nova aba,
  dividir à direita, dividir abaixo. Meio: as abas (como hoje, `flex: 1`).
  Grupo direito: buscar, menu.
- Ícones em SVG inline (sem dependência), traço claro, botão com fundo ao
  passar o mouse, no estilo dos botões do Tilix.
- Tooltip de cada botão traz o primeiro atalho configurado da ação
  (`formatChord`), que acompanha a config.
- Split, busca e "Fechar painel" agem no painel focado; nova aba, na janela.
- ☰ abre o mesmo componente do menu de contexto, ancorado abaixo do botão
  e alinhado à direita, com: Perfil…, Preferências…, Abrir configuração…,
  —, Hints, Ajuda. Teclado (setas, Enter, Esc) igual ao menu de contexto.
- Itens do ☰ vêm de função pura `appMenuItems(keys)` em `contextmenu.ts`,
  coberta por teste Vitest; ações reaproveitam `Panes.runMenu`.
- O "+" sai do fim da faixa e vai para o grupo esquerdo.

## Decisões minhas

- Ordem e conteúdo do ☰ (só o que não tem botão próprio).
- Ícones desenhados à mão em SVG, não fonte de ícones.
