// @vitest-environment happy-dom
// plugins regex, http-status e chmod
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

type Group = { name: string | null; value: string | undefined };
type Match = { index: number; end: number; text: string; groups: Group[] };
type RR = { matches: Match[]; truncated: boolean } | { error: string };
const Re = lib<{ parse(src: string, flags: string): { source: string; flags: string }; run(src: string, flags: string, text: string, opts?: { limit?: number; budget?: number }): RR }>(
  'regex', 'regex.js', 'GlzRegex');
type St = { code: number; name: string; desc: string };
const H = lib<{ list: St[]; find(q: string): St[] }>('http-status', 'status.js', 'GlzHttp');
const C = lib<{ parse(s: string): number | null; octal(n: number): string; symbolic(n: number): string; explain(n: number): string }>(
  'chmod', 'chmod.js', 'GlzChmod');

describe('regex', () => {
  it('acha os casamentos com grupos numerados e nomeados', () => {
    const r = Re.run('(?<ano>\\d{4})-(\\d\\d)', '', 'de 2024-05 a 2025-12') as { matches: Match[] };
    expect(r.matches.map((m) => [m.index, m.end, m.text])).toEqual([[3, 10, '2024-05'], [13, 20, '2025-12']]);
    expect(r.matches[0].groups).toEqual([{ name: 'ano', value: '2024' }, { name: null, value: '05' }]);
  });

  it('aceita /expressão/flags colado', () => {
    expect(Re.parse('/a+b/gi', '')).toEqual({ source: 'a+b', flags: 'i', literal: true });
    expect(Re.parse('a/b', 'm')).toEqual({ source: 'a/b', flags: 'm' });
    expect((Re.run('/A/i', '', 'aa') as { matches: Match[] }).matches).toHaveLength(2);
  });

  it('casamento vazio não trava; com u avança um caractere inteiro', () => {
    expect((Re.run('x*', '', 'ab') as { matches: Match[] }).matches.map((m) => m.index)).toEqual([0, 1, 2]);
    expect((Re.run('', 'u', '😀') as { matches: Match[] }).matches.map((m) => m.index)).toEqual([0, 2]);
  });

  it('para no limite de casamentos', () => {
    const r = Re.run('a', '', 'a'.repeat(5000)) as { matches: Match[]; truncated: boolean };
    expect(r.matches).toHaveLength(1000);
    expect(r.truncated).toBe(true);
    expect((Re.run('a', '', 'aaa', { budget: -1 }) as { truncated: boolean }).truncated).toBe(true);
  });

  it('expressão inválida dá o erro do motor', () => {
    expect(Re.run('(a', '', 'a')).toEqual({ error: expect.stringMatching(/^expressão inválida: /) });
    expect(Re.run('a', 'q', 'a')).toEqual({ error: expect.stringMatching(/^expressão inválida: /) });
  });

  it('painel: destaca os casamentos e lista os grupos', async () => {
    const { on, glz } = boot('regex', 'id=42; id=7');
    on.open(null);
    type('re', 'id=(\\d+)');
    await expect.poll(() => document.querySelectorAll('#out mark').length).toBe(2);
    expect($('out').textContent).toBe('id=42; id=7');
    expect($('note').textContent).toBe('2 casamentos');
    expect($('groups').textContent).toContain('42');
    $('paste').click();
    expect(glz.paste).toHaveBeenCalledWith('id=(\\d+)');
    type('re', '(');
    await expect.poll(() => $('err').textContent).toMatch(/^expressão inválida/);
    expect(document.querySelectorAll('#out mark')).toHaveLength(0);
  });
});

describe('http-status', () => {
  it('tabela com os códigos comuns, nome e descrição', () => {
    const c = H.list.map((s) => s.code);
    for (const k of [100, 200, 201, 204, 301, 302, 304, 400, 401, 403, 404, 409, 418, 422, 429, 500, 502, 503, 504]) expect(c).toContain(k);
    expect(H.list.find((s) => s.code === 404)).toEqual({ code: 404, name: 'Not Found', desc: expect.any(String) });
    for (const s of H.list) expect(s.desc.length).toBeGreaterThan(5);
  });

  it('busca por código, prefixo, classe e texto sem acento', () => {
    expect(H.find('404').map((s) => s.code)).toEqual([404]);
    expect(H.find('50').map((s) => s.code)).toEqual([500, 501, 502, 503, 504, 505, 506, 507, 508]);
    expect(H.find('2xx').every((s) => s.code >= 200 && s.code < 300)).toBe(true);
    expect(H.find('teapot').map((s) => s.code)).toEqual([418]);
    expect(H.find('nao encontrado').map((s) => s.code)).toContain(404);
    expect(H.find('').length).toBe(H.list.length);
  });

  it('painel: filtra pela seleção e cola o código', async () => {
    const { on, glz } = boot('http-status', 'HTTP/1.1 429 Too Many Requests');
    on.open(null);
    await expect.poll(() => $('table').textContent).toContain('Too Many Requests');
    expect(document.querySelectorAll('#table tr')).toHaveLength(1);
    $('paste').click();
    expect(glz.paste).toHaveBeenCalledWith('429');
  });
});

describe('chmod', () => {
  it('lê octal e simbólico', () => {
    expect(C.parse('755')).toBe(0o755);
    expect(C.parse('0644')).toBe(0o644);
    expect(C.parse('4755')).toBe(0o4755);
    expect(C.parse('rwxr-xr-x')).toBe(0o755);
    expect(C.parse('-rw-r--r--')).toBe(0o644);
    expect(C.parse('drwxrwxrwt')).toBe(0o1777);
    expect(C.parse('rwsr-sr-x')).toBe(0o6755);
    expect(C.parse('rwSr--r--')).toBe(0o4644);
    expect(C.parse('8')).toBe(null);
    expect(C.parse('rwz------')).toBe(null);
    expect(C.parse('77777')).toBe(null);
  });

  it('escreve octal (4 dígitos só com bit especial) e simbólico', () => {
    expect(C.octal(0o755)).toBe('755');
    expect(C.octal(0o4755)).toBe('4755');
    expect(C.symbolic(0o755)).toBe('rwxr-xr-x');
    expect(C.symbolic(0o1777)).toBe('rwxrwxrwt');
    expect(C.symbolic(0o6644)).toBe('rwSr-Sr--');
    expect(C.explain(0o640)).toBe('dono: ler, escrever · grupo: ler · outros: nada');
  });

  it('painel: caixas acompanham a entrada e vice-versa; cola chmod', async () => {
    const { on, glz } = boot('chmod', '-rwxr-x---');
    on.open(null);
    await expect.poll(() => $('symbolic').textContent).toBe('rwxr-x---');
    expect($('octal').textContent).toBe('750');
    expect($<HTMLInputElement>('b-o-r').checked).toBe(false);
    const ow = $<HTMLInputElement>('b-o-r');
    ow.checked = true;
    ow.dispatchEvent(new Event('change', { bubbles: true }));
    expect($('octal').textContent).toBe('754');
    expect($<HTMLInputElement>('input').value).toBe('754');
    $('paste').click();
    expect(glz.paste).toHaveBeenCalledWith('chmod 754 ');
  });
});
