// @vitest-environment happy-dom
import { describe, expect, it, vi } from 'vitest';
import type { GfxDef } from './frame';
import { MediaLayer, type MediaVis, ytPlayChange } from './medialayer';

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
    expect(f.getAttribute('referrerpolicy')).toBe('no-referrer'); // a URL da janela tem o token mestre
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

describe('controles', () => {
  it('barra de áudio', () => {
    const { host, layer } = setup();
    layer.sync(vis([def(2, 'K#música boa.mp3', 1, 1), 0, 0]), 8, 16);
    const bar = host.querySelector('.inline-audio')!;
    for (const c of ['button.ia-play', 'span.ia-name', 'input.ia-seek', 'span.ia-time', 'input.ia-vol']) expect(bar.querySelector(c)).not.toBeNull();
    expect(bar.querySelector('.ia-name')!.textContent).toBe('música boa');
    const a = host.querySelector('audio')!;
    expect(a.getAttribute('src')).toBe('/inline/K/');
    const play = vi.spyOn(a, 'play').mockResolvedValue(undefined);
    (bar.querySelector('.ia-play') as HTMLButtonElement).click();
    expect(play).toHaveBeenCalled();
    Object.defineProperty(a, 'duration', { value: 200, configurable: true });
    a.currentTime = 65;
    a.dispatchEvent(new Event('timeupdate'));
    expect(bar.querySelector('.ia-time')!.textContent).toBe('1:05 / 3:20');
  });

  it('⇱ manda para a TV', () => {
    const { host, layer, sent } = setup();
    layer.sync(vis([def(1, 'K#v.mp4'), 0, 0]), 8, 16);
    const v = host.querySelector('video')!;
    v.currentTime = 30;
    const pause = vi.spyOn(v, 'pause');
    (host.querySelector('.inline-tv') as HTMLButtonElement).click();
    expect(sent).toContainEqual({ t: 'inline-tv', text: 'K', at: 30 });
    expect(pause).toHaveBeenCalled();
    expect(host.querySelector('.inline-msg')!.textContent).toContain('tocando na TV');
  });

  it('erro de formato com mpv', () => {
    const { host, layer, sent } = setup(true);
    layer.sync(vis([def(1, 'K#v.mkv'), 0, 0]), 8, 16);
    const v = host.querySelector('video')!;
    Object.defineProperty(v, 'error', { value: { code: 4 }, configurable: true });
    v.dispatchEvent(new Event('error'));
    const msg = host.querySelector('.inline-msg')!;
    expect(msg.textContent).toContain('não toca aqui');
    const b = [...msg.querySelectorAll('button')].find((x) => x.textContent === 'Abrir no mpv')!;
    b.click();
    expect(sent).toContainEqual({ t: 'inline-mpv', text: 'K' });
  });

  it('erro de formato sem mpv', () => {
    const { host, layer } = setup(false);
    layer.sync(vis([def(1, 'K#v.mkv'), 0, 0]), 8, 16);
    const v = host.querySelector('video')!;
    Object.defineProperty(v, 'error', { value: { code: 3 }, configurable: true });
    v.dispatchEvent(new Event('error'));
    expect(host.querySelector('.inline-msg')!.textContent).toContain('não toca aqui');
    expect(host.querySelector('.inline-msg button')).toBeNull();
  });
});

describe('nomes estranhos', () => {
  it('link de áudio com % inválido não quebra', () => {
    const { host, layer } = setup();
    expect(() => layer.sync(vis([def(2, 'url:http://h/100%.mp3', 1, 1), 0, 0]), 8, 16)).not.toThrow();
    expect(host.querySelector('.ia-name')!.textContent).toBe('100%');
  });
});

describe('estado do YouTube', () => {
  it('buffering não solta o "tocando agora"', () => {
    expect(ytPlayChange('playing')).toBe('start');
    expect(ytPlayChange('buffering')).toBeNull();
    expect(ytPlayChange('paused')).toBe('stop');
    expect(ytPlayChange('ended')).toBe('stop');
  });
});
