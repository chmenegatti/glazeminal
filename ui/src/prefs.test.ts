import { describe, expect, it } from 'vitest';
import { coerce, FIELDS, filterFields, formatEnv, keepZoom, normalize, parseEnv, PROFILE_FIELDS, SECTIONS, validProfileName, type FieldSpec } from './prefs';

const KEYS = ['shell', 'scrollback', 'shell_integration', 'notify_after', 'restore_session', 'check_updates', 'theme.name',
  'font.family', 'font.size', 'font.line_height', 'font.ligatures', 'font.padding', 'cursor.style', 'cursor.blink'];
const spec = (k: string) => FIELDS.find((f) => f.key === k) as FieldSpec;

describe('FIELDS', () => {
  it('as 14 chaves do Go, na ordem do spec', () => {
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
    expect(k('')).toHaveLength(14);
    expect(k('  ')).toHaveLength(14);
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

  it('primeira config (sem base anterior) usa o font.size, não o tamanho inicial', () => {
    expect(keepZoom(undefined, 20, 14)).toBe(20);
  });
});

describe('perfis', () => {
  it('parseEnv aceita NOME=valor por linha', () => {
    expect(parseEnv('A=1\n\n  B=x=y  \n')).toEqual(['A=1', 'B=x=y']);
    expect(parseEnv('')).toEqual([]);
    expect(parseEnv('A')).toBeNull();
    expect(parseEnv('=1')).toBeNull();
  });
  it('formatEnv volta ao texto', () => {
    expect(formatEnv(['A=1', 'B=2'])).toBe('A=1\nB=2');
    expect(parseEnv(formatEnv(['A=1', 'B=2']))).toEqual(['A=1', 'B=2']);
  });
  it('validProfileName segue o Go', () => {
    for (const ok of ['noite', 'Trabalho 2', 'ação_x-1', 'x (cópia)']) expect(validProfileName(ok)).toBe(true);
    for (const bad of ['', ' a', '.oculto', 'a/b', '..', 'a\\b', 'a'.repeat(41)]) expect(validProfileName(bad)).toBe(false);
  });
  it('PROFILE_FIELDS na ordem de ProfileKeys', () => {
    expect(PROFILE_FIELDS.map((f) => f.key)).toEqual([
      'shell', 'cwd', 'env', 'scrollback', 'theme.name', 'font.family', 'font.size', 'font.line_height', 'font.ligatures',
    ]);
    expect(PROFILE_FIELDS.every((f) => f.section === 'perfis')).toBe(true);
    expect(PROFILE_FIELDS.find((f) => f.key === 'env')?.control.kind).toBe('lines');
  });
  it('Perfis vem antes de Atalhos, a última seção', () => {
    expect(SECTIONS.slice(-2)).toEqual([['perfis', 'Perfis'], ['atalhos', 'Atalhos']]);
  });
});
