// Menu de contexto do botão direito: copiar, colar, selecionar tudo,
// links, abas/splits, busca, hints, configuração e ajuda. Cada item mostra
// o primeiro atalho configurado da ação.
import { formatChord } from './help';

export type MenuItem = { id: string; label: string; chord?: string; disabled?: boolean } | 'sep';
/** blocks: o painel tem shell integration (marcas de comando); fold: o
 * bloco da linha clicada pode ser recolhido ou está recolhido */
export interface MenuState { hasSelection: boolean; link: boolean; blocks?: boolean; fold?: 'collapse' | 'expand' }

type Spec = [id: string, label: string] | 'sep';

const SPECS: Spec[] = [
  ['copy', 'Copiar'],
  ['paste', 'Colar'],
  ['select_all', 'Selecionar tudo'],
  ['copy_output_here', 'Copiar saída do comando'],
  ['fold', 'Recolher saída'],
  'sep',
  ['open_link', 'Abrir link'],
  ['copy_link', 'Copiar link'],
  'sep',
  ['split_right', 'Dividir à direita'],
  ['split_down', 'Dividir abaixo'],
  ['new_tab', 'Nova aba'],
  ['close', 'Fechar painel'],
  'sep',
  ['search', 'Buscar…'],
  ['hints', 'Hints'],
  ['profile_switch', 'Perfil…'],
  ['theme_switch', 'Tema…'],
  ['preferences', 'Preferências…'],
  ['open_config', 'Abrir configuração…'],
  ['help', 'Ajuda'],
];

/** Itens do menu para o estado do clique, com os atalhos de keys. */
export function menuItems(keys: Record<string, string[]>, st: MenuState): MenuItem[] {
  const out: MenuItem[] = [];
  for (const s of SPECS) {
    if (s === 'sep') {
      if (out.length && out[out.length - 1] !== 'sep') out.push('sep');
      continue;
    }
    const [id, label] = s;
    if (!st.link && (id === 'open_link' || id === 'copy_link')) continue;
    if (!st.blocks && id === 'copy_output_here') continue;
    if ((!st.blocks || !st.fold) && id === 'fold') continue;
    const chord = keys[id]?.[0];
    const it: MenuItem = { id, label: id === 'fold' && st.fold === 'expand' ? 'Mostrar saída' : label };
    if (chord) it.chord = formatChord(chord);
    if (id === 'copy' && !st.hasSelection) it.disabled = true;
    out.push(it);
  }
  if (out[out.length - 1] === 'sep') out.pop();
  return out;
}

const APP_IDS = ['player', 'sep', 'profile_switch', 'theme_switch', 'preferences', 'open_config', 'sep', 'hints', 'help', 'about'];

/** Itens do menu ☰ da barra: o que não tem botão próprio, com atalhos.
 * updateAvailable: a verificação achou versão nova (o Sobre avisa). */
export function appMenuItems(keys: Record<string, string[]>, updateAvailable = false): MenuItem[] {
  return APP_IDS.map((id): MenuItem => {
    if (id === 'sep') return 'sep';
    if (id === 'about') return { id, label: updateAvailable ? 'Sobre · nova versão' : 'Sobre' };
    if (id === 'player') {
      const p: MenuItem = { id, label: 'Player' };
      if (keys.player?.[0]) p.chord = formatChord(keys.player[0]);
      return p;
    }
    const spec = SPECS.find((s) => s !== 'sep' && s[0] === id) as [string, string];
    const it: MenuItem = { id, label: spec[1] };
    const chord = keys[id]?.[0];
    if (chord) it.chord = formatChord(chord);
    return it;
  });
}

/** Botão direito abre o menu; se o app pediu mouse, só com Shift. */
export function rightClickOpensMenu(e: { button: number; shiftKey: boolean }, appMouse: boolean): boolean {
  return e.button === 2 && (!appMouse || e.shiftKey);
}

const usable = (i: MenuItem) => i !== 'sep' && !i.disabled;

/** Próximo item usável a partir de i na direção dir, dando a volta. */
export function nextIndex(items: MenuItem[], i: number, dir: 1 | -1): number {
  const n = items.length;
  let j = i < 0 ? (dir > 0 ? -1 : n) : i;
  for (let k = 0; k < n; k++) {
    j = (j + dir + n) % n;
    if (usable(items[j])) return j;
  }
  return -1;
}

/** O menu na tela: abre no ponto, fecha com Esc, clique fora, rolagem,
 * perda de foco ou ao executar um item. */
export class ContextMenu {
  private el?: HTMLDivElement;
  private items: MenuItem[] = [];
  private cur = -1;
  private run: (id: string) => void = () => {};
  private onClose: () => void = () => {};
  private ac?: AbortController;

  get isOpen(): boolean { return this.el !== undefined; }

  open(x: number, y: number, items: MenuItem[], run: (id: string) => void, onClose: () => void): void {
    this.close();
    this.items = items;
    this.run = run;
    this.onClose = onClose;
    this.cur = -1;
    const el = document.createElement('div');
    el.className = 'ctxmenu';
    el.setAttribute('role', 'menu');
    items.forEach((it, i) => {
      if (it === 'sep') {
        const hr = document.createElement('div');
        hr.className = 'ctxmenu-sep';
        el.appendChild(hr);
        return;
      }
      const row = document.createElement('div');
      row.className = 'ctxmenu-item' + (it.disabled ? ' disabled' : '');
      row.setAttribute('role', 'menuitem');
      row.dataset.i = String(i);
      const l = document.createElement('span');
      l.textContent = it.label;
      row.appendChild(l);
      if (it.chord) {
        const k = document.createElement('span');
        k.className = 'ctxmenu-chord';
        k.textContent = it.chord;
        row.appendChild(k);
      }
      row.addEventListener('mouseenter', () => { if (!it.disabled) this.highlight(i); });
      row.addEventListener('mousedown', (e) => { e.preventDefault(); e.stopPropagation(); });
      row.addEventListener('click', () => { if (!it.disabled) this.choose(i); });
      el.appendChild(row);
    });
    document.body.appendChild(el);
    // dentro da janela
    const r = el.getBoundingClientRect();
    el.style.left = `${Math.max(0, Math.min(x, window.innerWidth - r.width - 4))}px`;
    el.style.top = `${Math.max(0, Math.min(y, window.innerHeight - r.height - 4))}px`;
    this.el = el;
    this.ac = new AbortController();
    const opt = { signal: this.ac.signal, capture: true };
    window.addEventListener('mousedown', (e) => { if (!el.contains(e.target as Node)) this.close(); }, opt);
    window.addEventListener('wheel', () => this.close(), opt);
    window.addEventListener('blur', () => this.close(), opt);
    window.addEventListener('resize', () => this.close(), opt);
  }

  close(): void {
    if (!this.el) return;
    this.ac?.abort();
    this.el.remove();
    this.el = undefined;
    this.onClose();
  }

  /** Tecla com o menu aberto; true = consumida (nada vai ao terminal). */
  key(e: KeyboardEvent): boolean {
    if (!this.el) return false;
    if (e.type !== 'keydown') return true;
    switch (e.key) {
      case 'Escape': this.close(); break;
      case 'ArrowDown': this.highlight(nextIndex(this.items, this.cur, 1)); break;
      case 'ArrowUp': this.highlight(nextIndex(this.items, this.cur, -1)); break;
      case 'Home': this.highlight(nextIndex(this.items, -1, 1)); break;
      case 'End': this.highlight(nextIndex(this.items, -1, -1)); break;
      case 'Enter': case ' ': if (this.cur >= 0) this.choose(this.cur); break;
    }
    return true;
  }

  private highlight(i: number): void {
    this.cur = i;
    this.el?.querySelectorAll('.ctxmenu-item').forEach((n) => {
      (n as HTMLElement).classList.toggle('active', (n as HTMLElement).dataset.i === String(i));
    });
  }

  private choose(i: number): void {
    const it = this.items[i];
    if (it === 'sep' || it.disabled) return;
    this.close();
    this.run(it.id);
  }
}

const URL_RE = /\b(?:https?:\/\/|mailto:|file:\/\/)[^\s"'<>`]+/g;

/** Há uma URL solta na coluna col da linha? (o menu mostra Abrir/Copiar
 * link; caminhos de arquivo continuam no Ctrl+clique e nos hints). Colunas
 * contam caracteres, como o rowText do renderer. */
export function urlAt(row: string, col: number): boolean {
  return urlSpan(row, col) !== null;
}

/** Colunas [start, end) da URL solta sob a coluna col, ou null. */
export function urlSpan(row: string, col: number): { start: number; end: number } | null {
  for (const m of row.matchAll(URL_RE)) {
    const start = Array.from(row.slice(0, m.index)).length;
    const end = start + Array.from(m[0]).length;
    if (col >= start && col < end) return { start, end };
  }
  return null;
}
