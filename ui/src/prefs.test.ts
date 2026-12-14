import { describe, expect, it } from 'vitest';
import { coerce, FIELDS, filterFields, keepZoom, normalize, type FieldSpec } from './prefs';

const KEYS = ['shell', 'scrollback', 'shell_integration', 'notify_after', 'restore_session', 'theme.name',
  'font.family', 'font.size', 'font.line_height', 'font.ligatures', 'font.padding', 'cursor.style', 'cursor.blink'];
const spec = (k: string) => FIELDS.find((f) => f.key === k) as FieldSpec;

describe('FIELDS', () => {
  it('as 13 chaves do Go, na ordem do spec', () => {
    // mesma ordem de config.PrefKeys no Go
    expect(FIELDS.map((f) => f.key)).toEqual(KEYS);
  });
  it('nota de painéis novos onde o spec pede', () => {
    expect(FIELDS.filter((f) => f.newPanesOnly).map((f) => f.key)).toEqual(['shell', 'scrollback', 'shell_integration']);
  });
});

describe('filterFields', () => {
  it('rótulo, descrição e chave, sem acento nem caixa', () => {
    const k = (q: string) => filterFields(FIELDS, q).map((f) => f.key);
    expect(k('LINHA')).toEqual(expect.arrayContaining(['font.line_height', 'scrollback']));
    expect(k('line_height')).toEqual(['font.line_height']);
    expect(k('historico')).toContain('scrollback');
    expect(k('')).toHaveLength(13);
    expect(k('  ')).toHaveLength(13);
    expect(k('xyzzy')).toEqual([]);
  });
  it('normalize tira acento e caixa', () => {
    expect(normalize('Aparência ÇÃO')).toBe('aparencia cao');
  });
});

describe('coerce', () => {
  it('número aceita vírgula e respeita o passo inteiro', () => {
    expect(coerce(spec('font.size'), '16,5')).toBe(16.5);
    expect(coerce(spec('font.size'), 'abc')).toBeNull();
    expect(coerce(spec('font.padding'), '4')).toBe(4);
    expect(coerce(spec('font.padding'), '4.5')).toBeNull();
    expect(coerce(spec('scrollback'), ' 2000 ')).toBe(2000);
    expect(coerce(spec('scrollback'), '')).toBeNull();
  });
  it('texto e liga/desliga passam', () => {
    expect(coerce(spec('shell'), 'zsh -l')).toBe('zsh -l');
    expect(coerce(spec('font.ligatures'), true)).toBe(true);
    expect(coerce(spec('cursor.style'), 'bar')).toBe('bar');
    expect(coerce(spec('cursor.style'), 'nada')).toBeNull();
  });
});

describe('keepZoom', () => {
  it('só um font.size novo desfaz o zoom', () => {
    expect(keepZoom(14, 14, 18)).toBe(18);
    expect(keepZoom(14, 16, 18)).toBe(16);
  });
});
