import { describe, expect, it } from 'vitest';
import { bars } from './spectrum';

describe('bars', () => {
  it('cheio dá 1, vazio dá 0', () => {
    expect(bars(new Uint8Array(1024).fill(255), 12)).toEqual(new Array(12).fill(1));
    expect(bars(new Uint8Array(1024), 12)).toEqual(new Array(12).fill(0));
  });
  it('mais barras que bins não quebra', () => {
    const b = bars(new Uint8Array(4).fill(255), 16);
    expect(b).toHaveLength(16);
    for (const v of b) expect(v).toBeGreaterThanOrEqual(0);
  });
  it('graves à esquerda', () => {
    const d = new Uint8Array(1024);
    d.fill(255, 0, 8); // só grave
    const b = bars(d, 8);
    expect(b[0]).toBeGreaterThan(0);
    expect(b[7]).toBe(0);
  });
});
