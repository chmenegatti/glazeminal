import { describe, expect, it } from 'vitest';
import { LRU } from './atlas';

describe('LRU do atlas de glifos', () => {
  it('devolve a mesma entrada para a mesma chave', () => {
    let made = 0;
    const c = new LRU<number>(4096, () => ++made);
    expect(c.get('a')).toBe(1);
    expect(c.get('a')).toBe(1);
    expect(made).toBe(1);
  });

  it('despeja a menos usada acima da capacidade', () => {
    let made = 0;
    const c = new LRU<number>(4096, () => ++made);
    for (let i = 0; i < 4096; i++) c.get('k' + i);
    c.get('k0'); // k0 vira a mais recente; k1 é a menos usada
    c.get('nova');
    expect(c.size).toBe(4096);
    expect(c.has('k0')).toBe(true);
    expect(c.has('k1')).toBe(false);
  });
});
