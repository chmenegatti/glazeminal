// Camada da tela de preferências: painel à direita (o terminal fica à
// vista para o preview), seções, busca e um controle por campo. Cada
// mudança vai ao Go (prefs-set), que grava o config.toml; o hot reload
// aplica e a tela relê o estado (prefs-get).
import { showNotice } from './notice';
import { ThemeEditor, type ThemeColors } from './themeeditor';
import type { ThemeInfo } from './themeswitch';
import { chordOf } from './keys';
import type { KeyState } from './keyseditor';
import { KeysSection } from './keysview';
import { coerce, FIELDS, filterFields, formatEnv, parseEnv, PROFILE_FIELDS, SECTIONS, validProfileName, type FieldSpec, type SectionId } from './prefs';

interface PrefField { key: string; inFile: boolean; file?: unknown; effective: unknown; default: unknown; warning?: string; profile?: string }
export interface ProfileState { name: string; fields: PrefField[]; error?: string }
export interface PrefsMsg {
  state: { fields: PrefField[]; themes: ThemeInfo[]; error?: string; path: string; profile?: string; configured?: string; profiles?: ProfileState[]; keys?: KeyState[] };
  fonts: { mono: string[] | null; all: string[] | null; ok: boolean };
  warning?: { key: string; text: string; profile?: string };
  selected?: string;
  reply?: string; // 'theme-save' na resposta da gravação do editor
  files?: boolean; // há diálogo de arquivo (importar arquivo, exportar)
}

/** resposta de theme-import */
export interface ImportMsg { t: 'theme-import'; name?: string; colors?: ThemeColors; error?: string; cancelled?: boolean }
/** resposta de theme-export */
export interface ExportMsg { t: 'theme-export'; path?: string; text?: string; error?: string; cancelled?: boolean }

const PREVIEW_END = '\u0000preview'; // timer da volta atrasada da prévia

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
  private previewing = false; // galeria com um tema em prévia (hover)
  private editor?: ThemeEditor; // editor de cores aberto (sobrevive a redesenhos)
  private clicked = false; // clicou num tema nesta passada do mouse pela galeria
  private shape = ''; // o que exige redesenhar a lista (seção, busca, erro, fontes)
  private profileSel = ''; // perfil aberto na seção Perfis
  private editing: 'new' | 'rename' | null = null; // campo de nome aberto
  private confirmDel = false;
  private opError = ''; // erro da última operação de perfil
  private keysSec = new KeysSection((m) => this.send(m), () => this.render());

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

  /** galeria: o mouse saiu (ou a tela fechou) com um tema em prévia */
  private endPreview(): void {
    clearTimeout(this.timers.get(PREVIEW_END));
    this.timers.delete(PREVIEW_END);
    this.clicked = false;
    if (!this.previewing) return;
    this.previewing = false;
    this.send({ t: 'theme-preview', name: '' });
    this.editor?.repreview(); // galeria de perfil com o editor aberto
  }

  private themeInfo(name: unknown): ThemeInfo | undefined {
    return this.msg?.state.themes.find((t) => t.name === name);
  }

  /** abre o editor de cores com o tema em vigor como base */
  private openEditor(): void {
    const f = this.msg?.state.fields.find((x) => x.key === 'theme.name');
    const base = this.themeInfo(f?.effective);
    if (base) this.openEditorWith(base);
  }

  /** campo de colar tema sob os botões (abre ou fecha) */
  private togglePaste(ctl: HTMLElement): void {
    const cur = ctl.querySelector('.prefs-paste-box');
    if (cur) { cur.remove(); return; }
    const box = h('div', 'prefs-paste-box');
    const ta = h('textarea', 'prefs-input prefs-paste');
    ta.rows = 6;
    ta.spellcheck = false;
    ta.placeholder = 'Cole aqui um tema do iTerm2, Ghostty, Alacritty, Windows Terminal, Gogh ou base16';
    const ok = h('button', 'prefs-btn prefs-paste-ok', 'Importar');
    ok.addEventListener('click', () => { if (ta.value.trim()) this.send({ t: 'theme-import', text: ta.value }); });
    const no = h('button', 'prefs-btn prefs-btn-soft prefs-paste-cancel', 'Cancelar');
    no.addEventListener('click', () => box.remove());
    const bar = h('div', 'prefs-paste-bar');
    bar.append(no, ok);
    box.append(ta, bar);
    ctl.append(box);
    ta.focus();
  }

  /** resposta de theme-import: abre o editor com o tema convertido */
  importResult(m: ImportMsg): void {
    if (!this.el || m.cancelled) return;
    if (m.error || !m.colors) { this.themeWarning(m.error ?? 'importação falhou'); return; }
    const c = m.colors;
    const name = m.name ?? 'Importado';
    const ed = this.openEditorWith({ name: '', title: name, user: false, fg: c.fg, bg: c.bg, cursor: c.cursor, selection: c.selection, ansi: c.ansi }, name);
    ed.repreview();
  }

  /** resposta de theme-export: aviso no canto ou cópia para o clipboard */
  exportResult(m: ExportMsg): void {
    if (m.cancelled) return;
    if (m.path) { showNotice(`Tema exportado em ${m.path}`); return; }
    if (m.text !== undefined) {
      const text = m.text;
      Promise.resolve(navigator.clipboard?.writeText(text))
        .then(() => showNotice('Tema copiado'))
        .catch(() => this.themeWarning('não deu para copiar o tema'));
      return;
    }
    this.themeWarning(m.error ?? 'exportação falhou');
  }

  /** aviso na linha do tema (ou no canto, com a tela fechada) */
  private themeWarning(text: string): void {
    if (!this.el) { showNotice(text); return; }
    this.warnings.set('theme.name', text);
    this.render();
  }

  private openEditorWith(base: ThemeInfo, name?: string): ThemeEditor {
    this.endPreview();
    const old = this.editor;
    this.editor = undefined;
    old?.saved(); // some sem prévia: o editor novo manda a dele
    const ed = new ThemeEditor(base, this.send, () => {
      if (this.editor !== ed) return;
      this.editor = undefined;
      this.shape = '';
      this.render();
      // o foco estava no editor, que saiu: sem isso cai no body
      this.body?.querySelector<HTMLElement>('.prefs-theme-edit')?.focus();
    }, undefined, name);
    this.editor = ed;
    this.shape = '';
    this.render();
    ed.el.querySelector<HTMLInputElement>('.te-name-input')?.focus();
    return ed;
  }

  close(): void {
    if (!this.el) return;
    for (const [k, t] of this.timers) { clearTimeout(t); this.flush(k); }
    this.timers.clear();
    this.endPreview();
    const ed = this.editor;
    this.editor = undefined;
    ed?.cancel(); // volta ao tema de antes
    this.el.remove();
    this.el = this.body = this.search = undefined;
    this.rows.clear();
    this.warnings.clear();
    this.editing = null;
    this.confirmDel = false;
    this.opError = '';
    this.keysSec.stop();
    this.onClose();
  }

  /** pede o estado de novo (config recarregada, aviso novo) */
  refresh(): void {
    if (this.el) this.send({ t: 'prefs-get' });
  }

  update(m: PrefsMsg): void {
    if (!this.el) return;
    this.msg = m;
    this.keysSec.setState(m.state.keys);
    if (m.warning?.key === 'keys') this.keysSec.warn(m.warning.text);
    if (m.warning) {
      const w = m.warning;
      if (w.key === 'profile' && !w.profile) this.opError = w.text;
      else this.warnings.set(w.profile ? `${w.profile}\u0000${w.key}` : w.key, w.text);
    }
    if (m.selected) this.profileSel = m.selected;
    if (this.editor?.saving && m.reply === 'theme-save') {
      if (m.warning?.key === 'theme.edit') this.editor.fail(m.warning.text);
      else this.editor.saved();
    }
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
      if (this.keysSec.escape()) return;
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
    const prof = this.section === 'perfis' && !q.trim() && m ? this.profShape(m) : '';
    const keys = (this.section === 'atalhos' || q.trim()) && m ? this.keysSec.shape() : '';
    const shape = [this.section, q, m ? (m.state.error ?? '') : 'loading', m?.fonts.ok, this.allFonts, prof, m?.files, keys].join('\u0000');
    if (shape !== this.shape) {
      this.shape = shape;
      this.build(q);
      // a grade sumiu debaixo do mouse (busca, seção): sem mouseleave
      if (!this.body.querySelector('.prefs-themes')) this.endPreview();
    }
    if (!m || m.state.error) return;
    for (const f of m.state.fields) this.rows.get(f.key)?.sync(f);
    const ps = this.curProfile();
    if (ps) for (const f of ps.fields) this.rows.get(`${ps.name}\u0000${f.key}`)?.sync(f);
  }

  /** perfil aberto na seção: o escolhido, senão o ativo, senão o primeiro */
  private curProfile(): ProfileState | undefined {
    const ps = this.msg?.state.profiles ?? [];
    const cur = ps.find((p) => p.name === this.profileSel)
      ?? ps.find((p) => p.name === this.msg?.state.profile) ?? ps[0];
    this.profileSel = cur?.name ?? '';
    return cur;
  }

  private profShape(m: PrefsMsg): string {
    const cur = this.curProfile();
    const names = (m.state.profiles ?? []).map((p) => p.name).join('/');
    return [names, m.state.profile ?? '', cur?.name ?? '', cur?.error ?? '', this.editing ?? '', this.confirmDel, this.opError].join('|');
  }

  /** seção Perfis: lista, botões e o editor do perfil aberto */
  private buildProfiles(body: HTMLElement): void {
    const m = this.msg as PrefsMsg;
    const ps = m.state.profiles ?? [];
    const cur = this.curProfile();
    const active = m.state.profile ?? '';
    const pick = (name: string) => { this.profileSel = name; this.editing = null; this.confirmDel = false; this.opError = ''; this.render(); };

    const list = h('div', 'prefs-prof-list');
    for (const p of ps) {
      const b = h('button', 'prefs-prof-item' + (p.name === cur?.name ? ' active' : ''));
      b.append(h('span', 'prefs-prof-mark', p.name === active ? '●' : ''), document.createTextNode(p.name));
      if (p.name === active) b.title = 'Perfil em uso';
      b.addEventListener('click', () => pick(p.name));
      list.append(b);
    }
    if (ps.length === 0) list.append(h('p', 'prefs-empty', 'Nenhum perfil ainda. Um perfil troca tema, fonte e shell de uma vez (Ctrl+Shift+,).'));

    if (this.editing) {
      const inp = h('input', 'prefs-input');
      inp.type = 'text';
      inp.spellcheck = false;
      inp.placeholder = 'Nome do perfil';
      const mode = this.editing;
      inp.value = mode === 'rename' ? (cur?.name ?? '') : '';
      inp.addEventListener('input', () => inp.classList.remove('invalid'));
      inp.addEventListener('keydown', (e) => {
        if (e.key === 'Enter') {
          e.preventDefault();
          const n = inp.value.trim();
          if (!validProfileName(n)) { inp.classList.add('invalid'); return; }
          if (mode === 'new') this.send({ t: 'profile-op', op: 'new', text: n });
          else if (cur && n !== cur.name) this.send({ t: 'profile-op', op: 'rename', profile: cur.name, text: n }); // a resposta (selected) abre o nome novo
          this.editing = null;
          this.render();
        } else if (e.key === 'Escape') {
          e.preventDefault();
          e.stopPropagation();
          this.editing = null;
          this.render();
        }
      });
      list.append(inp);
      queueMicrotask(() => { inp.focus(); inp.select(); });
    }

    const bar = h('div', 'prefs-prof-bar');
    const btn = (label: string, on: () => void, disabled = false) => {
      const b = h('button', 'prefs-btn', label);
      b.disabled = disabled;
      b.addEventListener('click', on);
      bar.append(b);
    };
    btn('Novo', () => { this.editing = 'new'; this.confirmDel = false; this.opError = ''; this.render(); });
    btn('Duplicar', () => { this.opError = ''; this.send({ t: 'profile-op', op: 'dup', profile: cur?.name }); }, !cur);
    btn('Renomear', () => { this.editing = 'rename'; this.confirmDel = false; this.opError = ''; this.render(); }, !cur);
    btn('Apagar', () => { this.confirmDel = true; this.editing = null; this.render(); }, !cur);
    btn(cur && cur.name === active ? 'Em uso' : 'Usar este', () => this.send({ t: 'prefs-set', name: 'profile', value: cur?.name }), !cur || cur.name === active);
    if (this.confirmDel && cur) {
      const ask = h('div', 'prefs-prof-ask');
      ask.append(document.createTextNode(`Apagar o perfil ${cur.name}? `));
      const yes = h('button', 'prefs-btn danger', 'Sim');
      yes.addEventListener('click', () => { this.confirmDel = false; this.send({ t: 'profile-op', op: 'delete', profile: cur.name }); this.profileSel = ''; this.render(); });
      const no = h('button', 'prefs-btn', 'Não');
      no.addEventListener('click', () => { this.confirmDel = false; this.render(); });
      ask.append(yes, no);
      bar.append(ask);
    }
    body.append(list, bar);
    if (this.opError) body.append(h('div', 'prefs-warn', this.opError));
    if (!cur) return;
    if (cur.error) {
      const box = h('div', 'prefs-error');
      box.append(h('p', '', 'Este perfil tem um erro e não pode ser editado aqui até ser corrigido:'));
      box.append(h('pre', '', `${m.state.path.replace(/config\.toml$/, `profiles/${cur.name}.toml`)}\n${cur.error}`));
      body.append(box);
      return;
    }
    body.append(h('h3', 'prefs-prof-title', cur.name));
    for (const spec of PROFILE_FIELDS) {
      const row = this.row(spec, false, cur.name);
      this.rows.set(`${cur.name}\u0000${spec.key}`, row);
      body.append(row.el);
    }
  }

  private build(q: string): void {
    const body = this.body as HTMLDivElement;
    body.replaceChildren();
    this.rows.clear();
    const m = this.msg;
    // captura só vive com a lista de atalhos na tela
    if (!m || m.state.error || (!q.trim() && this.section !== 'atalhos')) this.keysSec.stop();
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
    if (!searching && this.section === 'perfis') { this.buildProfiles(body); return; }
    if (!searching && this.section === 'atalhos') { this.keysSec.build(body); return; }
    const list = searching ? filterFields(FIELDS, q) : FIELDS.filter((f) => f.section === this.section);
    for (const spec of list) {
      const row = this.row(spec, searching);
      this.rows.set(spec.key, row);
      body.append(row.el);
    }
    const keys = searching ? this.keysSec.build(body, q) : 0;
    if (list.length === 0 && keys === 0) body.append(h('p', 'prefs-empty', 'Nada encontrado.'));
  }

  private set(key: string, value: unknown, profile?: string): void {
    this.warnings.delete(profile ? `${profile}\u0000${key}` : key);
    this.send(profile ? { t: 'prefs-set', name: key, value, profile } : { t: 'prefs-set', name: key, value });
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

  private row(spec: FieldSpec, showSection: boolean, profile?: string): Row {
    const rk = profile ? `${profile}\u0000${spec.key}` : spec.key; // timers, avisos, linhas
    const set = (k: string, v: unknown) => this.set(k, v, profile);
    const el = h('div', 'prefs-field');
    const top = h('div', 'prefs-top');
    const label = h('label', 'prefs-label', spec.label);
    if (showSection) top.append(h('span', 'prefs-where', SECTIONS.find(([id]) => id === spec.section)?.[1] ?? ''));
    top.append(label);
    const mark = h('span', 'prefs-mark', '●');
    mark.title = profile ? 'Definido neste perfil' : 'Alterado no config.toml';
    const reset = h('button', 'prefs-reset', profile ? 'Herdar' : 'Padrão');
    reset.title = profile ? 'Volta ao valor do config.toml (remove a linha do perfil)' : 'Voltar ao padrão (remove a linha do config.toml)';
    reset.addEventListener('click', () => set(spec.key, null));
    top.append(mark, reset);
    const ctl = h('div', 'prefs-ctl');
    const desc = h('div', 'prefs-desc', spec.desc + (spec.newPanesOnly ? ' Vale para painéis novos.' : ''));
    const warn = h('div', 'prefs-warn');
    // campo da base que o perfil ativo define: mostra o efetivo e leva ao perfil
    const via = h('div', 'prefs-via');
    via.hidden = true;
    el.append(top, ctl, desc, via, warn);

    const shown = (f: PrefField) => (f.inFile && !f.profile ? f.file : f.effective);
    let sync: (f: PrefField) => void = () => {};
    const c = spec.control;
    const typed = (input: HTMLInputElement, toValue: (s: string) => unknown) => {
      const go = () => {
        const v = toValue(input.value);
        input.classList.toggle('invalid', v === null);
        if (v !== null) set(spec.key, v);
      };
      input.addEventListener('input', () => {
        this.pending.set(rk, go);
        this.later(rk, 400, () => this.flush(rk));
      });
      const now = () => { clearTimeout(this.timers.get(rk)); this.timers.delete(rk); this.flush(rk); };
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
        label.htmlFor = input.id = `pref-${rk}`;
        typed(input, (s) => coerce(spec, s));
        ctl.append(input);
        sync = (f) => { if (document.activeElement !== input) { input.value = String(shown(f) ?? ''); input.classList.remove('invalid'); } };
        break;
      }
      case 'lines': {
        const ta = h('textarea', 'prefs-input prefs-lines');
        ta.spellcheck = false;
        ta.rows = 4;
        label.htmlFor = ta.id = `pref-${rk}`;
        const go = () => {
          const v = parseEnv(ta.value);
          ta.classList.toggle('invalid', v === null);
          if (v !== null) set(spec.key, v);
        };
        ta.addEventListener('input', () => {
          this.pending.set(rk, go);
          this.later(rk, 400, () => this.flush(rk));
        });
        ta.addEventListener('blur', () => { clearTimeout(this.timers.get(rk)); this.timers.delete(rk); this.flush(rk); });
        ctl.append(ta);
        sync = (f) => {
          if (document.activeElement === ta) return;
          ta.value = formatEnv(Array.isArray(shown(f)) ? (shown(f) as string[]) : []);
          ta.classList.remove('invalid');
        };
        break;
      }
      case 'slider': {
        const input = h('input', 'prefs-range');
        input.type = 'range';
        input.min = String(c.min); input.max = String(c.max); input.step = String(c.step);
        const out = h('span', 'prefs-out');
        let last = 0;
        const send = () => set(spec.key, Number(input.value));
        input.addEventListener('input', () => {
          out.textContent = Number(input.value).toFixed(2).replace('.', ',');
          if (performance.now() - last > 150) { last = performance.now(); send(); }
        });
        input.addEventListener('change', send);
        label.htmlFor = input.id = `pref-${rk}`;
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
        sw.addEventListener('change', () => set(spec.key, sw.checked));
        label.htmlFor = sw.id = `pref-${rk}`;
        ctl.append(sw);
        sync = (f) => { sw.checked = Boolean(f.effective); };
        break;
      }
      case 'choice': {
        const btns = c.options.map(([v, l]) => {
          const b = h('button', 'prefs-opt', l);
          b.addEventListener('click', () => set(spec.key, v));
          ctl.append(b);
          return [v, b] as const;
        });
        sync = (f) => { for (const [v, b] of btns) b.classList.toggle('active', f.effective === v); };
        break;
      }
      case 'theme': {
        if (!profile && this.editor) { ctl.append(this.editor.el); break; }
        const grid = h('div', 'prefs-themes');
        grid.addEventListener('mouseleave', () => {
          // depois de um clique a config recarrega em ~100 ms: voltar já
          // pintaria o tema antigo por um instante, então espera
          if (this.clicked) this.later(PREVIEW_END, 500, () => this.endPreview());
          else this.endPreview();
        });
        ctl.append(grid);
        const items = new Map<string, HTMLButtonElement>();
        for (const th of this.msg?.state.themes ?? []) {
          const b = h('button', 'prefs-theme');
          b.style.background = hex(th.bg);
          b.style.color = hex(th.fg);
          b.append(h('span', 'prefs-theme-name', th.name));
          const dots = h('span', 'prefs-dots');
          for (const a of th.ansi.slice(0, 8)) { const d = h('i'); d.style.background = hex(a); dots.append(d); }
          b.append(dots);
          b.addEventListener('click', () => { this.clicked = true; set(spec.key, th.name); });
          b.addEventListener('mouseenter', () => {
            clearTimeout(this.timers.get(PREVIEW_END));
            this.timers.delete(PREVIEW_END);
            this.previewing = true;
            this.send({ t: 'theme-preview', name: th.name });
          });
          grid.append(b);
          items.set(th.name, b);
        }
        sync = (f) => { for (const [n, b] of items) b.classList.toggle('active', n === f.effective); };
        if (!profile) {
          const acts = h('div', 'prefs-theme-actions');
          const eb = h('button', 'prefs-btn prefs-theme-edit', 'Editar cópia…');
          eb.addEventListener('click', () => this.openEditor());
          acts.append(eb);
          const act = (label: string, fn: () => void) => {
            const b = h('button', 'prefs-btn prefs-btn-soft', label);
            b.addEventListener('click', fn);
            acts.append(b);
          };
          if (this.msg?.files) act('Importar arquivo…', () => this.send({ t: 'theme-import' }));
          act('Colar tema…', () => this.togglePaste(ctl));
          act('Exportar…', () => this.send({ t: 'theme-export' }));
          ctl.append(acts);
          const syncGrid = sync;
          sync = (f) => {
            syncGrid(f);
            eb.textContent = this.themeInfo(f.effective)?.user ? 'Editar' : 'Editar cópia…';
          };
        }
        break;
      }
      case 'font': {
        const fonts = this.msg?.fonts;
        if (!fonts?.ok) {
          const input = h('input', 'prefs-input');
          input.type = 'text';
          input.spellcheck = false;
          input.placeholder = 'Nome da família (vazio = padrão)';
          label.htmlFor = input.id = `pref-${rk}`;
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
        const def = h('button', 'prefs-font', profile ? 'Herdar do config.toml' : 'Padrão do Glazeminal');
        def.addEventListener('click', () => set(spec.key, null));
        list.append(def);
        items.set('', def);
        for (const n of names) {
          const b = h('button', 'prefs-font', n);
          b.style.fontFamily = `"${n.replace(/["\\]/g, '')}", monospace`;
          b.addEventListener('click', () => set(spec.key, n));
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
          if (cur && !items.has(cur) && !profile) def.textContent = `Padrão do Glazeminal (atual: ${cur})`;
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
        const w = this.warnings.get(rk) ?? f.warning ?? '';
        warn.textContent = w;
        warn.hidden = w === '';
        via.hidden = !f.profile;
        if (f.profile) {
          const name = f.profile;
          via.replaceChildren(document.createTextNode(`Definido pelo perfil ${name}. `));
          const go = h('button', 'prefs-link', 'Editar perfil');
          go.addEventListener('click', () => {
            this.section = 'perfis';
            this.profileSel = name;
            if (this.search) this.search.value = '';
            this.render();
          });
          via.append(go);
        }
      },
    };
  }
}
