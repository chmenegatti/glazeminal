// código comum dos painéis (plugins/_lib): bytes/UTF-8 e hashes
import { createHash, createHmac } from 'node:crypto';
import { describe, expect, it } from 'vitest';
import { lib } from './load';

type Bytes = {
  utf8(s: string): Uint8Array;
  text(b: Uint8Array): string | null;
  toHex(b: Uint8Array, sep?: string): string;
  fromHex(s: string): Uint8Array;
  toB64(b: Uint8Array, url?: boolean): string;
  fromB64(s: string): Uint8Array;
};
type Alg = 'md5' | 'sha1' | 'sha256' | 'sha384' | 'sha512';
type Hash = Record<Alg, (b: Uint8Array) => Uint8Array> & {
  hmac(alg: Alg, key: Uint8Array, msg: Uint8Array): Uint8Array;
};
const B = lib<Bytes>('_lib', 'bytes.js', 'GlzBytes');
const H = lib<Hash>('_lib', 'hash.js', 'GlzHash');
const hex = (b: Uint8Array) => Buffer.from(b).toString('hex');

describe('_lib/bytes.js', () => {
  it('hex e UTF-8', () => {
    expect(B.toHex(B.utf8('é😀'))).toBe('c3a9f09f9880');
    expect(B.toHex(B.utf8('ab'), ' ')).toBe('61 62');
    expect(B.text(B.utf8('é😀'))).toBe('é😀');
    expect(B.text(B.fromHex('ff fe'))).toBeNull();
    expect([...B.fromHex('0x4a:4B')]).toEqual([0x4a, 0x4b]);
    expect(() => B.fromHex('abc')).toThrow('hex inválido');
    expect(() => B.fromHex('zz')).toThrow('hex inválido');
  });

  it('base64 e base64url', () => {
    expect(B.toB64(B.utf8('😀?'))).toBe('8J+YgD8=');
    expect(B.toB64(B.utf8('😀?'), true)).toBe('8J-YgD8');
    expect(hex(B.fromB64('8J-YgD8'))).toBe(hex(B.fromB64('8J+Y gD8=')));
    expect(B.text(B.fromB64('8J+YgD8='))).toBe('😀?');
    expect(() => B.fromB64('a$')).toThrow('base64 inválido');
    expect(() => B.fromB64('a')).toThrow('base64 inválido');
    const big = new Uint8Array(300000).map((_, i) => i & 255);
    expect(hex(B.fromB64(B.toB64(big)))).toBe(hex(big));
  });
});

describe('_lib/hash.js', () => {
  const inputs = ['', 'abc', 'é😀', 'a'.repeat(200000), 'x'.repeat(55), 'x'.repeat(56), 'x'.repeat(111), 'x'.repeat(112)];
  const algs: Alg[] = ['md5', 'sha1', 'sha256', 'sha384', 'sha512'];
  it('bate com o node:crypto', () => {
    for (const a of algs) {
      for (const s of inputs) {
        expect(hex(H[a](B.utf8(s))), `${a}(${s.slice(0, 8)}… ${s.length})`).toBe(createHash(a).update(s).digest('hex'));
      }
    }
  });

  it('HMAC bate com o node:crypto, inclusive chave maior que o bloco', () => {
    for (const a of algs) {
      for (const key of ['k', 'chave-é', 'K'.repeat(200)]) {
        expect(hex(H.hmac(a, B.utf8(key), B.utf8('mensagem é😀'))), `${a} ${key.length}`)
          .toBe(createHmac(a, key).update('mensagem é😀').digest('hex'));
      }
    }
  });
});
