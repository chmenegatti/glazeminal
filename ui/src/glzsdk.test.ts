// @vitest-environment happy-dom
// glz.js (internal/plugins/glz.js): a API que o painel do plugin usa, falando
// com o terminal por postMessage.
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const src = readFileSync(resolve(__dirname, '../../internal/plugins/glz.js'), 'utf8');

type Glz = {
  selection(): Promise<string>;
  storage: { get(k: string): Promise<unknown>; set(k: string, v: unknown): Promise<void>; keys(): Promise<string[]> };
  paste(t: string): Promise<void>; copy(t: string): Promise<void>; toast(t: string): Promise<void>;
  call(fn: string, input?: unknown): Promise<string>; close(): Promise<void>;
  on(ev: string, fn: (d: unknown) => void): void;
};

let sent: { glz: number; id: number; op: string; args?: unknown }[];
let glz: Glz;
const fakeParent = { postMessage: (m: never) => sent.push(m) };

function reply(m: object): void {
  window.dispatchEvent(new MessageEvent('message', { data: { glz: 1, ...m }, source: fakeParent as never }));
}

beforeEach(() => {
  sent = [];
  document.documentElement.removeAttribute('style');
  Object.defineProperty(window, 'parent', { value: fakeParent, configurable: true });
  new Function(src)();
  glz = (window as unknown as { glz: Glz }).glz;
});

describe('glz.js', () => {
  it('chamada vira mensagem e resolve com a resposta do mesmo id', async () => {
    const p = glz.storage.set('k', 1);
    expect(sent[0]).toMatchObject({ glz: 1, op: 'storage.set', args: { key: 'k', value: 1 } });
    reply({ id: sent[0].id + 1000, ok: true }); // outro id: ignorado
    reply({ id: sent[0].id, ok: true, value: null });
    await expect(p).resolves.toBeNull();
  });

  it('erro vira rejeição com a mensagem', async () => {
    const p = glz.paste('ls');
    expect(sent[0]).toMatchObject({ op: 'paste', args: { text: 'ls' } });
    reply({ id: sent[0].id, ok: false, error: 'sem permissão: pane.write' });
    await expect(p).rejects.toThrow('sem permissão: pane.write');
  });

  it('mensagem que não vem do terminal é ignorada', async () => {
    const p = glz.selection();
    window.dispatchEvent(new MessageEvent('message', { data: { glz: 1, id: sent[0].id, ok: true, value: 'x' }, source: window as never }));
    reply({ id: sent[0].id, ok: true, value: 'certo' });
    await expect(p).resolves.toBe('certo');
  });

  it('ops e argumentos', () => {
    glz.storage.get('a'); glz.storage.keys(); glz.copy('c'); glz.toast('t'); glz.call('jwt', { a: 1 }); glz.call('x', 'oi'); glz.close();
    glz.storage.set('b', undefined);
    expect(sent.map((m) => [m.op, m.args])).toEqual([
      ['storage.get', { key: 'a' }], ['storage.keys', undefined], ['copy', { text: 'c' }], ['toast', { text: 't' }],
      ['call', { fn: 'jwt', input: '{"a":1}' }], ['call', { fn: 'x', input: 'oi' }], ['close', undefined],
      ['storage.set', { key: 'b', value: null }],
    ]);
  });

  it('eventos: open e theme repetem o último para quem chega depois; storage não', () => {
    const early = vi.fn();
    glz.on('open', early);
    reply({ event: 'open', data: { kind: 'json' } });
    reply({ event: 'theme', data: { bg: '#111111', fg: '#eeeeee', accent: '#3366ff', font: 'Mono', fontSize: 13 } });
    reply({ event: 'storage', data: ['s:1'] });
    expect(early).toHaveBeenCalledWith({ kind: 'json' });
    const late = vi.fn(), th = vi.fn(), st = vi.fn();
    glz.on('open', late); glz.on('theme', th); glz.on('storage', st);
    expect(late).toHaveBeenCalledWith({ kind: 'json' });
    expect(th).toHaveBeenCalledWith(expect.objectContaining({ bg: '#111111' }));
    expect(st).not.toHaveBeenCalled();
    const s = document.documentElement.style;
    expect(s.getPropertyValue('--glz-bg')).toBe('#111111');
    expect(s.getPropertyValue('--glz-fg')).toBe('#eeeeee');
    expect(s.getPropertyValue('--glz-accent')).toBe('#3366ff');
    expect(s.getPropertyValue('--glz-font')).toBe('Mono');
    expect(s.getPropertyValue('--glz-font-size')).toBe('13px');
  });

  it('theme com as 16 cores ANSI vira --glz-ansi-N', () => {
    const ansi = Array.from({ length: 16 }, (_, i) => `#0000${i.toString(16).padStart(2, '0')}`);
    reply({ event: 'theme', data: { bg: '#000000', ansi } });
    const s = document.documentElement.style;
    expect(s.getPropertyValue('--glz-ansi-0')).toBe('#000000');
    expect(s.getPropertyValue('--glz-ansi-3')).toBe('#000003');
    expect(s.getPropertyValue('--glz-ansi-15')).toBe('#00000f');
  });

  it('Esc fecha, a menos que o painel trate', () => {
    document.body.addEventListener('keydown', (e) => { if ((e.target as HTMLElement).id === 'meu') e.preventDefault(); }, { once: true });
    const inp = document.createElement('input');
    inp.id = 'meu';
    document.body.append(inp);
    inp.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
    expect(sent).toEqual([]);
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
    expect(sent.map((m) => m.op)).toEqual(['close']);
  });
});

describe('glz.js: foco', () => {
  it('janela do painel ganha o foco sem nada focado: volta ao último campo', () => {
    document.body.innerHTML = '<input id="a"><input id="b">';
    const b = document.getElementById('b') as HTMLInputElement;
    b.focus();
    b.blur();
    expect(document.activeElement).toBe(document.body);
    window.dispatchEvent(new Event('focus'));
    expect(document.activeElement).toBe(b);
  });

  it('evento focus do terminal escolhe o campo (autofocus é bloqueado no iframe)', () => {
    document.body.innerHTML = '<input id="a"><input id="c" autofocus>';
    (document.activeElement as HTMLElement | null)?.blur();
    reply({ event: 'focus' });
    expect(document.activeElement?.id).toBe('c');
  });

  it('sem campo anterior, vai ao [autofocus]', () => {
    document.body.innerHTML = '<input id="a"><input id="c" autofocus>';
    (document.activeElement as HTMLElement | null)?.blur();
    window.dispatchEvent(new Event('focus'));
    expect(document.activeElement?.id).toBe('c');
  });
});
