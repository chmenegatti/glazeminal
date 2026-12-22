// @vitest-environment happy-dom
// Barras dos blocos acompanham a altura da linha (fonte nova).
import { afterEach, describe, expect, it, vi } from 'vitest';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { decodeFrame, type FrameLine } from './frame';
import { Renderer } from './renderer';

function fakeCtx() {
  return new Proxy({}, {
    get: (_t, k) => (k === 'measureText' ? () => ({ width: 8, fontBoundingBoxAscent: 10, fontBoundingBoxDescent: 3, actualBoundingBoxDescent: 2 }) : () => {}),
    set: () => true,
  });
}

describe('Renderer', () => {
  afterEach(() => { vi.restoreAllMocks(); vi.unstubAllGlobals(); });

  it('fonte nova avisa as barras (a altura da linha mudou)', () => {
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(fakeCtx() as never);
    const r = new Renderer(document.createElement('canvas'), { family: 'mono', sizePx: 14, lineHeight: 1.2 });
    const onMarks = vi.fn();
    r.onMarks = onMarks;
    r.setFont({ family: 'mono', sizePx: 15, lineHeight: 1.2 });
    expect(onMarks).toHaveBeenCalled();
    r.destroy();
  });

  it('linhas recolhidas por linha e aviso quando mudam', () => {
    vi.stubGlobal('requestAnimationFrame', () => 0); // sem desenho: só o estado
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(fakeCtx() as never);
    const bin = readFileSync(resolve(process.cwd(), '../internal/bridge/testdata/frame_v5.bin')) // happy-dom: import.meta.url não é file:;
    const buf = bin.buffer.slice(bin.byteOffset, bin.byteOffset + bin.byteLength);
    const r = new Renderer(document.createElement('canvas'), { family: 'mono', sizePx: 14, lineHeight: 1.2 });
    r.apply(decodeFrame(buf));
    expect(r.folded[1]).toBe(70000);
    const onMarks = vi.fn();
    r.onMarks = onMarks;
    const f = decodeFrame(buf);
    f.lines[0].folded = 5; // mesma marca, outra contagem
    r.apply(f);
    expect(r.folded[1]).toBe(5);
    expect(onMarks).toHaveBeenCalled();
    r.destroy();
  });

  it('nomes de mídia da linha; desligados na tela alternativa', () => {
    vi.stubGlobal('requestAnimationFrame', () => 0);
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(fakeCtx() as never);
    const cols = 12, text = 'ver foto.png';
    const line: FrameLine = {
      y: 0, ch: Uint32Array.from([...text].map((c) => c.codePointAt(0)!)), fg: new Uint32Array(cols), bg: new Uint32Array(cols),
      ul: new Uint32Array(cols), attr: new Uint16Array(cols), link: new Uint16Array(cols), selected: new Uint8Array(cols),
      clusters: new Map(), mark: 0, exit: 0, folded: 0,
    };
    const r = new Renderer(document.createElement('canvas'), { family: 'mono', sizePx: 14, lineHeight: 1.2 });
    r.apply({ pane: 1, seq: 1, cols, rows: 1, cx: 0, cy: 0, cursor: { visible: true, blink: false, style: 0 }, reverse: false,
      marks: false, viewport: 0, sblen: 0, lines: [line] });
    expect(r.mediaLinks()).toBe(true);
    expect(r.mediaSpansOf(0)).toEqual([{ start: 4, end: 12 }]);
    r.setMediaLinks(false);
    expect(r.mediaLinks()).toBe(false);
    expect(r.mediaSpansOf(0)).toEqual([]);
    r.destroy();
  });

  it('trechos de plugin até chegar frame com linhas novas', () => {
    vi.stubGlobal('requestAnimationFrame', () => 0);
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(fakeCtx() as never);
    const cols = 8;
    const line = (): FrameLine => ({
      y: 0, ch: Uint32Array.from([...'ver TK-1'].map((c) => c.codePointAt(0)!)), fg: new Uint32Array(cols), bg: new Uint32Array(cols),
      ul: new Uint32Array(cols), attr: new Uint16Array(cols), link: new Uint16Array(cols), selected: new Uint8Array(cols),
      clusters: new Map(), mark: 0, exit: 0, folded: 0,
    });
    const frame = (lines: FrameLine[]) => ({ pane: 1, seq: 1, cols, rows: 1, cx: 0, cy: 0, cursor: { visible: true, blink: false, style: 0 as const },
      reverse: false, marks: false, viewport: 0, sblen: 0, lines });
    const r = new Renderer(document.createElement('canvas'), { family: 'mono', sizePx: 14, lineHeight: 1.2 });
    r.apply(frame([line()]));
    r.setPluginLinks([{ row: 0, col: 4, len: 4 }]);
    expect(r.pluginSpanAt(0, 5)).toEqual({ start: 4, end: 8 });
    expect(r.pluginSpanAt(0, 2)).toBeNull();
    r.apply(frame([])); // só cursor: os trechos continuam
    expect(r.pluginSpanAt(0, 5)).not.toBeNull();
    r.apply(frame([line()]));
    expect(r.pluginSpanAt(0, 5)).toBeNull();
    r.destroy();
  });
});

describe('Renderer: fundo padrão transparente', () => {
  afterEach(() => { vi.restoreAllMocks(); vi.unstubAllGlobals(); });

  it('com transparentDefault, célula de fundo padrão é apagada (clearRect)', () => {
    vi.stubGlobal('requestAnimationFrame', (cb: () => void) => { cb(); return 0; });
    const calls: string[] = [];
    const ctx = new Proxy({}, {
      get: (_t, k) => (k === 'measureText' ? () => ({ width: 8, fontBoundingBoxAscent: 10, fontBoundingBoxDescent: 3, actualBoundingBoxDescent: 2 })
        : (...a: unknown[]) => { if (k === 'clearRect') calls.push(`clear ${a.join(',')}`); }),
      set: () => true,
    });
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(ctx as never);
    const cols = 2;
    const l: FrameLine = { y: 0, ch: new Uint32Array(cols), fg: new Uint32Array(cols), bg: Uint32Array.from([0, 0x02ff0000]),
      ul: new Uint32Array(cols), attr: new Uint16Array(cols), link: new Uint16Array(cols), selected: new Uint8Array(cols),
      clusters: new Map(), mark: 0, exit: 0, folded: 0 };
    const r = new Renderer(document.createElement('canvas'), { family: 'mono', sizePx: 14, lineHeight: 1.2 });
    r.transparentDefault = true;
    r.apply({ pane: 1, seq: 1, cols, rows: 1, cx: 0, cy: 0, cursor: { visible: false, blink: false, style: 0 }, reverse: false,
      marks: false, viewport: 0, sblen: 0, lines: [l] });
    expect(calls.some((c) => c.startsWith('clear 0,0,'))).toBe(true);
    r.destroy();
  });
});
