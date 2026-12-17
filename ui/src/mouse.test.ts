// @vitest-environment happy-dom
// Clique simples num nome de mídia: abre o que estava na linha ao apertar.
import { describe, expect, it, vi } from 'vitest';
import { attachMouse, type Keyboard, type PaneView } from './input';
import type { Renderer } from './renderer';

describe('clique simples em nome de mídia', () => {
  it('manda o texto da linha do mousedown, mesmo se a linha andou até o mouseup', () => {
    let row = 'a.png  b.png';
    const r = {
      cols: 20, rows: 2, cellSize: () => ({ w: 10, h: 10 }), linkAt: () => 0, rowText: () => row,
      mediaLinks: () => true, setHoverLink: () => {}, setHoverSpan: () => {},
    } as unknown as Renderer;
    const canvas = document.createElement('canvas');
    document.body.appendChild(canvas);
    const v: PaneView = { pane: 7, canvas, renderer: r, modes: { mouse: false } };
    const send = vi.fn();
    const kb = { focus: () => {}, guard: { middleClick: () => {} }, pasteClipboard: async () => {} } as unknown as Keyboard;
    const off = attachMouse(v, { send, focused: () => v, setFontSize: () => {} }, kb);
    canvas.dispatchEvent(new MouseEvent('mousedown', { button: 0, detail: 1, clientX: 15, clientY: 5, bubbles: true }));
    row = 'https://outro.dev/x';
    window.dispatchEvent(new MouseEvent('mouseup', { button: 0, clientX: 15, clientY: 5 }));
    const open = send.mock.calls.map((c) => c[0]).find((m) => m.t === 'open-at');
    expect(open).toMatchObject({ pane: 7, text: 'a.png  b.png', sel: { col: 1, row: 0 } });
    off();
  });
});
