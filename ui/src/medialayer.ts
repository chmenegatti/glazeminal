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

/** chave do def → endereço do arquivo (rota aberta inline) ou link */
export function inlineSrc(key: string): string {
  if (key.startsWith('url:')) return key.slice(4);
  return `/inline/${encodeURIComponent(key)}/`;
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
          if (e.state === 'playing') startedPlaying(this, this.ctx);
          else stoppedPlaying(this);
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
    this.media = m;
    this.el.append(m);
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
