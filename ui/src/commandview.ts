// Paleta de comandos (Ctrl+Shift+P): ações, temas, perfis e seções das
// preferências numa lista com filtro. Ação roda pelo executor único da
// janela (depois de a paleta fechar); tema e perfil gravam como as listas de
// troca; seção abre as preferências nela.
import { catalogMsg, commandItems, pluginMsg, pushRecent, type CatalogAction, type CommandItem, type PluginCommand } from './commands';
import type { SectionId } from './prefs';
import type { PrefsMsg } from './prefsview';
import { activeOf } from './profileswitch';
import { h, SwitchList } from './switchlist';

export class CommandPaletteView extends SwitchList<CommandItem> {
  private themes: string[] = [];
  private activeTheme = '';
  private profiles: string[] = [];
  private activeProfile = '';
  private recents: string[] = [];
  private plugins: PluginCommand[] = [];
  private panels: { plugin: string; title: string }[] = [];
  private openPanel: (name: string) => void = () => {};
  private catalog: CatalogAction[] = [];
  protected startAtActive = false;

  constructor(
    private send: (m: object) => void,
    keys: () => Record<string, string[]>,
    onClose: () => void,
    private run: (id: string) => void,
    private openPrefsAt: (s: SectionId) => void,
  ) {
    super({ aria: 'Paleta de comandos', placeholder: 'Comando, tema, perfil…', empty: 'Nenhum comando.', toggleKey: 'command_palette' },
      keys, onClose);
  }

  // as ações não dependem do Go: a lista aparece já; temas e perfis chegam depois
  protected onOpen(): void {
    this.loaded = true;
    this.render();
    this.send({ t: 'prefs-get' });
  }

  /** pede o estado de novo (config recarregada) */
  refresh(): void {
    if (this.isOpen) this.send({ t: 'prefs-get' });
  }

  /** comandos dos plugins carregados (mensagem plugins do Go) */
  setPlugins(cmds: PluginCommand[]): void {
    this.plugins = cmds;
    if (this.isOpen) this.render();
  }

  /** painéis dos plugins (item "Título — plugin" abre o painel) */
  setPanels(panels: { plugin: string; title: string }[], open: (name: string) => void): void {
    this.panels = panels;
    this.openPanel = open;
    if (this.isOpen) this.render();
  }

  /** instalar/atualizar/desinstalar do catálogo de plugins */
  setCatalog(list: CatalogAction[]): void {
    this.catalog = list;
    if (this.isOpen) this.render();
  }

  update(m: PrefsMsg): void {
    if (!this.isOpen) return;
    this.themes = (m.state.themes ?? []).map((t) => t.name);
    const f = m.state.fields.find((x) => x.key === 'theme.name');
    this.activeTheme = typeof f?.effective === 'string' ? f.effective : '';
    this.profiles = (m.state.profiles ?? []).map((p) => p.name);
    this.activeProfile = activeOf(m.state.profile ?? '', m.state.configured ?? '');
    this.render();
  }

  protected itemsFor(q: string): CommandItem[] {
    return commandItems({
      keys: this.keys(), themes: this.themes, activeTheme: this.activeTheme,
      profiles: this.profiles, activeProfile: this.activeProfile, recents: this.recents, plugins: this.plugins, panels: this.panels, catalog: this.catalog,
    }, q);
  }

  protected row(it: CommandItem): HTMLElement {
    const r = h('span', 'cmd-row');
    const label = h('span', 'cmd-label');
    const cut = it.kind === 'action' ? -1 : it.label.indexOf(': ');
    if (cut >= 0) label.append(h('span', 'cmd-group', it.label.slice(0, cut + 2)), it.label.slice(cut + 2));
    else label.textContent = it.label;
    r.append(label);
    if (it.chord) r.append(h('span', 'cmd-chord', it.chord));
    return r;
  }

  protected choose(it: CommandItem): void {
    switch (it.kind) {
      case 'action':
        this.recents = pushRecent(this.recents, it.id);
        this.run(it.id);
        return;
      case 'theme':
        if (!it.active) this.send({ t: 'theme-set', value: it.id });
        return;
      case 'profile':
        if (!it.active) this.send({ t: 'prefs-set', name: 'profile', value: it.id || null });
        return;
      case 'section':
        this.openPrefsAt(it.id as SectionId);
        return;
      case 'plugin':
        this.send(pluginMsg(it.id));
        return;
      case 'panel':
        this.openPanel(it.id);
        return;
      case 'catalog':
        this.send(catalogMsg(it.id));
        return;
    }
  }
}
