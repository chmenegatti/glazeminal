import { describe, expect, it } from 'vitest';
import { runs, type RunCell } from './ligatures';

const cells = (s: string, style = 'a'): RunCell[] => Array.from(s, (ch) => ({ style, ch, wide: false }));

describe('runs', () => {
  it('sequência de mesmo estilo vira um run', () => {
    expect(runs(cells('a->b'), new Set())).toEqual([[0, 4]]);
  });
  it('estilo diferente corta', () => {
    const c = cells('a->b');
    c[2].style = 'b';
    c[3].style = 'b';
    expect(runs(c, new Set())).toEqual([[0, 2], [2, 4]]);
  });
  it('breakAt e espaço cortam; run de 1 célula não aparece', () => {
    expect(runs(cells('a->b'), new Set([2]))).toEqual([[0, 2], [2, 4]]);
    expect(runs(cells('-> =>'), new Set())).toEqual([[0, 2], [3, 5]]);
    expect(runs(cells('a b'), new Set())).toEqual([]);
    expect(runs(cells('!=x'), new Set([1, 2]))).toEqual([]);
  });
  it('célula larga ou não-ASCII interrompe e fica de fora', () => {
    const c = cells('->界=>');
    c[2].wide = true;
    expect(runs(c, new Set())).toEqual([[0, 2], [3, 5]]);
    expect(runs(cells('->é=>'), new Set())).toEqual([[0, 2], [3, 5]]);
  });
});
