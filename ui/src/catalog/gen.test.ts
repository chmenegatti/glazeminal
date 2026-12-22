// @vitest-environment happy-dom
// plugins uuid, password e lorem
import { afterEach, describe, expect, it, vi } from 'vitest';
import { $, boot, lib, type } from './load';

type Rand = (n: number) => Uint8Array;
const U = lib<{
  v4(r: Rand): string; v7(now: number, r: Rand): string; ulid(now: number, r: Rand): string;
  make(kind: string, count: number, upper: boolean): string[];
}>('uuid', 'uuid.js', 'GlzUuid');
type Sets = { lower: boolean; upper: boolean; digits: boolean; symbols: boolean };
const P = lib<{
  password(len: number, sets: Sets, noAmb: boolean, r: Rand): string; phrase(n: number, sep: string, r: Rand): string;
  bits(len: number, alphabet: number): number; pool(sets: Sets, noAmb: boolean): string;
}>('password', 'pass.js', 'GlzPass', ['words.js']);
const W = lib<string[]>('password', 'words.js', 'GlzWords');
const L = lib<{ make(kind: string, count: number, classic: boolean, rnd?: () => number): string }>('lorem', 'lorem.js', 'GlzLorem');

const crand: Rand = (n) => crypto.getRandomValues(new Uint8Array(n));
afterEach(() => vi.restoreAllMocks());

describe('uuid', () => {
  it('v4 no formato', () => {
    for (let i = 0; i < 100; i++) expect(U.v4(crand)).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
  });

  it('v7 traz o tempo e a versão', () => {
    const now = 0x0189abcdef12;
    const id = U.v7(now, crand);
    expect(id.replace(/-/g, '').slice(0, 12)).toBe('0189abcdef12');
    expect(id).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
  });

  it('v7 do mesmo milissegundo sai em ordem e sem repetir', () => {
    vi.spyOn(Date, 'now').mockReturnValue(1700000000000);
    const ids = U.make('v7', 1000, false);
    expect(ids).toHaveLength(1000);
    expect([...ids].sort()).toEqual(ids);
    expect(new Set(ids).size).toBe(1000);
  });

  it('ULID: 26 caracteres Crockford com o tempo na frente', () => {
    const id = U.ulid(1469918176385, crand);
    expect(id).toMatch(/^[0-9A-HJKMNP-TV-Z]{26}$/);
    expect(id.slice(0, 10)).toBe('01ARYZ6S41');
  });

  it('make limita a quantidade e faz maiúsculas', () => {
    expect(U.make('v4', 5000, true)).toHaveLength(1000);
    expect(U.make('v4', 0, true)).toHaveLength(1);
    expect(U.make('v4', 1, true)[0]).toMatch(/^[0-9A-F-]{36}$/);
  });
});

describe('password', () => {
  const all = { lower: true, upper: true, digits: true, symbols: true };
  it('tem uma de cada classe pedida, o tamanho certo e nada ambíguo', () => {
    for (let i = 0; i < 1000; i++) {
      const p = P.password(8, all, true, crand);
      expect(p).toHaveLength(8);
      expect(p).toMatch(/[a-z]/);
      expect(p).toMatch(/[A-Z]/);
      expect(p).toMatch(/[0-9]/);
      expect(p).toMatch(/[^a-zA-Z0-9]/);
      expect(p).not.toMatch(/[0O1lI]/);
    }
    expect(P.password(20, { lower: false, upper: false, digits: true, symbols: false }, false, crand)).toMatch(/^\d{20}$/);
  });

  it('rejeição termina e não trava com bytes altos', () => {
    let k = 0;
    const alt: Rand = (n) => new Uint8Array(n).fill(k++ % 2 ? 0 : 255);
    expect(P.password(10, all, false, alt)).toHaveLength(10);
  });

  it('nunca usa Math.random', () => {
    const spy = vi.spyOn(Math, 'random');
    P.password(30, all, false, crand);
    P.phrase(6, '-', crand);
    expect(spy).not.toHaveBeenCalled();
  });

  it('frase-senha e entropia', () => {
    const f = P.phrase(5, '-', crand).split('-');
    expect(f).toHaveLength(5);
    for (const w of f) expect(W).toContain(w);
    expect(Math.round(P.bits(16, P.pool(all, false).length))).toBe(Math.round(16 * Math.log2(P.pool(all, false).length)));
  });

  it('lista de palavras: 1024+, únicas, 4 a 8 letras sem acento', () => {
    expect(W.length).toBeGreaterThanOrEqual(1024);
    expect(new Set(W).size).toBe(W.length);
    for (const w of W) expect(w).toMatch(/^[a-z]{4,8}$/);
  });
});

describe('lorem', () => {
  const fixed = () => { let x = 0.123; return () => { x = (x * 9301 + 49297) % 233280 / 233280; return x; }; };
  it('clássico começa certo; parágrafos separados por linha em branco', () => {
    expect(L.make('s', 1, true, fixed())).toBe('Lorem ipsum dolor sit amet, consectetur adipiscing elit.');
    const p = L.make('p', 3, true, fixed());
    expect(p.startsWith('Lorem ipsum dolor sit amet, consectetur adipiscing elit.')).toBe(true);
    expect(p.split('\n\n')).toHaveLength(3);
    expect(L.make('w', 4, true, fixed())).toBe('lorem ipsum dolor sit');
    expect(L.make('w', 12, false, fixed()).split(' ')).toHaveLength(12);
    expect(L.make('s', 3, false, fixed()).match(/\./g)).toHaveLength(3);
  });
});

describe('painéis geradores', () => {
  it('uuid gera ao abrir e de novo; muda o tipo', async () => {
    const { on, glz } = boot('uuid');
    on.open(null);
    await expect.poll(() => $('out').textContent).toMatch(/^[0-9a-f-]{36}$/);
    const first = $('out').textContent;
    $('again').click();
    expect($('out').textContent).not.toBe(first);
    type('count', '3');
    expect($('out').textContent?.split('\n')).toHaveLength(3);
    type('kind', 'ulid');
    expect($('out').textContent?.split('\n')[0]).toMatch(/^[0-9A-Z]{26}$/);
    $('paste').click();
    expect(String(glz.paste.mock.calls.at(-1)?.[0]).split(' ')).toHaveLength(3);
  });

  it('password mostra a entropia; frase-senha', async () => {
    const { on } = boot('password');
    on.open(null);
    await expect.poll(() => $('out').textContent?.length).toBe(20);
    expect($('note').textContent).toMatch(/^~ \d+ bits$/);
    type('mode', 'phrase');
    expect($('out').textContent?.split('-')).toHaveLength(5);
  });

  it('lorem gera ao abrir', async () => {
    const { on } = boot('lorem');
    on.open(null);
    await expect.poll(() => $('out').textContent).toMatch(/^Lorem ipsum/);
  });
});
