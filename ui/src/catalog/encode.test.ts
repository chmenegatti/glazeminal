// @vitest-environment happy-dom
// plugins base64, url-encode e html-entities
import { describe, expect, it } from 'vitest';
import { $, boot, lib, type } from './load';

type R = { out: string; hex?: string } | { error: string };
const B = lib<{ run(t: string, mode: string, url: boolean): R; looks(t: string): boolean }>('base64', 'b64.js', 'GlzB64', ['bytes.js']);
const U = lib<{ run(t: string, mode: string, whole: boolean): R; parts(t: string): { label: string; value: string }[] | null; looks(t: string): boolean }>(
  'url-encode', 'url.js', 'GlzUrl');
const E = lib<{ encode(t: string, nonAscii: boolean): string; decode(t: string): string; looks(t: string): boolean }>(
  'html-entities', 'entities.js', 'GlzEntities');

describe('base64', () => {
  it('ida e volta com acento e emoji; base64url', () => {
    expect(B.run('é😀', 'enc', false)).toEqual({ out: 'w6nwn5iA' });
    expect(B.run('w6nwn5iA', 'dec', false)).toEqual({ out: 'é😀' });
    expect(B.run('??>', 'enc', true)).toEqual({ out: 'Pz8-' });
    expect(B.run('Pz8-', 'dec', false)).toEqual({ out: '??>' });
  });

  it('bytes que não são UTF-8 vêm em hex; base64 ruim dá erro', () => {
    expect(B.run('/w==', 'dec', false)).toEqual({ out: '', hex: 'ff' });
    expect(B.run('a$b', 'dec', false)).toEqual({ error: 'base64 inválido' });
  });

  it('parece base64: tamanho ≥ 8 e vira texto', () => {
    expect(B.looks('aGVsbG8gbXVuZG8=')).toBe(true);
    expect(B.looks('aGk=')).toBe(false);
    expect(B.looks('password')).toBe(false);
    expect(B.looks('olá mundo')).toBe(false);
  });

  it('painel abre em Decodificar com base64; bytes soltos mostram o hex', async () => {
    const { on } = boot('base64', 'aGVsbG8gbXVuZG8=');
    on.open(null);
    await expect.poll(() => $('out').textContent).toBe('hello mundo');
    expect($<HTMLSelectElement>('mode').value).toBe('dec');
    type('input', '/w==');
    await expect.poll(() => $('out').textContent).toBe('ff');
    expect($('note').textContent).toBe('não é texto UTF-8; bytes em hex');
  });
});

describe('url-encode', () => {
  it('codifica componente ou URL inteira; decodifica com + virando espaço', () => {
    expect(U.run('a b&c=é😀', 'enc', false)).toEqual({ out: 'a%20b%26c%3D%C3%A9%F0%9F%98%80' });
    expect(U.run('https://x.com/a b?q=é', 'enc', true)).toEqual({ out: 'https://x.com/a%20b?q=%C3%A9' });
    expect(U.run('a+b%20%C3%A9%F0%9F%98%80', 'dec', false)).toEqual({ out: 'a b é😀' });
    expect(U.run('a%2', 'dec', false)).toEqual({ error: 'sequência % inválida' });
  });

  it('partes da URL', () => {
    expect(U.parts('https://u:p@h.com:8080/x/y?a=1&a=2&b=%C3%A9#f')).toEqual([
      { label: 'Esquema', value: 'https' }, { label: 'Usuário', value: 'u' }, { label: 'Senha', value: '••••' },
      { label: 'Host', value: 'h.com' }, { label: 'Porta', value: '8080' }, { label: 'Caminho', value: '/x/y' },
      { label: '?a', value: '1' }, { label: '?a', value: '2' }, { label: '?b', value: 'é' }, { label: 'Fragmento', value: 'f' },
    ]);
    expect(U.parts('não é url')).toBeNull();
    expect(U.parts('/so/caminho')).toBeNull();
  });

  it('painel: decodifica %XX ao abrir e mostra as partes', async () => {
    const { on } = boot('url-encode', 'https://h.com/?q=%C3%A9');
    on.open(null);
    await expect.poll(() => $('out').textContent).toBe('https://h.com/?q=é');
    expect($<HTMLSelectElement>('mode').value).toBe('dec');
    expect([...$('parts').querySelectorAll('tr')].map((r) => r.textContent)).toContain('?qé');
  });
});

describe('html-entities', () => {
  it('codifica o básico e, se pedido, tudo fora do ASCII', () => {
    expect(E.encode('<a href="x">\'é\'</a>', false)).toBe('&lt;a href=&quot;x&quot;&gt;&#39;é&#39;&lt;/a&gt;');
    expect(E.encode('<a href="x">é</a>', true)).toBe('&lt;a href=&quot;x&quot;&gt;&#xe9;&lt;/a&gt;');
    expect(E.encode('😀', true)).toBe('&#x1f600;');
  });

  it('decodifica nomeadas e numéricas; tags ficam como texto', () => {
    expect(E.decode('&eacute;&#128512;&amp;&lt;b&gt;')).toBe('é😀&<b>');
    expect(E.decode('<img src=x onerror=alert(1)>')).toBe('<img src=x onerror=alert(1)>');
  });

  it('painel abre em Decodificar com entidades', async () => {
    const { on } = boot('html-entities', 'a &amp; b');
    on.open(null);
    await expect.poll(() => $('out').textContent).toBe('a & b');
    expect($<HTMLSelectElement>('mode').value).toBe('dec');
  });
});
