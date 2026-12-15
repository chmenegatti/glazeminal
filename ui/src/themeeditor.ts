// Editor de cores de tema (preferências › Aparência): 20 cores com seletor
// do sistema e campo hex; cada mudança faz prévia no terminal (uma por
// quadro); "Salvar como" grava em themes/ (theme-save) e o tema passa a
// valer; Cancelar ou Esc voltam ao tema de antes.
import type { ThemeInfo } from './themeswitch';

export interface ThemeColors { fg: number; bg: number; cursor: number; selection: number; ansi: number[] }

/** #rrggbb ou rrggbb (maiúsculas e espaços nas pontas valem); null se não */
export function parseHex(s: string): number | null {
  const m = /^#?([0-9a-f]{6})$/i.exec(s.trim());
  return m ? parseInt(m[1], 16) : null;
}

const toHex = (n: number) => `#${(n & 0xffffff).toString(16).padStart(6, '0')}`;

function h<K extends keyof HTMLElementTagNameMap>(tag: K, cls = '', text = ''): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

const NAMED: [key: 'fg' | 'bg' | 'cursor' | 'selection', label: string][] = [
  ['fg', 'Texto'], ['bg', 'Fundo'], ['cursor', 'Cursor'], ['selection', 'Seleção'],
];

export class ThemeEditor {
  readonly el: HTMLElement;
  private colors: ThemeColors;
  private nameInput: HTMLInputElement;
  private warn: HTMLElement;
  private saveBtn: HTMLButtonElement;
  private cancelBtn: HTMLButtonElement;
  private pending = false; // prévia agendada para o próximo quadro
  private busy = false;
  private closed = false; // depois de fechar, prévia agendada não sai

  constructor(
    private base: ThemeInfo,
    private send: (m: object) => void,
    private onDone: () => void,
    private frame: (f: () => void) => void = (f) => { requestAnimationFrame(() => f()); },
    name?: string, // nome inicial (tema importado); sem ele, "<título> (cópia)" ou o próprio
  ) {
    this.colors = { fg: base.fg, bg: base.bg, cursor: base.cursor, selection: base.selection, ansi: [...base.ansi] };
    const el = h('div', 'theme-editor');
    const top = h('div', 'te-name');
    const label = h('label', 'te-label', 'Nome');
    this.nameInput = h('input', 'te-name-input');
    this.nameInput.type = 'text';
    this.nameInput.spellcheck = false;
    this.nameInput.value = name ?? (base.user ? base.title : `${base.title} (cópia)`);
    this.nameInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); this.save(); } });
    label.htmlFor = this.nameInput.id = 'te-name';
    this.warn = h('div', 'te-warn');
    top.append(label, this.nameInput, this.warn);

    const named = h('div', 'te-named');
    for (const [k, l] of NAMED) {
      named.append(this.entry(k, l, () => this.colors[k], (v) => { this.colors[k] = v; }));
    }
    const ansiBox = h('div', 'te-ansi');
    for (const [row, l] of [[0, 'Normais'], [1, 'Claras']] as const) {
      const r = h('div', 'te-ansi-row');
      r.append(h('span', 'te-label', l));
      for (let i = row * 8; i < row * 8 + 8; i++) {
        r.append(this.entry(`ansi${i}`, '', () => this.colors.ansi[i], (v) => { this.colors.ansi[i] = v; }));
      }
      ansiBox.append(r);
    }

    const actions = h('div', 'te-actions');
    const cancel = h('button', 'prefs-btn te-cancel', 'Cancelar');
    cancel.addEventListener('click', () => this.cancel());
    this.cancelBtn = cancel;
    this.saveBtn = h('button', 'prefs-btn te-save', 'Salvar como');
    this.saveBtn.addEventListener('click', () => this.save());
    actions.append(cancel, this.saveBtn);

    el.append(top, named, ansiBox, actions);
    el.addEventListener('keydown', (e) => {
      if (e.key !== 'Escape') return;
      e.preventDefault();
      e.stopPropagation();
      if (!this.busy) this.cancel(); // gravando: espera a resposta
    });
    this.el = el;
  }

  get saving(): boolean { return this.busy; }

  /** uma cor: quadrado (seletor do sistema) + campo hex, sincronizados */
  private entry(key: string, label: string, get: () => number, set: (v: number) => void): HTMLElement {
    const box = h('div', 'te-color');
    box.dataset.key = key;
    const pick = h('input', 'te-pick');
    pick.type = 'color';
    pick.value = toHex(get());
    const hex = h('input', 'te-hex');
    hex.type = 'text';
    hex.spellcheck = false;
    hex.value = toHex(get());
    if (label) {
      const l = h('label', 'te-label', label);
      l.htmlFor = pick.id = `te-${key}`;
      box.append(l);
    } else pick.title = hex.title = key.replace('ansi', 'ANSI ');
    pick.addEventListener('input', () => {
      const v = parseHex(pick.value);
      if (v === null) return;
      set(v);
      hex.value = toHex(v);
      hex.classList.remove('invalid');
      this.syncButtons();
      this.preview();
    });
    hex.addEventListener('input', () => {
      const v = parseHex(hex.value);
      hex.classList.toggle('invalid', v === null);
      this.syncButtons();
      if (v === null) return;
      set(v);
      pick.value = toHex(v);
      this.preview();
    });
    box.append(pick, hex);
    return box;
  }

  private snapshot(): ThemeColors { return { ...this.colors, ansi: [...this.colors.ansi] }; }

  private preview(): void {
    if (this.pending) return;
    this.pending = true;
    this.frame(() => {
      this.pending = false;
      if (this.closed) return;
      this.send({ t: 'theme-preview', colors: this.snapshot() });
    });
  }

  /** manda de novo a prévia das cores editadas (outra prévia a desfez) */
  repreview(): void {
    if (!this.closed) this.send({ t: 'theme-preview', colors: this.snapshot() });
  }

  private hasInvalid(): boolean { return this.el?.querySelector('.te-hex.invalid') != null; }

  /** Salvar: nem gravando nem com hex inválido; Cancelar: não gravando */
  private syncButtons(): void {
    this.saveBtn.disabled = this.busy || this.hasInvalid();
    this.cancelBtn.disabled = this.busy;
  }

  private save(): void {
    if (this.busy || this.hasInvalid()) return;
    this.busy = true;
    this.syncButtons();
    this.warn.textContent = '';
    this.send({ t: 'theme-save', name: this.nameInput.value, colors: this.snapshot(), text: this.base.user ? this.base.name : '' });
  }

  /** gravação recusada ou falhou: avisa e libera o botão */
  fail(text: string): void {
    this.busy = false;
    this.syncButtons();
    this.warn.textContent = text;
  }

  /** gravou: fecha sem prévia (o tema novo chega pela recarga) */
  saved(): void {
    this.closed = true;
    this.onDone();
  }

  /** fecha sem gravar e volta ao tema de antes */
  cancel(): void {
    this.closed = true;
    this.send({ t: 'theme-preview', name: '' });
    this.onDone();
  }
}
