// @vitest-environment happy-dom
// painel do plugin jq (plugins/jq/panel): colorir a saída, comando, histórico e o painel
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { afterEach, describe, expect, it, vi } from 'vitest';

type Tok = { t: string; s: string };
type JQ = {
  tokens(text: string): Tok[];
  shellQuote(s: string): string;
  command(filter: string, o: { raw: boolean; compact: boolean; slurp: boolean }): string;
  pushHistory(list: string[], f: string): string[];
};
const dir = resolve(__dirname, '../../plugins/jq/panel');
const L = new Function(readFileSync(resolve(dir, 'jqview.js'), 'utf8') + '\nreturn GlzJq;')() as JQ;

describe('jq: jqview.js', () => {
  it('tokens: chave, texto, número, literais e null', () => {
    expect(L.tokens('{"a": "b:c", "n": -1.5e3, "t": true, "z": null}').filter((x) => x.t !== 'ws' && x.t !== 'punct'))
      .toEqual([{ t: 'key', s: '"a"' }, { t: 'str', s: '"b:c"' }, { t: 'key', s: '"n"' }, { t: 'num', s: '-1.5e3' },
        { t: 'key', s: '"t"' }, { t: 'lit', s: 'true' }, { t: 'key', s: '"z"' }, { t: 'null', s: 'null' }]);
    expect(L.tokens('"a\\"b"')).toEqual([{ t: 'str', s: '"a\\"b"' }]);
    expect(L.tokens('texto cru')).toEqual([{ t: 'plain', s: 'texto cru' }]);
    expect(L.tokens('{\n  "k" : 1\n}').map((x) => x.s).join('')).toBe('{\n  "k" : 1\n}'); // nada se perde
    expect(L.tokens('{\n  "k" : 1\n}').find((x) => x.s === '"k"')?.t).toBe('key');
  });

  it('comando jq equivalente', () => {
    expect(L.shellQuote("a'b")).toBe("'a'\\''b'");
    expect(L.command('.x', { raw: true, compact: false, slurp: true })).toBe("jq -r -s '.x'");
    expect(L.command('.', { raw: false, compact: true, slurp: false })).toBe("jq -c '.'");
  });

  it('histórico sem repetir, mais recente na frente, até 20', () => {
    expect(L.pushHistory(['.a', '.b'], '.b')).toEqual(['.b', '.a']);
    expect(L.pushHistory(['.a'], '  ')).toEqual(['.a']);
    const many = Array.from({ length: 25 }, (_, i) => `.${i}`);
    expect(L.pushHistory(many, '.x')).toHaveLength(20);
  });
});

describe('jq: panel.js', () => {
  afterEach(() => vi.useRealTimers());

  function boot(sel = '{"a":1}', reply: object = { ok: true, out: '1\n' }) {
    const html = readFileSync(resolve(dir, 'index.html'), 'utf8');
    document.body.innerHTML = html.slice(html.indexOf('<body>') + 6, html.indexOf('<script src="panel.js">'));
    const on: Record<string, (d: unknown) => void> = {};
    const store: Record<string, unknown> = {};
    const glz = {
      on: (ev: string, fn: (d: unknown) => void) => { on[ev] = fn; },
      selection: vi.fn(() => Promise.resolve(sel)),
      call: vi.fn(() => Promise.resolve(JSON.stringify(reply))),
      storage: {
        get: vi.fn((k: string) => Promise.resolve(store[k] ?? null)),
        set: vi.fn((k: string, v: unknown) => { store[k] = v; return Promise.resolve(null); }),
      },
      copy: vi.fn(() => Promise.resolve(null)), paste: vi.fn(() => Promise.resolve(null)), toast: vi.fn(() => Promise.resolve(null)),
    };
    const kit = new Function('glz', readFileSync(resolve(dir, '../../_kit/kit.js'), 'utf8') + '\nreturn GlzKit;')(glz);
    new Function('glz', 'GlzKit', 'GlzJq', readFileSync(resolve(dir, 'panel.js'), 'utf8'))(glz, kit, L);
    return { on, glz, store };
  }
  const $ = <T extends HTMLElement>(id: string) => document.getElementById(id) as T;
  const flush = () => new Promise((r) => setTimeout(r, 0));

  it('abre com a seleção, roda o filtro digitado depois de 300 ms e colore a saída', async () => {
    const { on, glz } = boot('{"a":1}', { ok: true, out: '{\n  "a": 1\n}\n' });
    on.open(null);
    await vi.waitFor(() => expect($<HTMLTextAreaElement>('input').value).toBe('{"a":1}'));
    vi.useFakeTimers();
    glz.call.mockClear();
    const f = $<HTMLInputElement>('filter');
    f.value = '.a';
    f.dispatchEvent(new Event('input', { bubbles: true }));
    vi.advanceTimersByTime(299);
    expect(glz.call).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1);
    expect(glz.call).toHaveBeenCalledTimes(1);
    expect(glz.call).toHaveBeenCalledWith('run', { filter: '.a', input: '{"a":1}', slurp: false, raw: false, compact: false });
    vi.useRealTimers();
    await vi.waitFor(() => expect($('out').querySelector('.key')?.textContent).toBe('"a"'));
  });

  it('erro aparece e a saída anterior fica', async () => {
    const { on, glz } = boot('1', { ok: true, out: '1\n' });
    on.open(null);
    await vi.waitFor(() => expect($('out').textContent).toBe('1\n'));
    glz.call.mockImplementation(() => Promise.resolve(JSON.stringify({ ok: false, error: 'filtro: x' })));
    const f = $<HTMLInputElement>('filter');
    f.value = '.[';
    f.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    await vi.waitFor(() => expect($('err').textContent).toBe('filtro: x'));
    expect($('out').textContent).toBe('1\n');
  });

  it('Enter grava o histórico; ↑ volta ao filtro anterior', async () => {
    const { on, glz, store } = boot();
    on.open(null);
    const f = $<HTMLInputElement>('filter');
    for (const v of ['.a', '.b']) {
      f.value = v;
      f.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
      await flush();
    }
    expect(store.history).toEqual(['.b', '.a']);
    expect(glz.storage.set).toHaveBeenLastCalledWith('history', ['.b', '.a']);
    f.value = '';
    f.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowUp', bubbles: true }));
    expect(f.value).toBe('.b');
    f.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowUp', bubbles: true }));
    expect(f.value).toBe('.a');
  });

  it('opções e botões: -r muda a chamada; copiar, colar e copiar comando', async () => {
    const { on, glz } = boot('{"s":"x"}', { ok: true, out: 'x\n', truncated: true });
    on.open(null);
    await flush();
    $<HTMLInputElement>('raw').click();
    await vi.waitFor(() => expect(glz.call).toHaveBeenLastCalledWith('run', expect.objectContaining({ raw: true })));
    await vi.waitFor(() => expect($('note').textContent).toMatch(/cortada/));
    $<HTMLButtonElement>('copy').click();
    expect(glz.copy).toHaveBeenLastCalledWith('x\n');
    $<HTMLButtonElement>('paste').click();
    expect(glz.paste).toHaveBeenLastCalledWith('x');
    $<HTMLInputElement>('filter').value = '.s';
    $<HTMLButtonElement>('cmd').click();
    expect(glz.copy).toHaveBeenLastCalledWith("jq -r '.s'");
  });
});
