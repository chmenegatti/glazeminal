import { describe, expect, it } from 'vitest';
import { fontSpec, type UIConfig } from './config';
import { DEFAULT_FONT_FAMILY } from './font';

const base: UIConfig = {
  font: { family: '', size: 14, lineHeight: 1.2, padding: 0 },
  cursor: { style: 'block', blink: true },
  keys: {},
  selection: 0x264f78,
  background: 0x1e1e1e,
};

describe('fontSpec', () => {
  it('família da config na frente da pilha padrão', () => {
    const f = fontSpec({ ...base, font: { ...base.font, family: 'Fira Code', size: 16 } });
    expect(f.family).toBe(`"Fira Code", ${DEFAULT_FONT_FAMILY}`);
    expect(f.sizePx).toBe(16);
  });
  it('família vazia = pilha padrão', () => {
    expect(fontSpec(base).family).toBe(DEFAULT_FONT_FAMILY);
  });
  it('line-height 0 vira 1.2', () => {
    expect(fontSpec({ ...base, font: { ...base.font, lineHeight: 0 } }).lineHeight).toBe(1.2);
  });
  it('aspas na família não quebram o CSS', () => {
    expect(fontSpec({ ...base, font: { ...base.font, family: 'A"B' } }).family.startsWith('"AB"')).toBe(true);
  });
});
