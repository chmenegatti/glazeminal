// @vitest-environment happy-dom
// kit comum dos painéis do catálogo (plugins/_kit/kit.js)
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { afterEach, describe, expect, it, vi } from 'vitest';

type Kit = {
  el(tag: string, cls?: string, text?: string): HTMLElement;
  debounce(fn: (...a: unknown[]) => void, ms: number): (...a: unknown[]) => void;
  onOpenSelection(cb: (text: string, data: unknown) => void): void;
  bindOutput(get: () => string): void;
  showError(msg: string): void;
  converter(run: (text: string) => { out?: string; error?: string; note?: string } | void,
    opts?: { onOpen?: (text: string) => void }): { update(): void };
};
const src = readFileSync(resolve(__dirname, '../../plugins/_kit/kit.js'), 'utf8');
function load(glz: unknown): Kit {
  return new Function('glz', src + '\nreturn GlzKit;')(glz) as Kit;
}

afterEach(() => vi.useRealTimers());

describe('kit.js', () => {
  it('el cria elemento com classe e texto', () => {
    const e = load({}).el('div', 'a b', 'oi');
    expect(e.tagName).toBe('DIV');
    expect(e.className).toBe('a b');
    expect(e.textContent).toBe('oi');
  });

  it('debounce junta chamadas seguidas e usa os últimos argumentos', () => {
    vi.useFakeTimers();
    const fn = vi.fn();
    const d = load({}).debounce(fn, 300);
    d(1); d(2); d(3);
    vi.advanceTimersByTime(299);
    expect(fn).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1);
    expect(fn).toHaveBeenCalledTimes(1);
    expect(fn).toHaveBeenCalledWith(3);
  });

  it('onOpenSelection entrega a seleção ao abrir; erro vira texto vazio', async () => {
    let open: (d: unknown) => void = () => {};
    let sel: () => Promise<string> = () => Promise.resolve('{"a":1}');
    const glz = { on: (ev: string, fn: (d: unknown) => void) => { if (ev === 'open') open = fn; }, selection: () => sel() };
    const cb = vi.fn();
    load(glz).onOpenSelection(cb);
    open({ x: 1 });
    await vi.waitFor(() => expect(cb).toHaveBeenCalledWith('{"a":1}', { x: 1 }));
    sel = () => Promise.reject(new Error('sem permissão'));
    open(null);
    await vi.waitFor(() => expect(cb).toHaveBeenLastCalledWith('', null));
  });

  it('bindOutput liga Copiar e Colar no prompt; sem texto não manda nada', () => {
    document.body.innerHTML = '<button id="copy"></button><button id="paste"></button><div id="err"></div>';
    const glz = { copy: vi.fn(), paste: vi.fn() };
    let text = 'x\n';
    const kit = load(glz);
    kit.bindOutput(() => text);
    (document.getElementById('copy') as HTMLButtonElement).click();
    (document.getElementById('paste') as HTMLButtonElement).click();
    expect(glz.copy).toHaveBeenCalledWith('x\n');
    expect(glz.paste).toHaveBeenCalledWith('x');
    text = '';
    (document.getElementById('copy') as HTMLButtonElement).click();
    (document.getElementById('paste') as HTMLButtonElement).click();
    expect(glz.copy).toHaveBeenCalledTimes(1);
    expect(glz.paste).toHaveBeenCalledTimes(1);
    kit.showError('e');
    expect(document.getElementById('err')?.textContent).toBe('e');
    kit.showError('');
    expect(document.getElementById('err')?.textContent).toBe('');
  });

  it('converter: abre com a seleção, converte ao digitar (200 ms) e ao trocar opção; erro limpa a saída', async () => {
    document.body.innerHTML = '<select id="mode"><option>a</option><option>b</option></select><textarea id="input"></textarea>' +
      '<pre id="out"></pre><div id="err"></div><span id="note"></span><button id="copy"></button><button id="paste"></button>';
    let open: (d: unknown) => void = () => {};
    const glz = { on: (ev: string, fn: (d: unknown) => void) => { if (ev === 'open') open = fn; },
      selection: () => Promise.resolve('oi'), copy: vi.fn(), paste: vi.fn() };
    const mode = () => (document.getElementById('mode') as HTMLSelectElement).value;
    const run = vi.fn((t: string) => (t === 'ruim' ? { error: 'deu ruim' } : { out: `${mode()}:${t}\n`, note: 'nota' }));
    load(glz).converter(run);
    open(null);
    const out = () => document.getElementById('out')?.textContent;
    await vi.waitFor(() => expect(out()).toBe('a:oi\n'));
    expect((document.getElementById('input') as HTMLTextAreaElement).value).toBe('oi');
    expect(document.getElementById('note')?.textContent).toBe('nota');
    const sel = document.getElementById('mode') as HTMLSelectElement;
    sel.value = 'b';
    sel.dispatchEvent(new Event('change', { bubbles: true }));
    expect(out()).toBe('b:oi\n');
    (document.getElementById('paste') as HTMLButtonElement).click();
    expect(glz.paste).toHaveBeenLastCalledWith('b:oi');
    vi.useFakeTimers();
    const inp = document.getElementById('input') as HTMLTextAreaElement;
    inp.value = 'ruim';
    inp.dispatchEvent(new Event('input', { bubbles: true }));
    vi.advanceTimersByTime(199);
    expect(out()).toBe('b:oi\n');
    vi.advanceTimersByTime(1);
    expect(out()).toBe('');
    expect(document.getElementById('err')?.textContent).toBe('deu ruim');
    expect(document.getElementById('note')?.textContent).toBe('');
    (document.getElementById('copy') as HTMLButtonElement).click();
    expect(glz.copy).not.toHaveBeenCalled();
  });

  it('converter: onOpen recebe a seleção antes de converter', async () => {
    document.body.innerHTML = '<textarea id="input"></textarea><pre id="out"></pre><div id="err"></div>';
    let open: (d: unknown) => void = () => {};
    const glz = { on: (ev: string, fn: (d: unknown) => void) => { if (ev === 'open') open = fn; }, selection: () => Promise.resolve('sel') };
    let mode = 'a';
    load(glz).converter(() => ({ out: mode }), { onOpen: (t) => { mode = t; } });
    open(null);
    await vi.waitFor(() => expect(document.getElementById('out')?.textContent).toBe('sel'));
  });

  it('converter: exceção em run vira erro e limpa a saída', async () => {
    document.body.innerHTML = '<textarea id="input"></textarea><pre id="out"></pre><div id="err"></div><button id="copy"></button>';
    let open: (d: unknown) => void = () => {};
    const glz = { on: (ev: string, fn: (d: unknown) => void) => { if (ev === 'open') open = fn; }, selection: () => Promise.resolve('ok'), copy: vi.fn() };
    const c = load(glz).converter((t) => { if (t === 'boom') throw new RangeError('Invalid time value'); return { out: t }; });
    open(null);
    await vi.waitFor(() => expect(document.getElementById('out')?.textContent).toBe('ok'));
    (document.getElementById('input') as HTMLTextAreaElement).value = 'boom';
    c.update();
    expect(document.getElementById('out')?.textContent).toBe('');
    expect(document.getElementById('err')?.textContent).toBe('Invalid time value');
    (document.getElementById('copy') as HTMLButtonElement).click();
    expect(glz.copy).not.toHaveBeenCalled();
  });
});
