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
});
