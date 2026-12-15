import { describe, expect, it } from 'vitest';
import { addChord, conflictOf, filterKeyRows, keyGroups, removeChord, reservedForTerminal, restoreAll, type KeyState } from './keyseditor';
import { DEFAULT_KEYS } from './keys';

const state = (over: Record<string, string[]> = {}, inFile: string[] = []): KeyState[] =>
  Object.keys(DEFAULT_KEYS).sort().map((action) => ({
    action, keys: over[action] ?? DEFAULT_KEYS[action], default: DEFAULT_KEYS[action], inFile: inFile.includes(action),
  }));

describe('keyGroups', () => {
  it('segue a ajuda e cobre as 26 ações', () => {
    const g = keyGroups(state());
    expect(g[0].title).toBe('Abas e painéis');
    expect(g[0].rows[0]).toMatchObject({ action: 'new_tab', label: 'Nova aba' });
    const rows = g.flatMap((x) => x.rows);
    expect(rows).toHaveLength(26);
    expect(rows.every((r) => typeof r.action === 'string')).toBe(true);
    expect(g.every((x) => x.rows.length > 0)).toBe(true);
  });
  it('paleta de comandos fica no grupo Ajuda', () => {
    const g = keyGroups(state());
    expect(g.find((x) => x.rows.some((r) => r.action === 'command_palette'))?.title).toBe('Ajuda');
  });
  it('ação fora da ajuda vai em Outras', () => {
    const g = keyGroups([...state(), { action: 'nova_coisa', keys: [], default: [], inFile: false }]);
    expect(g.at(-1)).toMatchObject({ title: 'Outras', rows: [{ action: 'nova_coisa', label: 'nova_coisa' }] });
  });
});

describe('filterKeyRows', () => {
  const g = keyGroups(state());
  const actions = (q: string) => filterKeyRows(g, q).flatMap((x) => x.rows.map((r) => r.action));
  it('acha por rótulo, tecla crua e formatada', () => {
    expect(actions('buscar')).toContain('search');
    expect(actions('ctrl+shift+f')).toEqual(['search']);
    expect(actions('Ctrl+Shift+F')).toEqual(['search']);
    expect(actions('zzz')).toEqual([]);
  });
});

describe('conflictOf', () => {
  it('acha o dono da tecla', () => {
    const s = state();
    expect(conflictOf(s, 'ctrl+shift+f', 'zoom')).toBe('search');
    expect(conflictOf(s, 'ctrl+shift+f', 'search')).toBeNull();
    expect(conflictOf(s, 'f9', 'zoom')).toBeNull();
  });
});

describe('reservedForTerminal', () => {
  it.each([
    ['c', true], ['shift+a', true], ['ctrl+c', true], ['ctrl+minus', true], ['ctrl+space', true],
    ['f5', false], ['ctrl+shift+c', false], ['alt+x', false], ['ctrl+alt+c', false], ['ctrl+f5', false],
  ])('%s → %s', (c, want) => expect(reservedForTerminal(c)).toBe(want));
});

describe('mudanças', () => {
  const s = state();
  it('addChord', () => {
    expect(addChord(s, 'zoom', 'ctrl+shift+f')).toEqual({ zoom: ['ctrl+shift+x', 'ctrl+shift+f'], search: [] });
    expect(addChord(s, 'zoom', 'f9')).toEqual({ zoom: ['ctrl+shift+x', 'f9'] });
    expect(addChord(s, 'zoom', 'ctrl+shift+x')).toEqual({ zoom: ['ctrl+shift+x'] });
  });
  it('removeChord', () => {
    expect(removeChord(s, 'split_right', 'ctrl+alt+r')).toEqual({ split_right: ['ctrl+shift+e'] });
  });
  it('restoreAll', () => {
    expect(restoreAll(state({ zoom: ['f11'] }, ['zoom']))).toEqual({ zoom: null });
    expect(restoreAll(s)).toEqual({});
  });
});
