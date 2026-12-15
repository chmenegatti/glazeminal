// Lista de troca de tema (Ctrl+Shift+.): mover a seleção mostra o tema no
// terminal (theme-preview, nada é gravado); Enter grava (theme-set, no
// perfil se ele define o tema); fechar sem escolher volta ao tema da config.
import type { PrefsMsg } from './prefsview';
import { h, SwitchList } from './switchlist';
import { themeItems, type ThemeInfo, type ThemeItem } from './themeswitch';

const hex = (n: number) => `#${n.toString(16).padStart(6, '0')}`;

/** amostra do tema: nome nas cores dele e as 8 cores ANSI */
export function themeSwatch(t: ThemeInfo): HTMLElement {
  const s = h('span', 'tswitch-swatch');
  s.style.background = hex(t.bg);
  s.style.color = hex(t.fg);
  s.append(h('span', 'tswitch-name', t.name));
  const dots = h('span', 'prefs-dots');
  for (const a of t.ansi.slice(0, 8)) { const d = h('i'); d.style.background = hex(a); dots.append(d); }
  s.append(dots);
  return s;
}

export class ThemeSwitchView extends SwitchList<ThemeItem> {
  private themes: ThemeInfo[] = [];
  private active = '';

  constructor(private send: (m: object) => void, keys: () => Record<string, string[]>, onClose: () => void) {
    super({ aria: 'Trocar tema', placeholder: 'Tema…', empty: 'Nenhum tema.', toggleKey: 'theme_switch' }, keys, onClose);
  }

  protected onOpen(): void { this.send({ t: 'prefs-get' }); }

  refresh(): void {
    if (this.isOpen) this.send({ t: 'prefs-get' });
  }

  update(m: PrefsMsg): void {
    if (!this.isOpen) return;
    this.themes = m.state.themes ?? [];
    const f = m.state.fields.find((x) => x.key === 'theme.name');
    this.active = typeof f?.effective === 'string' ? f.effective : '';
    this.loaded = true;
    this.render();
  }

  protected itemsFor(q: string): ThemeItem[] { return themeItems(this.themes, this.active, q); }

  protected row(it: ThemeItem): HTMLElement { return themeSwatch(it); }

  protected onSelect(it: ThemeItem | undefined): void {
    if (it) this.send({ t: 'theme-preview', name: it.name });
  }

  protected onCancel(): void { this.send({ t: 'theme-preview', name: '' }); }

  protected choose(it: ThemeItem): void {
    if (it.active) { this.onCancel(); return; } // volta da prévia ao em vigor
    this.send({ t: 'theme-set', value: it.name });
  }
}
