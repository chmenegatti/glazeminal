// Lista de troca de perfil (Ctrl+Shift+,): Enter troca o perfil da janela
// (prefs-set profile). O estado vem do mesmo controle {t:"prefs"} da tela
// de preferências.
import { activeOf, switchItems, type SwitchItem } from './profileswitch';
import type { PrefsMsg } from './prefsview';
import { SwitchList } from './switchlist';

export class ProfileSwitchView extends SwitchList<SwitchItem> {
  private profiles: string[] = [];
  private active = '';

  constructor(
    private send: (m: object) => void,
    keys: () => Record<string, string[]>,
    onClose: () => void,
    private openPrefsAt: (section: 'perfis') => void,
  ) {
    super({ aria: 'Trocar perfil', placeholder: 'Perfil…', empty: 'Nenhum perfil.', toggleKey: 'profile_switch' },
      keys, onClose);
  }

  protected onOpen(): void { this.send({ t: 'prefs-get' }); }

  /** pede o estado de novo (config recarregada) */
  refresh(): void {
    if (this.isOpen) this.send({ t: 'prefs-get' });
  }

  update(m: PrefsMsg): void {
    if (!this.isOpen) return;
    this.profiles = (m.state.profiles ?? []).map((p) => p.name);
    this.active = activeOf(m.state.profile ?? '', m.state.configured ?? '');
    this.loaded = true;
    this.render();
  }

  protected itemsFor(q: string): SwitchItem[] { return switchItems(this.profiles, this.active, q); }

  protected rowClass(it: SwitchItem): string { return it.kind === 'create' ? ' create' : ''; }

  protected choose(it: SwitchItem): void {
    if (it.kind === 'create') { this.openPrefsAt('perfis'); return; }
    if (it.active) return;
    this.send({ t: 'prefs-set', name: 'profile', value: it.kind === 'none' ? null : it.name });
  }
}
