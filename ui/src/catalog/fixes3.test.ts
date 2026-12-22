// @vitest-environment happy-dom
// correções da revisão final da parte 3
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

const Re = lib<{ risky(src: string): boolean }>('regex', 'regex.js', 'GlzRegex');
const Sv = lib<{ satisfies(v: string, r: string): boolean | null }>('semver', 'semver.js', 'GlzSemver');
const Cr = lib<{ explain(e: string): string | { error: string } }>('cron', 'cron.js', 'GlzCron');

describe('regex com quantificador aninhado não roda sozinho', () => {
  it('detecta (…+)+, (…*)*, (…+){2,}; não acusa o comum', () => {
    for (const r of ['(a+)+$', '(\\w+\\s?)+$', '(a*)*', '(?:x+y?)*z', '((ab)+c)+', '(a+){2,}', '(\\d+)+']) expect(Re.risky(r), r).toBe(true);
    for (const r of ['(\\d+)-(\\w+)', '(?:ab)+', '(a|b)+', '[(+)]+', '\\(a+\\)+', '(a+)', '(a+){2}', 'a++']) expect(Re.risky(r), r).toBe(false);
  });

  it('painel: não roda ao digitar; o botão roda mesmo assim', async () => {
    const { on } = boot('regex', 'aaaa');
    on.open(null);
    await expect.poll(() => $<HTMLTextAreaElement>('input').value).toBe('aaaa');
    type('re', '(a+)+$');
    await expect.poll(() => $('force').hidden).toBe(false);
    expect(document.querySelectorAll('#out mark')).toHaveLength(0);
    expect($('note').textContent).toBe('quantificador aninhado pode travar o terminal');
    $('force').click();
    expect(document.querySelectorAll('#out mark')).toHaveLength(1);
    expect($('force').hidden).toBe(true);
    type('re', 'a');
    await expect.poll(() => document.querySelectorAll('#out mark').length).toBe(4);
  });
});

describe('semver com -0 escrito na faixa', () => {
  it('aceita pré-lançamento como o npm', () => {
    expect(Sv.satisfies('1.0.0-beta', '>=1.0.0-0')).toBe(true);
    expect(Sv.satisfies('1.2.3-beta', '^1.2.3-0')).toBe(true);
    expect(Sv.satisfies('1.2.3-alpha', '>=1.2.3-0 <2')).toBe(true);
    expect(Sv.satisfies('1.2.3-0', '>=1.2.3-0')).toBe(true);
    expect(Sv.satisfies('1.3.0-beta', '^1.2.3-0')).toBe(false);
    expect(Sv.satisfies('2.0.0-rc.1', '^1.2')).toBe(false);
  });
});

describe('cron explica o dia da semana com * no começo', () => {
  it('dia do mês fixo e dia da semana */2 (vale E)', () => {
    expect(Cr.explain('0 0 1 * */2')).toBe('às 00:00, no dia 1 do mês, se cair em domingo, terça, quinta ou sábado');
  });
});
