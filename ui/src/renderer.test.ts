// @vitest-environment happy-dom
// Barras dos blocos acompanham a altura da linha (fonte nova).
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Renderer } from './renderer';

function fakeCtx() {
  return new Proxy({}, {
    get: (_t, k) => (k === 'measureText' ? () => ({ width: 8, fontBoundingBoxAscent: 10, fontBoundingBoxDescent: 3, actualBoundingBoxDescent: 2 }) : () => {}),
    set: () => true,
  });
}

describe('Renderer', () => {
  afterEach(() => vi.restoreAllMocks());

  it('fonte nova avisa as barras (a altura da linha mudou)', () => {
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(fakeCtx() as never);
    const r = new Renderer(document.createElement('canvas'), { family: 'mono', sizePx: 14, lineHeight: 1.2 });
    const onMarks = vi.fn();
    r.onMarks = onMarks;
    r.setFont({ family: 'mono', sizePx: 15, lineHeight: 1.2 });
    expect(onMarks).toHaveBeenCalled();
    r.destroy();
  });
});
