// @vitest-environment happy-dom
// plugin jwt: decodifica e confere assinatura HS*
import { createHmac } from 'node:crypto';
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

type D = { header: Record<string, unknown>; payload: Record<string, unknown>; times: { name: string; date: string; rel: string }[]; expired: boolean };
const J = lib<{ decode(t: string, now?: number): D | { error: string }; verify(d: D, secret: string, b64: boolean): string }>(
  'jwt', 'jwt.js', 'GlzJwt', ['bytes.js', 'hash.js', 'time.js']);

const IO = 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c';
const b64u = (s: string | Buffer) => Buffer.from(s).toString('base64url');
function make(alg: string, payload: object, secret: string) {
  const signed = b64u(JSON.stringify({ alg, typ: 'JWT' })) + '.' + b64u(JSON.stringify(payload));
  const h = { HS256: 'sha256', HS384: 'sha384', HS512: 'sha512' }[alg] ?? 'sha256';
  return signed + '.' + b64u(createHmac(h, secret).update(signed).digest());
}

describe('jwt.js', () => {
  it('decodifica cabeçalho e payload; Bearer e espaços', () => {
    const d = J.decode('Bearer  ' + IO + '\n') as D;
    expect(d.header).toEqual({ alg: 'HS256', typ: 'JWT' });
    expect(d.payload).toMatchObject({ sub: '1234567890', name: 'John Doe' });
    expect(d.times.map((t) => t.name)).toEqual(['iat']);
  });

  it('confere HS256/384/512; segredo errado, base64 e alg sem suporte', () => {
    expect(J.verify(J.decode(IO) as D, 'your-256-bit-secret', false)).toBe('ok');
    expect(J.verify(J.decode(IO) as D, 'outro', false)).toBe('bad');
    for (const alg of ['HS384', 'HS512']) expect(J.verify(J.decode(make(alg, { a: 1 }, 'k')) as D, 'k', false)).toBe('ok');
    expect(J.verify(J.decode(make('HS256', { a: 1 }, 'chave')) as D, Buffer.from('chave').toString('base64'), true)).toBe('ok');
    expect(J.verify(J.decode(make('RS256', { a: 1 }, 'k')) as D, 'k', false)).toBe('unsupported');
  });

  it('datas: exp no passado é expirado, relativo em português', () => {
    const now = Date.UTC(2026, 0, 10);
    const d = J.decode(make('HS256', { exp: now / 1000 - 3 * 3600, nbf: now / 1000 + 2 * 86400 }, 'k'), now) as D;
    expect(d.expired).toBe(true);
    expect(d.times.find((t) => t.name === 'exp')?.rel).toBe('há 3 horas');
    expect(d.times.find((t) => t.name === 'nbf')?.rel).toBe('em 2 dias');
  });

  it('erros claros', () => {
    expect(J.decode('Bearer x.y')).toEqual({ error: 'JWT tem três partes separadas por ponto' });
    expect(J.decode('a.b.c')).toEqual({ error: 'cabeçalho não é JSON em base64url' });
  });
});

describe('jwt: painel', () => {
  it('mostra as partes, confere com o segredo e nunca usa o storage', async () => {
    const { on, glz } = boot('jwt', IO);
    on.open(null);
    await expect.poll(() => $('payload').textContent).toContain('"name": "John Doe"');
    expect($('header').textContent).toContain('"alg": "HS256"');
    expect($('verdict').textContent).toBe('');
    type('secret', 'your-256-bit-secret');
    await expect.poll(() => $('verdict').textContent).toBe('assinatura confere');
    type('secret', 'x');
    await expect.poll(() => $('verdict').textContent).toBe('assinatura não confere');
    $('copy').click();
    expect(String(glz.copy.mock.calls.at(-1)?.[0])).toContain('"sub": "1234567890"');
    type('input', 'lixo');
    await expect.poll(() => $('err').textContent).toBe('JWT tem três partes separadas por ponto');
    expect($('payload').textContent).toBe('');
    expect(glz.storage.get).not.toHaveBeenCalled();
    expect(glz.storage.set).not.toHaveBeenCalled();
  });
});
