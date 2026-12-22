// @vitest-environment happy-dom
// ajustes menores da revisão final da parte 3
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

type Op = { t: string; s: string; eol: boolean };
const Re = lib<{ parse(src: string, flags: string): { source: string; flags: string; literal?: boolean } }>('regex', 'regex.js', 'GlzRegex');
const Ci = lib<{ info(s: string): { rows: { label: string; value: string }[] } | { error: string } }>('cidr', 'cidr.js', 'GlzCidr');
const D = lib<{ lines(a: string, b: string): Op[]; unified(ops: Op[]): string }>('diff', 'diff.js', 'GlzDiff');
const Co = lib<{ parse(s: string): unknown }>('color', 'color.js', 'GlzColor');
const Sv = lib<{ satisfies(v: string, r: string): boolean | null }>('semver', 'semver.js', 'GlzSemver');

const rows = (s: string) => Object.fromEntries((Ci.info(s) as { rows: { label: string; value: string }[] }).rows.map((r) => [r.label, r.value]));

describe('regex', () => {
  it('/…/flags só quando o miolo não tem / solta e as flags valem', () => {
    expect(Re.parse('/a+b/gi', '')).toEqual({ source: 'a+b', flags: 'i', literal: true });
    expect(Re.parse('/usr/bin/sim', 'm')).toEqual({ source: '/usr/bin/sim', flags: 'm' });
    expect(Re.parse('/home/x', 'i')).toEqual({ source: '/home/x', flags: 'i' });
    expect(Re.parse('/a\\/b/i', '')).toEqual({ source: 'a\\/b', flags: 'i', literal: true });
    expect(Re.parse('/a/ii', '')).toEqual({ source: '/a/ii', flags: '' });
  });

  it('painel: erro não deixa copiar; nota avisa flags do literal e o corte dos grupos', async () => {
    const { on, glz } = boot('regex', 'a'.repeat(150));
    on.open(null);
    await expect.poll(() => $<HTMLTextAreaElement>('input').value.length).toBe(150);
    type('re', '(');
    await expect.poll(() => $('err').textContent).not.toBe('');
    $('copy').click();
    $('paste').click();
    expect(glz.copy).not.toHaveBeenCalled();
    expect(glz.paste).not.toHaveBeenCalled();
    type('re', '/(a)/i');
    await expect.poll(() => $('note').textContent).toBe('150 casamentos · grupos dos 100 primeiros · flags do /…/ no lugar das caixas');
  });
});

describe('cidr', () => {
  it('zona, IPv4 mapeado, zero à esquerda e tipo da rede', () => {
    const z = rows('fe80::1%eth0/64');
    expect([z.Rede, z.Zona]).toEqual(['fe80::/64', 'eth0']);
    expect(rows('::ffff:192.168.1.1').Rede).toBe('::ffff:192.168.1.1/128');
    expect(Ci.info('010.0.0.1')).toEqual({ error: 'IPv4 inválido (zero à esquerda)' });
    expect(rows('0.0.0.0/0').Tipo).toBe('todo o espaço de endereços');
    expect(rows('::/0').Tipo).toBe('todo o espaço de endereços');
    expect(rows('10.0.0.0/7').Tipo).toBe('misto (inclui faixas especiais)');
    expect(rows('8.0.0.0/8').Tipo).toBe('público');
    expect(rows('192.168.1.0/24').Tipo).toBe('privado (RFC 1918)');
  });
});

describe('diff', () => {
  it('funde trechos com até 2·contexto linhas iguais entre as mudanças, como o GNU', () => {
    const a = Array.from({ length: 14 }, (_, i) => 'l' + i).join('\n') + '\n';
    const b = a.replace('l2\n', 'X\n').replace('l9\n', 'Y\n');
    expect(D.unified(D.lines(a, b)).split('\n').filter((l) => l.startsWith('@@'))).toEqual(['@@ -1,13 +1,13 @@']);
  });
});

describe('color', () => {
  it('ângulo em turn, rad e grad', () => {
    expect(Co.parse('hsl(0.5turn 100% 50%)')).toEqual({ r: 0, g: 255, b: 255, a: 1 });
    expect(Co.parse('hsl(3.14159rad 100% 50%)')).toEqual({ r: 0, g: 255, b: 255, a: 1 });
    expect(Co.parse('hsl(200grad 100% 50%)')).toEqual({ r: 0, g: 255, b: 255, a: 1 });
    expect(Co.parse('hsl(10foo 100% 50%)')).toBe(null);
  });
});

describe('semver', () => {
  it('recusa zero à esquerda e coringa antes de número, como o npm', () => {
    expect(Sv.satisfies('1.2.0', '>01.2.0')).toBe(null);
    expect(Sv.satisfies('1.1.2', 'x.1.2')).toBe(null);
    expect(Sv.satisfies('1.2.0', '1.x.x')).toBe(true);
  });
});

describe('count', () => {
  it('rótulos em português', async () => {
    const { on } = boot('count', 'abc');
    on.open(null);
    await expect.poll(() => $('table').textContent).toContain('Pontos de código');
  });
});
