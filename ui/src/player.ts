// Mini-player de rádio e música: flutua por cima do terminal, toca o som
// (o Go guarda o estado e manda um retrato completo a cada mudança) e
// devolve comandos e o estado real do áudio. Visual próprio, no espírito
// dos players de mesa dos anos 90 — sem imitar nenhum.

import { bars } from './spectrum';

export interface StationView {
  uuid: string; name: string; country: string; countryCode: string;
  codec: string; bitrate: number; favicon: string; tags: string[] | null; hls: boolean; fav: boolean;
}

export interface PlayerState {
  t: 'player'; visible: boolean; focusSearch: boolean; query: string;
  source: 'radio' | 'folder' | ''; status: 'stopped' | 'loading' | 'playing' | 'paused' | 'error';
  error: string; play: number; url: string; analyse: boolean;
  title: string; sub: string; live: boolean;
  station: StationView | null; tracks: { name: string }[]; index: number;
  results: StationView[]; searching: boolean; searchError: string; favorites: StationView[];
  ui: { volume: number; x: number | null; y: number | null; collapsed: boolean; drawer: boolean; shuffle: boolean; repeat: 'off' | 'all' | 'one' };
}

const BARS = 16;
const TXT = {
  live: 'AO VIVO', searching: 'Buscando…', none: 'Nenhuma rádio encontrada.',
  favs: 'Favoritas', results: 'Rádios', popular: 'Mais ouvidas do Brasil', tracks: 'Faixas',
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
  private onDocDown = (e: MouseEvent) => { if (!this.root.contains(e.target as Node)) this.setFocus(false); };

  constructor(private send: (m: object) => void, private onFocusTerminal: () => void) {
    const r = this.root;
    r.setAttribute('role', 'region');
    r.setAttribute('aria-label', 'Player');
    r.hidden = true;

    const grip = el('div', 'pl-grip');
    grip.append(el('span', 'pl-label', '▪▪▪ GLAZEMINAL FM ▪▪▪'), btn('collapse', '▴', 'Encolher'), btn('close', '×', 'Fechar'));
    this.drag(grip);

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
    full.append(grip, lcd, ctrl, this.drawer);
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
    this.twin.preload = 'none';
    document.body.appendChild(r);
  }

  get hasFocus(): boolean { return this.focused; }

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
    if (s.ui.x !== null && s.ui.y !== null) this.place(s.ui.x, s.ui.y);
    if (!prev || prev.ui.volume !== s.ui.volume) this.setVolume(s.ui.volume, false);

    const a = this.audio;
    if (s.status === 'stopped' || s.status === 'error') {
      if (a.getAttribute('src')) { a.pause(); a.removeAttribute('src'); }
      this.twinStop();
    } else if (s.play !== this.lastPlay && s.status === 'loading' && s.url) {
      this.twinStop(); // volta a tocar junto quando o som começar
      this.audio.src = s.url;
      // autoplay barrado: fica pausado, e o ▶ (um clique) destrava
      void this.audio.play()?.catch((e: unknown) => {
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

  /** comando do MPRIS (teclas de mídia, GNOME) */
  command(c: { cmd: string; value?: number }): void {
    const a = this.audio;
    switch (c.cmd) {
      case 'play': if (a.getAttribute('src')) void a.play()?.catch(() => {}); else this.resume(); break;
      case 'pause': a.pause(); break;
      case 'toggle': this.toggle(); break;
      case 'volume': if (typeof c.value === 'number') this.setVolume(c.value, false); break;
    }
  }

  /** tecla com o player em foco; devolve se consumiu */
  key(e: KeyboardEvent): boolean {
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
    this.twin.pause();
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
      case 'play': if (this.audio.getAttribute('src')) void this.audio.play()?.catch(() => {}); else this.resume(); break;
      case 'pause': this.audio.pause(); break;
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
    else if (s.source === 'folder' && s.tracks.length) this.send({ t: 'player-track', n: s.index });
  }

  private toggle(): void {
    const a = this.audio;
    if (!a.getAttribute('src')) { this.resume(); return; }
    if (a.paused) void a.play()?.catch(() => {}); else a.pause();
  }

  private leave(): void {
    this.setFocus(false);
    this.onFocusTerminal();
  }

  private status(text: string): void {
    const d = this.audio.duration;
    this.send({ t: 'player-status', text, ...(Number.isFinite(d) && d > 0 ? { player: { duration: d } } : {}) });
  }

  private setVolume(v: number, save: boolean): void {
    v = Math.round(Math.min(1, Math.max(0, v)) * 100) / 100;
    this.audio.volume = v;
    this.vol.value = String(v);
    if (save) this.send({ t: 'player-ui', player: { volume: v } });
  }

  private nudgeVolume(d: number): void { this.setVolume(this.audio.volume + d, true); }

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
    const a = this.audio;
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
      : s.source === 'folder' ? `${s.index + 1} de ${s.tracks.length}` : '';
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
    section(this.tracksEl, TXT.tracks, s.source === 'folder' ? s.tracks.map((t, i) => {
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
