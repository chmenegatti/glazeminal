// @vitest-environment happy-dom
// plugins hex e text-binary
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

type R = { out: string; dump?: string } | { error: string };
const H = lib<{ run(t: string, mode: string, sep: string): R; dump(b: Uint8Array): string }>('hex', 'hex.js', 'GlzHex', ['bytes.js']);
const N = lib<{ run(t: string, mode: string): R }>('text-binary', 'bin.js', 'GlzBin', ['bytes.js']);

describe('hex', () => {
  it('texto ↔ hex com separador; acento e emoji', () => {
    expect(H.run('é😀', 'enc', '')).toEqual({ out: 'c3a9f09f9880' });
    expect(H.run('ab', 'enc', ':')).toEqual({ out: '61:62' });
    expect(H.run('c3 a9 f0 9f 98 80', 'dec', '')).toEqual({ out: 'é😀' });
    expect(H.run('xyz', 'dec', '')).toEqual({ error: 'hex inválido' });
  });

  it('dump igual ao xxd; bytes que não são texto vêm no dump', () => {
    const b = new Uint8Array([...new TextEncoder().encode('Hello, mundo! 0123456789'), 0, 255]);
    expect(H.dump(b)).toBe('00000000: 4865 6c6c 6f2c 206d 756e 646f 2120 3031  Hello, mundo! 01\n' +
      '00000010: 3233 3435 3637 3839 00ff                 23456789..');
    expect(H.dump(new TextEncoder().encode('abc'))).toBe('00000000: 6162 63                                  abc');
    expect(H.run('ff fe', 'dec', '')).toEqual({ out: '', dump: '00000000: fffe                                     ..' });
  });

  it('painel: hex na seleção abre decodificando', async () => {
    const { on } = boot('hex', '68 65 6c 6c 6f');
    on.open(null);
    await expect.poll(() => $('out').textContent).toBe('hello');
    expect($<HTMLSelectElement>('mode').value).toBe('dec');
    type('input', 'ff');
    await expect.poll(() => $('note').textContent).toBe('não é texto UTF-8; dump dos bytes');
  });
});

describe('text-binary', () => {
  it('texto ↔ binário em grupos de 8 bits', () => {
    expect(N.run('A', 'enc')).toEqual({ out: '01000001' });
    expect(N.run('é', 'enc')).toEqual({ out: '11000011 10101001' });
    expect(N.run('01000001\n0100 0010', 'dec')).toEqual({ out: 'AB' });
    expect(N.run('0100000', 'dec')).toEqual({ error: 'quantidade de bits não é múltipla de 8' });
    expect(N.run('0100000a', 'dec')).toEqual({ error: 'só 0 e 1' });
    expect(N.run('11111111', 'dec')).toEqual({ out: '', dump: '00000000: ff                                       .' });
  });

  it('painel: binário na seleção abre decodificando', async () => {
    const { on } = boot('text-binary', '01101111 01101001');
    on.open(null);
    await expect.poll(() => $('out').textContent).toBe('oi');
  });
});
