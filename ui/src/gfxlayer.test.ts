// @vitest-environment happy-dom
import { describe, expect, it } from 'vitest';
import type { DecodedFrame, FrameLine, GfxDef, GfxRef } from './frame';
import { GfxLayer } from './gfxlayer';

function line(y: number, gfx: GfxRef[]): FrameLine {
  const z = new Uint32Array(0);
  return { y, ch: z, fg: z, bg: z, ul: z, attr: new Uint16Array(0), link: new Uint16Array(0), selected: new Uint8Array(0),
    clusters: new Map(), mark: 0, exit: 0, folded: 0, gfx };
}
function frame(lines: FrameLine[], gfxDefs: GfxDef[] = []): DecodedFrame {
  return { pane: 1, seq: 1, cols: 20, rows: 6, cx: 0, cy: 0, cursor: { visible: true, blink: false, style: 0 }, reverse: false,
    marks: false, viewport: 0, sblen: 0, lines, gfxDefs };
}
const def = (z = 0, offx = 0, offy = 0, stretch = false): GfxDef => ({ id: 1, key: 'K', cols: 4, rows: 3, offx, offy, z, stretch, kind: 0 });
const ref = (row: number): GfxRef => ({ id: 1, row, x: 2, c0: 0, n: 4 });

function setup() {
  const host = document.createElement('div');
  const layer = new GfxLayer(host, (k) => `gfx/${k}`);
  layer.layout(8, 16);
  return { host, layer };
}

describe('GfxLayer', () => {
  it('faixa por ref', () => {
    const { host, layer } = setup();
    layer.apply(frame([line(1, [ref(0)]), line(2, [ref(1)]), line(3, [ref(2)])], [def()]));
    const strips = [...host.querySelectorAll<HTMLElement>('.gfx-strip')];
    expect(strips.length).toBe(3);
    const s = strips.find((e) => e.style.top === '32px')!;
    expect([s.style.left, s.style.width, s.style.height]).toEqual(['16px', '32px', '16px']);
    const img = s.querySelector('img')!;
    expect(img.getAttribute('src')).toBe('gfx/K');
    expect([img.style.width, img.style.height, img.style.left, img.style.top]).toEqual(['32px', '48px', '0px', '-16px']);
    expect(img.style.objectFit).toBe('contain'); // sem distorcer ao arredondar para células
  });

  it('stretch preenche a caixa', () => {
    const { host, layer } = setup();
    layer.apply(frame([line(0, [ref(0)])], [def(0, 0, 0, true)]));
    expect(host.querySelector<HTMLElement>('.gfx-strip img')!.style.objectFit).toBe('fill');
  });

  it('definição sem faixa sai (o Go reenvia com a linha)', () => {
    const { host, layer } = setup();
    layer.apply(frame([line(0, [ref(0)])], [def()]));
    layer.apply(frame([line(0, [])]));
    layer.apply(frame([line(0, [ref(0)])]));
    expect(host.querySelectorAll('.gfx-strip').length).toBe(0);
  });

  it('offx/offy deslocam o img', () => {
    const { host, layer } = setup();
    layer.apply(frame([line(0, [{ id: 1, row: 0, x: 0, c0: 1, n: 3 }])], [def(0, 3, 2)]));
    const img = host.querySelector<HTMLElement>('.gfx-strip img')!;
    expect([img.style.left, img.style.top]).toEqual(['-5px', '2px']);
    expect([img.style.width, img.style.height]).toEqual(['29px', '46px']); // a borda não sai da caixa
  });

  it('linha sem gfx apaga as faixas da linha', () => {
    const { host, layer } = setup();
    layer.apply(frame([line(1, [ref(0)]), line(2, [ref(1)])], [def()]));
    layer.apply(frame([line(1, [])]));
    expect(host.querySelectorAll('.gfx-strip').length).toBe(1);
  });

  it('z<0 vai para a camada de trás', () => {
    const { host, layer } = setup();
    expect(layer.hasBehind()).toBe(false);
    layer.apply(frame([line(0, [ref(0)])], [def(-1)]));
    expect(host.querySelector('.gfx-back .gfx-strip')).not.toBeNull();
    expect(host.querySelector('.gfx-front .gfx-strip')).toBeNull();
    expect(layer.hasBehind()).toBe(true);
    layer.apply(frame([line(0, [])]));
    expect(layer.hasBehind()).toBe(false);
  });

  it('img com erro mostra imagem descartada', () => {
    const { host, layer } = setup();
    layer.apply(frame([line(0, [ref(0)])], [def()]));
    const img = host.querySelector('img')!;
    img.dispatchEvent(new Event('error'));
    const s = host.querySelector<HTMLElement>('.gfx-strip')!;
    expect(s.classList.contains('gfx-gone')).toBe(true);
    expect(s.textContent).toContain('imagem descartada');
  });

  it('layout reposiciona', () => {
    const { host, layer } = setup();
    layer.apply(frame([line(1, [ref(0)])], [def()]));
    layer.layout(10, 20);
    const s = host.querySelector<HTMLElement>('.gfx-strip')!;
    expect([s.style.left, s.style.top, s.style.width]).toEqual(['20px', '20px', '40px']);
  });

  it('linhas além do tamanho novo somem', () => {
    const { host, layer } = setup();
    layer.apply(frame([line(5, [ref(0)])], [def()]));
    const f = frame([]);
    f.rows = 3;
    layer.apply(f);
    expect(host.querySelectorAll('.gfx-strip').length).toBe(0);
  });
});

describe('GfxLayer com mídia', () => {
  it('ref de vídeo não vira faixa e vai para a camada de mídia', () => {
    const host = document.createElement('div');
    const layer = new GfxLayer(host, (k) => `gfx/${k}`, { send: () => {}, mpv: () => false });
    layer.layout(8, 16);
    const d: GfxDef = { id: 1, key: 'V', cols: 4, rows: 2, offx: 0, offy: 0, z: 0, stretch: false, kind: 1 };
    layer.apply(frame([line(1, [{ id: 1, row: 0, x: 0, c0: 0, n: 4 }]), line(2, [{ id: 1, row: 1, x: 0, c0: 0, n: 4 }])], [d]));
    expect(host.querySelectorAll('.gfx-strip').length).toBe(0);
    expect(host.querySelectorAll('.inline-media video').length).toBe(1);
  });
});
