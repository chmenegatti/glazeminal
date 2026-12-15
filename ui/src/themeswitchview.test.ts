// @vitest-environment happy-dom
// Regras de abrir, fechar e prévia da lista de troca de tema.
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import type { PrefsMsg } from './prefsview';
import { ThemeSwitchView } from './themeswitchview';

const th = (name: string) => ({ name, title: name, fg: 0xffffff, bg: 0, cursor: 0, selection: 0, ansi: [], user: false });

function state(active: string): PrefsMsg {
  return {
    state: { fields: [{ key: 'theme.name', effective: active }] as never, themes: [th('dracula'), th('gruvbox'), th('nord')], path: '' },
    fonts: { mono: null, all: null, ok: false },
  };
}

const keys = () => ({ theme_switch: ['ctrl+shift+period'] });

function press(target: EventTarget, key: string, init: KeyboardEventInit = {}) {
  target.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, ...init }));
}

describe('ThemeSwitchView', () => {
  let sent: Record<string, unknown>[];
  let closed: number;
  let v: ThemeSwitchView;
  const q = () => document.querySelector<HTMLInputElement>('.pswitch-q')!;
  const previews = () => sent.filter((m) => m.t === 'theme-preview').map((m) => m.name);

  beforeEach(() => {
    sent = [];
    closed = 0;
    v = new ThemeSwitchView((m) => sent.push(m as Record<string, unknown>), keys, () => closed++);
    v.open();
    v.update(state('dracula'));
  });
  afterEach(() => { v.close(); document.body.replaceChildren(); });

  it('pede o estado ao abrir e não faz prévia antes da pessoa mexer', () => {
    expect(sent[0]).toEqual({ t: 'prefs-get' });
    expect(previews()).toEqual([]);
  });

  it('setas fazem prévia do tema selecionado', () => {
    press(q(), 'ArrowDown');
    press(q(), 'ArrowDown');
    expect(previews()).toEqual(['gruvbox', 'nord']);
  });

  it('Esc fecha e volta ao tema da config', () => {
    press(q(), 'ArrowDown');
    press(q(), 'Escape');
    expect(v.isOpen).toBe(false);
    expect(previews()).toEqual(['gruvbox', '']);
    expect(closed).toBe(1);
  });

  it('Enter grava o tema escolhido sem desfazer a prévia', () => {
    press(q(), 'ArrowDown');
    press(q(), 'Enter');
    expect(v.isOpen).toBe(false);
    expect(sent.at(-1)).toEqual({ t: 'theme-set', value: 'gruvbox' });
    expect(previews()).toEqual(['gruvbox']);
  });

  it('Enter no tema em vigor só fecha e desfaz a prévia', () => {
    press(q(), 'Enter');
    expect(sent.filter((m) => m.t === 'theme-set')).toEqual([]);
    expect(previews()).toEqual(['']);
  });

  it('o atalho na caixa fecha e volta ao tema da config', () => {
    press(q(), 'ArrowDown');
    press(q(), '>', { code: 'Period', ctrlKey: true, shiftKey: true });
    expect(v.isOpen).toBe(false);
    expect(previews().at(-1)).toBe('');
  });

  it('o atalho vindo do terminal (foco fora da caixa) também fecha', () => {
    press(q(), 'ArrowDown');
    const e = new KeyboardEvent('keydown', { key: '>', code: 'Period', ctrlKey: true, shiftKey: true });
    expect(v.key(e)).toBe(true);
    expect(v.isOpen).toBe(false);
    expect(previews().at(-1)).toBe('');
  });

  it('prévia volta a funcionar depois de um filtro sem resultado', () => {
    q().value = 'zzz';
    q().dispatchEvent(new Event('input'));
    q().value = 'nord';
    q().dispatchEvent(new Event('input'));
    expect(previews()).toEqual(['nord']);
  });

  it('config recarregada com a lista aberta não gera prévia', () => {
    v.update(state('dracula'));
    expect(previews()).toEqual([]);
  });
});
