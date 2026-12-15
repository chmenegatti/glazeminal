import { describe, expect, it } from 'vitest';
import { chordOf, DEFAULT_KEYS, Keymap, shortcutFor } from './keys';
import { actionFor, keyEventToMsg, setKeymap } from './input';

type KE = Partial<KeyboardEvent>;
const ev = (o: KE) => ({ type: 'keydown', repeat: false, isComposing: false, ctrlKey: false, shiftKey: false,
  altKey: false, metaKey: false, key: '', getModifierState: () => false, ...o }) as KeyboardEvent;

describe('chordOf', () => {
  it('ponto vira period (troca de tema)', () => {
    expect(chordOf(ev({ code: 'Period', ctrlKey: true, shiftKey: true }))).toBe('ctrl+shift+period');
    expect(DEFAULT_KEYS.theme_switch).toEqual(['ctrl+shift+period']);
  });
  it('normaliza pelo code', () => {
    expect(chordOf(ev({ code: 'KeyT', ctrlKey: true, shiftKey: true }))).toBe('ctrl+shift+t');
    expect(chordOf(ev({ code: 'ArrowLeft', altKey: true }))).toBe('alt+left');
    expect(chordOf(ev({ code: 'Digit0', ctrlKey: true }))).toBe('ctrl+0');
    expect(chordOf(ev({ code: 'Equal', ctrlKey: true, shiftKey: true }))).toBe('ctrl+shift+equal');
    expect(chordOf(ev({ code: 'PageDown', ctrlKey: true }))).toBe('ctrl+pagedown');
    expect(chordOf(ev({ code: 'F5', metaKey: true, altKey: true }))).toBe('alt+meta+f5');
    expect(chordOf(ev({ code: 'NumpadAdd', ctrlKey: true }))).toBe('ctrl+plus');
  });
});

describe('Keymap', () => {
  const km = new Keymap(DEFAULT_KEYS);
  it('splits do Terminator e do Tilix', () => {
    expect(km.action(ev({ code: 'KeyE', ctrlKey: true, shiftKey: true }))).toEqual({ action: 'split', dir: 0 });
    expect(km.action(ev({ code: 'KeyO', ctrlKey: true, shiftKey: true }))).toEqual({ action: 'split', dir: 1 });
    expect(km.action(ev({ code: 'KeyD', ctrlKey: true, altKey: true }))).toEqual({ action: 'split', dir: 1 });
    expect(km.action(ev({ code: 'KeyR', ctrlKey: true, altKey: true }))).toEqual({ action: 'split', dir: 0 });
  });
  it('atalhos locais', () => {
    expect(km.action(ev({ code: 'KeyC', ctrlKey: true, shiftKey: true }))).toBe('copy');
    expect(km.action(ev({ code: 'NumpadAdd', ctrlKey: true }))).toBe('fontUp');
    expect(km.action(ev({ code: 'Equal', ctrlKey: true, shiftKey: true }))).toBe('fontUp');
  });
  it('busca e pulo entre prompts', () => {
    expect(km.action(ev({ code: 'KeyF', ctrlKey: true, shiftKey: true }))).toBe('search');
    expect(km.action(ev({ code: 'ArrowUp', ctrlKey: true, shiftKey: true }))).toBe('promptPrev');
    expect(km.action(ev({ code: 'ArrowDown', ctrlKey: true, shiftKey: true }))).toBe('promptNext');
  });
  it('tecla comum não é atalho', () => {
    expect(km.action(ev({ code: 'KeyE', ctrlKey: true }))).toBeNull();
  });
});

describe('Keymap configurado', () => {
  it('ação desligada vira tecla para o PTY', () => {
    setKeymap(new Keymap({ ...DEFAULT_KEYS, sync: [] }));
    const e = ev({ code: 'KeyS', key: 's', ctrlKey: true, altKey: true });
    expect(actionFor(e)).toBeNull();
    expect(keyEventToMsg(e)).not.toBeNull();
    setKeymap(new Keymap(DEFAULT_KEYS));
  });
  it('remapear tira a tecla antiga', () => {
    setKeymap(new Keymap({ ...DEFAULT_KEYS, zoom: ['ctrl+shift+z'] }));
    expect(actionFor(ev({ code: 'KeyX', ctrlKey: true, shiftKey: true }))).toBeNull();
    expect(actionFor(ev({ code: 'KeyZ', ctrlKey: true, shiftKey: true }))).toEqual({ action: 'zoom' });
    setKeymap(new Keymap(DEFAULT_KEYS));
  });
});

describe('preferências', () => {
  it('Ctrl+, abre as preferências', () => {
    expect(DEFAULT_KEYS.preferences).toEqual(['ctrl+comma']);
    expect(chordOf(ev({ code: 'Comma', ctrlKey: true }))).toBe('ctrl+comma');
    expect(new Keymap(DEFAULT_KEYS).action(ev({ code: 'Comma', ctrlKey: true }))).toBe('preferences');
  });
});

describe('shortcutFor', () => {
  it('nome do [keys] → atalho local, ou null', () => {
    expect(shortcutFor('font_up')).toBe('fontUp');
    expect(shortcutFor('command_palette')).toBe('commandPalette');
    expect(shortcutFor('split_right')).toBeNull();
    expect(shortcutFor('nada')).toBeNull();
  });
});
