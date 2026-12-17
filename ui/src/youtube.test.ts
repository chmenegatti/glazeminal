// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { YouTubeFrame, type YTEvent } from './youtube';

const YT = 'https://www.youtube-nocookie.com';
let box: HTMLElement;
let got: YTEvent[];
let f: YouTubeFrame;
const from = (data: unknown, origin = YT, source: unknown = f.iframe!.contentWindow) =>
  window.dispatchEvent(new MessageEvent('message', { data: JSON.stringify(data), origin, source: source as Window }));

beforeEach(() => {
  box = document.createElement('div');
  document.body.append(box);
  got = [];
  f = new YouTubeFrame(box, (e) => got.push(e));
});
// o happy-dom não carrega iframes: uma janela de mentira faz o papel do player
const frameWin = () => {
  const win = { postMessage: vi.fn() };
  Object.defineProperty(f.iframe!, 'contentWindow', { value: win, configurable: true });
  return win;
};
afterEach(() => { f.destroy(); document.body.innerHTML = ''; });

describe('YouTubeFrame', () => {
  it('monta o iframe com o endereço oficial', () => {
    f.load('aqz-KE-bpKQ', 90);
    const i = box.querySelector('iframe')!;
    expect(i.src).toBe(`${YT}/embed/aqz-KE-bpKQ?enablejsapi=1&playsinline=1&rel=0&start=90&origin=${encodeURIComponent(location.origin)}`);
    expect(i.getAttribute('allow')).toBe('autoplay; encrypted-media');
  });

  it('comandos vão ao player só para a origem do YouTube', () => {
    f.load('aqz-KE-bpKQ', 0);
    const post = frameWin().postMessage;
    f.play(); // antes do player ficar pronto: guardado
    expect(post).not.toHaveBeenCalledWith('{"event":"command","func":"playVideo","args":[]}', YT);
    from({ event: 'onReady', info: null });
    f.setVolume(0.5);
    f.pause();
    f.stop();
    expect(post).toHaveBeenCalledWith('{"event":"command","func":"playVideo","args":[]}', YT);
    expect(post).toHaveBeenCalledWith('{"event":"command","func":"setVolume","args":[50]}', YT);
    expect(post).toHaveBeenCalledWith('{"event":"command","func":"unMute","args":[]}', YT); // o mudo do YouTube fica guardado
    expect(post).toHaveBeenCalledWith('{"event":"command","func":"pauseVideo","args":[]}', YT);
    expect(post).toHaveBeenCalledWith('{"event":"command","func":"stopVideo","args":[]}', YT);
  });

  it('lê estado, tempo, título e erro', () => {
    f.load('aqz-KE-bpKQ', 0);
    frameWin();
    from({ event: 'infoDelivery', info: { playerState: 1, currentTime: 3, duration: 60, videoData: { title: 'Big Buck' } } });
    from({ event: 'onStateChange', info: 2 });
    from({ event: 'onStateChange', info: 0 });
    from({ event: 'onError', info: 150 });
    expect(got).toContainEqual({ type: 'state', state: 'playing' });
    expect(got).toContainEqual({ type: 'time', time: 3, duration: 60 });
    expect(got).toContainEqual({ type: 'title', title: 'Big Buck' });
    expect(got).toContainEqual({ type: 'state', state: 'paused' });
    expect(got).toContainEqual({ type: 'state', state: 'ended' });
    expect(got).toContainEqual({ type: 'error', code: 150 });
  });

  it('entrega parcial guarda a duração', () => {
    f.load('aqz-KE-bpKQ', 0);
    frameWin();
    from({ event: 'initialDelivery', info: { currentTime: 1, duration: 60 } });
    from({ event: 'infoDelivery', info: { currentTime: 2 } });
    expect(got.at(-1)).toEqual({ type: 'time', time: 2, duration: 60 });
  });

  it('ignora outra origem e outro frame', () => {
    f.load('aqz-KE-bpKQ', 0);
    frameWin();
    from({ event: 'infoDelivery', info: { videoData: { title: 'Falso' } } }, 'https://evil.com');
    from({ event: 'infoDelivery', info: { videoData: { title: 'Falso' } } }, YT, window);
    from('lixo');
    expect(got).toEqual([]);
  });

  it('destroy tira o iframe e para de ouvir', () => {
    f.load('aqz-KE-bpKQ', 0);
    const win = frameWin();
    f.destroy();
    expect(box.querySelector('iframe')).toBeNull();
    window.dispatchEvent(new MessageEvent('message', { data: JSON.stringify({ event: 'onError', info: 150 }), origin: YT, source: win as unknown as Window }));
    expect(got).toEqual([]);
  });
});
