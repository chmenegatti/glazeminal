import { describe, expect, it } from 'vitest';
import { matchColors } from './renderer';

it('cores da busca vêm do amarelo do tema', () => {
  const p = new Uint32Array(259);
  p[3] = 0xffff00; p[11] = 0xeeee00; p[257] = 0x000000;
  const c = matchColors(p);
  expect(c.current).toBe(0xeeee00);
  expect(c.match).toBe(0x666600); // 40% de ffff00 sobre preto
});

import { rowString } from './renderer';

describe('rowString', () => {
  it('uma runa por coluna; metade direita do largo vira \\0; cluster pega o primeiro', () => {
    const ch = [0x61, 0x4e2d, 0, 0x65, 32];
    const at = [0, 256, 512, 0, 0];
    expect(rowString(ch, at, new Map([[3, 'é']]))).toBe('a中\u0000e ');
  });
});
