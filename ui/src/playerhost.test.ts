// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { PlayerHost } from './playerhost';
import { Keymap, shortcutFor, DEFAULT_KEYS } from './keys';
import { appMenuItems } from './contextmenu';
import { commandItems } from './commands';
import { helpSections } from './help';

const snap = (o: Record<string, unknown> = {}) => ({
  t: 'player', visible: true, focusSearch: false, query: '', source: 'radio', status: 'stopped', error: '',
  play: 0, url: '', analyse: true, title: 'X', sub: '', live: true, station: null, tracks: [], index: 0,
  results: [], searching: false, searchError: '', favorites: [],
  ui: { volume: 0.8, x: null, y: null, collapsed: false, drawer: false, shuffle: false, repeat: 'off' }, ...o,
});

let sent: Record<string, unknown>[];
let focused: number;
let h: PlayerHost;
beforeEach(() => {
  HTMLMediaElement.prototype.play = vi.fn(() => Promise.resolve()) as never;
  HTMLMediaElement.prototype.pause = vi.fn() as never;
  sent = []; focused = 0;
  h = new PlayerHost((m) => sent.push(m as Record<string, unknown>), () => focused++);
});
afterEach(() => { h.destroy(); document.body.innerHTML = ''; });

describe('PlayerHost', () => {
  it('toggle manda player-toggle', () => {
    h.toggle();
    expect(sent).toEqual([{ t: 'player-toggle' }]);
  });

  it('cria o widget uma vez e atualiza', () => {
    expect(h.control(snap())).toBe(true);
    h.control(snap({ title: 'Outra' }));
    expect(document.querySelectorAll('.player')).toHaveLength(1);
    expect(document.querySelector('.pl-title')!.textContent).toContain('Outra');
    expect(h.control({ t: 'outra' })).toBe(false);
  });

  it('player-cmd chega ao widget', () => {
    h.control(snap({ status: 'loading', play: 1, url: 'radio/x' }));
    h.control({ t: 'player-cmd', cmd: 'volume', value: 0.2 });
    expect((document.querySelector('.player audio') as HTMLAudioElement).volume).toBeCloseTo(0.2);
  });

  it('teclas só vão ao player com ele em foco', () => {
    h.control(snap());
    const k = new KeyboardEvent('keydown', { key: 'ArrowRight' });
    expect(h.captureKey(k)).toBe(false);
    document.querySelector('.pl-lcd')!.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true }));
    expect(h.captureKey(k)).toBe(true);
    expect(sent).toContainEqual({ t: 'player-next' });
    expect(h.captureKey(new KeyboardEvent('keyup', { key: 'ArrowRight' }))).toBe(true);
    h.captureKey(new KeyboardEvent('keydown', { key: 'Escape' }));
    expect(focused).toBe(1);
    expect(h.captureKey(k)).toBe(false);
  });

  it('player escondido não pega teclas', () => {
    h.control(snap());
    document.querySelector('.pl-lcd')!.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true }));
    h.control(snap({ visible: false }));
    expect(h.captureKey(new KeyboardEvent('keydown', { key: ' ' }))).toBe(false);
  });
});

describe('ação player na janela', () => {
  it('Ctrl+Shift+M é o atalho player', () => {
    const km = new Keymap(DEFAULT_KEYS);
    expect(km.action(new KeyboardEvent('keydown', { key: 'M', code: 'KeyM', ctrlKey: true, shiftKey: true }))).toBe('player');
    expect(shortcutFor('player')).toBe('player');
  });
  it('menu ≡, paleta e ajuda', () => {
    expect(appMenuItems(DEFAULT_KEYS).some((i) => i !== 'sep' && i.id === 'player' && i.label === 'Player' && i.chord)).toBe(true);
    const items = commandItems({ keys: DEFAULT_KEYS, themes: [], activeTheme: '', profiles: [], activeProfile: '', recents: [] }, 'player');
    expect(items.some((i) => i.id === 'player')).toBe(true);
    const rows = helpSections(DEFAULT_KEYS).flatMap((s) => s.rows);
    expect(rows.some((r) => r.label === 'Mostrar ou esconder o player' && r.keys.length === 1)).toBe(true);
  });
});
