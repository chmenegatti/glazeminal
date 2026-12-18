// Entrada do front: teclado (com IME e dead keys via textarea), atalhos
// locais, mouse (relato ou seleção), roda, foco e resize.
import { rightClickOpensMenu, urlSpan } from './contextmenu';
import { mediaSpanAt } from './medialinks';
import { DEFAULT_KEYS, Keymap } from './keys';
import type { Renderer } from './renderer';

export const KIND = { press: 1, repeat: 2, release: 3 } as const;

interface ModKeys { shiftKey: boolean; altKey: boolean; ctrlKey: boolean; metaKey: boolean }

export function modsOf(e: ModKeys, caps = false, num = false): number {
  return (e.shiftKey ? 1 : 0) | (e.altKey ? 2 : 0) | (e.ctrlKey ? 4 : 0) | (e.metaKey ? 8 : 0) |
    (caps ? 64 : 0) | (num ? 128 : 0);
}

export type Shortcut = 'copy' | 'paste' | 'pageUp' | 'pageDown' | 'fontUp' | 'fontDown' | 'fontReset' |
  'search' | 'promptPrev' | 'promptNext' | 'hints' | 'help' | 'preferences' | 'profileSwitch' | 'themeSwitch' |
  'commandPalette' | 'player';

let keymap = new Keymap(DEFAULT_KEYS);

/** troca os atalhos (config nova do Go) */
export function setKeymap(k: Keymap): void { keymap = k; }

export function localShortcut(e: KeyboardEvent): Shortcut | null {
  // rolagem do histórico: fixa, não configurável
  if (e.shiftKey && !e.ctrlKey && !e.altKey && !e.metaKey) {
    if (e.code === 'PageUp') return 'pageUp';
    if (e.code === 'PageDown') return 'pageDown';
  }
  const a = keymap.action(e);
  return typeof a === 'string' ? a : null;
}

export interface WindowAction { action: string; dir?: 0 | 1; side?: 0 | 1 | 2 | 3 }

/** Atalhos de janela (config [keys]; padrão: Tilix + Terminator). */
export function actionFor(e: KeyboardEvent): WindowAction | null {
  const a = keymap.action(e);
  return a && typeof a !== 'string' ? a : null;
}

/** lado (0 esq, 1 dir, 2 cima, 3 baixo) do retângulo mais perto do ponto;
 * no empate (centro), o do eixo maior */
export function dropSide(r: { x: number; y: number; w: number; h: number }, x: number, y: number): 0 | 1 | 2 | 3 {
  const fx = (x - r.x) / r.w, fy = (y - r.y) / r.h;
  const dist = [fx, 1 - fx, fy, 1 - fy];
  const order: (0 | 1 | 2 | 3)[] = r.w >= r.h ? [1, 0, 3, 2] : [3, 2, 1, 0];
  let best = order[0];
  for (const s of order) if (dist[s] < dist[best]) best = s;
  return best;
}

/** Converte um keydown/keyup na mensagem `key`, ou null se a tecla fica
 * com o textarea (composição, dead key) ou é atalho local. */
export function keyEventToMsg(e: KeyboardEvent) {
  if (e.isComposing || e.key === 'Dead' || e.key === 'Process' || e.key === 'Unidentified') return null;
  if (localShortcut(e) || actionFor(e)) return null;
  const kind = e.type === 'keyup' ? KIND.release : e.repeat ? KIND.repeat : KIND.press;
  const single = [...e.key].length === 1;
  const text = single && !e.ctrlKey && !e.metaKey && kind !== KIND.release ? e.key : '';
  const mods = modsOf(e, e.getModifierState('CapsLock'), e.getModifierState('NumLock'));
  return { t: 'key', key: { code: e.code, key: e.key, text, mods, kind } };
}

/** botão do DOM (0 esq, 1 meio, 2 dir) → protocolo; outros = nenhum */
/** Ctrl+clique abre o link da célula. Sem mouse do app, abre ao soltar se
 * o mouse não andou ('release'; Ctrl+arrastar seleciona, Ctrl+duplo clique
 * pega a palavra). Com o mouse pedido pelo app, só célula com hyperlink
 * OSC 8, na hora ('now'); o resto vai ao app. */
export function ctrlClickOpens(e: { button: number; ctrlKey: boolean; shiftKey: boolean; detail: number },
  appMouse: boolean, linkId: number): 'now' | 'release' | 'no' {
  if (e.button !== 0 || !e.ctrlKey || e.shiftKey) return 'no';
  if (appMouse) return linkId !== 0 ? 'now' : 'no';
  return e.detail === 1 ? 'release' : 'no';
}

export function mouseButton(b: number): number {
  return b >= 0 && b <= 2 ? b : -1;
}

/** Decide o que o textarea manda como texto. O texto composto sai no
 * compositionend; o WebKit ainda dispara um input final com o mesmo texto
 * (insertFromComposition/insertText), que é ignorado uma vez. */
export class TextFilter {
  private justComposed: string | null = null;

  compositionEnd(data: string): string | null {
    this.justComposed = data || null;
    return data || null;
  }

  input(data: string | null, isComposing: boolean, inputType: string): string | null {
    if (isComposing || inputType === 'insertCompositionText') return null;
    if (this.justComposed !== null) {
      if (data === this.justComposed || inputType === 'insertFromComposition') return null;
      this.justComposed = null;
    }
    return data || null;
  }

  /** uma tecla nova encerra a janela de eco da composição */
  keydown(): void {
    this.justComposed = null;
  }
}

/** O WebKitGTK, no clique do meio, também cola por conta própria (paste
 * nativo no textarea). Como o clique do meio já cola o clipboard,
 * o paste nativo que chega logo depois é ignorado uma vez. */
export class PasteGuard {
  private until = 0;

  middleClick(now: number): void {
    this.until = now + 500;
  }

  allowNative(now: number): boolean {
    if (now < this.until) {
      this.until = 0;
      return false;
    }
    return true;
  }
}

export interface TermModes { mouse: boolean; alt?: boolean }

/** um painel visto pela entrada */
export interface PaneView {
  pane: number;
  canvas: HTMLCanvasElement;
  renderer: Renderer;
  modes: TermModes;
}

export interface InputCtx {
  send(msg: object): void;
  /** painel em foco (recebe teclado, paste e copy) */
  focused(): PaneView | undefined;
  setFontSize(px: number): void;
  /** atalho de janela (abas, splits); true = consumido */
  windowKey?(e: KeyboardEvent): boolean;
  /** clique num painel */
  clicked?(v: PaneView): void;
  /** a janela ganhou/perdeu o foco do teclado */
  windowFocus?(on: boolean): void;
  toggleHelp?(): void;
  /** Ctrl+Shift+M : mostra ou esconde o mini-player */
  togglePlayer?(): void;
  /** Ctrl+, : tela de preferências */
  openPrefs?(): void;
  openProfiles?(): void;
  /** Ctrl+Shift+. : lista de temas */
  openThemes?(): void;
  /** Ctrl+Shift+P : paleta de comandos */
  openPalette?(): void;
  /** elemento que deve receber o foco quando a janela volta (camada modal aberta) */
  modalFocus?(): HTMLElement | null;
  /** tecla tomada por um modo (hints); true = consumida */
  captureKey?(e: KeyboardEvent): boolean;
  /** abre a barra de busca do painel */
  openSearch?(v: PaneView): void;
  /** Ctrl+Shift+arrastar: mover o painel */
  moveStart?(v: PaneView, e: MouseEvent): void;
  /** botão direito: menu de contexto no ponto (x, y da janela) */
  contextMenu?(v: PaneView, x: number, y: number, at: MenuAt): void;
}

/** Onde o menu de contexto foi aberto: célula, link OSC 8 e texto da linha
 * (para abrir ou copiar o link sob o mouse). */
export interface MenuAt { col: number; row: number; link: number; text: string }

const FONT_DEFAULT = 14;

export interface Keyboard {
  focus(): void;
  /** tamanho da config: base de Ctrl+= / Ctrl+- / Ctrl+0 */
  setBaseFont(px: number): void;
  /** tamanho em uso (com o zoom de Ctrl+= / Ctrl+-) */
  currentFont(): number;
  placeIME(): void;
  pasteClipboard(pane: number): Promise<void>;
  guard: PasteGuard;
  /** roda um atalho local como se a tecla tivesse sido apertada (paleta) */
  run(s: Shortcut): void;
}

/** Teclado, IME e paste: um textarea só para a janela; tudo vai ao painel em foco. */
export function attachKeyboard(root: HTMLElement, ctx: InputCtx): Keyboard {
  const ta = document.createElement('textarea');
  ta.className = 'ime';
  ta.setAttribute('autocapitalize', 'off');
  ta.setAttribute('autocomplete', 'off');
  ta.spellcheck = false;
  root.appendChild(ta);
  const focus = () => ta.focus({ preventScroll: true });
  focus();

  const toPane = (m: object) => {
    const v = ctx.focused();
    if (v) ctx.send({ ...m, pane: v.pane });
  };

  let fontBase = FONT_DEFAULT;
  let fontSize = FONT_DEFAULT;
  const setBaseFont = (px: number) => { fontBase = px; fontSize = px; };
  const placeIME = () => {
    const v = ctx.focused();
    if (!v) return;
    const c = v.renderer.cursorPx();
    const b = v.canvas.getBoundingClientRect(), rb = root.getBoundingClientRect();
    ta.style.left = `${b.left - rb.left + c.x}px`;
    ta.style.top = `${b.top - rb.top + c.y}px`;
    ta.style.height = `${c.h}px`;
  };

  const pasteClipboard = async (pane: number) => {
    try {
      const text = await navigator.clipboard.readText();
      if (text) ctx.send({ t: 'paste', pane, text });
    } catch { /* sem permissão */ }
  };

  const runShortcut = (s: Shortcut, e?: KeyboardEvent) => {
    const v = ctx.focused();
    const rows = v ? Math.max(1, v.renderer.rows - 1) : 1;
    switch (s) {
      case 'copy': toPane({ t: 'copy' }); break;
      case 'paste': if (v) void pasteClipboard(v.pane); break;
      case 'pageUp': toPane({ t: 'scroll', delta: rows }); break;
      case 'pageDown': toPane({ t: 'scroll', delta: -rows }); break;
      case 'fontUp': fontSize = Math.min(72, fontSize + 1); ctx.setFontSize(fontSize); break;
      case 'fontDown': fontSize = Math.max(6, fontSize - 1); ctx.setFontSize(fontSize); break;
      case 'fontReset': fontSize = fontBase; ctx.setFontSize(fontSize); break;
      case 'search': if (v) ctx.openSearch?.(v); break;
      // a tecla vai junto: na tela alternativa o Go a entrega ao app
      case 'promptPrev': toPane({ t: 'prompt', delta: -1, key: e ? keyEventToMsg(e)?.key : undefined }); break;
      case 'promptNext': toPane({ t: 'prompt', delta: 1, key: e ? keyEventToMsg(e)?.key : undefined }); break;
      case 'hints': toPane({ t: 'hints' }); break;
      case 'help': ctx.toggleHelp?.(); break;
      case 'preferences': ctx.openPrefs?.(); break;
      case 'profileSwitch': ctx.openProfiles?.(); break;
      case 'themeSwitch': ctx.openThemes?.(); break;
      case 'commandPalette': ctx.openPalette?.(); break;
      case 'player': ctx.togglePlayer?.(); break;
    }
  };

  const filter = new TextFilter();
  const guard = new PasteGuard();
  const onKey = (e: KeyboardEvent) => {
    if (ctx.captureKey?.(e)) { e.preventDefault(); return; }
    if (e.type === 'keydown' && !e.isComposing) filter.keydown();
    if (e.type === 'keydown') {
      if (ctx.windowKey?.(e)) { e.preventDefault(); return; }
      const s = localShortcut(e);
      if (s) { e.preventDefault(); runShortcut(s, e); return; }
    }
    const m = keyEventToMsg(e);
    if (!m) return; // fica com o textarea (IME, dead key)
    e.preventDefault(); // sem isso o textarea também emitiria input
    toPane(m);
  };
  ta.addEventListener('keydown', onKey);
  ta.addEventListener('keyup', onKey);

  // texto que não veio por keydown: dead keys, IME, emoji picker
  ta.addEventListener('compositionstart', placeIME);
  ta.addEventListener('compositionend', (e) => {
    const text = filter.compositionEnd(e.data);
    if (text) toPane({ t: 'text', text });
    ta.value = '';
  });
  ta.addEventListener('input', (e) => {
    const ie = e as InputEvent;
    if (ie.inputType === 'insertFromPaste') { ta.value = ''; return; } // colar sai pelo evento paste
    const text = filter.input(ie.data, ie.isComposing, ie.inputType);
    if (text) toPane({ t: 'text', text });
    if (!ie.isComposing) ta.value = '';
  });
  ta.addEventListener('paste', (e) => {
    e.preventDefault();
    if (!guard.allowNative(performance.now())) return;
    const text = e.clipboardData?.getData('text/plain');
    if (text) toPane({ t: 'paste', text });
  });
  const reporter = new FocusReporter((on) => {
    ctx.windowFocus?.(on);
    ctx.send({ t: 'focus', in: on }); // o Go entrega ao painel em foco dele
  });
  ta.addEventListener('focus', () => reporter.focus());
  // foco indo para a barra de busca (dentro do terminal) não é saída da janela
  // (nem para a tela de preferências, que fica fora do root)
  ta.addEventListener('blur', (e) => reporter.blur(insideTerminal(e.relatedTarget, root)));
  window.addEventListener('blur', () => reporter.blur(false));
  root.addEventListener('mousedown', () => focus());
  // de volta à janela: o foco vai para a camada aberta (preferências), se houver
  window.addEventListener('focus', () => {
    const t = onWindowFocus(document.activeElement, ctx.modalFocus?.() ?? null);
    if (t === 'terminal') focus(); else if (t !== 'keep') t.focus();
  });
  return { focus, setBaseFont, currentFont: () => fontSize, placeIME, pasteClipboard, guard, run: (s) => runShortcut(s) };
}

/** Para onde vai o foco quando a janela volta a tê-lo: um iframe focado
 * (painel de plugin, player) fica com ele; senão a camada aberta
 * (preferências), se houver; senão o terminal. */
export function onWindowFocus(active: Element | null, modal: HTMLElement | null): 'keep' | 'terminal' | HTMLElement {
  if (active instanceof HTMLIFrameElement) return 'keep';
  return modal ?? 'terminal';
}

/** O elemento que recebeu o foco é do próprio terminal (dentro do root,
 * ou numa camada marcada data-glz-internal, como as preferências)? */
export function insideTerminal(to: unknown, root: { contains(n: never): boolean }): boolean {
  if (!to || typeof to !== 'object') return false;
  if (root.contains(to as never)) return true;
  const c = (to as { closest?: (sel: string) => unknown }).closest;
  return typeof c === 'function' && c.call(to, '[data-glz-internal]') != null;
}

/** Relata foco da janela uma vez por mudança; o foco ir para um elemento
 * do próprio terminal (barra de busca) não conta como saída. */
export class FocusReporter {
  private on = false;
  constructor(private send: (on: boolean) => void) {}
  focus(): void {
    if (this.on) return;
    this.on = true;
    this.send(true);
  }
  blur(internal: boolean): void {
    if (internal || !this.on) return;
    this.on = false;
    this.send(false);
  }
}

/** Mouse de um painel: relato à aplicação, seleção, roda, botão do meio.
 * Devolve a função que solta os listeners (painel fechado). */
export function attachMouse(v: PaneView, ctx: InputCtx, kb: Keyboard): () => void {
  const ac = new AbortController();
  const opt = { signal: ac.signal };
  const { canvas, modes } = v;
  const r = v.renderer;
  const send = (m: object) => ctx.send({ ...m, pane: v.pane });
  const cell = (e: MouseEvent) => {
    const b = canvas.getBoundingClientRect();
    const { w, h } = r.cellSize();
    const px = e.clientX - b.left, py = e.clientY - b.top;
    return {
      col: Math.min(Math.max(Math.floor(px / w), 0), r.cols - 1),
      row: Math.min(Math.max(Math.floor(py / h), 0), r.rows - 1),
      px: Math.round(px), py: Math.round(py),
    };
  };
  const report = (e: MouseEvent) => modes.mouse && !e.shiftKey;
  let selecting = false;
  let pressed = -1;
  let lastCell = '';
  // um clique simples só vira seleção quando o mouse anda
  let pending: { col: number; row: number } | null = null;
  // Ctrl+clique sem mouse do app: abre no mouseup se o mouse não andou
  let toOpen: (() => void) | null = null;

  canvas.addEventListener('mousedown', (e) => {
    e.preventDefault();
    kb.focus();
    ctx.clicked?.(v);
    if (e.button === 0 && e.ctrlKey && e.shiftKey && ctx.moveStart) { ctx.moveStart(v, e); return; }
    const c = cell(e);
    const link = r.linkAt(c.col, c.row);
    // a linha como estava ao apertar: com saída correndo, a do mouseup é outra
    const text = r.rowText(c.row);
    const openAt = () => send({ t: 'open-at', sel: { op: 'open', col: c.col, row: c.row, mode: 0 }, link, text });
    if (rightClickOpensMenu(e, modes.mouse) && ctx.contextMenu) {
      ctx.contextMenu(v, e.clientX, e.clientY, { col: c.col, row: c.row, link, text });
      return;
    }
    const how = ctrlClickOpens(e, modes.mouse, link);
    if (how === 'now') { openAt(); return; }
    const media = r.mediaLinks() && mediaSpanAt(text, c.col) !== null;
    toOpen = how === 'release' || plainClickOpens(e, modes.mouse, media) ? openAt : null;
    if (report(e)) {
      pressed = mouseButton(e.button);
      send({ t: 'mouse', mouse: { ...c, button: pressed, action: 1, mods: modsOf(e) } });
      return;
    }
    if (e.button === 1) { kb.guard.middleClick(performance.now()); void kb.pasteClipboard(v.pane); return; } // botão do meio cola
    if (e.button !== 0) return;
    const mode = e.altKey ? 3 : e.detail >= 3 ? 2 : e.detail === 2 ? 1 : 0;
    if (mode === 0 && !e.altKey) send({ t: 'select', sel: { op: 'clear', col: 0, row: 0, mode: 0 } });
    send({ t: 'select', sel: { op: 'start', col: c.col, row: c.row, mode } });
    selecting = mode !== 0 || e.altKey;
    pending = mode === 0 && !e.altKey ? c : null;
  }, opt);

  // mouse sobre um link (OSC 8 ou URL no texto) sublinha; com Ctrl, mãozinha
  canvas.addEventListener('mousemove', (e) => {
    const c = cell(e);
    const h = hoverAt(r.linkAt(c.col, c.row), r.rowText(c.row), c.col, e.ctrlKey && !e.shiftKey, r.mediaLinks() && !modes.mouse, r.pluginSpanAt(c.row, c.col));
    r.setHoverLink(h.link);
    r.setHoverSpan(h.span ? { row: c.row, ...h.span } : null);
    canvas.style.cursor = h.pointer ? 'pointer' : modes.mouse ? 'default' : 'text';
  }, opt);
  canvas.addEventListener('mouseleave', () => { r.setHoverLink(0); r.setHoverSpan(null); }, opt);

  window.addEventListener('mousemove', (e) => {
    const owns = pressed >= 0 || selecting || pending !== null || e.target === canvas;
    if (!owns) return;
    const c = cell(e);
    const key = `${c.col},${c.row}`;
    if (key === lastCell) return;
    lastCell = key;
    if (modes.mouse && pressed >= 0) {
      send({ t: 'mouse', mouse: { ...c, button: pressed, action: 4, mods: modsOf(e) } });
      return;
    }
    if (modes.mouse && e.target === canvas && !e.shiftKey) {
      send({ t: 'mouse', mouse: { ...c, button: -1, action: 4, mods: modsOf(e) } });
      return;
    }
    if (pending && e.buttons & 1) { selecting = true; pending = null; toOpen = null; }
    if (selecting && e.buttons & 1) send({ t: 'select', sel: { op: 'extend', col: c.col, row: c.row, mode: 0 } });
  }, opt);

  window.addEventListener('mouseup', (e) => {
    if (pressed >= 0) {
      send({ t: 'mouse', mouse: { ...cell(e), button: pressed, action: 3, mods: modsOf(e) } });
      pressed = -1;
      return;
    }
    if (pending) send({ t: 'select', sel: { op: 'clear', col: 0, row: 0, mode: 0 } });
    if (pending && toOpen) toOpen();
    pending = null;
    toOpen = null;
    selecting = false;
  }, opt);
  canvas.addEventListener('contextmenu', (e) => e.preventDefault(), opt);
  canvas.addEventListener('auxclick', (e) => { if (e.button === 1) e.preventDefault(); }, opt);

  // roda: relato de mouse, ou scroll (o Go vira setas na tela alternativa)
  let wheelAcc = 0;
  let reportAcc = 0;
  canvas.addEventListener('wheel', (e) => {
    e.preventDefault();
    const lines = e.deltaMode === 1 ? e.deltaY : e.deltaMode === 2 ? e.deltaY * r.rows : e.deltaY / r.cellSize().h;
    wheelAcc += lines;
    const n = Math.trunc(wheelAcc);
    if (!n) return;
    wheelAcc -= n;
    if (report(e)) { // um evento de roda a cada 3 linhas (1 notch)
      reportAcc += n;
      const k = Math.trunc(reportAcc / 3);
      reportAcc -= k * 3;
      const c = cell(e);
      for (let i = 0; i < Math.abs(k); i++) {
        send({ t: 'mouse', mouse: { ...c, button: -1, action: k < 0 ? 5 : 6, mods: modsOf(e) } });
      }
      return;
    }
    send({ t: 'scroll', delta: -n });
  }, { passive: false, signal: ac.signal });
  return () => ac.abort();
}

/** O que o mouse sobre (col) sublinha: o link OSC 8 da célula, a URL solta
 * da linha ou (media ligado) o nome de imagem/vídeo; a mãozinha com Ctrl, que
 * é quando o clique abre — no nome de mídia, sem Ctrl (o clique simples abre). */
export function hoverAt(link: number, row: string, col: number, ctrl: boolean, media = false,
  plink: { start: number; end: number } | null = null):
  { link: number; span: { start: number; end: number } | null; pointer: boolean } {
  const span = link ? null : urlSpan(row, col);
  if (!link && !span && media) {
    const m = mediaSpanAt(row, col);
    if (m) return { link, span: m, pointer: true };
  }
  // trecho de plugin: depois de OSC 8, URL e mídia; abre só com Ctrl
  if (!link && !span && plink) return { link, span: plink, pointer: ctrl };
  return { link, span, pointer: ctrl && (link !== 0 || span !== null) };
}

/** Clique simples (esquerdo, sem modificador, primeiro clique) sobre um nome
 * de mídia abre ao soltar, como o Ctrl+clique; com mouse do app, vai ao app. */
export function plainClickOpens(e: { button: number; ctrlKey: boolean; shiftKey: boolean; altKey: boolean; metaKey: boolean; detail: number },
  appMouse: boolean, onMedia: boolean): boolean {
  return onMedia && !appMouse && e.button === 0 && e.detail === 1 && !e.ctrlKey && !e.shiftKey && !e.altKey && !e.metaKey;
}
