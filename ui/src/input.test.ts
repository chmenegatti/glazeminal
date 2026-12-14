import { describe, expect, it } from 'vitest';
import { keyEventToMsg, localShortcut, mouseButton, modsOf } from './input';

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
