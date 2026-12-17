// YouTubeFrame: o player oficial de incorporação do YouTube (youtube-nocookie)
// num iframe, comandado por postMessage — o mesmo protocolo da IFrame API,
// sem carregar o script dela. Só ouve mensagens da origem do YouTube vindas
// do próprio iframe.

export type YTEvent =
  | { type: 'state'; state: 'playing' | 'paused' | 'ended' | 'buffering' }
  | { type: 'time'; time: number; duration: number }
  | { type: 'title'; title: string }
  | { type: 'error'; code: number };

const ORIGIN = 'https://www.youtube-nocookie.com';
const STATES: Record<number, 'playing' | 'paused' | 'ended' | 'buffering'> = { 0: 'ended', 1: 'playing', 2: 'paused', 3: 'buffering' };

interface Msg { event?: string; info?: unknown }
interface Info { playerState?: number; currentTime?: number; duration?: number; videoData?: { title?: string } }

export class YouTubeFrame {
  iframe: HTMLIFrameElement | null = null;
  private ready = false;
  private queue: string[] = [];
  private poll = 0;
  private title = '';
  private state = -2;
  private duration = 0; // as entregas parciais não repetem a duração

  constructor(private container: HTMLElement, private onEvent: (e: YTEvent) => void) {
    window.addEventListener('message', this.onMessage);
  }

  load(id: string, start: number): void {
    this.clear();
    const f = document.createElement('iframe');
    f.src = `${ORIGIN}/embed/${encodeURIComponent(id)}?enablejsapi=1&playsinline=1&rel=0&start=${Math.max(0, Math.floor(start))}&origin=${encodeURIComponent(location.origin)}`;
    f.setAttribute('allow', 'autoplay; encrypted-media');
    f.setAttribute('allowfullscreen', '');
    f.title = 'YouTube';
    // como a IFrame API: avisa que ouve até o player responder
    f.addEventListener('load', () => {
      let n = 0;
      const hello = () => {
        if (this.ready || this.iframe !== f || n++ > 40) { clearInterval(this.poll); return; }
        this.post(JSON.stringify({ event: 'listening', id: 1, channel: 'widget' }));
      };
      hello();
      this.poll = window.setInterval(hello, 250);
    });
    this.iframe = f;
    this.container.append(f);
  }

  play(): void { this.command('playVideo'); }
  pause(): void { this.command('pauseVideo'); }
  stop(): void { this.command('stopVideo'); }
  setVolume(v: number): void {
    const n = Math.round(Math.min(1, Math.max(0, v)) * 100);
    this.command('setVolume', [n]);
    if (n > 0) this.command('unMute'); // o mudo dos controles do YouTube fica guardado no iframe
  }

  /** tira o iframe e segue ouvindo (o próximo load monta outro) */
  destroyFrame(): void { this.clear(); }

  destroy(): void {
    this.clear();
    window.removeEventListener('message', this.onMessage);
  }

  private clear(): void {
    clearInterval(this.poll);
    this.iframe?.remove();
    this.iframe = null;
    this.ready = false;
    this.queue = [];
    this.title = '';
    this.state = -2;
    this.duration = 0;
  }

  private command(func: string, args: unknown[] = []): void {
    const m = JSON.stringify({ event: 'command', func, args });
    if (this.ready) this.post(m);
    else if (this.iframe) this.queue.push(m);
  }

  private post(m: string): void { this.iframe?.contentWindow?.postMessage(m, ORIGIN); }

  private onMessage = (e: MessageEvent) => {
    if (!this.iframe || e.origin !== ORIGIN || e.source !== this.iframe.contentWindow) return;
    let m: Msg;
    try { m = typeof e.data === 'string' ? JSON.parse(e.data) : e.data; } catch { return; }
    if (!m || typeof m !== 'object') return;
    if (!this.ready) {
      this.ready = true;
      clearInterval(this.poll);
      for (const name of ['onStateChange', 'onError']) this.post(JSON.stringify({ event: 'command', func: 'addEventListener', args: [name] }));
      for (const q of this.queue.splice(0)) this.post(q);
    }
    switch (m.event) {
      case 'onStateChange': this.setState(Number(m.info)); break;
      case 'onError': this.onEvent({ type: 'error', code: Number(m.info) }); break;
      case 'infoDelivery': case 'initialDelivery': {
        const i = (m.info ?? {}) as Info;
        if (typeof i.playerState === 'number') this.setState(i.playerState);
        if (typeof i.duration === 'number') this.duration = i.duration;
        if (typeof i.currentTime === 'number') this.onEvent({ type: 'time', time: i.currentTime, duration: this.duration });
        const t = i.videoData?.title;
        if (t && t !== this.title) { this.title = t; this.onEvent({ type: 'title', title: t }); }
        break;
      }
    }
  };

  private setState(n: number): void {
    const s = STATES[n];
    if (!s || n === this.state) return;
    this.state = n;
    this.onEvent({ type: 'state', state: s });
  }
}
