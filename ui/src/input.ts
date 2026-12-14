// Entrada do front: teclado (com IME e dead keys via textarea), atalhos
// locais, mouse (relato ou seleção), roda, foco e resize.
import type { Renderer } from './renderer';

export const KIND = { press: 1, repeat: 2, release: 3 } as const;

interface ModKeys { shiftKey: boolean; altKey: boolean; ctrlKey: boolean; metaKey: boolean }

export function modsOf(e: ModKeys, caps = false, num = false): number {
  return (e.shiftKey ? 1 : 0) | (e.altKey ? 2 : 0) | (e.ctrlKey ? 4 : 0) | (e.metaKey ? 8 : 0) |
    (caps ? 64 : 0) | (num ? 128 : 0);
}

export type Shortcut = 'copy' | 'paste' | 'pageUp' | 'pageDown' | 'fontUp' | 'fontDown' | 'fontReset';

export function localShortcut(e: KeyboardEvent): Shortcut | null {
  const cs = e.ctrlKey && e.shiftKey && !e.altKey && !e.metaKey;
  if (cs && e.code === 'KeyC') return 'copy';
  if (cs && e.code === 'KeyV') return 'paste';
  if (e.shiftKey && !e.ctrlKey && !e.altKey && !e.metaKey) {
    if (e.code === 'PageUp') return 'pageUp';
    if (e.code === 'PageDown') return 'pageDown';
  }
  if (e.ctrlKey && !e.altKey && !e.metaKey) {
    if (e.code === 'Equal' || e.code === 'NumpadAdd') return 'fontUp';
    if (e.code === 'Minus' || e.code === 'NumpadSubtract') return 'fontDown';
    if (e.code === 'Digit0' || e.code === 'Numpad0') return 'fontReset';
  }
  return null;
}

export interface WindowAction { action: string; dir?: 0 | 1; side?: 0 | 1 | 2 | 3 }

/** Atalhos de janela (padrão do Tilix; configuráveis na Fase 2b). */
export function actionFor(e: KeyboardEvent): WindowAction | null {
  const c = e.ctrlKey, s = e.shiftKey, a = e.altKey;
  if (e.metaKey) return null;
  if (c && s && !a) {
    if (e.code === 'KeyT') return { action: 'new-tab' };
    if (e.code === 'KeyW') return { action: 'close' };
    if (e.code === 'KeyX') return { action: 'zoom' };
  }
  if (c && a && !s) {
    if (e.code === 'KeyR') return { action: 'split', dir: 0 };
    if (e.code === 'KeyD') return { action: 'split', dir: 1 };
    if (e.code === 'KeyS') return { action: 'sync' };
  }
  if (a && !c && !s) {
    const side = ({ ArrowLeft: 0, ArrowRight: 1, ArrowUp: 2, ArrowDown: 3 } as const)[e.code as 'ArrowLeft'];
    if (side !== undefined) return { action: 'neighbor', side };
  }
  if (c && !a && !s) {
    if (e.code === 'PageUp') return { action: 'tab-prev' };
    if (e.code === 'PageDown') return { action: 'tab-next' };
  }
  return null;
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

export interface TermModes { mouse: boolean }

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
  /** Ctrl+Shift+arrastar: mover o painel */
  moveStart?(v: PaneView, e: MouseEvent): void;
}

const FONT_DEFAULT = 14;

export interface Keyboard {
  focus(): void;
  /** tamanho da config: base de Ctrl+= / Ctrl+- / Ctrl+0 */
  setBaseFont(px: number): void;
  placeIME(): void;
  pasteClipboard(pane: number): Promise<void>;
  guard: PasteGuard;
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

  const runShortcut = (s: Shortcut) => {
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
    }
  };

  const filter = new TextFilter();
  const guard = new PasteGuard();
  const onKey = (e: KeyboardEvent) => {
    if (e.type === 'keydown' && !e.isComposing) filter.keydown();
    if (e.type === 'keydown') {
      if (ctx.windowKey?.(e)) { e.preventDefault(); return; }
      const s = localShortcut(e);
      if (s) { e.preventDefault(); runShortcut(s); return; }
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
  const setFocus = (on: boolean) => {
    ctx.windowFocus?.(on);
    ctx.send({ t: 'focus', in: on }); // o Go entrega ao painel em foco dele
  };
  ta.addEventListener('focus', () => setFocus(true));
  ta.addEventListener('blur', () => setFocus(false));
  root.addEventListener('mousedown', () => focus());
  window.addEventListener('focus', focus);
  return { focus, setBaseFont, placeIME, pasteClipboard, guard };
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

  canvas.addEventListener('mousedown', (e) => {
    e.preventDefault();
    kb.focus();
    ctx.clicked?.(v);
    if (e.button === 0 && e.ctrlKey && e.shiftKey && ctx.moveStart) { ctx.moveStart(v, e); return; }
    const c = cell(e);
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
    if (pending && e.buttons & 1) { selecting = true; pending = null; }
    if (selecting && e.buttons & 1) send({ t: 'select', sel: { op: 'extend', col: c.col, row: c.row, mode: 0 } });
  }, opt);

  window.addEventListener('mouseup', (e) => {
    if (pressed >= 0) {
      send({ t: 'mouse', mouse: { ...cell(e), button: pressed, action: 3, mods: modsOf(e) } });
      pressed = -1;
      return;
    }
    if (pending) send({ t: 'select', sel: { op: 'clear', col: 0, row: 0, mode: 0 } });
    pending = null;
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
