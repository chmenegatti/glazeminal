// Base das listas de troca (perfil, tema): caixa no topo com filtro; setas
// movem, Enter escolhe e fecha, Esc ou o próprio atalho fecham. Teclado,
// filtro, foco e seleção ficam aqui; a subclasse diz os itens, a linha e o
// que escolher faz.
import { chordOf } from './keys';
import { moveSel } from './profileswitch';

export function h<K extends keyof HTMLElementTagNameMap>(tag: K, cls = '', text = ''): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

export interface SwitchListOpts {
  aria: string; // rótulo do diálogo
  placeholder: string;
  empty: string; // texto sem itens
  toggleKey: string; // ação de [keys] que abre (e fecha) a lista
}

export abstract class SwitchList<T extends { label: string; active: boolean }> {
  private el?: HTMLDivElement;
  private input?: HTMLInputElement;
  private list?: HTMLDivElement;
  private items: T[] = [];
  private sel = 0;
  private notified?: T; // último item passado a onSelect
  private primed = false; // já houve a seleção inicial depois de carregar
  protected loaded = false;
  /** seleção inicial no item ativo (listas de troca); a paleta começa no primeiro */
  protected startAtActive = true;

  constructor(
    private opts: SwitchListOpts,
    protected keys: () => Record<string, string[]>,
    private onClose: () => void,
  ) {}

  /** itens para o filtro q, na ordem de exibição */
  protected abstract itemsFor(q: string): T[];
  /** Enter ou clique num item (a lista já fechou) */
  protected abstract choose(it: T): void;
  /** conteúdo da linha; padrão: só o rótulo */
  protected row(it: T): HTMLElement { return h('span', '', it.label); }
  /** a seleção mudou por ação da pessoa (setas, mouse, filtro) */
  protected onSelect(_it: T | undefined): void {}
  /** fechou sem escolher (Esc, atalho, close() de fora) */
  protected onCancel(): void {}
  /** a lista abriu (pedir estado, por exemplo) */
  protected onOpen(): void {}

  get isOpen(): boolean { return this.el !== undefined; }

  focusTarget(): HTMLElement | null { return this.input ?? null; }

  open(): void {
    if (this.el) { this.input?.focus(); return; }
    const el = h('div', 'pswitch');
    el.setAttribute('role', 'dialog');
    el.setAttribute('aria-label', this.opts.aria);
    el.dataset.glzInternal = ''; // foco aqui não é saída da janela (input.ts)
    const input = h('input', 'pswitch-q');
    input.type = 'search';
    input.placeholder = this.opts.placeholder;
    input.spellcheck = false;
    input.addEventListener('input', () => { this.sel = -1; this.render(); });
    const list = h('div', 'pswitch-list');
    list.setAttribute('role', 'listbox');
    el.append(input, list);
    el.addEventListener('keydown', (e) => this.onKey(e));
    el.addEventListener('keyup', (e) => e.stopPropagation());
    el.addEventListener('mousedown', (e) => { if (e.target !== input) e.preventDefault(); });
    document.body.append(el);
    this.el = el;
    this.input = input;
    this.list = list;
    this.loaded = false;
    this.notified = undefined;
    this.primed = false;
    this.sel = -1;
    this.render();
    input.focus();
    this.onOpen();
  }

  /** fecha sem escolher */
  close(): void { this.finish(false); }

  private finish(chosen: boolean): void {
    if (!this.el) return;
    this.el.remove();
    this.el = this.input = this.list = undefined;
    if (!chosen) this.onCancel();
    this.onClose();
  }

  /** tecla vinda do terminal (foco fora da caixa): Esc e o atalho fecham;
   * nada vai ao shell */
  key(e: KeyboardEvent): boolean {
    if (!this.el) return false;
    if (e.type === 'keydown' && (e.key === 'Escape' || this.isToggle(e))) this.close();
    return true;
  }

  private isToggle(e: KeyboardEvent): boolean {
    return (this.keys()[this.opts.toggleKey] ?? []).includes(chordOf(e));
  }

  private onKey(e: KeyboardEvent): void {
    e.stopPropagation();
    const n = this.items.length;
    switch (e.key) {
      case 'Escape': e.preventDefault(); this.close(); return;
      case 'ArrowDown': e.preventDefault(); this.sel = moveSel(this.sel, 1, n); this.paint(); return;
      case 'ArrowUp': e.preventDefault(); this.sel = moveSel(this.sel, -1, n); this.paint(); return;
      case 'Enter': e.preventDefault(); if (this.items[this.sel]) this.pick(this.items[this.sel]); return;
    }
    if (this.isToggle(e)) { e.preventDefault(); this.close(); }
  }

  private pick(it: T): void {
    this.finish(true);
    this.choose(it);
  }

  /** redesenha (estado novo ou filtro) */
  protected render(): void {
    if (!this.list || !this.input) return;
    if (!this.loaded) { this.list.replaceChildren(h('div', 'pswitch-empty', 'Carregando…')); return; }
    // estado novo com a lista aberta: a seleção segue o item, não o índice
    const prev = this.sel >= 0 ? this.items[this.sel]?.label : undefined;
    this.items = this.itemsFor(this.input.value);
    if (prev !== undefined) this.sel = this.items.findIndex((i) => i.label === prev);
    // seleção inicial (e depois de filtrar): o ativo, senão o primeiro
    if (this.sel < 0 || this.sel >= this.items.length) {
      const a = this.items.findIndex((i) => i.active);
      this.sel = this.startAtActive && a >= 0 && !this.input.value.trim() ? a : 0;
    }
    // a primeira seleção depois de carregar não é ação da pessoa
    if (!this.primed) { this.primed = true; this.notified = this.items[this.sel]; }
    const rows = this.items.map((it, i) => {
      const r = h('div', 'pswitch-item' + this.rowClass(it));
      r.setAttribute('role', 'option');
      r.append(h('span', 'pswitch-mark', it.active ? '●' : ''), this.row(it));
      r.addEventListener('mousemove', () => { if (this.sel !== i) { this.sel = i; this.paint(); } });
      r.addEventListener('click', () => this.pick(it));
      return r;
    });
    this.list.replaceChildren(...(rows.length ? rows : [h('div', 'pswitch-empty', this.opts.empty)]));
    this.paint();
  }

  /** classe extra da linha (ex.: ' create') */
  protected rowClass(_it: T): string { return ''; }

  private paint(): void {
    if (!this.list) return;
    this.list.querySelectorAll<HTMLElement>('.pswitch-item').forEach((r, i) => {
      r.classList.toggle('sel', i === this.sel);
      r.setAttribute('aria-selected', String(i === this.sel));
      if (i === this.sel) r.scrollIntoView({ block: 'nearest' });
    });
    const cur = this.items[this.sel];
    if (this.loaded && cur?.label !== this.notified?.label) {
      this.notified = cur;
      this.onSelect(cur);
    }
  }
}
