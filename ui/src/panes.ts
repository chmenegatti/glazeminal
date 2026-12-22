// Painéis no front: um canvas e um Renderer por painel, posicionados pelo
// layout que vem do Go, mais barra de abas e divisores arrastáveis.
import { GfxLayer } from './gfxlayer';
import { fontSpec, type UIConfig } from './config';
import type { DecodedFrame } from './frame';
import { actionFor, attachMouse, dropSide, setKeymap, type InputCtx, type Keyboard, type MenuAt, type PaneView } from './input';
import { chordOf, DEFAULT_KEYS, Keymap, shortcutFor, windowAction } from './keys';
import { appMenuItems, ContextMenu, menuItems, urlAt } from './contextmenu';
import { appVersion, formatChord, HelpOverlay } from './help';
import { AboutOverlay, type UpdateMsg } from './about';
import { QuickLookOverlay, type QuickLookMsg } from './quicklook';
import { PlayerHost } from './playerhost';
import { keepZoom } from './prefs';
import { PrefsView, type ExportMsg, type ImportMsg, type PrefsMsg } from './prefsview';
import { ProfileSwitchView } from './profileswitchview';
import { ThemeSwitchView } from './themeswitchview';
import { CommandPaletteView } from './commandview';
import { themeNotice } from './themeswitch';
import type { SectionId } from './prefs';
import { dividers, GUTTER, gridOf, paneRects, ratioAt, type LayoutSnap, type Rect, leavesOf } from './layout';
import { Renderer, type FontSpec } from './renderer';
import type { Control } from './transport';
import { SearchBar, type SearchResult } from './search';
import { HintOverlay, type Hint } from './hints';
import { showNotice } from './notice';
import { newErrors, PluginConsent, type PendingPlugin } from './plugins';
import { PluginPanels, type PanelRef } from './pluginpanel';
import type { CatalogAction, PluginCommand } from './commands';
import { foldChips, foldStateAt, gutterBars } from './gutter';

const BAR_COLOR = { ok: 2, err: 1, run: 8 } as const;

/** redesenha as barras de status dos comandos na margem do painel e os
 * avisos de saída recolhida; clicar na barra de um comando terminado ou no
 * aviso chama fold(row) */
function paintGutter(g: HTMLDivElement, chips: HTMLDivElement, r: Renderer, fold: (row: number) => void): void {
  g.style.background = r.paletteCSS(257);
  const h = r.cellSize().h;
  g.replaceChildren(...gutterBars(r.marks, r.exits).map((b) => {
    const el = document.createElement('div');
    el.className = `cmdbar ${b.kind}`;
    el.title = b.title;
    Object.assign(el.style, { top: `${b.row * h}px`, height: `${h}px`, background: r.paletteCSS(BAR_COLOR[b.kind]) });
    if (b.kind !== 'run') {
      el.classList.add('foldable');
      el.title += foldStateAt(r.marks, b.row) === 'expand' ? ' · clique para mostrar a saída' : ' · clique para recolher a saída';
      el.addEventListener('click', () => fold(b.row));
    }
    return el;
  }));
  chips.replaceChildren(...foldChips(r.folded).map((c) => {
    const el = document.createElement('div');
    el.className = 'foldchip';
    el.textContent = c.text;
    el.title = 'Mostrar saída';
    Object.assign(el.style, {
      top: `${c.row * h}px`, height: `${h}px`, lineHeight: `${h}px`, fontSize: `${Math.min(12, Math.max(h - 4, 8))}px`,
      color: r.paletteCSS(8), background: r.paletteCSS(257), borderColor: r.paletteCSS(8),
    });
    el.addEventListener('mousedown', (e) => e.preventDefault());
    el.addEventListener('click', () => fold(c.row));
    return el;
  }));
}

interface Entry {
  view: PaneView;
  div: HTMLDivElement;
  gutter: HTMLDivElement;
  detach: () => void;
  grid: string;
  rect: string;
  search?: SearchBar;
  gfx: GfxLayer;
}

export interface LayoutMsg { layout: LayoutSnap; titles: Record<string, string>; activity?: number[] }

export class Panes {
  private entries = new Map<number, Entry>();
  private snap: LayoutSnap = { tabs: [], active: 0 };
  private titles: Record<string, string> = {};
  private activity = new Set<number>();
  private divs: HTMLDivElement[] = [];
  private kb?: Keyboard;
  private resizeTimer = 0;
  private booted = false;
  private winFocus = true;
  private selection = 0x264f78;
  config?: UIConfig;

  constructor(
    private tabbar: HTMLElement,
    private area: HTMLElement,
    private font: FontSpec,
    private ctx: InputCtx,
    private desync: boolean,
  ) {
    // clique na barra não tira o foco do textarea (o teclado segue no painel)
    tabbar.addEventListener('mousedown', (e) => e.preventDefault());
    this.buildToolbar();
    new ResizeObserver(() => {
      clearTimeout(this.resizeTimer);
      this.resizeTimer = window.setTimeout(() => this.relayout(), 50);
    }).observe(area);
  }

  setKeyboard(kb: Keyboard): void { this.kb = kb; }

  /** atalho de janela → ação no Go. Sem pane: o Go usa o foco dele, que já
   * inclui ações anteriores cujo layout o front ainda não recebeu. */
  windowKey(e: KeyboardEvent): boolean {
    const a = actionFor(e);
    if (!a) return false;
    this.ctx.send({ t: 'action', ...a });
    return true;
  }

  setWindowFocus(on: boolean): void {
    this.winFocus = on;
    this.paintFocus();
  }

  /** cursor cheio só no painel em foco com a janela em foco */
  private paintFocus(): void {
    const f = this.focused();
    for (const e of this.entries.values()) e.view.renderer.setFocused(this.winFocus && e.view === f);
  }

  clicked(v: PaneView): void {
    if (this.focused() !== v) this.ctx.send({ t: 'action', action: 'focus', pane: v.pane });
  }

  /** Ctrl+Shift+arrastar um painel: realça o lado do destino e, ao soltar, move */
  moveStart(v: PaneView): void {
    const hint = document.createElement('div');
    hint.className = 'drop';
    this.area.appendChild(hint);
    let target: { pane: number; side: 0 | 1 | 2 | 3 } | null = null;
    const move = (ev: MouseEvent) => {
      const base = this.area.getBoundingClientRect();
      const x = ev.clientX - base.left, y = ev.clientY - base.top;
      target = null;
      hint.style.display = 'none';
      for (const [id, e] of this.entries) {
        if (id === v.pane || e.div.style.visibility !== 'visible') continue;
        const r = { x: e.div.offsetLeft, y: e.div.offsetTop, w: e.div.offsetWidth, h: e.div.offsetHeight };
        if (x < r.x || y < r.y || x >= r.x + r.w || y >= r.y + r.h) continue;
        const side = dropSide(r, x, y);
        target = { pane: id, side };
        const half = { ...r };
        if (side === 0) half.w /= 2;
        if (side === 1) { half.x += r.w / 2; half.w /= 2; }
        if (side === 2) half.h /= 2;
        if (side === 3) { half.y += r.h / 2; half.h /= 2; }
        Object.assign(hint.style, { display: 'block', left: `${half.x}px`, top: `${half.y}px`, width: `${half.w}px`, height: `${half.h}px` });
      }
    };
    const up = () => {
      window.removeEventListener('mousemove', move);
      window.removeEventListener('mouseup', up);
      hint.remove();
      if (target) this.ctx.send({ t: 'action', action: 'move', pane: v.pane, target: target.pane, side: target.side });
    };
    window.addEventListener('mousemove', move);
    window.addEventListener('mouseup', up);
  }

  /** conexão nova: o próximo layout vazio pede a primeira aba */
  reset(): void {
    this.booted = false;
    for (const e of this.entries.values()) e.grid = '';
  }

  focused(): PaneView | undefined {
    const t = this.snap.tabs[this.snap.active];
    return t ? this.entries.get(t.focus)?.view : undefined;
  }

  activeTab() { return this.snap.tabs[this.snap.active]; }

  views(): PaneView[] { return [...this.entries.values()].map((e) => e.view); }

  frame(f: DecodedFrame): void {
    const e = this.entries.get(f.pane);
    if (e) {
      const r = e.view.renderer, c = r.cellSize();
      e.gfx.layout(c.w, c.h);
      e.gfx.apply(f);
      const behind = e.gfx.hasBehind();
      if (behind !== r.transparentDefault) {
        r.transparentDefault = behind;
        e.div.style.background = behind ? r.paletteCSS(257) : '';
        r.markAll();
      }
      r.apply(f);
    } else this.ctx.send({ t: 'ack', pane: f.pane, n: 1 }); // painel que o front ainda não conhece
  }

  private hints?: HintOverlay;
  private swallow = new Set<string>(); // keyup das teclas usadas nos hints

  private keys: Record<string, string[]> = DEFAULT_KEYS; // atalhos em vigor (ajuda)
  private help?: HelpOverlay;
  private about?: AboutOverlay;
  private quicklook?: QuickLookOverlay;
  /** mini-player: fora das camadas modais (não fecha com elas nem as fecha) */
  readonly player = new PlayerHost((m) => this.ctx.send(m as never), () => this.kb?.focus());
  /** último resultado da verificação de atualizações (Sobre e menu ☰) */
  private update?: UpdateMsg;
  private menu = new ContextMenu();
  private strip = document.createElement('div');
  private tbButtons: HTMLButtonElement[] = [];
  private menuWasOpen = false;
  private prefs = new PrefsView((m) => this.ctx.send(m as never), () => this.keys, () => this.kb?.focus());

  private switcher = new ProfileSwitchView((m) => this.ctx.send(m as never), () => this.keys, () => this.kb?.focus(),
    (s) => this.openPrefs(s));

  private themes = new ThemeSwitchView((m) => this.ctx.send(m as never), () => this.keys, () => this.kb?.focus());

  private consent = new PluginConsent((m) => this.ctx.send(m as never));
  private pluginPanels = new PluginPanels((m) => this.ctx.send(m as never), () => this.focused()?.pane, () => this.kb?.focus());
  private pluginErrors: string[] = [];
  private palette = new CommandPaletteView((m) => this.ctx.send(m as never), () => this.keys, () => this.kb?.focus(),
    (id) => this.runAction(id), (s) => this.openPrefs(s));

  /** Ctrl+, : abre a tela de preferências (ou traz o foco de volta a ela) */
  openPrefs(section?: SectionId): void {
    this.closeOverlays();
    this.switcher.close();
    this.themes.close();
    this.palette.close();
    this.prefs.open(section);
  }

  /** Ctrl+Shift+, : lista de troca de perfil (fecha as preferências) */
  openProfiles(): void {
    this.closeOverlays();
    this.prefs.close();
    this.themes.close();
    this.palette.close();
    this.switcher.open();
  }

  /** Ctrl+Shift+. : lista de troca de tema com prévia */
  openThemes(): void {
    this.closeOverlays();
    this.prefs.close();
    this.switcher.close();
    this.palette.close();
    this.themes.open();
  }

  /** Ctrl+Shift+P : paleta de comandos */
  openPalette(): void {
    this.closeOverlays();
    this.prefs.close();
    this.switcher.close();
    this.themes.close();
    this.palette.open();
  }

  /** foco ao voltar à janela com uma camada (preferências, perfis) aberta */
  modalFocus(): HTMLElement | null {
    return this.prefs.focusTarget() ?? this.switcher.focusTarget() ?? this.themes.focusTarget() ?? this.palette.focusTarget();
  }

  /** config recarregada ou aviso novo: as camadas releem o estado */
  refreshPrefs(): void { this.prefs.refresh(); this.switcher.refresh(); this.themes.refresh(); this.palette.refresh(); }

  /** botão direito no painel v: menu no ponto (x, y) */
  contextMenu(v: PaneView, x: number, y: number, at: MenuAt): void {
    this.hints?.destroy();
    this.hints = undefined;
    const r = v.renderer;
    const items = menuItems(this.keys, {
      hasSelection: r.hasSelection(), link: at.link !== 0 || urlAt(at.text, at.col) || r.pluginSpanAt(at.row, at.col) !== null, blocks: r.blocks,
      fold: r.blocks ? foldStateAt(r.marks, at.row) : undefined,
    });
    this.menu.open(x, y, items, (id) => this.runMenu(v, id, at), () => this.kb?.focus());
  }

  private runMenu(v: PaneView, id: string, at: MenuAt): void {
    const pane = v.pane;
    const sel = { op: 'open', col: at.col, row: at.row, mode: 0 };
    switch (id) {
      case 'open_link': this.ctx.send({ t: 'open-at', pane, sel, link: at.link, text: at.text }); return;
      case 'copy_link': this.ctx.send({ t: 'copy-link', pane, sel, link: at.link, text: at.text }); return;
      case 'copy_output_here': this.ctx.send({ t: 'copy-output', pane, sel }); return;
      case 'fold': this.ctx.send({ t: 'fold', pane, sel }); return;
    }
    this.runAction(id, v);
  }

  /** Executor único de ações (menu, ☰, paleta): nome do [keys] ou do menu.
   * Com v, a ação é desse painel; sem v, do painel em foco (como o atalho). */
  runAction(id: string, v?: PaneView): void {
    const target = v ?? this.focused();
    switch (id) {
      case 'select_all': if (target) this.ctx.send({ t: 'select', pane: target.pane, all: true }); return;
      case 'open_config': this.ctx.send({ t: 'action', action: 'open-config' }); return;
      case 'copy': if (target) this.ctx.send({ t: 'copy', pane: target.pane }); return;
      case 'copy_output': if (target) this.ctx.send({ t: 'copy-output', pane: target.pane }); return;
      case 'paste': if (target) void this.kb?.pasteClipboard(target.pane); return;
      case 'search': if (target) this.openSearch(target); return;
      case 'hints': if (target) this.ctx.send({ t: 'hints', pane: target.pane }); return;
      case 'help': this.toggleHelp(); return;
      case 'about': this.toggleAbout(); return;
      case 'player': this.player.toggle(); return;
      case 'preferences': this.openPrefs(); return;
      case 'profile_switch': this.openProfiles(); return;
      case 'theme_switch': this.openThemes(); return;
    }
    const a = windowAction(id);
    if (a) { this.ctx.send({ t: 'action', ...a, ...(v ? { pane: v.pane } : {}) }); return; }
    const s = shortcutFor(id);
    if (s) this.kb?.run(s);
  }

  /** fecha a ajuda, o Sobre e a visualização rápida */
  private closeOverlays(): void {
    this.help?.destroy();
    this.help = undefined;
    this.about?.destroy();
    this.about = undefined;
    this.quicklook?.destroy();
    this.quicklook = undefined;
  }

  /** visualização rápida de imagem pedida pelo Go (glz show, Ctrl+clique) */
  private openQuickLook(m: QuickLookMsg): void {
    this.closeOverlays();
    this.hints?.destroy();
    this.hints = undefined;
    this.prefs.close();
    this.switcher.close();
    this.themes.close();
    this.palette.close();
    if (this.menu.isOpen) this.menu.close();
    this.quicklook = new QuickLookOverlay(m, (msg) => this.ctx.send(msg as never), () => {
      this.quicklook?.destroy();
      this.quicklook = undefined;
      this.kb?.focus();
    });
  }

  /** resultado da verificação de atualizações vindo do Go */
  setUpdate(u: UpdateMsg): void {
    this.update = u;
    this.about?.setUpdate(u);
  }

  /** abre ou fecha o Sobre (menu ☰) */
  toggleAbout(): void {
    if (this.about) {
      this.closeOverlays();
      this.kb?.focus();
      return;
    }
    this.closeOverlays();
    this.prefs.close();
    this.switcher.close();
    this.themes.close();
    this.palette.close();
    this.about = new AboutOverlay(appVersion(location.search), this.update,
      (m) => this.ctx.send(m as never), () => this.toggleAbout());
  }

  /** abre ou fecha a ajuda (F1) */
  toggleHelp(): void {
    if (this.help) {
      this.help.destroy();
      this.help = undefined;
      this.kb?.focus();
      return;
    }
    this.closeOverlays();
    this.help = new HelpOverlay(this.keys, () => this.toggleHelp(), appVersion(location.search));
  }

  /** teclado enquanto os hints ou a ajuda estão na tela */
  captureKey(e: KeyboardEvent): boolean {
    if (this.prefs.isOpen) {
      if (e.type === 'keydown') this.swallow.add(e.code);
      return this.prefs.key(e);
    }
    if (this.switcher.isOpen) {
      if (e.type === 'keydown') this.swallow.add(e.code);
      return this.switcher.key(e);
    }
    if (this.themes.isOpen) {
      if (e.type === 'keydown') this.swallow.add(e.code);
      return this.themes.key(e);
    }
    if (this.palette.isOpen) {
      if (e.type === 'keydown') this.swallow.add(e.code);
      return this.palette.key(e);
    }
    if (this.menu.isOpen) {
      if (e.type === 'keydown') this.swallow.add(e.code);
      return this.menu.key(e);
    }
    if (this.player.captureKey(e)) return true; // só com o player em foco
    if (e.type === 'keyup') {
      if (this.swallow.delete(e.code)) return true;
      return this.hints !== undefined || this.help !== undefined || this.about !== undefined
        || this.quicklook !== undefined;
    }
    if (this.quicklook && e.type === 'keydown') {
      // modal: as teclas da visualização; o resto não vai ao terminal
      this.swallow.add(e.code);
      return this.quicklook.key(e);
    }
    if (this.about && e.type === 'keydown') {
      // modal: Esc fecha; o resto não vai ao terminal
      this.swallow.add(e.code);
      if (e.key === 'Escape') this.toggleAbout();
      return true;
    }
    if (this.help && e.type === 'keydown') {
      // modal: Esc ou a tecla da ajuda fecham; o resto não vai ao terminal
      this.swallow.add(e.code);
      if (e.key === 'Escape' || (this.keys.help ?? []).includes(chordOf(e))) this.toggleHelp();
      return true;
    }
    if (!this.hints || e.type !== 'keydown') return false;
    this.swallow.add(e.code);
    if (this.hints.key(e) === 'done') {
      this.hints.destroy();
      this.hints = undefined;
    }
    return true;
  }

  private showHints(e: Entry, list: Hint[]): void {
    this.hints?.destroy();
    this.hints = undefined;
    if (list.length === 0) { showNotice('Nenhum link, caminho, hash ou IP na tela'); return; }
    const pane = e.view.pane;
    this.hints = new HintOverlay(e.div, e.view.canvas, e.view.renderer.cellSize(), list, (h, copy) => {
      if (copy) navigator.clipboard?.writeText(h.text).catch(() => {});
      else this.ctx.send({ t: 'open', pane, text: h.text, kind: h.kind });
    });
  }

  /** abre (ou foca) a barra de busca do painel */
  openSearch(v: PaneView): void {
    const e = this.entries.get(v.pane);
    if (!e) return;
    e.search ??= new SearchBar(e.div, (m) => this.ctx.send({ ...m, pane: v.pane }), () => this.kb?.focus());
    e.search.open();
  }

  control(c: Control): void {
    const e = this.entries.get(Number(c.pane));
    switch (c.t) {
      case 'quicklook':
        this.openQuickLook(c as unknown as QuickLookMsg);
        return;
      case 'player': case 'player-cmd':
        this.player.control(c as never);
        return;
      case 'prefs':
        this.prefs.update(c as unknown as PrefsMsg);
        this.switcher.update(c as unknown as PrefsMsg);
        this.themes.update(c as unknown as PrefsMsg);
        this.palette.update(c as unknown as PrefsMsg);
        { // troca de tema recusada com as camadas fechadas: avisa no canto
          const w = (c as unknown as PrefsMsg).warning;
          if (w?.key === 'theme.name' && !this.prefs.isOpen) showNotice(themeNotice(w));
        }
        break;
      case 'search':
        e?.search?.result(c as unknown as SearchResult);
        break;
      case 'theme-import':
        this.prefs.importResult(c as unknown as ImportMsg);
        break;
      case 'theme-export':
        this.prefs.exportResult(c as unknown as ExportMsg);
        break;
      case 'hints':
        if (e) this.showHints(e, (c.hints as Hint[] | undefined) ?? []);
        break;
      case 'plugins': {
        this.palette.setPlugins((c.commands as PluginCommand[] | undefined) ?? []);
        {
          const panels = (c.panels as PanelRef[] | undefined) ?? [];
          this.pluginPanels.update(panels);
          this.palette.setPanels(panels, (name) => this.pluginPanels.open(name));
        }
        this.palette.setCatalog((c.catalog as CatalogAction[] | undefined) ?? []);
        this.consent.update((c.pending as PendingPlugin[] | undefined) ?? []);
        const errs = (c.errors as string[] | undefined) ?? [];
        const fresh = newErrors(this.pluginErrors, errs);
        this.pluginErrors = errs;
        if (fresh.length) showNotice(`Plugins com problema:\n${fresh.join('\n')}`);
        break;
      }
      case 'plugin-panel': case 'plugin-api-res': case 'plugin-storage':
        this.pluginPanels.control(c as never);
        break;
      case 'plinks':
        e?.view.renderer.setPluginLinks((c.links as { row: number; col: number; len: number }[] | undefined) ?? []);
        break;
      case 'modes':
        if (!e) return;
        e.view.modes.mouse = Boolean(c.mouse);
        e.view.modes.alt = Boolean(c.alt);
        e.view.canvas.style.cursor = e.view.modes.mouse ? 'default' : 'text';
        // vim, less, htop: nomes de mídia sem pontilhado nem clique simples
        e.view.renderer.setMediaLinks(!e.view.modes.alt && !e.view.modes.mouse);
        break;
      case 'bell': {
        const el = e?.div ?? this.area;
        el.classList.add('bell');
        setTimeout(() => el.classList.remove('bell'), 120);
        break;
      }
    }
  }

  /** config nova do Go: fonte, padding, seleção (atalhos: Task 6) */
  applyConfig(c: UIConfig): void {
    const prevSize = this.config?.font.size;
    this.config = c;
    setKeymap(new Keymap(c.keys));
    this.keys = c.keys;
    this.updateToolbarTitles();
    this.selection = c.selection;
    const hex = (n: number) => `#${n.toString(16).padStart(6, '0')}`;
    this.area.style.background = hex(c.background); // o padding fica na cor do tema
    document.body.style.background = hex(c.background);
    for (const e of this.entries.values()) e.view.renderer.setSelectionBG(c.selection);
    // o zoom da sessão (Ctrl+= / Ctrl+-) só cai quando o font.size muda
    const size = keepZoom(prevSize, c.font.size, this.kb?.currentFont() ?? c.font.size);
    if (prevSize !== c.font.size) this.kb?.setBaseFont(c.font.size);
    this.setFont({ ...fontSpec(c), sizePx: size });
    this.pluginPanels.theme({ bg: hex(c.background), fg: hex(c.foreground ?? 0xd0d0d0), accent: hex(c.accent ?? 0x5c8fd6),
      font: fontSpec(c).family, fontSize: size, ansi: (c.ansi ?? []).map(hex) });
  }

  setFont(font: FontSpec): void {
    this.font = font;
    for (const e of this.entries.values()) { e.view.renderer.setFont(font); e.grid = ''; }
    this.relayout();
  }

  layout(m: LayoutMsg): void {
    this.snap = m.layout;
    this.titles = m.titles ?? {};
    this.activity = new Set(m.activity ?? []);
    const alive = new Set<number>();
    const walk = (n: { pane?: number; a?: unknown; b?: unknown }) => {
      if (n.a) { walk(n.a as typeof n); walk(n.b as typeof n); } else if (n.pane) alive.add(n.pane);
    };
    for (const t of this.snap.tabs) walk(t.root);
    for (const [id, e] of this.entries) {
      if (alive.has(id)) continue;
      e.detach();
      e.gfx.clear(); // vídeo da saída para junto com o painel
      e.view.renderer.destroy();
      e.div.remove();
      this.entries.delete(id);
    }
    for (const id of alive) if (!this.entries.has(id)) this.create(id);
    if (this.snap.tabs.length === 0 && !this.booted) {
      // primeira conexão: o Go cria a primeira aba com o tamanho real
      this.booted = true;
      const g = gridOf(this.areaRect(), this.cell());
      this.ctx.send({ t: 'resize', cols: g.cols, rows: g.rows, ...this.cellPx() });
    }
    this.booted = true;
    this.relayout();
    this.drawTabs();
  }

  /** tamanho da célula em px para o Go (imagens: XTWINOPS 14/16 e TIOCGWINSZ) */
  private cellPx() {
    const c = this.cell();
    return { cw: c.w, ch: c.h };
  }

  private cell() {
    const any = this.entries.values().next().value as Entry | undefined;
    if (any) return any.view.renderer.cellSize();
    // ainda sem painel: mede com um renderer descartável
    const r = new Renderer(document.createElement('canvas'), this.font);
    const c = r.cellSize();
    r.destroy();
    return c;
  }

  /** área útil (sem o padding da config); os painéis são posicionados nela */
  private areaRect(): Rect {
    const p = this.config?.font.padding ?? 0;
    return { x: p, y: p, w: Math.max(0, this.area.clientWidth - 2 * p), h: Math.max(0, this.area.clientHeight - 2 * p) };
  }

  private create(id: number): void {
    const div = document.createElement('div');
    div.className = 'pane';
    const canvas = document.createElement('canvas');
    canvas.className = 'grid';
    canvas.style.cursor = 'text';
    const gutter = document.createElement('div');
    gutter.className = 'gutter';
    gutter.style.width = `${GUTTER}px`;
    canvas.style.left = `${GUTTER}px`;
    canvas.style.width = `calc(100% - ${GUTTER}px)`;
    const chips = document.createElement('div');
    chips.className = 'chips';
    chips.style.left = `${GUTTER}px`;
    div.append(gutter, canvas, chips);
    const gfx = new GfxLayer(div, (k) => `gfx/${encodeURIComponent(k)}`, { send: (m) => this.ctx.send(m), mpv: () => this.config?.mpv === true });
    const [back, front] = gfx.elements();
    for (const l of [back, front]) Object.assign(l.style, { left: `${GUTTER}px`, width: `calc(100% - ${GUTTER}px)` });
    div.insertBefore(back, canvas); // atrás do texto (z<0); a da frente fica depois do canvas
    canvas.after(front);
    this.area.appendChild(div);
    const renderer = new Renderer(canvas, this.font, this.desync);
    renderer.setSelectionBG(this.selection);
    const view: PaneView = { pane: id, canvas, renderer, modes: { mouse: false } };
    renderer.onDrawn = (n) => this.ctx.send({ t: 'ack', pane: id, n });
    renderer.onCursor = () => { if (this.focused() === view) this.kb?.placeIME(); };
    const fold = (row: number) => this.ctx.send({ t: 'fold', pane: id, sel: { op: 'open', col: 0, row, mode: 0 } });
    renderer.onMarks = () => paintGutter(gutter, chips, renderer, fold);
    const detach = this.kb ? attachMouse(view, this.ctx, this.kb) : () => {};
    this.entries.set(id, { view, div, gutter, detach, grid: '', rect: '', gfx });
  }

  /** posiciona os painéis da aba ativa e manda resize de quem mudou */
  relayout(): void {
    const tab = this.activeTab();
    for (const d of this.divs) d.remove();
    this.divs = [];
    for (const e of this.entries.values()) e.div.style.visibility = 'hidden';
    if (!tab) return;
    const area = this.areaRect();
    const rects = paneRects(tab.root, area, tab.zoomed ? tab.focus : undefined);
    const cell = this.cell();
    this.area.classList.toggle('sync', tab.sync);
    for (const [id, r] of rects) {
      const e = this.entries.get(id);
      if (!e) continue;
      Object.assign(e.div.style, { left: `${r.x}px`, top: `${r.y}px`, width: `${r.w}px`, height: `${r.h}px`, visibility: 'visible' });
      e.div.classList.toggle('focused', id === tab.focus && rects.size > 1);
      const rk = `${r.x},${r.y},${r.w},${r.h}`;
      if (rk !== e.rect) { e.rect = rk; e.view.renderer.refit(); }
      const g = gridOf(r, cell);
      const gk = `${g.cols}x${g.rows}`;
      if (gk !== e.grid) {
        e.grid = gk;
        this.ctx.send({ t: 'resize', pane: id, cols: g.cols, rows: g.rows, ...this.cellPx() });
      }
    }
    if (!tab.zoomed) for (const d of dividers(tab.root, area)) this.addDivider(d);
    this.paintFocus();
    this.kb?.placeIME();
  }

  private addDivider(d: ReturnType<typeof dividers>[number]): void {
    const el = document.createElement('div');
    el.className = `divider ${d.dir === 0 ? 'h' : 'v'}`;
    Object.assign(el.style, { left: `${d.rect.x}px`, top: `${d.rect.y}px`, width: `${d.rect.w}px`, height: `${d.rect.h}px` });
    el.addEventListener('mousedown', (e) => {
      e.preventDefault();
      e.stopPropagation();
      const base = this.area.getBoundingClientRect();
      let raf = 0;
      const move = (ev: MouseEvent) => {
        cancelAnimationFrame(raf);
        raf = requestAnimationFrame(() => {
          const ratio = ratioAt(d, ev.clientX - base.left, ev.clientY - base.top);
          this.ctx.send({ t: 'action', action: 'ratio', pane: d.pane, target: d.other, dir: d.dir, ratio });
        });
      };
      const up = () => {
        window.removeEventListener('mousemove', move);
        window.removeEventListener('mouseup', up);
        this.kb?.focus();
      };
      window.addEventListener('mousemove', move);
      window.addEventListener('mouseup', up);
    });
    this.area.appendChild(el);
    this.divs.push(el);
  }

  /** barra: [+][split →][split ↓] | abas | [busca][☰] */
  private buildToolbar(): void {
    const left = document.createElement('div');
    left.className = 'tb-group tb-left';
    const right = document.createElement('div');
    right.className = 'tb-group tb-right';
    this.strip.className = 'tabstrip';
    const btn = (id: string, icon: string, act: () => void) => {
      const b = document.createElement('button');
      b.className = 'tb-btn';
      b.dataset.id = id;
      b.innerHTML = `<svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true">${icon}</svg>`;
      b.addEventListener('click', act);
      this.tbButtons.push(b);
      return b;
    };
    const onPane = (f: (v: PaneView) => void) => () => { const v = this.focused(); if (v) f(v); };
    left.append(
      btn('new_tab', ICONS.plus, () => this.ctx.send({ t: 'action', action: 'new-tab' })),
      btn('split_right', ICONS.splitRight, onPane((v) => this.runMenu(v, 'split_right', NO_AT))),
      btn('split_down', ICONS.splitDown, onPane((v) => this.runMenu(v, 'split_down', NO_AT))),
    );
    const menuBtn = btn('menu', ICONS.menu, () => {
      const was = this.menuWasOpen;
      this.menuWasOpen = false;
      if (was) return; // o clique que fechou o ☰ não reabre
      const r = this.tabbar.getBoundingClientRect();
      menuBtn.classList.add('open');
      this.menu.open(window.innerWidth, r.bottom, appMenuItems(this.keys, this.update?.state === 'available'), (id) => this.runAction(id),
        () => { menuBtn.classList.remove('open'); this.kb?.focus(); });
    });
    // pointerdown vem antes do mousedown que fecha o menu aberto
    menuBtn.addEventListener('pointerdown', () => {
      this.menuWasOpen = this.menu.isOpen && menuBtn.classList.contains('open');
    });
    right.append(btn('search', ICONS.search, onPane((v) => {
      const bar = this.entries.get(v.pane)?.search;
      if (bar?.isOpen) bar.dismiss(); else this.openSearch(v);
    })), menuBtn);
    this.tabbar.replaceChildren(left, this.strip, right);
    this.updateToolbarTitles();
  }

  /** tooltips com o primeiro atalho configurado de cada ação */
  private updateToolbarTitles(): void {
    for (const b of this.tbButtons) {
      const id = b.dataset.id!;
      const chord = this.keys[id]?.[0];
      b.title = TB_LABELS[id] + (chord ? ` (${formatChord(chord)})` : '');
    }
  }

  private drawTabs(): void {
    const bar = this.strip;
    bar.replaceChildren();
    this.snap.tabs.forEach((t, i) => {
      const b = document.createElement('div');
      const busy = leavesOf(t.root).some((p) => this.activity.has(p));
      b.className = 'tab' + (i === this.snap.active ? ' active' : '') + (busy ? ' activity' : '');
      const label = document.createElement('span');
      label.textContent = this.titles[String(t.focus)] || 'Shell';
      b.title = label.textContent;
      const x = document.createElement('button');
      x.textContent = '×';
      x.title = 'Fechar aba';
      x.addEventListener('mousedown', (e) => e.stopPropagation());
      x.addEventListener('click', () => {
        for (const p of leavesOf(t.root)) this.ctx.send({ t: 'action', action: 'close', pane: p });
      });
      b.append(label, x);
      b.addEventListener('mousedown', () => this.ctx.send({ t: 'action', action: 'tab', tab: i }));
      bar.appendChild(b);
    });
  }
}

const NO_AT: MenuAt = { col: 0, row: 0, link: 0, text: '' };

const TB_LABELS: Record<string, string> = {
  new_tab: 'Nova aba', split_right: 'Dividir à direita', split_down: 'Dividir abaixo',
  search: 'Buscar', menu: 'Menu',
};

const ICONS = {
  plus: '<path d="M8 3v10M3 8h10"/>',
  splitRight: '<rect x="2.5" y="3.5" width="11" height="9" rx="1.5"/><path d="M8 3.5v9"/>',
  splitDown: '<rect x="2.5" y="3.5" width="11" height="9" rx="1.5"/><path d="M2.5 8h11"/>',
  search: '<circle cx="7" cy="7" r="4"/><path d="M10 10l3.5 3.5"/>',
  menu: '<path d="M3 4.5h10M3 8h10M3 11.5h10"/>',
};
