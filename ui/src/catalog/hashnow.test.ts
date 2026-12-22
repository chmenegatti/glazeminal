// @vitest-environment happy-dom
// plugins hash e now, e o _lib/time.js
import { createHash, createHmac } from 'node:crypto';
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

const T = lib<{ rel(sec: number, nowSec: number): string; iso(ms: number, tz?: string): string }>('_lib', 'time.js', 'GlzTime');
const H = lib<{ all(t: string, key: string | null): { alg: string; hex: string }[] }>('hash', 'hashview.js', 'GlzHashView', ['bytes.js', 'hash.js']);
const N = lib<{ parse(t: string, now: number): number | null; formats(ms: number, tz?: string, now?: number): { label: string; value: string }[] }>(
  'now', 'now.js', 'GlzNow', ['time.js']);

describe('_lib/time.js', () => {
  it('relativo em português e ISO com offset do fuso', () => {
    expect(T.rel(1000 - 3 * 3600, 1000)).toBe('há 3 horas');
    expect(T.rel(1000 + 2 * 86400, 1000)).toBe('em 2 dias');
    expect(T.rel(1000, 1000)).toBe('em 0 segundo');
    expect(T.iso(1700000000000, 'America/Sao_Paulo')).toBe('2023-11-14T19:13:20-03:00');
    expect(T.iso(1700000000000, 'UTC')).toBe('2023-11-14T22:13:20+00:00');
    expect(T.iso(1700000000000, 'Asia/Kolkata')).toBe('2023-11-15T03:43:20+05:30');
  });
});

describe('hash', () => {
  it('os cinco batem com o node:crypto, com e sem chave', () => {
    const algs = ['md5', 'sha1', 'sha256', 'sha384', 'sha512'];
    expect(H.all('abc é😀', null)).toEqual(algs.map((a, i) => ({
      alg: ['MD5', 'SHA-1', 'SHA-256', 'SHA-384', 'SHA-512'][i], hex: createHash(a).update('abc é😀').digest('hex') })));
    expect(H.all('abc', 'k').map((x) => x.hex)).toEqual(algs.map((a) => createHmac(a, 'k').update('abc').digest('hex')));
  });

  it('1 MiB em menos de 1,5 s', () => {
    const t0 = performance.now();
    H.all('x'.repeat(1 << 20), null);
    expect(performance.now() - t0).toBeLessThan(1500);
  });

  it('painel: tabela com copiar por linha; colar manda o SHA-256', async () => {
    const { on, glz } = boot('hash', 'abc');
    on.open(null);
    await expect.poll(() => $('table').querySelectorAll('tr').length).toBe(5);
    const sha256 = createHash('sha256').update('abc').digest('hex');
    expect($('table').textContent).toContain(sha256);
    ($('table').querySelectorAll('button')[0] as HTMLButtonElement).click();
    expect(glz.copy).toHaveBeenLastCalledWith(createHash('md5').update('abc').digest('hex'));
    $('paste').click();
    expect(glz.paste).toHaveBeenLastCalledWith(sha256);
    type('key', 'k');
    await expect.poll(() => $('table').textContent).toContain(createHmac('sha256', 'k').update('abc').digest('hex'));
  });
});

describe('now', () => {
  it('reconhece epoch em s, ms, µs e ns, ISO e RFC 2822', () => {
    const ms = 1700000000000;
    expect(N.parse('1700000000', 0)).toBe(ms);
    expect(N.parse('1700000000000', 0)).toBe(ms);
    expect(N.parse('1700000000000000', 0)).toBe(ms);
    expect(N.parse('1700000000000000000', 0)).toBe(ms);
    expect(N.parse('  2023-11-14T22:13:20Z ', 0)).toBe(ms);
    expect(N.parse('Tue, 14 Nov 2023 22:13:20 +0000', 0)).toBe(ms);
    expect(N.parse('', 42)).toBe(42);
    expect(N.parse('ontem', 0)).toBeNull();
  });

  it('formatos', () => {
    const f = Object.fromEntries(N.formats(1700000000000, 'America/Sao_Paulo', 1700000000000 + 120000).map((x) => [x.label, x.value]));
    expect(f['Epoch (s)']).toBe('1700000000');
    expect(f['Epoch (ms)']).toBe('1700000000000');
    expect(f['ISO 8601 UTC']).toBe('2023-11-14T22:13:20.000Z');
    expect(f['ISO 8601 local']).toBe('2023-11-14T19:13:20-03:00');
    expect(f['RFC 2822']).toBe('Tue, 14 Nov 2023 22:13:20 +0000');
    expect(f['Por extenso']).toMatch(/14 de novembro de 2023/);
    expect(f['Relativo']).toBe('há 2 minutos');
  });

  it('painel: epoch da seleção; texto ruim mostra o aviso', async () => {
    const { on, glz } = boot('now', '1700000000');
    on.open(null);
    await expect.poll(() => $('table').textContent).toContain('2023-11-14T22:13:20.000Z');
    $('paste').click();
    expect(glz.paste).toHaveBeenLastCalledWith('1700000000');
    type('input', 'ontem');
    await expect.poll(() => $('err').textContent).toBe('não reconheço essa data');
    expect($('table').innerHTML).toBe('');
  });
});
