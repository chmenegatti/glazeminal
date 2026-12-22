// @vitest-environment happy-dom
// plugins cron, cidr e semver
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

const Cr = lib<{ explain(e: string): string | { error: string }; next(e: string, from: number, n: number): number[] | { error: string } }>(
  'cron', 'cron.js', 'GlzCron');
type Row = { label: string; value: string };
const Ci = lib<{ info(s: string): { rows: Row[]; cidr: string } | { error: string } }>('cidr', 'cidr.js', 'GlzCidr');
const Sv = lib<{ compare(a: string, b: string): number; satisfies(v: string, r: string): boolean | null; valid(v: string): boolean }>(
  'semver', 'semver.js', 'GlzSemver');

const at = (y: number, m: number, d: number, h = 0, mi = 0) => new Date(y, m - 1, d, h, mi).getTime();

describe('cron', () => {
  it('explica em português', () => {
    expect(Cr.explain('* * * * *')).toBe('a cada minuto');
    expect(Cr.explain('*/15 * * * *')).toBe('a cada 15 minutos');
    expect(Cr.explain('0 9 * * 1-5')).toBe('às 09:00, de segunda a sexta');
    expect(Cr.explain('30 2 1 * *')).toBe('às 02:30, no dia 1 do mês');
    expect(Cr.explain('@yearly')).toBe('às 00:00, no dia 1 do mês, em janeiro');
    expect(Cr.explain('0 */2 * * *')).toBe('no minuto 0, a cada 2 horas');
    expect(Cr.explain('5 * * * *')).toBe('no minuto 5 de cada hora');
    expect(Cr.explain('0,30 9 * * *')).toBe('às 09:00 e 09:30');
    expect(Cr.explain('0 9 1,15 * mon')).toBe('às 09:00, nos dias 1 e 15 do mês ou às segundas');
    expect(Cr.explain('5 4 * * sun,6')).toBe('às 04:05, aos domingos e aos sábados');
    expect(Cr.explain('0 8-18/2 * mar-mai *')).toBe('no minuto 0, das 8h às 18h a cada 2 horas, de março a maio');
  });

  it('erros com o campo', () => {
    expect(Cr.explain('61 * * * *')).toEqual({ error: 'minuto: 61 fora de 0–59' });
    expect(Cr.explain('* * * *')).toEqual({ error: 'cron tem 5 campos: minuto hora dia mês dia-da-semana' });
    expect(Cr.explain('* * * foo *')).toEqual({ error: 'mês: não entendi "foo"' });
    expect(Cr.explain('@reboot')).toEqual({ error: '@reboot roda só quando a máquina liga' });
    expect(Cr.explain('*/0 * * * *')).toEqual({ error: 'minuto: passo 0' });
  });

  it('próximas execuções', () => {
    expect(Cr.next('*/15 * * * *', at(2026, 1, 1, 10, 7), 3)).toEqual([at(2026, 1, 1, 10, 15), at(2026, 1, 1, 10, 30), at(2026, 1, 1, 10, 45)]);
    expect(Cr.next('0 9 * * 1-5', at(2026, 1, 2, 10), 2)).toEqual([at(2026, 1, 5, 9), at(2026, 1, 6, 9)]);
    expect(Cr.next('0 0 1 1 *', at(2026, 6, 1), 1)).toEqual([at(2027, 1, 1)]);
    expect(Cr.next('0 0 29 2 *', at(2026, 1, 1), 1)).toEqual([at(2028, 2, 29)]);
    expect(Cr.next('0 0 31 2 *', at(2026, 1, 1), 1)).toEqual([]);
    expect(Cr.next('0 0 7 * 7', at(2026, 1, 1), 1)).toEqual([at(2026, 1, 4)]);
  });

  it('dia do mês OU dia da semana; com * em um deles, E', () => {
    expect(Cr.next('0 0 13 * 5', at(2026, 1, 1), 4)).toEqual([at(2026, 1, 2), at(2026, 1, 9), at(2026, 1, 13), at(2026, 1, 16)]);
    expect(Cr.next('0 0 */2 * 1', at(2026, 1, 1), 2)).toEqual([at(2026, 1, 5), at(2026, 1, 19)]);
  });

  it('painel: explica a seleção e lista as próximas 5', async () => {
    const { on, glz } = boot('cron', '0 9 * * 1-5 /usr/bin/backup');
    on.open(null);
    await expect.poll(() => $('explain').textContent).toBe('às 09:00, de segunda a sexta');
    expect($<HTMLInputElement>('input').value).toBe('0 9 * * 1-5');
    expect(document.querySelectorAll('#next li')).toHaveLength(5);
    $('paste').click();
    expect(glz.paste).toHaveBeenCalledWith('0 9 * * 1-5');
    type('input', '0 0 31 2 *');
    await expect.poll(() => $('note').textContent).toBe('nunca roda (nos próximos 10 anos)');
  });
});

describe('cidr', () => {
  const rows = (s: string) => Object.fromEntries((Ci.info(s) as { rows: Row[] }).rows.map((r) => [r.label, r.value]));

  it('IPv4 com host dentro da rede', () => {
    expect(rows('192.168.1.77/24')).toEqual({
      Endereço: '192.168.1.77', Rede: '192.168.1.0/24', Máscara: '255.255.255.0', Wildcard: '0.0.0.255',
      Broadcast: '192.168.1.255', 'Primeiro host': '192.168.1.1', 'Último host': '192.168.1.254',
      Hosts: '254', Endereços: '256', Tipo: 'privado (RFC 1918)',
    });
  });

  it('bordas: /31, /32, /0, máscara por extenso, sem prefixo', () => {
    const r31 = rows('10.0.0.0/31');
    expect([r31['Primeiro host'], r31['Último host'], r31.Hosts, r31.Broadcast]).toEqual(['10.0.0.0', '10.0.0.1', '2', '—']);
    const r32 = rows('8.8.8.8');
    expect([r32.Rede, r32.Hosts, r32.Tipo]).toEqual(['8.8.8.8/32', '1', 'público']);
    expect(rows('0.0.0.0/0').Endereços).toBe('4.294.967.296');
    expect(rows('172.20.3.4/255.255.240.0').Rede).toBe('172.20.0.0/20');
    expect(Ci.info('10.0.0.0/255.0.255.0')).toEqual({ error: 'máscara não contígua' });
    expect(Ci.info('300.1.1.1/8')).toEqual({ error: 'IPv4 inválido' });
    expect(Ci.info('10.0.0.0/33')).toEqual({ error: 'prefixo fora de 0–32' });
  });

  it('IPv6 comprimido e bordas', () => {
    const r = rows('2001:db8::abcd/64');
    expect(r.Rede).toBe('2001:db8::/64');
    expect(r['Primeiro']).toBe('2001:db8::');
    expect(r['Último']).toBe('2001:db8::ffff:ffff:ffff:ffff');
    expect(r.Endereços).toBe('2^64 (18.446.744.073.709.551.616)');
    expect(r.Tipo).toBe('documentação');
    expect(rows('::1').Rede).toBe('::1/128');
    expect(rows('::1').Tipo).toBe('loopback');
    expect(rows('fe80::1:0:0:1/127').Rede).toBe('fe80::1:0:0:0/127');
    expect(rows('::/0').Rede).toBe('::/0');
    expect(rows('2001:0:0:1:0:0:0:1').Rede).toBe('2001:0:0:1::1/128');
    expect(rows('::ffff:10.0.0.1').Rede).toBe('::ffff:10.0.0.1/128');
    expect(Ci.info('1::2::3')).toEqual({ error: 'IPv6 inválido' });
    expect(Ci.info('::/129')).toEqual({ error: 'prefixo fora de 0–128' });
  });

  it('painel: abre com a seleção e cola a rede', async () => {
    const { on, glz } = boot('cidr', '10.1.2.3/8');
    on.open(null);
    await expect.poll(() => $('table').textContent).toContain('10.0.0.0/8');
    $('paste').click();
    expect(glz.paste).toHaveBeenCalledWith('10.0.0.0/8');
  });
});

describe('semver', () => {
  it('ordem da semver 2.0; build não conta', () => {
    const order = ['1.0.0-alpha', '1.0.0-alpha.1', '1.0.0-alpha.beta', '1.0.0-beta', '1.0.0-beta.2', '1.0.0-beta.11', '1.0.0-rc.1', '1.0.0', '1.0.1', '1.10.0', '2.0.0'];
    for (let i = 1; i < order.length; i++) expect(Sv.compare(order[i - 1], order[i]), order[i]).toBe(-1);
    expect(Sv.compare('v1.2.3+abc', '1.2.3')).toBe(0);
    expect(Sv.valid('1.2')).toBe(false);
    expect(Sv.valid('01.2.3')).toBe(false);
  });

  it('faixas como o npm', () => {
    const t: [string, string, boolean][] = [
      ['1.3.0', '^1.2', true], ['2.0.0', '^1.2', false], ['1.2.9', '~1.2.3', true], ['1.3.0', '~1.2.3', false],
      ['1.5.0', '>=1 <2', true], ['2.0.0', '>=1 <2', false], ['1.2.3-beta.2', '^1.2.3-beta.1', true],
      ['1.3.0-beta', '^1.2.3-beta', false], ['0.2.5', '^0.2.3', true], ['0.3.0', '^0.2.3', false], ['0.0.4', '^0.0.3', false],
      ['1.0.0', '1.x || >=3', true], ['2.5.0', '1.x || >=3', false], ['3.1.0', '1.x || >=3', true],
      ['2.3.9', '1.2.3 - 2.3', true], ['2.4.0', '1.2.3 - 2.3', false], ['1.2.3+build', '=1.2.3', true],
      ['9.9.9', '*', true], ['1.0.0-rc.1', '*', false], ['1.2.0', '>1.1', true], ['1.1.5', '>1.1', false], ['1.1.9', '<=1.1', true],
    ];
    for (const [v, r, want] of t) expect(Sv.satisfies(v, r), `${v} em ${r}`).toBe(want);
    expect(Sv.satisfies('1.0.0', '>=abc')).toBe(null);
  });

  it('painel: compara ou testa a faixa', async () => {
    const { on } = boot('semver', 'v1.4.2');
    on.open(null);
    await expect.poll(() => $<HTMLInputElement>('input').value).toBe('v1.4.2');
    type('b', '1.10.0');
    await expect.poll(() => $('out').textContent).toBe('1.4.2 < 1.10.0');
    type('b', '^1.2 || ^2');
    await expect.poll(() => $('out').textContent).toBe('1.4.2 satisfaz ^1.2 || ^2');
    type('b', '>=2');
    await expect.poll(() => $('out').textContent).toBe('1.4.2 não satisfaz >=2');
    type('input', '1.4');
    await expect.poll(() => $('err').textContent).toBe('versão inválida: use MAIOR.MENOR.CORREÇÃO');
    expect($('out').textContent).toBe('');
  });
});
