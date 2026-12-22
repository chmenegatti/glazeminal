// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { PlayerWidget, type PlayerState } from './player';

const st = (o: Partial<PlayerState> = {}): PlayerState => ({
  t: 'player', visible: true, focusSearch: false, query: '', source: 'radio', status: 'playing', error: '',
  play: 0, url: '', analyse: true, title: 'Rádio Jazz', sub: '', live: true,
  station: { uuid: 'a', name: 'Rádio Jazz', country: 'Brasil', countryCode: 'BR', codec: 'AAC', bitrate: 128, favicon: '', tags: [], hls: false, fav: false },
  tracks: [], index: 0, results: [], searching: false, searchError: '', favorites: [],
  ui: { volume: 0.8, x: null, y: null, collapsed: false, drawer: false, shuffle: false, repeat: 'off' },
  ...o,
});
const R = (uuid: string, name: string, fav = false) => ({ uuid, name, country: 'Brasil', countryCode: 'BR', codec: 'MP3', bitrate: 96, favicon: '', tags: [], hls: false, fav });

let sent: Record<string, unknown>[];
let focusTerm: number;
let w: PlayerWidget;
let play: ReturnType<typeof vi.fn>;
let pause: ReturnType<typeof vi.fn>;
const $ = <T extends Element = HTMLElement>(s: string) => document.querySelector(s) as T;
const click = (s: string) => $(s).dispatchEvent(new MouseEvent('click', { bubbles: true }));
const key = (k: string) => w.key(new KeyboardEvent('keydown', { key: k }));
const audio = () => $('.player audio') as HTMLAudioElement;

beforeEach(() => {
  play = vi.fn(() => Promise.resolve());
  pause = vi.fn();
  HTMLMediaElement.prototype.play = play as never;
  HTMLMediaElement.prototype.pause = pause as never;
  sent = []; focusTerm = 0;
  w = new PlayerWidget((m) => sent.push(m as Record<string, unknown>), () => focusTerm++);
});
afterEach(() => { w.destroy(); document.body.innerHTML = ''; });

describe('PlayerWidget', () => {
  it('mostra o visor', () => {
    w.update(st());
    expect($('.pl-title').textContent).toContain('Rádio Jazz');
    expect($('.pl-time').textContent).toContain('AO VIVO');
    expect($('.pl-meta').textContent).toContain('AAC');
    expect($('.pl-meta').textContent).toContain('128');
    expect($('.pl-grip').textContent).toContain('GLAZEMINAL FM');
    w.update(st({ visible: false }));
    expect($('.player').hidden).toBe(true);
  });

  it('toca quando play muda e para quando parado', () => {
    w.update(st({ play: 1, url: 'radio/x', status: 'loading' }));
    expect(audio().src).toMatch(/radio\/x$/);
    expect(play).toHaveBeenCalledTimes(1);
    w.update(st({ play: 1, url: 'radio/x', status: 'playing' }));
    expect(play).toHaveBeenCalledTimes(1);
    w.update(st({ play: 1, url: 'radio/x', status: 'stopped' }));
    expect(pause).toHaveBeenCalled();
    expect(audio().getAttribute('src')).toBeNull();
  });

  it('página recarregada parada não toca sozinha', () => {
    w.update(st({ play: 5, url: 'radio/x', status: 'stopped' }));
    expect(play).not.toHaveBeenCalled();
  });

  it('botões', () => {
    w.update(st({ play: 1, url: 'radio/x', status: 'loading' }));
    click('.pl-ctrl [data-act=next]');
    click('.pl-ctrl [data-act=prev]');
    click('.pl-ctrl [data-act=stop]');
    expect(sent).toContainEqual({ t: 'player-next' });
    expect(sent).toContainEqual({ t: 'player-prev' });
    expect(sent).toContainEqual({ t: 'player-stop' });
    click('.pl-ctrl [data-act=pause]');
    expect(pause).toHaveBeenCalled();
  });

  it('▶ com o player parado pede ao Go para tocar de novo', () => {
    w.update(st({ status: 'stopped' }));
    click('.pl-ctrl [data-act=play]');
    expect(sent).toContainEqual({ t: 'player-play', text: 'a' });
    w.update(st({ source: 'folder', station: null, status: 'stopped', tracks: [{ name: 'a' }, { name: 'b' }], index: 1 }));
    click('.pl-ctrl [data-act=play]');
    expect(sent).toContainEqual({ t: 'player-track', n: 1 });
  });

  it('eventos do áudio', () => {
    w.update(st({ play: 1, url: 'radio/x', status: 'loading' }));
    for (const [ev, text] of [['playing', 'playing'], ['ended', 'ended'], ['error', 'error']]) {
      audio().dispatchEvent(new Event(ev));
      expect(sent.some((m) => m.t === 'player-status' && m.text === text)).toBe(true);
    }
  });

  it('gaveta: busca, tocar, favoritar, faixas e mensagens', () => {
    w.update(st());
    click('[data-act=list]');
    expect(sent).toContainEqual({ t: 'player-ui', player: { drawer: true } });
    expect($('.pl-drawer').hidden).toBe(false);
    const input = $('.pl-search') as HTMLInputElement;
    input.value = 'jazz';
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    expect(sent).toContainEqual({ t: 'player-search', text: 'jazz' });
    w.update(st({ ui: { ...st().ui, drawer: true }, searching: true, query: 'jazz' }));
    expect($('.pl-msg').textContent).toBe('Buscando…');
    w.update(st({ ui: { ...st().ui, drawer: true }, query: 'jazz', results: [R('b', 'Rádio B'), R('c', 'Rádio C', true)] }));
    click('.pl-results [data-uuid=b] .pl-name');
    expect(sent).toContainEqual({ t: 'player-play', text: 'b' });
    click('.pl-results [data-uuid=b] .pl-star');
    expect(sent).toContainEqual({ t: 'player-fav', text: 'b' });
    expect($('.pl-results [data-uuid=c] .pl-star').textContent).toBe('★');
    expect($('.pl-results [data-uuid=b]').textContent).toContain('Brasil (BR)');
    w.update(st({ ui: { ...st().ui, drawer: true }, query: 'zzz', results: [] }));
    expect($('.pl-msg').textContent).toBe('Nenhuma rádio encontrada.');
    w.update(st({ ui: { ...st().ui, drawer: true }, searchError: 'Sem conexão com o catálogo de rádios.' }));
    expect($('.pl-msg').textContent).toBe('Sem conexão com o catálogo de rádios.');
    w.update(st({ ui: { ...st().ui, drawer: true }, source: 'folder', station: null, tracks: [{ name: 'um' }, { name: 'dois' }], index: 0 }));
    click('.pl-tracks [data-n="1"]');
    expect(sent).toContainEqual({ t: 'player-track', n: 1 });
  });

  it('focusSearch abre a gaveta e foca a busca', () => {
    w.update(st({ focusSearch: true, query: 'rock', ui: { ...st().ui, drawer: true } }));
    expect(document.activeElement).toBe($('.pl-search'));
    expect(($('.pl-search') as HTMLInputElement).value).toBe('rock');
  });

  it('encolher e voltar', () => {
    w.update(st());
    click('[data-act=collapse]');
    expect($('.player').classList.contains('collapsed')).toBe(true);
    expect(sent).toContainEqual({ t: 'player-ui', player: { collapsed: true } });
    expect($('.pl-strip .pl-strip-title').textContent).toContain('Rádio Jazz');
    click('.pl-strip [data-act=expand]');
    expect(sent).toContainEqual({ t: 'player-ui', player: { collapsed: false } });
  });

  it('foco: botões não tiram o foco; visor recebe teclas', () => {
    w.update(st({ play: 1, url: 'radio/x', status: 'loading' }));
    for (const s of ['.pl-ctrl [data-act=next]', '.pl-grip', '.pl-lcd']) {
      const ev = new MouseEvent('mousedown', { bubbles: true, cancelable: true });
      $(s).dispatchEvent(ev);
      expect(ev.defaultPrevented).toBe(true);
    }
    expect(w.hasFocus).toBe(true); // clicou no visor
    key('ArrowRight');
    expect(sent).toContainEqual({ t: 'player-next' });
    key('ArrowUp');
    expect(audio().volume).toBeCloseTo(0.85);
    expect(sent).toContainEqual({ t: 'player-ui', player: { volume: 0.85 } });
    Object.defineProperty(audio(), 'paused', { value: false, configurable: true }); // tocando
    key(' ');
    expect(pause).toHaveBeenCalled();
    key('Escape');
    expect(focusTerm).toBe(1);
    expect(w.hasFocus).toBe(false);
  });

  it('clique fora tira o foco do player', () => {
    w.update(st());
    $('.pl-lcd').dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true }));
    expect(w.hasFocus).toBe(true);
    document.body.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }));
    expect(w.hasFocus).toBe(false);
  });

  it('player-cmd', () => {
    w.update(st({ play: 1, url: 'radio/x', status: 'loading' }));
    w.command({ cmd: 'volume', value: 0.3 });
    expect(audio().volume).toBeCloseTo(0.3);
    w.command({ cmd: 'pause' });
    expect(pause).toHaveBeenCalled();
    const n = play.mock.calls.length;
    w.command({ cmd: 'play' });
    expect(play.mock.calls.length).toBe(n + 1);
  });

  it('arrastar pela alça grava a posição presa à janela', () => {
    w.update(st());
    $('.pl-grip').dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true, clientX: 100, clientY: 100 }));
    window.dispatchEvent(new MouseEvent('mousemove', { clientX: -500, clientY: 150 }));
    window.dispatchEvent(new MouseEvent('mouseup', { clientX: -500, clientY: 150 }));
    const ui = sent.find((m) => m.t === 'player-ui' && (m.player as { x?: number }).x !== undefined);
    expect(ui).toBeTruthy();
    const p = ui!.player as { x: number; y: number };
    expect(p.x).toBe(0);
    expect(p.y).toBeGreaterThanOrEqual(0);
  });

  it('fechar e repetir/embaralhar', () => {
    w.update(st({ ui: { ...st().ui, drawer: true } }));
    click('[data-act=close]');
    expect(sent).toContainEqual({ t: 'player-close' });
    click('[data-act=shuffle]');
    expect(sent).toContainEqual({ t: 'player-ui', player: { shuffle: true } });
    click('[data-act=repeat]');
    expect(sent).toContainEqual({ t: 'player-ui', player: { repeat: 'all' } });
  });
});

describe('revisão final', () => {
  const down = (s: string) => {
    const ev = new MouseEvent('mousedown', { bubbles: true, cancelable: true });
    $(s).dispatchEvent(ev);
    return ev;
  };

  it('volume aceita o mouse e devolve o foco ao terminal', () => {
    w.update(st());
    expect(down('.pl-vol').defaultPrevented).toBe(false);
    $('.pl-vol').dispatchEvent(new Event('change'));
    expect(focusTerm).toBe(1);
  });

  it('foco do player aparece e sai na primeira tecla que ele não usa', () => {
    w.update(st());
    down('.pl-lcd');
    expect($('.player').classList.contains('focused')).toBe(true);
    expect(key('g')).toBe(false);
    expect(w.hasFocus).toBe(false);
    expect($('.player').classList.contains('focused')).toBe(false);
  });

  it('autoplay barrado vira pausado', async () => {
    play.mockImplementation(() => Promise.reject(new DOMException('x', 'NotAllowedError')));
    w.update(st({ status: 'loading', play: 1, url: 'radio/x' }));
    await new Promise((r) => setTimeout(r, 0));
    expect(sent).toContainEqual({ t: 'player-status', text: 'paused' });
  });
});

// o WebKitGTK cala a saída do Web Audio com fone Bluetooth (A2DP): o som
// sai por um <audio> comum e o espectro lê um gêmeo ligado a ganho zero
describe('espectro por um gêmeo mudo', () => {
  let wiredEls: HTMLAudioElement[];
  let gains: { gain: { value: number } }[];
  beforeEach(() => {
    wiredEls = []; gains = [];
    class FakeAC {
      state = 'running'; destination = {};
      createAnalyser() { return { fftSize: 0, frequencyBinCount: 8, connect: vi.fn(), getByteFrequencyData: vi.fn() }; }
      createGain() { const g = { gain: { value: 1 }, connect: vi.fn() }; gains.push(g); return g; }
      createMediaElementSource(el: HTMLAudioElement) { wiredEls.push(el); return { connect: vi.fn() }; }
      resume() { return Promise.resolve(); }
      close() { return Promise.resolve(); }
    }
    (window as unknown as { AudioContext: unknown }).AudioContext = FakeAC;
  });
  afterEach(() => { delete (window as unknown as { AudioContext?: unknown }).AudioContext; });
  const els = () => [...document.querySelectorAll('.player audio')] as HTMLAudioElement[];

  it('o som nunca passa pelo Web Audio; o gêmeo sai a ganho zero', () => {
    w.update(st({ status: 'loading', play: 1, url: 'radio/x' }));
    const [main, twin] = els();
    main.dispatchEvent(new Event('playing'));
    expect(wiredEls).toEqual([twin]);
    expect(twin.getAttribute('src')).toBe('radio/x');
    expect(wiredEls).not.toContain(main);
    expect(gains[0].gain.value).toBe(0);
    expect(main.getAttribute('src')).toBe('radio/x');
  });

  it('gêmeo segue o player: toca junto, pausa junto, para junto', () => {
    w.update(st({ status: 'loading', play: 1, url: 'music/a/0', source: 'folder', live: false }));
    const [main, twin] = els();
    play.mockClear();
    main.dispatchEvent(new Event('playing'));
    expect(twin.getAttribute('src')).toBe('music/a/0');
    expect(play.mock.contexts).toContain(twin);
    main.dispatchEvent(new Event('pause'));
    expect(pause.mock.contexts).toContain(twin);
    w.update(st({ status: 'stopped', play: 1, url: '' }));
    expect(twin.getAttribute('src')).toBeNull();
  });

  it('HLS (outra origem) não carrega o gêmeo', () => {
    w.update(st({ status: 'loading', play: 1, url: 'https://x/live.m3u8', analyse: false }));
    const [main, twin] = els();
    main.dispatchEvent(new Event('playing'));
    expect(twin.getAttribute('src')).toBeNull();
    expect(wiredEls).toHaveLength(0);
  });
});

describe('tela de vídeo', () => {
  const V = (o: Partial<PlayerState> = {}) => st({
    source: 'video', live: false, station: null, analyse: false, title: 'palestra', status: 'loading', play: 1, url: 'video/a/0',
    tracks: [{ name: 'palestra' }, { name: 'outro' }], index: 0,
    video: { kind: 'file', url: '', id: '', start: 0 }, ...o,
  });
  const video = () => $('.pl-video') as HTMLVideoElement;

  it('mostra a TV só com vídeo', () => {
    w.update(V());
    expect($('.pl-tv').hidden).toBe(false);
    expect($('.pl-tv-label').textContent).toContain('GLAZEMINAL TV');
    expect($('.player').classList.contains('video')).toBe(true);
    w.update(st());
    expect($('.pl-tv').hidden).toBe(true);
    expect($('.player').classList.contains('video')).toBe(false);
  });

  it('vídeo de arquivo começa no ponto do ⇱', () => {
    w.update(V({ play: 7, video: { kind: 'file', url: '', id: '', start: 75 } }));
    video().dispatchEvent(new Event('loadedmetadata'));
    expect(video().currentTime).toBe(75);
    video().currentTime = 80;
    video().dispatchEvent(new Event('loadedmetadata'));
    expect(video().currentTime).toBe(80); // o mesmo play não volta o ponto
  });

  it('vídeo toca no <video> e o <audio> fica parado', () => {
    w.update(V());
    expect(video().getAttribute('src')).toBe('video/a/0');
    expect(play.mock.contexts).toContain(video());
    expect(audio().getAttribute('src')).toBeNull();
    w.update(st({ status: 'loading', play: 2, url: 'radio/x' }));
    expect(video().getAttribute('src')).toBeNull();
    expect(audio().getAttribute('src')).toBe('radio/x');
  });

  it('tamanhos', () => {
    w.update(V());
    expect($('.player').classList.contains('tv-1x')).toBe(true);
    click('[data-act=tv-2x]');
    expect(sent).toContainEqual({ t: 'player-ui', player: { videoSize: '2x' } });
    w.update(V({ ui: { ...st().ui, videoSize: '2x' } }));
    expect($('.player').classList.contains('tv-2x')).toBe(true);
    click('[data-act=tv-fill]');
    expect(sent).toContainEqual({ t: 'player-ui', player: { videoSize: 'fill' } });
    w.update(V({ ui: { ...st().ui, videoSize: 'fill' } }));
    expect($('.player').classList.contains('tv-fill')).toBe(true);
    sent = [];
    expect(key('Escape')).toBe(true);
    expect(sent).toContainEqual({ t: 'player-ui', player: { videoSize: '1x' } });
    expect(focusTerm).toBe(0);
  });

  it('arrasta pela barra da TV', () => {
    w.update(V());
    const bar = $('.pl-tv-bar');
    bar.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, button: 0, clientX: 10, clientY: 10 }));
    window.dispatchEvent(new MouseEvent('mousemove', { clientX: 60, clientY: 40 }));
    window.dispatchEvent(new MouseEvent('mouseup', { clientX: 60, clientY: 40 }));
    expect(sent.some((m) => m.t === 'player-ui' && typeof (m.player as { x?: number }).x === 'number')).toBe(true);
  });

  it('eventos do vídeo viram status', () => {
    w.update(V());
    video().dispatchEvent(new Event('playing'));
    video().dispatchEvent(new Event('ended'));
    expect(sent).toContainEqual({ t: 'player-status', text: 'playing' });
    expect(sent).toContainEqual({ t: 'player-status', text: 'ended' });
    expect($('.pl-meta').textContent).toContain('1 de 2');
    expect($('.pl-tracks').textContent).toContain('outro');
  });

  it('duração infinita mostra AO VIVO', () => {
    w.update(V({ url: 'https://x/live.m3u8', video: { kind: 'direct', url: 'https://x/live.m3u8', id: '', start: 0 }, tracks: [] }));
    Object.defineProperty(video(), 'duration', { value: Infinity, configurable: true });
    video().dispatchEvent(new Event('timeupdate'));
    expect($('.pl-time').textContent).toContain('AO VIVO');
  });

  it('▶ parado num link recomeça pelo Go', () => {
    w.update(V({ status: 'stopped', url: '', video: { kind: 'direct', url: 'https://x/a.mp4', id: '', start: 0 }, tracks: [] }));
    click('.pl-ctrl [data-act=play]');
    expect(sent).toContainEqual({ t: 'player-track', n: 0 });
  });
});

describe('YouTube na tela', () => {
  const YT = 'https://www.youtube-nocookie.com';
  const link = 'https://youtu.be/aqz-KE-bpKQ';
  const Y = (o: Partial<PlayerState> = {}) => st({
    source: 'video', live: false, station: null, analyse: false, title: 'YouTube', status: 'loading', play: 1, url: '',
    video: { kind: 'youtube', url: link, id: 'aqz-KE-bpKQ', start: 0 }, ...o,
  });
  const frame = () => $('.pl-screen iframe') as HTMLIFrameElement;
  const fake = () => {
    const win = { postMessage: vi.fn() };
    Object.defineProperty(frame(), 'contentWindow', { value: win, configurable: true });
    return win;
  };
  const from = (win: unknown, data: unknown) =>
    window.dispatchEvent(new MessageEvent('message', { data: JSON.stringify(data), origin: YT, source: win as Window }));

  it('monta o iframe e deixa <video>/<audio> sem som', () => {
    w.update(st({ play: 1, url: 'radio/x', status: 'loading' }));
    w.update(Y({ play: 2 }));
    expect(frame().src).toContain('/embed/aqz-KE-bpKQ?');
    expect(audio().getAttribute('src')).toBeNull();
    expect(($('.pl-video') as HTMLVideoElement).getAttribute('src')).toBeNull();
    w.update(st({ play: 3, url: 'radio/y', status: 'loading' }));
    expect(frame()).toBeNull();
  });

  it('título, estado e comandos', () => {
    w.update(Y());
    const win = fake();
    from(win, { event: 'onReady' });
    from(win, { event: 'infoDelivery', info: { playerState: 1, videoData: { title: 'Big Buck' } } });
    expect(sent).toContainEqual({ t: 'player-title', text: 'Big Buck' });
    expect(sent).toContainEqual({ t: 'player-status', text: 'playing' });
    expect(win.postMessage).toHaveBeenCalledWith('{"event":"command","func":"playVideo","args":[]}', YT);
    w.update(Y({ status: 'playing' }));
    expect(key(' ')).toBe(true);
    expect(win.postMessage).toHaveBeenCalledWith('{"event":"command","func":"pauseVideo","args":[]}', YT);
    w.command({ cmd: 'volume', value: 0.3 });
    expect(win.postMessage).toHaveBeenCalledWith('{"event":"command","func":"setVolume","args":[30]}', YT);
  });

  it('incorporação bloqueada: aviso e abrir no navegador', () => {
    w.update(Y());
    const win = fake();
    from(win, { event: 'onError', info: 150 });
    expect(sent).toContainEqual({ t: 'player-status', text: 'blocked' });
    w.update(Y({ status: 'error', error: 'Este vídeo não toca aqui.' }));
    expect($('.pl-screen').textContent).toContain('Este vídeo não toca aqui.');
    click('[data-act=yt-open]');
    expect(sent).toContainEqual({ t: 'open', text: link, kind: 'url' });
    from(win, { event: 'onError', info: 5 });
    expect(sent).toContainEqual({ t: 'player-status', text: 'error' });
  });

  it('clique no iframe devolve o teclado ao terminal', async () => {
    w.update(Y());
    frame().focus();
    Object.defineProperty(document, 'activeElement', { value: frame(), configurable: true });
    window.dispatchEvent(new Event('blur'));
    await new Promise((r) => requestAnimationFrame(() => r(0)));
    delete (document as unknown as { activeElement?: unknown }).activeElement;
    expect(focusTerm).toBe(1);
  });
});

describe('posição com a TV', () => {
  it('2× perto da borda cabe na janela', () => {
    const d = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'offsetWidth');
    Object.defineProperty(HTMLElement.prototype, 'offsetWidth', { configurable: true, get(this: HTMLElement) { return this.classList.contains('tv-2x') ? 600 : this.classList.contains('player') ? 300 : 0; } });
    try {
      const V = (size: '1x' | '2x') => st({ source: 'video', live: false, station: null, analyse: false, title: 'a', status: 'playing', play: 1, url: 'video/a/0',
        tracks: [{ name: 'a' }], video: { kind: 'file', url: '', id: '', start: 0 }, ui: { ...st().ui, x: 700, y: 0, videoSize: size } });
      w.update(V('1x'));
      w.update(V('2x'));
      expect(parseFloat($('.player').style.left)).toBeLessThanOrEqual(window.innerWidth - 600);
    } finally {
      if (d) Object.defineProperty(HTMLElement.prototype, 'offsetWidth', d);
    }
  });
});

describe('redimensionar a TV', () => {
  const V = (ui: Partial<PlayerState['ui']> = {}) => st({ source: 'video', live: false, station: null, analyse: false, title: 'a', status: 'playing', play: 1, url: 'video/a/0',
    tracks: [{ name: 'a' }], video: { kind: 'file', url: '', id: '', start: 0 }, ui: { ...st().ui, x: 10, y: 10, ...ui } });

  it('arrastar a alça manda largura e altura', () => {
    w.update(V());
    const h = $('.pl-resize');
    expect(h).not.toBeNull();
    h.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, button: 0, clientX: 300, clientY: 200 }));
    window.dispatchEvent(new MouseEvent('mousemove', { clientX: 700, clientY: 500 }));
    window.dispatchEvent(new MouseEvent('mouseup', { clientX: 700, clientY: 500 }));
    const m = sent.find((x) => x.t === 'player-ui' && (x.player as { videoSize?: string }).videoSize === 'custom');
    const p = m?.player as { videoW: number; videoH: number };
    expect(p.videoW).toBeGreaterThanOrEqual(240);
    expect(p.videoH).toBeGreaterThanOrEqual(135);
    expect(sent.filter((x) => x.t === 'player-ui').length).toBe(1); // não arrasta o player junto
  });

  it('tamanho custom aplica largura e altura', () => {
    w.update(V({ videoSize: 'custom', videoW: 820, videoH: 400 }));
    expect($('.player').classList.contains('tv-custom')).toBe(true);
    expect($('.player').style.width).toBe('820px');
    expect($('.pl-screen').style.height).toBe('400px');
    w.update(V({ videoSize: '2x' }));
    expect($('.player').style.width).toBe('');
    expect($('.pl-screen').style.height).toBe('');
  });

  it('a alça some em ⛶ e fora do vídeo', () => {
    w.update(V({ videoSize: 'fill' }));
    expect($('.pl-resize').hidden).toBe(true);
    w.update(V());
    expect($('.pl-resize').hidden).toBe(false);
  });
});
