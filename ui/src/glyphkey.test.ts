import { describe, expect, it } from 'vitest';
import { glyphKey, isRunKey, parseRunKey, runKey } from './renderer';

describe('chaves do cache de glifos', () => {
  it('a letra R não vira chave de trecho (quebrava o desenho da tela)', () => {
    for (const ch of ['R', 'G', 'x', '\u0001', '€']) {
      expect(isRunKey(glyphKey(ch, false, false, '#cdd6f4', false))).toBe(false);
    }
  });
  it('trecho com ligadura é reconhecido e lido de volta', () => {
    const k = runKey('R=>', true, false, '#ffffff', 3);
    expect(isRunKey(k)).toBe(true);
    expect(parseRunKey(k)).toEqual({ text: 'R=>', bold: true, italic: false, fg: '#ffffff', cells: 3 });
  });
});
