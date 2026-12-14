import { describe, expect, it } from 'vitest';
import { route } from './transport';

describe('route', () => {
  it('frame corrompido não derruba: avisa onBadFrame para o ack seguir', () => {
    const buf = new Uint8Array([0x46, 1, 0, 0, 0, 0, 3, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 9, 0]).buffer;
    let bad = 0;
    let frames = 0;
    route(buf, { onFrame: () => frames++, onBadFrame: () => bad++ });
    expect(frames).toBe(0);
    expect(bad).toBe(1);
  });
  it('controle JSON', () => {
    const buf = new TextEncoder().encode('C{"t":"bell"}').buffer;
    let t = '';
    route(buf as ArrayBuffer, { onControl: (c) => (t = c.t) });
    expect(t).toBe('bell');
  });
});
