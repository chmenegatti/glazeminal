// Mini-player de rádio e música: flutua por cima do terminal, toca o som
// (o Go guarda o estado e manda um retrato completo a cada mudança) e
// devolve comandos e o estado real do áudio. Visual próprio, no espírito
// dos players de mesa dos anos 90 — sem imitar nenhum.

import { YouTubeFrame, type YTEvent } from './youtube';
import { bars } from './spectrum';

export interface StationView {
  uuid: string; name: string; country: string; countryCode: string;
  codec: string; bitrate: number; favicon: string; tags: string[] | null; hls: boolean; fav: boolean;
}

export interface PlayerState {
  t: 'player'; visible: boolean; focusSearch: boolean; query: string;
  source: 'radio' | 'folder' | 'video' | ''; status: 'stopped' | 'loading' | 'playing' | 'paused' | 'error';
  error: string; play: number; url: string; analyse: boolean;
  title: string; sub: string; live: boolean;
  station: StationView | null; tracks: { name: string }[]; index: number;
  video?: VideoRef | null;
  results: StationView[]; searching: boolean; searchError: string; favorites: StationView[];
  ui: { volume: number; x: number | null; y: number | null; collapsed: boolean; drawer: boolean; shuffle: boolean; repeat: 'off' | 'all' | 'one'; videoSize?: VideoSize; videoW?: number; videoH?: number };
}

export type VideoSize = '1x' | '2x' | 'fill' | 'custom';
export interface VideoRef { kind: 'file' | 'direct' | 'youtube'; url: string; id: string; start: number }

const MIN_W = 240, MIN_H = 135; // menor TV (o Go confere o mesmo)
const BARS = 16;
const TXT = {
  live: 'AO VIVO', searching: 'Buscando…', none: 'Nenhuma rádio encontrada.',
  favs: 'Favoritas', results: 'Rádios', popular: 'Mais ouvidas do Brasil', tracks: 'Faixas', videos: 'Vídeos',
  search: 'buscar rádio: jazz, notícias, lofi…',
};
const REPEAT_NEXT = { off: 'all', all: 'one', one: 'off' } as const;
const REPEAT_LABEL = { off: 'REP', all: 'REP ∞', one: 'REP 1' } as const;

function el<K extends keyof HTMLElementTagNameMap>(tag: K, cls = '', text = ''): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

function btn(act: string, label: string, title: string): HTMLButtonElement {
  const b = el('button', 'pl-btn', label);
  b.type = 'button';
  b.dataset.act = act;
  b.title = title;
  b.tabIndex = -1;
  return b;
}

function clock(sec: number): string {
  if (!Number.isFinite(sec) || sec < 0) sec = 0;
  const m = Math.floor(sec / 60), s = Math.floor(sec % 60);
  return `${m}:${String(s).padStart(2, '0')}`;
}

export class PlayerWidget {
  private root = el('div', 'player');
  /** o som: <audio> comum, nunca ligado ao Web Audio (no WebKitGTK a saída
   * do Web Audio fica muda com fone Bluetooth em A2DP) */
  private audio = el('audio');
  /** gêmeo do som, só para o espectro: ligado ao analisador e daí a ganho
   * zero; o repasse divide a mesma conexão com a rádio entre os dois */
  private twin = el('audio');
  /** som e imagem dos vídeos de arquivo e de link direto */
  private vid = el('video', 'pl-video');
  private tv = el('div', 'pl-tv');
  private screen = el('div', 'pl-screen');
  private yt = new YouTubeFrame(this.screen, (e) => this.onYT(e));
  private ytPlaying = false;
  private ytTime = 0;
  private ytDur = 0;
  private ytFor = '';
  private blocked = el('div', 'pl-blocked');
  private grip2 = el('div', 'pl-resize', '◢');
  private wasCustom = false;
  private lcdTitle = el('div', 'pl-title');
  private lcdTime = el('div', 'pl-time');
  private lcdMeta = el('div', 'pl-meta');
  private spec = el('div', 'pl-spec');
  private vol = el('input', 'pl-vol');
  private drawer = el('div', 'pl-drawer');
  private search = el('input', 'pl-search');
  private msg = el('div', 'pl-msg');
  private favs = el('div', 'pl-favs');
  private results = el('div', 'pl-results');
  private tracksEl = el('div', 'pl-tracks');
  private stripTitle = el('span', 'pl-strip-title');
  private shuffleBtn = btn('shuffle', 'ALEAT', 'Embaralhar');
  private repeatBtn = btn('repeat', 'REP', 'Repetir');
  private s?: PlayerState;
  private lastPlay?: number;
  private focused = false;
  private ctx?: AudioContext;
  private analyser?: AnalyserNode;
  private wired = false;
  private raf = 0;
  private wasFill = false;
  private onDocDown = (e: MouseEvent) => { if (!this.root.contains(e.target as Node)) this.setFocus(false); };

  constructor(private send: (m: object) => void, private onFocusTerminal: () => void) {
    const r = this.root;
    r.setAttribute('role', 'region');
    r.setAttribute('aria-label', 'Player');
    r.hidden = true;

    const grip = el('div', 'pl-grip');
    grip.append(el('span', 'pl-label', '▪▪▪ GLAZEMINAL FM ▪▪▪'), btn('collapse', '▴', 'Encolher'), btn('close', '×', 'Fechar'));
    this.drag(grip);

    const tvBar = el('div', 'pl-tv-bar');
    tvBar.append(el('span', 'pl-tv-label', '▪▪▪ GLAZEMINAL TV ▪▪▪'), btn('tv-1x', '1×', 'Tamanho normal'),
      btn('tv-2x', '2×', 'Tamanho dobrado'), btn('tv-fill', '⛶', 'Ocupar o terminal'),
      btn('collapse', '▴', 'Encolher'), btn('close', '×', 'Fechar'));
    this.drag(tvBar);
    this.vid.preload = 'none';
    this.vid.setAttribute('playsinline', '');
    this.blocked.hidden = true;
    this.grip2.title = 'Redimensionar';
    this.resizer(this.grip2);
    this.screen.append(this.vid, this.blocked, this.grip2);
    this.tv.append(tvBar, this.screen);
    this.tv.hidden = true;

    const lcd = el('div', 'pl-lcd');
    lcd.dataset.focus = '1';
    for (let i = 0; i < BARS; i++) this.spec.append(el('i'));
    const info = el('div', 'pl-info');
    info.append(this.lcdTitle, this.lcdMeta, this.spec);
    lcd.append(this.lcdTime, info);

    const ctrl = el('div', 'pl-ctrl');
    this.vol.type = 'range';
    this.vol.min = '0'; this.vol.max = '1'; this.vol.step = '0.01';
    this.vol.tabIndex = -1;
    this.vol.addEventListener('input', () => this.setVolume(Number(this.vol.value), false));
    this.vol.addEventListener('change', () => {
      this.send({ t: 'player-ui', player: { volume: Number(this.vol.value) } });
      this.vol.blur();
      this.onFocusTerminal(); // arrastar o volume não leva o teclado
    });
    ctrl.append(btn('prev', '⏮', 'Anterior'), btn('play', '▶', 'Tocar'), btn('pause', '⏸', 'Pausar'),
      btn('stop', '⏹', 'Parar'), btn('next', '⏭', 'Próxima'), this.vol, btn('list', 'LISTA', 'Lista e busca'));

    this.search.type = 'search';
    this.search.placeholder = TXT.search;
    this.search.addEventListener('keydown', (e) => {
      e.stopPropagation();
      if (e.key === 'Enter') { e.preventDefault(); this.send({ t: 'player-search', text: this.search.value.trim() }); }
      if (e.key === 'Escape') { e.preventDefault(); this.search.blur(); this.leave(); }
    });
    const opts = el('div', 'pl-opts');
    opts.append(this.shuffleBtn, this.repeatBtn);
    this.drawer.append(this.search, this.msg, this.favs, this.results, this.tracksEl, opts);
    this.drawer.hidden = true;

    const strip = el('div', 'pl-strip');
    strip.append(el('span', 'pl-note', '♪'), this.stripTitle, btn('prev', '⏮', 'Anterior'),
      btn('toggle', '⏯', 'Tocar ou pausar'), btn('next', '⏭', 'Próxima'), btn('expand', '▾', 'Abrir o player'));

    const full = el('div', 'pl-full');
    full.append(this.tv, grip, lcd, ctrl, this.drawer);
    r.append(full, strip, this.audio, this.twin);

    r.addEventListener('mousedown', (e) => {
      const t = e.target as HTMLElement;
      if (t === this.search || t === this.vol) return; // busca e volume recebem o mouse de verdade
      e.preventDefault(); // o resto não tira o foco do terminal
      if (t.closest('.pl-lcd, .pl-drawer')) this.setFocus(true);
    });
    r.addEventListener('click', (e) => this.onClick(e));
    document.addEventListener('mousedown', this.onDocDown, true);

    this.listen(this.audio);
    this.listen(this.vid);
    this.twin.preload = 'none';
    window.addEventListener('resize', this.onResize);
    window.addEventListener('blur', this.onBlur);
    document.body.appendChild(r);
  }

  get hasFocus(): boolean { return this.focused; }

  /** o elemento que toca agora: <video> com vídeo de arquivo/link, <audio> no resto */
  private media(): HTMLMediaElement {
    const v = this.s?.video;
    return this.s?.source === 'video' && v && v.kind !== 'youtube' ? this.vid : this.audio;
  }

  private onResize = () => {
    const s = this.s;
    if (!s) return;
    this.layout(s);
    if (!this.filling(s) && s.ui.x !== null && s.ui.y !== null) this.place(s.ui.x, s.ui.y);
  };

  private isYT(s = this.s): boolean { return s?.source === 'video' && s.video?.kind === 'youtube'; }

  // clicar no iframe leva o teclado para dentro dele: devolve ao terminal
  private onBlur = () => {
    const f = this.yt.iframe;
    if (f && document.activeElement === f) requestAnimationFrame(() => this.onFocusTerminal());
  };

  private onYT(e: YTEvent): void {
    switch (e.type) {
      case 'state':
        this.ytPlaying = e.state === 'playing';
        if (e.state !== 'buffering') this.status(e.state);
        break;
      case 'time': this.ytTime = e.time; this.ytDur = e.duration; this.renderTime(); break;
      case 'title': this.send({ t: 'player-title', text: e.title }); break;
      case 'error': this.status([100, 101, 150, 153].includes(e.code) ? 'blocked' : 'error'); break;
    }
  }

  /** YouTube: o iframe toca; sai dele ao trocar de fonte */
  private updateYT(s: PlayerState): void {
    for (const m of [this.audio, this.vid]) if (m.getAttribute('src')) { m.pause(); m.removeAttribute('src'); }
    this.twinStop();
    const v = s.video!;
    const blocked = s.status === 'error';
    this.blocked.hidden = !blocked;
    if (blocked) {
      const b = btn('yt-open', 'Abrir no navegador', 'Abrir no navegador');
      this.blocked.replaceChildren(el('p', '', s.error), b);
      this.yt.stop();
      return;
    }
    if (s.status === 'stopped') { this.yt.stop(); this.ytPlaying = false; return; }
    const key = `${s.play}`;
    if (s.status === 'loading' && s.play !== this.lastPlay && this.ytFor !== key) {
      this.ytFor = key;
      this.ytTime = 0; this.ytDur = 0; this.ytPlaying = false;
      this.yt.load(v.id, v.start);
      this.yt.setVolume(s.ui.volume);
      this.yt.play(); // vai quando o player ficar pronto
    }
  }

  /** foco de teclado do player, com contorno no visor para ficar à vista */
  private setFocus(on: boolean): void {
    this.focused = on;
    this.root.classList.toggle('focused', on);
  }

  private listen(a: HTMLAudioElement): void {
    a.preload = 'none';
    a.addEventListener('playing', () => { this.status('playing'); this.twinPlay(); });
    a.addEventListener('pause', () => { this.twin.pause(); if (a.getAttribute('src') && !a.ended) this.status('paused'); });
    a.addEventListener('ended', () => this.status('ended'));
    a.addEventListener('error', () => { if (a.getAttribute('src')) this.status('error'); });
    a.addEventListener('timeupdate', () => { this.renderTime(); this.twinSync(); });
  }

  /** o gêmeo começa junto com o som (mesmo endereço, mesma posição) */
  private twinPlay(): void {
    const s = this.s, t = this.twin, a = this.audio;
    if (!s?.analyse || !a.getAttribute('src')) return;
    this.wireAnalyser();
    if (!this.analyser) return;
    if (t.getAttribute('src') !== a.getAttribute('src')) t.src = a.getAttribute('src')!;
    if (s.source === 'folder') t.currentTime = a.currentTime;
    void this.ctx?.resume();
    void t.play()?.catch(() => {});
  }

  /** música da pasta: o gêmeo que se afastou volta à posição do som */
  private twinSync(): void {
    const t = this.twin, a = this.audio;
    if (this.s?.source !== 'folder' || !t.getAttribute('src') || t.paused) return;
    if (Math.abs(t.currentTime - a.currentTime) > 0.25) t.currentTime = a.currentTime;
  }

  private twinStop(): void {
    this.twin.pause();
    this.twin.removeAttribute('src');
  }

  /** retrato novo do Go */
  update(s: PlayerState): void {
    const prev = this.s;
    this.s = s;
    const r = this.root;
    r.hidden = !s.visible;
    r.classList.toggle('collapsed', s.ui.collapsed);
    r.classList.toggle('playing', s.status === 'playing');
    this.layout(s); // tamanho da TV antes de posicionar: place limita pelo tamanho atual
    if (s.ui.x !== null && s.ui.y !== null && !this.filling(s)) this.place(s.ui.x, s.ui.y);
    if (!prev || prev.ui.volume !== s.ui.volume) this.setVolume(s.ui.volume, false);

    if (!this.isYT(s) && this.yt.iframe) { this.yt.destroyFrame(); this.ytFor = ''; this.ytPlaying = false; }
    if (!this.isYT(s)) this.blocked.hidden = true;
    const a = this.media();
    const other = a === this.vid ? this.audio : this.vid;
    if (other.getAttribute('src')) { other.pause(); other.removeAttribute('src'); }
    if (this.isYT(s)) {
      this.updateYT(s);
    } else if (s.status === 'stopped' || s.status === 'error') {
      if (a.getAttribute('src')) { a.pause(); a.removeAttribute('src'); }
      this.twinStop();
    } else if (s.play !== this.lastPlay && s.status === 'loading' && s.url) {
      this.twinStop(); // volta a tocar junto quando o som começar
      a.src = s.url;
      const start = s.source === 'video' ? s.video?.start ?? 0 : 0;
      if (start > 0) a.addEventListener('loadedmetadata', () => { a.currentTime = start; }, { once: true }); // ⇱ de um vídeo da saída
      // autoplay barrado: fica pausado, e o ▶ (um clique) destrava
      void a.play()?.catch((e: unknown) => {
        if ((e as { name?: string })?.name === 'NotAllowedError') this.status('paused');
      });
    }
    this.lastPlay = s.play;

    this.renderLCD();
    this.renderDrawer(s);
    if (s.focusSearch) {
      this.drawer.hidden = false;
      this.search.value = s.query;
      this.search.focus();
    }
    this.loop();
  }

  /** com vídeo: classes da TV e tamanho; ⛶ ocupa a área do terminal */
  private filling(s: PlayerState): boolean { return s.source === 'video' && s.ui.videoSize === 'fill'; }

  private layout(s: PlayerState): void {
    const r = this.root, isVideo = s.source === 'video';
    const size = isVideo ? (s.ui.videoSize ?? '1x') : '';
    this.tv.hidden = !isVideo;
    r.classList.toggle('video', isVideo);
    for (const z of ['1x', '2x', 'fill', 'custom']) r.classList.toggle(`tv-${z}`, size === z);
    this.grip2.hidden = size === 'fill';
    for (const b of this.tv.querySelectorAll<HTMLElement>('[data-act^="tv-"]')) b.classList.toggle('on', b.dataset.act === `tv-${size}`);
    if (size === 'fill') {
      const term = document.getElementById('term')?.getBoundingClientRect();
      const box = term && term.width ? term : { left: 0, top: 0, width: window.innerWidth, height: window.innerHeight };
      r.style.left = `${box.left}px`; r.style.top = `${box.top}px`;
      r.style.right = 'auto'; r.style.bottom = 'auto';
      r.style.width = `${box.width}px`;
      requestAnimationFrame(() => {
        const rest = r.offsetHeight - this.screen.offsetHeight;
        this.screen.style.height = `${Math.max(120, box.height - rest)}px`;
      });
      this.wasFill = true;
    } else {
      if (this.wasFill) {
        this.wasFill = false;
        r.style.width = ''; this.screen.style.height = '';
        if (s.ui.x !== null && s.ui.y !== null) this.place(s.ui.x, s.ui.y);
        else { r.style.left = ''; r.style.top = ''; r.style.right = ''; r.style.bottom = ''; }
      }
      if (size === 'custom' && s.ui.videoW && s.ui.videoH) {
        // arrastado pela alça; nunca maior que a janela
        r.style.width = `${Math.max(MIN_W, Math.min(s.ui.videoW, window.innerWidth))}px`;
        this.screen.style.height = `${Math.max(MIN_H, Math.min(s.ui.videoH, window.innerHeight - 200))}px`;
        this.wasCustom = true;
      } else if (this.wasCustom) {
        this.wasCustom = false;
        r.style.width = ''; this.screen.style.height = '';
      }
    }
  }

  /** alça ◢: largura do player e altura da tela de vídeo, livres */
  private resizer(h: HTMLElement): void {
    h.addEventListener('mousedown', (e) => {
      if (e.button !== 0) return;
      e.preventDefault();
      e.stopPropagation();
      const r = this.root, box = r.getBoundingClientRect();
      const w0 = r.offsetWidth, h0 = this.screen.offsetHeight, rest = r.offsetHeight - h0;
      let w = w0, hh = h0;
      const move = (m: MouseEvent) => {
        w = Math.round(Math.max(MIN_W, Math.min(w0 + m.clientX - e.clientX, window.innerWidth - box.left)));
        hh = Math.round(Math.max(MIN_H, Math.min(h0 + m.clientY - e.clientY, window.innerHeight - box.top - rest)));
        r.classList.remove('tv-1x', 'tv-2x');
        r.classList.add('tv-custom');
        r.style.width = `${w}px`;
        this.screen.style.height = `${hh}px`;
      };
      const up = (m: MouseEvent) => {
        move(m);
        window.removeEventListener('mousemove', move);
        window.removeEventListener('mouseup', up);
        r.classList.remove('resizing');
        this.send({ t: 'player-ui', player: { videoSize: 'custom', videoW: w, videoH: hh } });
      };
      r.classList.add('resizing'); // o iframe do YouTube não engole o mouse
      window.addEventListener('mousemove', move);
      window.addEventListener('mouseup', up);
    });
  }

  /** comando do MPRIS (teclas de mídia, GNOME) */
  command(c: { cmd: string; value?: number }): void {
    switch (c.cmd) {
      case 'play': this.doPlay(); break;
      case 'pause': if (this.isYT()) this.yt.pause(); else this.media().pause(); break;
      case 'toggle': this.toggle(); break;
      case 'volume': if (typeof c.value === 'number') this.setVolume(c.value, false); break;
    }
  }

  /** tecla com o player em foco; devolve se consumiu */
  key(e: KeyboardEvent): boolean {
    if (e.key === 'Escape' && this.s && this.filling(this.s)) { // sai do ⛶ antes de sair do player
      this.send({ t: 'player-ui', player: { videoSize: '1x' } });
      return true;
    }
    switch (e.key) {
      case ' ': this.toggle(); return true;
      case 'ArrowRight': this.send({ t: 'player-next' }); return true;
      case 'ArrowLeft': this.send({ t: 'player-prev' }); return true;
      case 'ArrowUp': this.nudgeVolume(0.05); return true;
      case 'ArrowDown': this.nudgeVolume(-0.05); return true;
      case 'Escape': this.leave(); return true;
    }
    if (!['Shift', 'Control', 'Alt', 'Meta'].includes(e.key)) this.setFocus(false); // a tecla segue para o terminal
    return false;
  }

  destroy(): void {
    cancelAnimationFrame(this.raf);
    document.removeEventListener('mousedown', this.onDocDown, true);
    this.audio.pause();
    this.vid.pause();
    this.twin.pause();
    this.yt.destroy();
    window.removeEventListener('resize', this.onResize);
    window.removeEventListener('blur', this.onBlur);
    this.root.remove();
    void this.ctx?.close();
  }

  // ---- ações ----

  private onClick(e: MouseEvent): void {
    const t = e.target as HTMLElement;
    const b = t.closest<HTMLElement>('[data-act]');
    if (b) { this.act(b.dataset.act!); return; }
    const row = t.closest<HTMLElement>('[data-uuid]');
    if (row) {
      const uuid = row.dataset.uuid!;
      if (t.closest('.pl-star')) this.send({ t: 'player-fav', text: uuid });
      else this.send({ t: 'player-play', text: uuid });
      return;
    }
    const tr = t.closest<HTMLElement>('[data-n]');
    if (tr) this.send({ t: 'player-track', n: Number(tr.dataset.n) });
  }

  private act(a: string): void {
    const ui = this.s?.ui;
    switch (a) {
      case 'prev': this.send({ t: 'player-prev' }); break;
      case 'next': this.send({ t: 'player-next' }); break;
      case 'stop': this.send({ t: 'player-stop' }); break;
      case 'play': this.doPlay(); break;
      case 'pause': if (this.isYT()) this.yt.pause(); else this.media().pause(); break;
      case 'yt-open': if (this.s?.video) this.send({ t: 'open', text: this.s.video.url, kind: 'url' }); break;
      case 'tv-1x': case 'tv-2x': case 'tv-fill':
        this.send({ t: 'player-ui', player: { videoSize: a.slice(3) } }); break;
      case 'toggle': this.toggle(); break;
      case 'close': this.send({ t: 'player-close' }); break;
      case 'list': {
        const open = this.drawer.hidden;
        this.drawer.hidden = !open;
        this.send({ t: 'player-ui', player: { drawer: open } });
        break;
      }
      case 'collapse': case 'expand': {
        const c = a === 'collapse';
        this.root.classList.toggle('collapsed', c);
        this.send({ t: 'player-ui', player: { collapsed: c } });
        break;
      }
      case 'shuffle': this.send({ t: 'player-ui', player: { shuffle: !ui?.shuffle } }); break;
      case 'repeat': this.send({ t: 'player-ui', player: { repeat: REPEAT_NEXT[ui?.repeat ?? 'off'] } }); break;
    }
  }

  /** toca de novo o que está carregado (parado): o Go recomeça */
  private resume(): void {
    const s = this.s;
    if (!s) return;
    if (s.source === 'radio' && s.station) this.send({ t: 'player-play', text: s.station.uuid });
    else if ((s.source === 'folder' || s.source === 'video') && (s.tracks.length || s.video)) this.send({ t: 'player-track', n: s.tracks.length ? s.index : 0 });
  }

  private doPlay(): void {
    if (this.isYT() && this.yt.iframe && this.s?.status !== 'error') { this.yt.play(); return; }
    const m = this.media();
    if (m.getAttribute('src')) void m.play()?.catch(() => {}); else this.resume();
  }

  private toggle(): void {
    if (this.isYT() && this.yt.iframe && this.s?.status !== 'error') {
      if (this.ytPlaying) this.yt.pause(); else this.yt.play();
      return;
    }
    const a = this.media();
    if (!a.getAttribute('src')) { this.resume(); return; }
    if (a.paused) void a.play()?.catch(() => {}); else a.pause();
  }

  private leave(): void {
    this.setFocus(false);
    this.onFocusTerminal();
  }

  private status(text: string): void {
    const d = this.media().duration;
    this.send({ t: 'player-status', text, ...(Number.isFinite(d) && d > 0 ? { player: { duration: d } } : {}) });
  }

  private setVolume(v: number, save: boolean): void {
    v = Math.round(Math.min(1, Math.max(0, v)) * 100) / 100;
    this.audio.volume = v;
    this.vid.volume = v;
    this.yt.setVolume(v);
    this.vol.value = String(v);
    if (save) this.send({ t: 'player-ui', player: { volume: v } });
  }

  private nudgeVolume(d: number): void { this.setVolume(this.media().volume + d, true); }

  // ---- posição ----

  private place(x: number, y: number): void {
    const r = this.root;
    const maxX = Math.max(0, window.innerWidth - (r.offsetWidth || 0));
    const maxY = Math.max(0, window.innerHeight - (r.offsetHeight || 0));
    const cx = Math.min(maxX, Math.max(0, x)), cy = Math.min(maxY, Math.max(0, y));
    r.style.left = `${cx}px`;
    r.style.top = `${cy}px`;
    r.style.right = 'auto';
    r.style.bottom = 'auto';
  }

  private drag(grip: HTMLElement): void {
    grip.addEventListener('mousedown', (e) => {
      if ((e.target as HTMLElement).closest('[data-act]') || e.button !== 0) return;
      const box = this.root.getBoundingClientRect();
      const dx = e.clientX - box.left, dy = e.clientY - box.top;
      let x = box.left, y = box.top;
      const move = (m: MouseEvent) => { x = m.clientX - dx; y = m.clientY - dy; this.place(x, y); };
      const up = (m: MouseEvent) => {
        move(m);
        window.removeEventListener('mousemove', move);
        window.removeEventListener('mouseup', up);
        this.send({ t: 'player-ui', player: { x: parseFloat(this.root.style.left), y: parseFloat(this.root.style.top) } });
      };
      window.addEventListener('mousemove', move);
      window.addEventListener('mouseup', up);
    });
  }

  // ---- desenho ----

  private renderTime(): void {
    const s = this.s;
    if (!s) return;
    if (s.status === 'error') { this.lcdTime.textContent = '--:--'; return; }
    if (s.live && s.source === 'radio') { this.lcdTime.textContent = TXT.live; return; }
    if (this.isYT(s)) {
      this.lcdTime.textContent = clock(this.ytTime) + (this.ytDur > 0 ? ` / ${clock(this.ytDur)}` : '');
      return;
    }
    const a = this.media();
    if (s.source === 'video' && a.duration === Infinity) { this.lcdTime.textContent = TXT.live; return; }
    this.lcdTime.textContent = clock(a.currentTime) + (Number.isFinite(a.duration) ? ` / ${clock(a.duration)}` : '');
  }

  private renderLCD(): void {
    const s = this.s!;
    const title = s.status === 'error' ? s.error : (s.title || '—');
    const text = s.sub ? `${title} · ${s.sub}` : title;
    const span = el('span', '', text);
    this.lcdTitle.replaceChildren(span);
    this.lcdTitle.title = text;
    this.stripTitle.textContent = text;
    // rola só o que não cabe, e só o que falta
    requestAnimationFrame(() => {
      const over = span.scrollWidth - this.lcdTitle.clientWidth;
      this.lcdTitle.classList.toggle('scroll', over > 0);
      this.lcdTitle.style.setProperty('--pl-over', `${-Math.max(0, over)}px`);
    });
    const st = s.station;
    const meta = st && s.source === 'radio'
      ? [st.codec, st.bitrate ? `${st.bitrate} kbps` : '', st.countryCode].filter(Boolean).join(' · ')
      : s.tracks.length && (s.source === 'folder' || s.source === 'video') ? `${s.index + 1} de ${s.tracks.length}` : '';
    this.lcdMeta.textContent = meta;
    this.renderTime();
  }

  private stationRow(v: StationView, current: boolean): HTMLElement {
    const row = el('div', 'pl-item');
    row.dataset.uuid = v.uuid;
    row.classList.toggle('cur', current);
    const name = el('span', 'pl-name', v.name);
    const where = el('span', 'pl-where', [v.country && `${v.country} (${v.countryCode})`, v.codec, v.bitrate ? `${v.bitrate} kbps` : ''].filter(Boolean).join(' · '));
    const star = el('button', 'pl-star', v.fav ? '★' : '☆');
    star.type = 'button';
    star.tabIndex = -1;
    star.title = v.fav ? 'Tirar das favoritas' : 'Favoritar';
    row.append(star, name, where);
    return row;
  }

  private renderDrawer(s: PlayerState): void {
    if (!s.focusSearch) this.drawer.hidden = !s.ui.drawer;
    if (document.activeElement !== this.search) this.search.value = s.query;
    const cur = s.source === 'radio' ? s.station?.uuid : undefined;
    const section = (box: HTMLElement, title: string, rows: HTMLElement[]) => {
      box.replaceChildren();
      if (!rows.length) return;
      box.append(el('div', 'pl-sec', title), ...rows);
    };
    section(this.favs, TXT.favs, s.favorites.map((v) => this.stationRow(v, v.uuid === cur)));
    section(this.results, s.query ? TXT.results : TXT.popular, s.results.map((v) => this.stationRow(v, v.uuid === cur)));
    section(this.tracksEl, s.source === 'video' ? TXT.videos : TXT.tracks, s.source === 'folder' || s.source === 'video' ? s.tracks.map((t, i) => {
      const row = el('div', 'pl-item', `${i + 1}. ${t.name}`);
      row.dataset.n = String(i);
      row.classList.toggle('cur', i === s.index);
      return row;
    }) : []);
    this.msg.textContent = s.searching ? TXT.searching
      : s.searchError ? s.searchError
        : s.query && !s.results.length ? TXT.none : '';
    this.msg.hidden = !this.msg.textContent;
    this.shuffleBtn.classList.toggle('on', s.ui.shuffle);
    this.repeatBtn.classList.toggle('on', s.ui.repeat !== 'off');
    this.repeatBtn.textContent = REPEAT_LABEL[s.ui.repeat];
  }

  // ---- espectro ----

  /** liga o gêmeo ao analisador uma vez; a saída vai a ganho zero (o
   * contexto precisa chegar ao destino para processar, mas não toca nada) */
  private wireAnalyser(): void {
    if (this.wired) return;
    const AC = (window as unknown as { AudioContext?: typeof AudioContext }).AudioContext;
    if (!AC) return;
    try {
      this.ctx = new AC();
      this.analyser = this.ctx.createAnalyser();
      this.analyser.fftSize = 2048;
      const mute = this.ctx.createGain();
      mute.gain.value = 0;
      this.analyser.connect(mute);
      mute.connect(this.ctx.destination);
      this.ctx.createMediaElementSource(this.twin).connect(this.analyser);
    } catch {
      this.analyser = undefined;
    }
    this.wired = true; // uma tentativa só: sem Web Audio, sem espectro
  }

  private loop(): void {
    cancelAnimationFrame(this.raf);
    const s = this.s;
    const bars$ = this.spec.children;
    const draw = (hs: number[]) => { for (let i = 0; i < bars$.length; i++) (bars$[i] as HTMLElement).style.height = `${Math.round(hs[i] * 100)}%`; };
    if (!s?.visible || s.status !== 'playing' || !this.analyser || !s.analyse || s.ui.collapsed) {
      draw(new Array(BARS).fill(0.04));
      return;
    }
    void this.ctx?.resume();
    const data = new Uint8Array(this.analyser.frequencyBinCount);
    const tick = () => {
      this.analyser!.getByteFrequencyData(data);
      draw(bars(data, BARS));
      this.raf = requestAnimationFrame(tick);
    };
    tick();
  }
}
