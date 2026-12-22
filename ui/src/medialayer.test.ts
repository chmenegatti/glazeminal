// @vitest-environment happy-dom
import { describe, expect, it, vi } from 'vitest';
import type { GfxDef } from './frame';
import { MediaLayer, type MediaVis } from './medialayer';

const def = (kind: number, key = 'K', id = 1, rows = 4): GfxDef =>
  ({ id, key, cols: 10, rows, offx: 0, offy: 0, z: 0, stretch: false, kind });

function vis(...items: [GfxDef, number, number][]): Map<number, MediaVis> {
  return new Map(items.map(([d, y, row]) => [d.id, { def: d, y, row }]));
}

function setup(mpv = false) {
  const host = document.createElement('div');
  document.body.append(host);
  const sent: object[] = [];
  const layer = new MediaLayer(host, { send: (m) => sent.push(m), mpv: () => mpv });
  return { host, layer, sent };
}

describe('MediaLayer', () => {
  it('cria um <video> por posição e reposiciona', () => {
    const { host, layer } = setup();
    const d = def(1);
    layer.sync(vis([d, 3, 1]), 8, 16);
    const v = host.querySelector('video')!;
    expect(v).not.toBeNull();
    expect(v.getAttribute('src')).toBe('/inline/K/');
    const box = v.closest<HTMLElement>('.inline-media')!;
    expect([box.style.top, box.style.left, box.style.width, box.style.height]).toEqual(['32px', '0px', '80px', '64px']);
    layer.sync(vis([d, 2, 1]), 8, 16);
    expect(host.querySelector('video')).toBe(v);
    expect(box.style.top).toBe('16px');
    expect(host.querySelectorAll('.inline-media').length).toBe(1);
  });

  it('link direto vai no src', () => {
    const { host, layer } = setup();
    layer.sync(vis([def(1, 'url:https://ex.com/a.mp4'), 0, 0]), 8, 16);
    expect(host.querySelector('video')!.getAttribute('src')).toBe('https://ex.com/a.mp4');
  });

  it('fora da tela pausa e volta o mesmo elemento', () => {
    const { host, layer } = setup();
    const d = def(1);
    layer.sync(vis([d, 0, 0]), 8, 16);
    const v = host.querySelector('video')!;
    const pause = vi.spyOn(v, 'pause');
    layer.sync(vis(), 8, 16);
    expect(pause).toHaveBeenCalled();
    expect(v.isConnected).toBe(false);
    layer.sync(vis([d, 1, 0]), 8, 16);
    expect(host.querySelector('video')).toBe(v);
  });

  it('guarda no máximo 16 destacados', () => {
    const { host, layer } = setup();
    const defs = Array.from({ length: 18 }, (_, i) => def(1, `K${i}`, i + 1));
    const els = defs.map((d) => { layer.sync(vis([d, 0, 0]), 8, 16); return host.querySelector('video')!; });
    layer.sync(vis(), 8, 16);
    layer.sync(vis([defs[0], 0, 0]), 8, 16);
    expect(host.querySelector('video')).not.toBe(els[0]); // o mais antigo foi descartado
    layer.sync(vis([defs[17], 0, 0]), 8, 16);
    expect(host.querySelector('video')).toBe(els[17]);
  });

  it('clear pausa tudo', () => {
    const { host, layer } = setup();
    const a = def(1, 'A', 1), b = def(1, 'B', 2);
    layer.sync(vis([a, 0, 0]), 8, 16);
    const va = host.querySelector('video')!;
    layer.sync(vis([b, 0, 0]), 8, 16);
    const vb = host.querySelector('video')!;
    const pa = vi.spyOn(va, 'pause'), pb = vi.spyOn(vb, 'pause');
    layer.clear();
    expect(pa).toHaveBeenCalled();
    expect(pb).toHaveBeenCalled();
    expect(host.querySelectorAll('.inline-media').length).toBe(0);
  });

  it('um por vez entre camadas', () => {
    const one = setup(), two = setup();
    one.layer.sync(vis([def(1, 'A'), 0, 0]), 8, 16);
    two.layer.sync(vis([def(1, 'B'), 0, 0]), 8, 16);
    const va = one.host.querySelector('video')!, vb = two.host.querySelector('video')!;
    const pa = vi.spyOn(va, 'pause');
    va.dispatchEvent(new Event('play'));
    expect(one.sent).toEqual([{ t: 'inline-play' }]);
    vb.dispatchEvent(new Event('play'));
    expect(pa).toHaveBeenCalled();
    expect(two.sent).toEqual([{ t: 'inline-play' }]);
  });

  it('html vira iframe sandbox', () => {
    const { host, layer } = setup();
    layer.sync(vis([def(3), 0, 0]), 8, 16);
    const f = host.querySelector('iframe')!;
    expect(f.getAttribute('sandbox')).toBe('allow-scripts');
    expect(f.getAttribute('src')).toBe('/inline/K/');
  });

  it('youtube', () => {
    const { host, layer } = setup();
    layer.sync(vis([def(1, 'yt:dQw4w9WgXcQ:42'), 0, 0]), 8, 16);
    const src = host.querySelector('iframe')!.getAttribute('src')!;
    expect(src).toContain('youtube-nocookie.com/embed/dQw4w9WgXcQ');
    expect(src).toContain('start=42');
  });
});
