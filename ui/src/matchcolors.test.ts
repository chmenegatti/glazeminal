import { expect, it } from 'vitest';
import { matchColors } from './renderer';

it('cores da busca vêm do amarelo do tema', () => {
  const p = new Uint32Array(259);
  p[3] = 0xffff00; p[11] = 0xeeee00; p[257] = 0x000000;
  const c = matchColors(p);
  expect(c.current).toBe(0xeeee00);
  expect(c.match).toBe(0x666600); // 40% de ffff00 sobre preto
});
