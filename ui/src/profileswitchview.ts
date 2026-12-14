// Lista de troca de perfil (Ctrl+Shift+,): caixa no topo com filtro; setas
// movem, Enter troca o perfil da janela (prefs-set profile) e fecha, Esc
// fecha. O estado vem do mesmo controle {t:"prefs"} da tela de preferências.
import { chordOf } from './keys';
import { activeOf, moveSel, switchItems, type SwitchItem } from './profileswitch';
import type { PrefsMsg } from './prefsview';

function h<K extends keyof HTMLElementTagNameMap>(tag: K, cls = '', text = ''): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

export class ProfileSwitchView {
  private el?: HTMLDivElement;
  private input?: HTMLInputElement;
  private list?: HTMLDivElement;
  private profiles: string[] = [];
  private active = '';
  private loaded = false;
  private items: SwitchItem[] = [];
  private sel = 0;

  constructor(
    private send: (m: object) => void,
    private keys: () => Record<string, string[]>,
    private onClose: () => void,
    private openPrefsAt: (section: 'perfis') => void,
  ) {}

  get isOpen(): boolean { return this.el !== undefined; }

  focusTarget(): HTMLElement | null { return this.input ?? null; }

  open(): void {
    if (this.el) { this.input?.focus(); return; }
    const el = h('div', 'pswitch');
    el.setAttribute('role', 'dialog');
    el.setAttribute('aria-label', 'Trocar perfil');
    el.dataset.glzInternal = ''; // foco aqui não é saída da janela (input.ts)
    const input = h('input', 'pswitch-q');
    input.type = 'search';
    input.placeholder = 'Perfil…';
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
    this.sel = -1;
    this.render();
    input.focus();
    this.send({ t: 'prefs-get' });
  }

  close(): void {
    if (!this.el) return;
    this.el.remove();
    this.el = this.input = this.list = undefined;
    this.onClose();
  }

  /** pede o estado de novo (config recarregada) */
  refresh(): void {
    if (this.el) this.send({ t: 'prefs-get' });
  }

  update(m: PrefsMsg): void {
    if (!this.el) return;
    this.profiles = (m.state.profiles ?? []).map((p) => p.name);
    this.active = activeOf(m.state.profile ?? '', m.state.configured ?? '');
    this.loaded = true;
    this.render();
  }

  /** tecla vinda do terminal (foco fora da caixa): nada vai ao shell */
  key(e: KeyboardEvent): boolean {
    if (!this.el) return false;
    if (e.type === 'keydown' && e.key === 'Escape') this.close();
    return true;
  }

  private onKey(e: KeyboardEvent): void {
    e.stopPropagation();
    const n = this.items.length;
    switch (e.key) {
      case 'Escape': e.preventDefault(); this.close(); return;
      case 'ArrowDown': e.preventDefault(); this.sel = moveSel(this.sel, 1, n); this.paint(); return;
      case 'ArrowUp': e.preventDefault(); this.sel = moveSel(this.sel, -1, n); this.paint(); return;
      case 'Enter': e.preventDefault(); if (this.items[this.sel]) this.choose(this.items[this.sel]); return;
    }
    if ((this.keys().profile_switch ?? []).includes(chordOf(e))) { e.preventDefault(); this.close(); }
  }

  private choose(it: SwitchItem): void {
    this.close();
    if (it.kind === 'create') { this.openPrefsAt('perfis'); return; }
    if (it.active) return;
    this.send({ t: 'prefs-set', name: 'profile', value: it.kind === 'none' ? null : it.name });
  }

  private render(): void {
    if (!this.list || !this.input) return;
    if (!this.loaded) { this.list.replaceChildren(h('div', 'pswitch-empty', 'Carregando…')); return; }
    this.items = switchItems(this.profiles, this.active, this.input.value);
    // seleção inicial (e depois de filtrar): o ativo, senão o primeiro
    if (this.sel < 0 || this.sel >= this.items.length) {
      const a = this.items.findIndex((i) => i.active);
      this.sel = a >= 0 && !this.input.value.trim() ? a : 0;
    }
    const rows = this.items.map((it, i) => {
      const r = h('div', 'pswitch-item' + (it.kind === 'create' ? ' create' : ''));
      r.setAttribute('role', 'option');
      r.append(h('span', 'pswitch-mark', it.active ? '●' : ''), h('span', '', it.label));
      r.addEventListener('mousemove', () => { if (this.sel !== i) { this.sel = i; this.paint(); } });
      r.addEventListener('click', () => this.choose(it));
      return r;
    });
    this.list.replaceChildren(...(rows.length ? rows : [h('div', 'pswitch-empty', 'Nenhum perfil.')]));
    this.paint();
  }

  private paint(): void {
    if (!this.list) return;
    this.list.querySelectorAll<HTMLElement>('.pswitch-item').forEach((r, i) => {
      r.classList.toggle('sel', i === this.sel);
      r.setAttribute('aria-selected', String(i === this.sel));
      if (i === this.sel) r.scrollIntoView({ block: 'nearest' });
    });
  }
}
