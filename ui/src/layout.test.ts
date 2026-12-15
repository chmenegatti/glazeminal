import { describe, expect, it } from 'vitest';
import { dividers, GUTTER, gridOf, paneRects, type NodeSnap, leavesOf } from './layout';

const H = (a: NodeSnap, b: NodeSnap, ratio = 0.5): NodeSnap => ({ dir: 0, ratio, a, b });
const V = (a: NodeSnap, b: NodeSnap, ratio = 0.5): NodeSnap => ({ dir: 1, ratio, a, b });
const P = (pane: number): NodeSnap => ({ pane, dir: 0 });
const area = { x: 0, y: 0, w: 1000, h: 600 };

describe('paneRects', () => {
  it('split horizontal com divisor de 4 px', () => {
    const r = paneRects(H(P(1), P(2)), area);
    expect(r.get(1)).toEqual({ x: 0, y: 0, w: 498, h: 600 });
    expect(r.get(2)).toEqual({ x: 502, y: 0, w: 498, h: 600 });
  });

  it('aninhado cobre a área sem sobreposição', () => {
    const r = paneRects(H(P(1), V(P(2), P(3), 0.3), 0.6), area);
    let sum = 0;
    for (const v of r.values()) sum += v.w * v.h;
    const divs = 4 * 600 + 4 * r.get(2)!.w;
    expect(sum + divs).toBe(1000 * 600);
    const b = r.get(2)!, c = r.get(3)!;
    expect(b.y + b.h + 4).toBe(c.y);
    expect(r.get(1)!.x + r.get(1)!.w + 4).toBe(b.x);
  });

  it('painel com zoom ocupa tudo e esconde os outros', () => {
    const r = paneRects(H(P(1), P(2)), area, 2);
    expect([...r.keys()]).toEqual([2]);
    expect(r.get(2)).toEqual(area);
  });

  it('folha única', () => {
    expect(paneRects(P(5), area).get(5)).toEqual(area);
  });
});

describe('dividers', () => {
  it('um por split, com o primeiro painel de A', () => {
    const d = dividers(H(P(1), V(P(2), P(3))), area);
    expect(d).toHaveLength(2);
    expect(d[0]).toMatchObject({ pane: 1, other: 2, dir: 0, rect: { x: 498, y: 0, w: 4, h: 600 } });
    expect(d[1]).toMatchObject({ pane: 2, other: 3, dir: 1 });
    expect(d[1].area).toEqual({ x: 502, y: 0, w: 498, h: 600 });
  });
});

describe('dividers aninhados na mesma direção', () => {
  it('o externo de H(H(1,2),3) separa 1 de 3', () => {
    const d = dividers(H(H(P(1), P(2)), P(3)), area);
    expect(d[0]).toMatchObject({ pane: 1, other: 3 });
    expect(d[1]).toMatchObject({ pane: 1, other: 2 });
  });
});

describe('gridOf', () => {
  it('desconta a margem dos blocos (GUTTER)', () => {
    expect(GUTTER).toBe(4);
    expect(gridOf({ x: 0, y: 0, w: 84, h: 20 }, { w: 10, h: 10 }).cols).toBe(8);
  });
  it('nunca menos que 2×1', () => {
    expect(gridOf({ x: 0, y: 0, w: 5, h: 5 }, { w: 8, h: 17 })).toEqual({ cols: 2, rows: 1 });
  });
  it('arredonda para baixo', () => {
    expect(gridOf({ x: 0, y: 0, w: 805, h: 340 }, { w: 8, h: 17 })).toEqual({ cols: 100, rows: 20 });
  });
});

describe('leavesOf', () => {
  it('lista os painéis da árvore em ordem', () => {
    const root = { a: { pane: 1 }, b: { a: { pane: 2 }, b: { pane: 3 } } };
    expect(leavesOf(root as never)).toEqual([1, 2, 3]);
  });
});
