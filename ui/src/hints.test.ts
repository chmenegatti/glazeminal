import { describe, expect, it } from 'vitest';
import { HintPicker, type Hint } from './hints';

const h = (label: string, text: string): Hint => ({ row: 0, col: 0, len: text.length, text, kind: 'url', label });

describe('HintPicker', () => {
  const run = (hints: Hint[], keys: { key: string; shiftKey?: boolean }[]) => {
    const got: string[] = [];
    const p = new HintPicker(hints, (x, copy) => got.push(`${copy ? 'copy' : 'open'}:${x.text}`));
    const res = keys.map((k) => p.key({ key: k.key, shiftKey: Boolean(k.shiftKey) }));
    return { got, res, p };
  };
  it('letra abre', () => {
    const { got, res } = run([h('a', 'x'), h('s', 'y')], [{ key: 's' }]);
    expect(got).toEqual(['open:y']);
    expect(res).toEqual(['done']);
  });
  it('Shift+letra copia', () => {
    const { got } = run([h('a', 'x')], [{ key: 'A', shiftKey: true }]);
    expect(got).toEqual(['copy:x']);
  });
  it('Esc ou tecla sem rótulo fecha sem agir', () => {
    expect(run([h('a', 'x')], [{ key: 'Escape' }]).res).toEqual(['done']);
    const r = run([h('a', 'x')], [{ key: 'z' }]);
    expect(r.res).toEqual(['done']);
    expect(r.got).toEqual([]);
  });
  it('rótulo de duas letras espera a segunda', () => {
    const { got, res, p } = run([h('as', 'x'), h('ad', 'y')], [{ key: 'a' }, { key: 'd' }]);
    expect(res).toEqual(['wait', 'done']);
    expect(got).toEqual(['open:y']);
    expect(p.typed).toBe('ad');
  });
  it('modificadores sozinhos não contam', () => {
    expect(run([h('a', 'x')], [{ key: 'Shift' }]).res).toEqual(['wait']);
  });
});
