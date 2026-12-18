// lógica do painel do plugin fmt (plugins/fmt/panel/tree.js)
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

type Tree = {
  pathOf(parts: (string | number)[]): string;
  filter(value: unknown, q: string): Set<string> | null;
  fmtDate(sec: number, locale?: string, tz?: string): string;
};
const tree = new Function(readFileSync(resolve(__dirname, '../../plugins/fmt/panel/tree.js'), 'utf8') + '\nreturn GlzTree;')() as Tree;

describe('fmt: tree.js', () => {
  it('caminho no estilo jq', () => {
    expect(tree.pathOf([])).toBe('.');
    expect(tree.pathOf(['items', 3, 'name'])).toBe('.items[3].name');
    expect(tree.pathOf(['chave com espaço', 'a-b', '_ok', '9x'])).toBe('["chave com espaço"]["a-b"]._ok["9x"]');
  });

  it('busca mantém quem casa e os ancestrais, sem acento e sem caixa', () => {
    const v = { usuario: { nome: 'José', idade: 30 }, itens: [{ sku: 'A1' }, { sku: 'B2' }], outro: true };
    expect(tree.filter(v, '')).toBeNull();
    expect([...tree.filter(v, 'jose')!].sort()).toEqual(['.', '.usuario', '.usuario.nome']);
    expect([...tree.filter(v, 'b2')!].sort()).toEqual(['.', '.itens', '.itens[1]', '.itens[1].sku']);
    expect([...tree.filter(v, 'IDADE')!].sort()).toEqual(['.', '.usuario', '.usuario.idade']);
    expect(tree.filter(v, 'nada')!.size).toBe(0);
  });

  it('data de claim em hora local legível', () => {
    expect(tree.fmtDate(1700000000, 'pt-BR', 'America/Sao_Paulo')).toBe('14/11/2023, 19:13:20');
  });
});
