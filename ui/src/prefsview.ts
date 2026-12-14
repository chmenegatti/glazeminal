// Camada da tela de preferências: painel à direita (o terminal fica à
// vista para o preview), seções, busca e um controle por campo. Cada
// mudança vai ao Go (prefs-set), que grava o config.toml; o hot reload
// aplica e a tela relê o estado (prefs-get).
import { chordOf } from './keys';
import { coerce, FIELDS, filterFields, SECTIONS, type FieldSpec, type SectionId } from './prefs';

interface PrefField { key: string; inFile: boolean; file?: unknown; effective: unknown; default: unknown; warning?: string; profile?: string }
export interface ProfileState { name: string; fields: PrefField[]; error?: string }
interface ThemeInfo { name: string; fg: number; bg: number; ansi: number[] }
export interface PrefsMsg {
  state: { fields: PrefField[]; themes: ThemeInfo[]; error?: string; path: string; profile?: string; profiles?: ProfileState[] };
  fonts: { mono: string[] | null; all: string[] | null; ok: boolean };
  warning?: { key: string; text: string };
  selected?: string;
}

const hex = (n: number) => `#${(n >>> 0).toString(16).padStart(6, '0').slice(-6)}`;

function h<K extends keyof HTMLElementTagNameMap>(tag: K, cls = '', text = ''): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

interface Row { spec: FieldSpec; el: HTMLElement; sync(f: PrefField): void }

export class PrefsView {
  private el?: HTMLDivElement;
  private body?: HTMLDivElement;
  private search?: HTMLInputElement;
  private msg?: PrefsMsg;
  private section: SectionId = 'geral';
  private allFonts = false;
  private rows = new Map<string, Row>();
  private warnings = new Map<string, string>(); // aviso do último prefs-set de cada chave
  private timers = new Map<string, number>();
  private shape = ''; // o que exige redesenhar a lista (seção, busca, erro, fontes)

  constructor(
    private send: (m: object) => void,
    private keys: () => Record<string, string[]>,
    private onClose: () => void,
  ) {}

  get isOpen(): boolean { return this.el !== undefined; }

  /** onde pôr o foco ao voltar à janela: o campo que o tinha ou a busca */
  focusTarget(): HTMLElement | null {
    if (!this.el) return null;
    return this.lastFocus && this.el.contains(this.lastFocus) ? this.lastFocus : (this.search ?? null);
  }
  private lastFocus?: HTMLElement;

  open(section?: SectionId): void {
    if (section) this.section = section;
    if (this.el) { if (section) { if (this.search) this.search.value = ''; this.render(); } this.search?.focus(); return; }
    const el = h('div', 'prefs');
    el.setAttribute('role', 'dialog');
    el.setAttribute('aria-label', 'Preferências');
    el.dataset.glzInternal = ''; // foco aqui não é saída da janela (input.ts)
    const head = h('div', 'prefs-head');
    head.append(h('span', 'prefs-title', 'Preferências'));
    const close = h('button', 'prefs-x', '×');
    close.title = 'Fechar (Esc)';
    close.addEventListener('click', () => this.close());
    head.append(close);
    const search = h('input', 'prefs-search');
    search.type = 'search';
    search.placeholder = 'Buscar configuração…';
    search.spellcheck = false;
    search.addEventListener('input', () => this.render());
    const main = h('div', 'prefs-main');
    const nav = h('nav', 'prefs-nav');
    for (const [id, label] of SECTIONS) {
      const b = h('button', 'prefs-sec', label);
      b.dataset.sec = id;
      b.addEventListener('click', () => { this.section = id; search.value = ''; this.render(); });
      nav.append(b);
    }
    const body = h('div', 'prefs-body');
    main.append(nav, body);
    el.append(head, search, main);
    el.addEventListener('keydown', (e) => this.onKey(e));
    el.addEventListener('keyup', (e) => e.stopPropagation());
    el.addEventListener('focusin', (e) => { this.lastFocus = e.target as HTMLElement; });
    document.body.append(el);
    this.el = el;
    this.body = body;
    this.search = search;
    this.shape = '';
    this.render();
    search.focus();
    this.refresh();
  }

  close(): void {
    if (!this.el) return;
    for (const [k, t] of this.timers) { clearTimeout(t); this.flush(k); }
    this.timers.clear();
    this.el.remove();
    this.el = this.body = this.search = undefined;
    this.rows.clear();
    this.warnings.clear();
    this.onClose();
  }

  /** pede o estado de novo (config recarregada, aviso novo) */
  refresh(): void {
    if (this.el) this.send({ t: 'prefs-get' });
  }

  update(m: PrefsMsg): void {
    if (!this.el) return;
    this.msg = m;
    if (m.warning) this.warnings.set(m.warning.key, m.warning.text);
    this.render();
  }

  /** tecla vinda do terminal (foco fora do painel): nada vai ao shell */
  key(e: KeyboardEvent): boolean {
    if (!this.el) return false;
    if (e.type === 'keydown' && e.key === 'Escape') this.close();
    return true;
  }

  private onKey(e: KeyboardEvent): void {
    e.stopPropagation();
    if (e.key === 'Escape') {
      e.preventDefault();
      if (this.search && this.search.value) { this.search.value = ''; this.render(); this.search.focus(); } else this.close();
      return;
    }
    if ((this.keys().preferences ?? []).includes(chordOf(e))) { e.preventDefault(); this.close(); }
  }

  private render(): void {
    if (!this.el || !this.body) return;
    const q = this.search?.value ?? '';
    const m = this.msg;
    for (const b of this.el.querySelectorAll<HTMLElement>('.prefs-sec')) {
      b.classList.toggle('active', !q.trim() && b.dataset.sec === this.section);
    }
    const shape = [this.section, q, m ? (m.state.error ?? '') : 'loading', m?.fonts.ok, this.allFonts].join('\u0000');
    if (shape !== this.shape) {
      this.shape = shape;
      this.build(q);
    }
    if (!m || m.state.error) return;
    for (const f of m.state.fields) this.rows.get(f.key)?.sync(f);
  }

  private build(q: string): void {
    const body = this.body as HTMLDivElement;
    body.replaceChildren();
    this.rows.clear();
    const m = this.msg;
    if (!m) { body.append(h('p', 'prefs-empty', 'Carregando…')); return; }
    if (m.state.error) {
      const box = h('div', 'prefs-error');
      box.append(h('p', '', 'O config.toml tem um erro e a tela não pode editá-lo até ser corrigido:'));
      box.append(h('pre', '', m.state.error));
      const b = h('button', 'prefs-btn', 'Abrir configuração…');
      b.addEventListener('click', () => this.send({ t: 'action', action: 'open-config' }));
      box.append(b);
      body.append(box);
      return;
    }
    const searching = q.trim() !== '';
    const list = searching ? filterFields(FIELDS, q) : FIELDS.filter((f) => f.section === this.section);
    if (list.length === 0) { body.append(h('p', 'prefs-empty', 'Nada encontrado.')); return; }
    for (const spec of list) {
      const row = this.row(spec, searching);
      this.rows.set(spec.key, row);
      body.append(row.el);
    }
  }

  private set(key: string, value: unknown): void {
    this.warnings.delete(key);
    this.send({ t: 'prefs-set', name: key, value });
  }

  private later(key: string, ms: number, fn: () => void): void {
    clearTimeout(this.timers.get(key));
    this.timers.set(key, window.setTimeout(() => { this.timers.delete(key); fn(); }, ms));
  }

  private pending = new Map<string, () => void>();
  private flush(key: string): void {
    const fn = this.pending.get(key);
    this.pending.delete(key);
    fn?.();
  }

  private row(spec: FieldSpec, showSection: boolean): Row {
    const el = h('div', 'prefs-field');
    const top = h('div', 'prefs-top');
    const label = h('label', 'prefs-label', spec.label);
    if (showSection) top.append(h('span', 'prefs-where', SECTIONS.find(([id]) => id === spec.section)?.[1] ?? ''));
    top.append(label);
    const mark = h('span', 'prefs-mark', '●');
    mark.title = 'Alterado no config.toml';
    const reset = h('button', 'prefs-reset', 'Padrão');
    reset.title = 'Voltar ao padrão (remove a linha do config.toml)';
    reset.addEventListener('click', () => this.set(spec.key, null));
    top.append(mark, reset);
    const ctl = h('div', 'prefs-ctl');
    const desc = h('div', 'prefs-desc', spec.desc + (spec.newPanesOnly ? ' Vale para painéis novos.' : ''));
    const warn = h('div', 'prefs-warn');
    el.append(top, ctl, desc, warn);

    const shown = (f: PrefField) => (f.inFile ? f.file : f.effective);
    let sync: (f: PrefField) => void = () => {};
    const c = spec.control;
    const typed = (input: HTMLInputElement, toValue: (s: string) => unknown) => {
      const go = () => {
        const v = toValue(input.value);
        input.classList.toggle('invalid', v === null);
        if (v !== null) this.set(spec.key, v);
      };
      input.addEventListener('input', () => {
        this.pending.set(spec.key, go);
        this.later(spec.key, 400, () => this.flush(spec.key));
      });
      const now = () => { clearTimeout(this.timers.get(spec.key)); this.timers.delete(spec.key); this.flush(spec.key); };
      input.addEventListener('blur', now);
      input.addEventListener('keydown', (e) => { if (e.key === 'Enter') now(); });
    };
    switch (c.kind) {
      case 'text':
      case 'number': {
        const input = h('input', 'prefs-input');
        input.type = 'text';
        input.spellcheck = false;
        if (c.kind === 'number') { input.inputMode = 'decimal'; input.classList.add('num'); }
        label.htmlFor = input.id = `pref-${spec.key}`;
        typed(input, (s) => coerce(spec, s));
        ctl.append(input);
        sync = (f) => { if (document.activeElement !== input) { input.value = String(shown(f) ?? ''); input.classList.remove('invalid'); } };
        break;
      }
      case 'slider': {
        const input = h('input', 'prefs-range');
        input.type = 'range';
        input.min = String(c.min); input.max = String(c.max); input.step = String(c.step);
        const out = h('span', 'prefs-out');
        let last = 0;
        const send = () => this.set(spec.key, Number(input.value));
        input.addEventListener('input', () => {
          out.textContent = Number(input.value).toFixed(2).replace('.', ',');
          if (performance.now() - last > 150) { last = performance.now(); send(); }
        });
        input.addEventListener('change', send);
        label.htmlFor = input.id = `pref-${spec.key}`;
        ctl.append(input, out);
        sync = (f) => {
          if (document.activeElement === input) return;
          const v = Number(shown(f));
          input.value = String(v);
          out.textContent = v.toFixed(2).replace('.', ',');
        };
        break;
      }
      case 'toggle': {
        const sw = h('input', 'prefs-toggle');
        sw.type = 'checkbox';
        sw.addEventListener('change', () => this.set(spec.key, sw.checked));
        label.htmlFor = sw.id = `pref-${spec.key}`;
        ctl.append(sw);
        sync = (f) => { sw.checked = Boolean(f.effective); };
        break;
      }
      case 'choice': {
        const btns = c.options.map(([v, l]) => {
          const b = h('button', 'prefs-opt', l);
          b.addEventListener('click', () => this.set(spec.key, v));
          ctl.append(b);
          return [v, b] as const;
        });
        sync = (f) => { for (const [v, b] of btns) b.classList.toggle('active', f.effective === v); };
        break;
      }
      case 'theme': {
        const grid = h('div', 'prefs-themes');
        ctl.append(grid);
        const items = new Map<string, HTMLButtonElement>();
        for (const th of this.msg?.state.themes ?? []) {
          const b = h('button', 'prefs-theme');
          b.style.background = hex(th.bg);
          b.style.color = hex(th.fg);
          b.append(h('span', 'prefs-theme-name', th.name));
          const dots = h('span', 'prefs-dots');
          for (const a of th.ansi) { const d = h('i'); d.style.background = hex(a); dots.append(d); }
          b.append(dots);
          b.addEventListener('click', () => this.set(spec.key, th.name));
          grid.append(b);
          items.set(th.name, b);
        }
        sync = (f) => { for (const [n, b] of items) b.classList.toggle('active', n === f.effective); };
        break;
      }
      case 'font': {
        const fonts = this.msg?.fonts;
        if (!fonts?.ok) {
          const input = h('input', 'prefs-input');
          input.type = 'text';
          input.spellcheck = false;
          input.placeholder = 'Nome da família (vazio = padrão)';
          label.htmlFor = input.id = `pref-${spec.key}`;
          typed(input, (s) => s.trim()); // vazio = pilha padrão
          ctl.append(input);
          sync = (f) => { if (document.activeElement !== input) input.value = String(shown(f) ?? ''); };
          break;
        }
        const filter = h('input', 'prefs-input');
        filter.type = 'search';
        filter.placeholder = 'Filtrar fontes…';
        const list = h('div', 'prefs-fonts');
        const all = h('label', 'prefs-allfonts');
        const cb = h('input');
        cb.type = 'checkbox';
        cb.checked = this.allFonts;
        cb.addEventListener('change', () => { this.allFonts = cb.checked; this.render(); });
        all.append(cb, document.createTextNode(' mostrar todas as fontes (não só monoespaçadas)'));
        ctl.append(filter, list, all);
        const names = (this.allFonts ? fonts.all : fonts.mono) ?? [];
        const items = new Map<string, HTMLButtonElement>();
        const def = h('button', 'prefs-font', 'Padrão do Glazeminal');
        def.addEventListener('click', () => this.set(spec.key, null));
        list.append(def);
        items.set('', def);
        for (const n of names) {
          const b = h('button', 'prefs-font', n);
          b.style.fontFamily = `"${n.replace(/["\\]/g, '')}", monospace`;
          b.addEventListener('click', () => this.set(spec.key, n));
          list.append(b);
          items.set(n, b);
        }
        filter.addEventListener('input', () => {
          const q = filter.value.trim().toLowerCase();
          for (const [n, b] of items) b.hidden = q !== '' && n !== '' && !n.toLowerCase().includes(q);
        });
        sync = (f) => {
          const cur = String(f.effective ?? '');
          for (const [n, b] of items) b.classList.toggle('active', n === cur);
          if (cur && !items.has(cur)) def.textContent = `Padrão do Glazeminal (atual: ${cur})`;
        };
        break;
      }
    }
    return {
      spec, el,
      sync: (f) => {
        sync(f);
        const changed = f.inFile;
        mark.hidden = !changed;
        reset.hidden = !changed;
        const w = this.warnings.get(spec.key) ?? f.warning ?? '';
        warn.textContent = w;
        warn.hidden = w === '';
      },
    };
  }
}
