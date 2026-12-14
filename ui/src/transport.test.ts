import { describe, expect, it } from 'vitest';
import { route } from './transport';

describe('route', () => {
  it('frame corrompido não derruba: avisa onBadFrame para o ack seguir', () => {
    const b = new Uint8Array(30); // v2 válido no cabeçalho, mas declara 9 linhas que não vêm
    b[0] = 0x46; b[1] = 2; b[2] = 5; b[10] = 3; b[12] = 2; b[28] = 9;
    const buf = b.buffer;
    let bad = 0;
    let frames = 0;
    let pane = -1;
    route(buf, { onFrame: () => frames++, onBadFrame: (_e, p) => { bad++; pane = p; } });
    expect(frames).toBe(0);
    expect(bad).toBe(1);
    expect(pane).toBe(5); // o ack precisa ir para o painel certo
  });
  it('controle JSON', () => {
    const buf = new TextEncoder().encode('C{"t":"bell"}').buffer;
    let t = '';
    route(buf as ArrayBuffer, { onControl: (c) => (t = c.t) });
    expect(t).toBe('bell');
  });
});
