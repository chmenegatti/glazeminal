// Camada de mídia da saída (glz video -i, audio -i, html): uma posição vira
// UM elemento (não faixas), mantido vivo entre quadros para não perder o
// ponto do vídeo. Fica na camada da frente, posicionado pela primeira fatia
// visível (top = (y - row) * ch, pode ser negativo) e recortado por ela.
// Fora da tela: pausa e guarda destacado (até MAX_DETACHED por painel).
import type { GfxDef } from './frame';
import { YouTubeFrame } from './youtube';

export interface MediaCtx {
  send(m: object): void;
  /** o mpv está no PATH (botão Abrir no mpv) */
  mpv(): boolean;
}

/** posição visível: y da fatia de referência e a linha da imagem dela */
export interface MediaVis { def: GfxDef; y: number; row: number }

const MAX_DETACHED = 16;
const KIND_VIDEO = 1, KIND_AUDIO = 2, KIND_HTML = 3;

interface Playable { pause(): void }

/** o que toca agora na janela (um por vez entre todos os painéis) */
let current: Playable | null = null;

function startedPlaying(p: Playable, ctx: MediaCtx): void {
  if (current && current !== p) current.pause();
  current = p;
  ctx.send({ t: 'inline-play' });
}

function stoppedPlaying(p: Playable): void {
  if (current === p) current = null;
}

/** estado do YouTube → começou/parou de tocar (buffering não muda nada:
 * soltar ali deixaria outro vídeo começar e os dois tocarem) */
export function ytPlayChange(state: 'playing' | 'paused' | 'ended' | 'buffering'): 'start' | 'stop' | null {
  if (state === 'playing') return 'start';
  if (state === 'buffering') return null;
  return 'stop';
}

/** chave do def sem o nome do arquivo (o Go manda `<chave>#<nome>`) */
export function inlineKey(key: string): string {
  if (key.startsWith('url:') || key.startsWith('yt:')) return key;
  const i = key.indexOf('#');
  return i < 0 ? key : key.slice(0, i);
}

/** nome para mostrar: o do arquivo (sem extensão) ou o fim do link */
function inlineName(key: string): string {
  const safeDecode = (s: string) => { try { return decodeURIComponent(s); } catch { return s; } };
  let n = key.startsWith('url:') ? safeDecode(key.slice(4).split(/[?#]/)[0].split('/').pop() ?? '')
    : key.includes('#') ? key.slice(key.indexOf('#') + 1) : '';
  const dot = n.lastIndexOf('.');
  if (dot > 0) n = n.slice(0, dot);
  return n || 'áudio';
}

/** chave do def → endereço do arquivo (rota aberta inline) ou link */
export function inlineSrc(key: string): string {
  if (key.startsWith('url:')) return key.slice(4);
  return `/inline/${encodeURIComponent(inlineKey(key))}/`;
}

function clock(t: number): string {
  if (!Number.isFinite(t) || t < 0) t = 0;
  const s = Math.floor(t);
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
}

function btn(cls: string, text: string, title: string): HTMLButtonElement {
  const b = document.createElement('button');
  b.className = cls;
  b.type = 'button';
  b.textContent = text;
  b.title = title;
  return b;
}

export class MediaItem implements Playable {
  readonly el: HTMLElement;
  media?: HTMLMediaElement;
  yt?: YouTubeFrame;
  private ytTime = 0;

  constructor(readonly def: GfxDef, private ctx: MediaCtx) {
    this.el = document.createElement('div');
    this.el.className = 'inline-media';
    const k = def.key;
    if (def.kind === KIND_HTML) {
      const f = document.createElement('iframe');
      f.setAttribute('sandbox', 'allow-scripts');
      // sem referrer: a URL da janela leva o token mestre (document.referrer)
      f.setAttribute('referrerpolicy', 'no-referrer');
      f.setAttribute('src', inlineSrc(k));
      f.title = 'página';
      this.el.append(f);
      return;
    }
    if (def.kind === KIND_VIDEO && k.startsWith('yt:')) {
      const [, id, start] = k.split(':');
      this.ytTime = Number(start) || 0;
      this.yt = new YouTubeFrame(this.el, (e) => {
        if (e.type === 'time') this.ytTime = e.time;
        if (e.type === 'state') {
          const c = ytPlayChange(e.state);
          if (c === 'start') startedPlaying(this, this.ctx);
          else if (c === 'stop') stoppedPlaying(this);
        }
      });
      this.yt.load(id, this.ytTime);
      return;
    }
    const m = document.createElement(def.kind === KIND_AUDIO ? 'audio' : 'video');
    m.preload = 'metadata';
    m.setAttribute('src', inlineSrc(k));
    if (m instanceof HTMLVideoElement) {
      m.controls = true;
      m.playsInline = true;
    }
    m.addEventListener('play', () => startedPlaying(this, this.ctx));
    m.addEventListener('pause', () => stoppedPlaying(this));
    m.addEventListener('ended', () => stoppedPlaying(this));
    m.addEventListener('error', () => this.failed(m));
    this.media = m;
    this.el.append(m);
    if (m instanceof HTMLVideoElement) {
      const tv = btn('inline-tv', '⇱', 'Abrir na TV');
      tv.addEventListener('click', () => this.toTV(m));
      this.el.append(tv);
    } else this.audioBar(m);
  }

  /** barra de 1 linha: ▶⏸, nome, barra, tempo, som */
  private audioBar(a: HTMLMediaElement): void {
    const bar = document.createElement('div');
    bar.className = 'inline-audio';
    const play = btn('ia-play', '▶', 'Tocar');
    const name = document.createElement('span');
    name.className = 'ia-name';
    name.textContent = inlineName(this.def.key);
    const seek = document.createElement('input');
    seek.className = 'ia-seek';
    seek.type = 'range';
    seek.min = '0'; seek.max = '1000'; seek.value = '0';
    const time = document.createElement('span');
    time.className = 'ia-time';
    time.textContent = '0:00';
    const vol = document.createElement('input');
    vol.className = 'ia-vol';
    vol.type = 'range';
    vol.min = '0'; vol.max = '1'; vol.step = '0.05'; vol.value = String(a.volume);
    vol.title = 'Volume';
    play.addEventListener('click', () => { if (a.paused) void a.play()?.catch(() => {}); else a.pause(); });
    a.addEventListener('play', () => { play.textContent = '⏸'; play.title = 'Pausar'; });
    a.addEventListener('pause', () => { play.textContent = '▶'; play.title = 'Tocar'; });
    a.addEventListener('timeupdate', () => {
      const d = a.duration;
      time.textContent = clock(a.currentTime) + (Number.isFinite(d) ? ` / ${clock(d)}` : '');
      if (Number.isFinite(d) && d > 0) seek.value = String(Math.round((a.currentTime / d) * 1000));
    });
    seek.addEventListener('input', () => {
      if (Number.isFinite(a.duration)) a.currentTime = (Number(seek.value) / 1000) * a.duration;
    });
    vol.addEventListener('input', () => { a.volume = Number(vol.value); });
    bar.append(play, name, seek, time, vol);
    this.el.append(bar);
  }

  /** quadro por cima da posição (tocando na TV, não toca aqui) */
  private message(text: string, button?: HTMLButtonElement): void {
    this.el.querySelector('.inline-msg')?.remove();
    const m = document.createElement('div');
    m.className = 'inline-msg';
    const p = document.createElement('span');
    p.textContent = text;
    m.append(p);
    if (button) m.append(button);
    this.el.append(m);
  }

  private toTV(v: HTMLMediaElement): void {
    v.pause();
    this.ctx.send({ t: 'inline-tv', text: inlineKey(this.def.key), at: v.currentTime });
    this.message('tocando na TV');
  }

  /** formato ou codec que o WebView não toca: oferece o mpv, se houver */
  private failed(m: HTMLMediaElement): void {
    const code = m.error?.code;
    if (code !== 3 && code !== 4) return; // 3 decodificação, 4 formato
    let b: HTMLButtonElement | undefined;
    if (this.ctx.mpv()) {
      b = btn('inline-mpv', 'Abrir no mpv', 'Abrir no mpv');
      b.addEventListener('click', () => this.ctx.send({ t: 'inline-mpv', text: inlineKey(this.def.key) }));
    }
    this.message('não toca aqui', b);
  }

  pause(): void {
    this.media?.pause();
    this.yt?.pause();
  }

  /** saiu da tela: pausa; o iframe do YouTube recarrega ao voltar */
  detach(): void {
    this.pause();
    stoppedPlaying(this);
    this.yt?.destroyFrame();
    this.el.remove();
  }

  attach(host: HTMLElement): void {
    if (this.el.parentElement === host) return;
    host.append(this.el);
    if (this.yt && !this.yt.iframe) this.yt.load(this.def.key.split(':')[1], this.ytTime);
  }

  destroy(): void {
    this.detach();
    this.yt?.destroy();
  }
}

export class MediaLayer {
  private items = new Map<number, MediaItem>(); // visíveis
  private detached = new Map<number, MediaItem>(); // ordem de saída da tela

  constructor(private host: HTMLElement, private ctx: MediaCtx) {}

  sync(visible: Map<number, MediaVis>, cw: number, ch: number): void {
    for (const [id, it] of this.items) {
      if (visible.has(id)) continue;
      it.detach();
      this.items.delete(id);
      this.detached.delete(id);
      this.detached.set(id, it);
      if (this.detached.size > MAX_DETACHED) {
        const [old, o] = this.detached.entries().next().value!;
        o.destroy();
        this.detached.delete(old);
      }
    }
    for (const [id, v] of visible) {
      let it = this.items.get(id) ?? this.detached.get(id);
      if (!it || it.def.key !== v.def.key) {
        it?.destroy();
        it = this.make(v.def);
      }
      this.detached.delete(id);
      this.items.set(id, it);
      it.attach(this.host);
      Object.assign(it.el.style, {
        left: '0px', top: `${(v.y - v.row) * ch}px`,
        width: `${v.def.cols * cw}px`, height: `${v.def.rows * ch}px`,
      });
    }
  }

  clear(): void {
    for (const it of [...this.items.values(), ...this.detached.values()]) it.destroy();
    this.items.clear();
    this.detached.clear();
  }

  protected make(def: GfxDef): MediaItem { return new MediaItem(def, this.ctx); }
}
