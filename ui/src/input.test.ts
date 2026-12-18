// @vitest-environment happy-dom
import { describe, expect, it } from 'vitest';
import { keyEventToMsg, localShortcut, mouseButton, modsOf, ctrlClickOpens, FocusReporter } from './input';
import { hoverAt, insideTerminal, plainClickOpens } from './input';

type KE = Partial<KeyboardEvent>;
const ev = (o: KE) => ({ type: 'keydown', repeat: false, isComposing: false, ctrlKey: false, shiftKey: false,
  altKey: false, metaKey: false, getModifierState: () => false, ...o }) as KeyboardEvent;

describe('keyEventToMsg', () => {
  it('letra simples leva o texto', () => {
    expect(keyEventToMsg(ev({ code: 'KeyA', key: 'a' }))).toEqual(
      { t: 'key', key: { code: 'KeyA', key: 'a', text: 'a', mods: 0, kind: 1 } });
  });

  it('Ctrl+c vai sem texto (o Go usa o code)', () => {
    expect(keyEventToMsg(ev({ code: 'KeyC', key: 'c', ctrlKey: true }))).toEqual(
      { t: 'key', key: { code: 'KeyC', key: 'c', text: '', mods: 4, kind: 1 } });
  });

  it('Shift+ArrowUp', () => {
    expect(keyEventToMsg(ev({ code: 'ArrowUp', key: 'ArrowUp', shiftKey: true }))).toEqual(
      { t: 'key', key: { code: 'ArrowUp', key: 'ArrowUp', text: '', mods: 1, kind: 1 } });
  });

  it('F5', () => {
    expect(keyEventToMsg(ev({ code: 'F5', key: 'F5' }))?.key.code).toBe('F5');
  });

  it('repetição e soltura', () => {
    expect(keyEventToMsg(ev({ code: 'KeyA', key: 'a', repeat: true }))?.key.kind).toBe(2);
    expect(keyEventToMsg(ev({ type: 'keyup', code: 'KeyA', key: 'a' }))?.key.kind).toBe(3);
  });

  it('composição e dead key ficam para o textarea', () => {
    expect(keyEventToMsg(ev({ code: 'KeyA', key: 'a', isComposing: true }))).toBeNull();
    expect(keyEventToMsg(ev({ code: 'BracketLeft', key: 'Dead' }))).toBeNull();
    expect(keyEventToMsg(ev({ code: 'KeyA', key: 'Process' }))).toBeNull();
  });

  it('Ctrl+Shift+C é atalho local', () => {
    const e = ev({ code: 'KeyC', key: 'C', ctrlKey: true, shiftKey: true });
    expect(keyEventToMsg(e)).toBeNull();
    expect(localShortcut(e)).toBe('copy');
  });

  it('outros atalhos locais', () => {
    expect(localShortcut(ev({ code: 'KeyV', key: 'V', ctrlKey: true, shiftKey: true }))).toBe('paste');
    expect(localShortcut(ev({ code: 'PageUp', key: 'PageUp', shiftKey: true }))).toBe('pageUp');
    expect(localShortcut(ev({ code: 'Equal', key: '=', ctrlKey: true }))).toBe('fontUp');
    expect(localShortcut(ev({ code: 'Minus', key: '-', ctrlKey: true }))).toBe('fontDown');
    expect(localShortcut(ev({ code: 'Digit0', key: '0', ctrlKey: true }))).toBe('fontReset');
    expect(localShortcut(ev({ code: 'PageUp', key: 'PageUp' }))).toBeNull();
  });
});

describe('mouse', () => {
  it('mapeia botões do DOM para o protocolo', () => {
    expect([0, 1, 2, 3].map(mouseButton)).toEqual([0, 1, 2, -1]);
  });
  it('modificadores', () => {
    expect(modsOf({ shiftKey: true, altKey: true, ctrlKey: true, metaKey: false })).toBe(7);
  });
});

import { TextFilter } from './input';

describe('TextFilter (textarea do IME)', () => {
  it('compositionend + input final do WebKit mandam o texto uma vez só', () => {
    const f = new TextFilter();
    expect(f.input('ç', true, 'insertCompositionText')).toBeNull();
    expect(f.compositionEnd('ção')).toBe('ção');
    expect(f.input('ção', false, 'insertFromComposition')).toBeNull();
    expect(f.input('ção', false, 'insertText')).toBeNull();
  });
  it('dead key sem composição chega por input', () => {
    const f = new TextFilter();
    expect(f.input('á', false, 'insertText')).toBe('á');
    expect(f.input('á', false, 'insertText')).toBe('á');
  });
  it('depois do texto composto, a próxima tecla (keydown) libera texto igual', () => {
    const f = new TextFilter();
    f.compositionEnd('a');
    expect(f.input('a', false, 'insertText')).toBeNull();
    f.keydown();
    expect(f.input('a', false, 'insertText')).toBe('a');
  });
});

import { PasteGuard } from './input';

describe('PasteGuard (clique do meio)', () => {
  it('ignora o paste nativo do WebKitGTK logo depois do clique do meio', () => {
    const g = new PasteGuard();
    expect(g.allowNative(1000)).toBe(true);
    g.middleClick(1000);
    expect(g.allowNative(1100)).toBe(false);
    expect(g.allowNative(1200)).toBe(true); // um só
  });
  it('paste nativo muito depois do clique passa (Ctrl+V do menu, etc.)', () => {
    const g = new PasteGuard();
    g.middleClick(1000);
    expect(g.allowNative(2000)).toBe(true);
  });
});

import { actionFor, dropSide } from './input';

describe('actionFor (atalhos do Tilix)', () => {
  const cases: [KE, object][] = [
    [{ code: 'KeyT', ctrlKey: true, shiftKey: true }, { action: 'new-tab' }],
    [{ code: 'KeyW', ctrlKey: true, shiftKey: true }, { action: 'close' }],
    [{ code: 'KeyR', ctrlKey: true, altKey: true }, { action: 'split', dir: 0 }],
    [{ code: 'KeyD', ctrlKey: true, altKey: true }, { action: 'split', dir: 1 }],
    [{ code: 'ArrowLeft', altKey: true }, { action: 'neighbor', side: 0 }],
    [{ code: 'ArrowRight', altKey: true }, { action: 'neighbor', side: 1 }],
    [{ code: 'ArrowUp', altKey: true }, { action: 'neighbor', side: 2 }],
    [{ code: 'ArrowDown', altKey: true }, { action: 'neighbor', side: 3 }],
    [{ code: 'KeyX', ctrlKey: true, shiftKey: true }, { action: 'zoom' }],
    [{ code: 'PageUp', ctrlKey: true }, { action: 'tab-prev' }],
    [{ code: 'PageDown', ctrlKey: true }, { action: 'tab-next' }],
    [{ code: 'KeyS', ctrlKey: true, altKey: true }, { action: 'sync' }],
  ];
  for (const [k, want] of cases) {
    it(JSON.stringify(k), () => expect(actionFor(ev(k))).toEqual(want));
  }
  it('teclas comuns não são atalho', () => {
    expect(actionFor(ev({ code: 'KeyT', ctrlKey: true }))).toBeNull();
    expect(actionFor(ev({ code: 'ArrowLeft' }))).toBeNull();
    expect(actionFor(ev({ code: 'ArrowLeft', altKey: true, shiftKey: true }))).toBeNull();
  });
  it('atalho não vira tecla para o PTY', () => {
    expect(keyEventToMsg(ev({ code: 'KeyT', key: 'T', ctrlKey: true, shiftKey: true }))).toBeNull();
    expect(keyEventToMsg(ev({ code: 'ArrowLeft', key: 'ArrowLeft', altKey: true }))).toBeNull();
  });
});

describe('dropSide', () => {
  const r = { x: 0, y: 0, w: 400, h: 200 };
  it('lado mais próximo', () => {
    expect(dropSide(r, 10, 100)).toBe(0);
    expect(dropSide(r, 390, 100)).toBe(1);
    expect(dropSide(r, 200, 5)).toBe(2);
    expect(dropSide(r, 200, 195)).toBe(3);
  });
  it('centro escolhe o lado do eixo maior', () => {
    expect(dropSide(r, 200, 100)).toBe(1);
    expect(dropSide({ x: 0, y: 0, w: 100, h: 300 }, 50, 150)).toBe(3);
  });
});

describe('ctrlClickOpens', () => {
  const ev = (o: Partial<{ button: number; ctrlKey: boolean; shiftKey: boolean; detail: number }>) =>
    ({ button: 0, ctrlKey: true, shiftKey: false, detail: 1, ...o });
  it('sem mouse do app, abre ao soltar (Ctrl+arrastar ainda seleciona)', () => {
    expect(ctrlClickOpens(ev({}), false, 0)).toBe('release');
    expect(ctrlClickOpens(ev({}), false, 3)).toBe('release');
  });
  it('Ctrl+duplo clique seleciona palavra', () => {
    expect(ctrlClickOpens(ev({ detail: 2 }), false, 0)).toBe('no');
  });
  it('com mouse do app, só link OSC 8, na hora', () => {
    expect(ctrlClickOpens(ev({}), true, 0)).toBe('no');
    expect(ctrlClickOpens(ev({}), true, 3)).toBe('now');
  });
  it('sem Ctrl, com Shift ou outro botão: não', () => {
    expect(ctrlClickOpens(ev({ ctrlKey: false }), false, 0)).toBe('no');
    expect(ctrlClickOpens(ev({ shiftKey: true }), false, 0)).toBe('no');
    expect(ctrlClickOpens(ev({ button: 2 }), false, 0)).toBe('no');
  });
});

describe('FocusReporter', () => {
  it('foco para a barra de busca não conta como saída da janela', () => {
    const sent: boolean[] = [];
    const f = new FocusReporter((on) => sent.push(on));
    f.focus();
    f.blur(true); // foco foi para um elemento dentro do terminal
    f.focus();
    f.blur(false); // saiu de verdade
    expect(sent).toEqual([true, false]);
  });
});

describe('insideTerminal', () => {
  const root = { contains: (n: unknown) => n === inRoot };
  const inRoot = { closest: () => null };
  it('foco indo para o terminal ou para a tela de preferências não é saída da janela', () => {
    expect(insideTerminal(inRoot, root)).toBe(true);
    expect(insideTerminal({ closest: (s: string) => (s === '[data-glz-internal]' ? {} : null) }, root)).toBe(true);
    expect(insideTerminal({ closest: () => null }, root)).toBe(false);
    expect(insideTerminal(null, root)).toBe(false);
  });
});

describe('hoverAt', () => {
  const row = 'veja https://x.dev agora';
  it('URL no texto sublinha só ao passar o mouse; mãozinha com Ctrl', () => {
    expect(hoverAt(0, row, 7, false)).toEqual({ link: 0, span: { start: 5, end: 18 }, pointer: false });
    expect(hoverAt(0, row, 7, true)).toEqual({ link: 0, span: { start: 5, end: 18 }, pointer: true });
  });
  it('link OSC 8 tem prioridade e sublinha sem Ctrl', () => {
    expect(hoverAt(3, row, 0, false)).toEqual({ link: 3, span: null, pointer: false });
    expect(hoverAt(3, row, 0, true)).toEqual({ link: 3, span: null, pointer: true });
  });
  it('fora de link, nada', () => {
    expect(hoverAt(0, row, 1, true)).toEqual({ link: 0, span: null, pointer: false });
  });
  it('nome de mídia: sublinha e mãozinha sem Ctrl (o clique simples abre)', () => {
    expect(hoverAt(0, 'a.png', 1, false, true)).toEqual({ link: 0, span: { start: 0, end: 5 }, pointer: true });
    expect(hoverAt(0, 'a.png', 1, false, false)).toEqual({ link: 0, span: null, pointer: false });
  });
  it('URL com cara de mídia continua URL (mãozinha só com Ctrl)', () => {
    expect(hoverAt(0, 'https://x.dev/a.png', 3, false, true)).toEqual({ link: 0, span: { start: 0, end: 19 }, pointer: false });
  });
});

describe('hoverAt com trecho de plugin', () => {
  const pl = { start: 0, end: 4 };
  it('URL e mídia ganham do plugin', () => {
    expect(hoverAt(0, 'https://x.dev', 2, false, true, pl).span).toEqual({ start: 0, end: 13 });
    expect(hoverAt(0, 'a.png', 1, false, true, pl)).toEqual({ link: 0, span: { start: 0, end: 5 }, pointer: true });
  });
  it('só plugin: sublinha; mãozinha só com Ctrl', () => {
    expect(hoverAt(0, 'TK-1 x', 1, false, true, pl)).toEqual({ link: 0, span: pl, pointer: false });
    expect(hoverAt(0, 'TK-1 x', 1, true, true, pl)).toEqual({ link: 0, span: pl, pointer: true });
  });
  it('OSC 8 continua na frente', () => {
    expect(hoverAt(5, 'TK-1 x', 1, true, true, pl)).toEqual({ link: 5, span: null, pointer: true });
  });
});

describe('plainClickOpens', () => {
  const plain = { button: 0, ctrlKey: false, shiftKey: false, altKey: false, metaKey: false, detail: 1 };
  it('só o clique simples do botão esquerdo, sem mouse do app, sobre mídia', () => {
    expect(plainClickOpens(plain, false, true)).toBe(true);
  });
  it('modificador, duplo clique, outro botão, mouse do app ou fora de mídia: não', () => {
    for (const k of ['ctrlKey', 'shiftKey', 'altKey', 'metaKey'] as const) {
      expect(plainClickOpens({ ...plain, [k]: true }, false, true)).toBe(false);
    }
    expect(plainClickOpens({ ...plain, detail: 2 }, false, true)).toBe(false);
    expect(plainClickOpens({ ...plain, button: 1 }, false, true)).toBe(false);
    expect(plainClickOpens({ ...plain, button: 2 }, false, true)).toBe(false);
    expect(plainClickOpens(plain, true, true)).toBe(false);
    expect(plainClickOpens(plain, false, false)).toBe(false);
  });
});

import { onWindowFocus } from './input';

describe('onWindowFocus (volta à janela)', () => {
  it('iframe focado (painel de plugin, player) fica com o foco', () => {
    const f = document.createElement('iframe');
    expect(onWindowFocus(f, null)).toBe('keep');
  });
  it('camada aberta ganha o foco; senão o terminal', () => {
    const m = document.createElement('div');
    expect(onWindowFocus(document.body, m)).toBe(m);
    expect(onWindowFocus(document.body, null)).toBe('terminal');
    expect(onWindowFocus(null, null)).toBe('terminal');
  });
});
