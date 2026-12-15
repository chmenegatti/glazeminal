// @vitest-environment happy-dom
// Paleta de comandos: itens, escolha de cada tipo, recentes e fechar.
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { CommandPaletteView } from './commandview';
import { DEFAULT_KEYS } from './keys';
import type { SectionId } from './prefs';
import type { PrefsMsg } from './prefsview';

const th = (name: string) => ({ name, title: name, fg: 0xffffff, bg: 0, cursor: 0, selection: 0, ansi: [], user: false });

function state(theme: string, profile = ''): PrefsMsg {
  return {
    state: {
      fields: [{ key: 'theme.name', effective: theme }] as never, themes: [th('dracula'), th('nord')], path: '',
      profiles: [{ name: 'work' }] as never, profile, configured: profile,
    } as never,
    fonts: { mono: null, all: null, ok: false },
  };
}

function press(target: EventTarget, key: string, init: KeyboardEventInit = {}) {
  target.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, ...init }));
}

describe('CommandPaletteView', () => {
  let sent: Record<string, unknown>[];
  let log: string[];
  let keys: Record<string, string[]>;
  let v: CommandPaletteView;
  const q = () => document.querySelector<HTMLInputElement>('.pswitch-q')!;
  const labels = () => [...document.querySelectorAll('.pswitch-item')].map((r) => r.querySelector('.cmd-label')?.textContent);
  const type = (s: string) => { q().value = s; q().dispatchEvent(new Event('input')); };
  const nonGet = () => sent.filter((m) => m.t !== 'prefs-get');

  beforeEach(() => {
    sent = [];
    log = [];
    keys = DEFAULT_KEYS;
    v = new CommandPaletteView((m) => sent.push(m as Record<string, unknown>), () => keys, () => log.push('close'),
      (id) => log.push(`run:${id}`), (s: SectionId) => log.push(`prefs:${s}`));
    v.open();
  });
  afterEach(() => { v.close(); document.body.replaceChildren(); });

  it('mostra as ações antes do estado e pede o estado', () => {
    expect(sent[0]).toEqual({ t: 'prefs-get' });
    expect(labels()[0]).toBe('Nova aba');
    const row = document.querySelector('.pswitch-item')!;
    expect(row.querySelector('.cmd-chord')?.textContent).toBe('Ctrl+Shift+T');
    expect(row.classList.contains('sel')).toBe(true);
  });

  it('estado novo mantém o filtro e traz os temas', () => {
    type('drac');
    v.update(state('nord'));
    expect(q().value).toBe('drac');
    expect(labels()[0]).toBe('Tema: dracula');
  });

  it('estado novo mantém o item selecionado, não o índice', () => {
    type('ar');
    press(q(), 'ArrowUp'); // última linha
    const before = document.querySelector('.pswitch-item.sel .cmd-label')?.textContent;
    v.update(state('dracula'));
    expect(document.querySelector('.pswitch-item.sel .cmd-label')?.textContent).toBe(before);
  });

  it('com estado, a primeira linha continua selecionada (não o tema em vigor)', () => {
    v.update(state('nord'));
    expect(document.querySelector('.pswitch-item.sel .cmd-label')?.textContent).toBe('Nova aba');
  });

  it('tema: grava; o em vigor não manda nada', () => {
    v.update(state('nord'));
    type('dracula');
    press(q(), 'Enter');
    expect(nonGet()).toEqual([{ t: 'theme-set', value: 'dracula' }]);
    v.open();
    v.update(state('nord'));
    type('tema: nord');
    press(q(), 'Enter');
    expect(nonGet()).toHaveLength(1);
  });

  it('perfil: troca; nenhum limpa; o ativo não manda nada', () => {
    v.update(state('nord'));
    type('perfil: work');
    press(q(), 'Enter');
    expect(nonGet()).toEqual([{ t: 'prefs-set', name: 'profile', value: 'work' }]);
    v.open();
    v.update(state('nord', 'work'));
    type('perfil: nenhum');
    press(q(), 'Enter');
    expect(nonGet()[1]).toEqual({ t: 'prefs-set', name: 'profile', value: null });
    v.open();
    v.update(state('nord', 'work'));
    type('perfil: work');
    press(q(), 'Enter');
    expect(nonGet()).toHaveLength(2);
  });

  it('seção abre as preferências nela', () => {
    v.update(state('nord'));
    type('preferencias: atalhos');
    press(q(), 'Enter');
    expect(log).toEqual(['close', 'prefs:atalhos']);
  });

  it('ação roda depois de fechar e vira recente', () => {
    type('maximizar');
    press(q(), 'Enter');
    expect(log).toEqual(['close', 'run:zoom']);
    v.open();
    expect(labels()[0]).toBe('Maximizar ou restaurar o painel');
  });

  it('sem resultado: aviso e Enter não faz nada', () => {
    type('xyzxyz');
    expect(document.querySelector('.pswitch-empty')?.textContent).toBe('Nenhum comando.');
    press(q(), 'Enter');
    expect(log).toEqual([]);
    expect(v.isOpen).toBe(true);
  });

  it('o atalho em vigor (trocado) fecha', () => {
    keys = { ...DEFAULT_KEYS, command_palette: ['ctrl+alt+p'] };
    press(q(), 'p', { code: 'KeyP', ctrlKey: true, altKey: true });
    expect(v.isOpen).toBe(false);
  });
});
