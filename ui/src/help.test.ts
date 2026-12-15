import { describe, expect, it } from 'vitest';
import { appVersion, formatChord, helpSections } from './help';
import { DEFAULT_KEYS } from './keys';

describe('formatChord', () => {
  it('period vira ponto', () => {
    expect(formatChord('ctrl+shift+period')).toBe('Ctrl+Shift+.');
  });
  it('escreve como no teclado', () => {
    expect(formatChord('ctrl+shift+t')).toBe('Ctrl+Shift+T');
    expect(formatChord('alt+left')).toBe('Alt+←');
    expect(formatChord('ctrl+shift+up')).toBe('Ctrl+Shift+↑');
    expect(formatChord('ctrl+pagedown')).toBe('Ctrl+PageDown');
    expect(formatChord('ctrl+equal')).toBe('Ctrl+=');
    expect(formatChord('ctrl+minus')).toBe('Ctrl+-');
    expect(formatChord('ctrl+plus')).toBe('Ctrl++');
    expect(formatChord('f1')).toBe('F1');
    expect(formatChord('meta+space')).toBe('Super+Espaço');
  });
});

describe('helpSections', () => {
  const keysOf = (secs: ReturnType<typeof helpSections>, label: string) =>
    secs.flatMap((s) => s.rows).find((r) => r.label === label)?.keys;

  it('toda ação configurável aparece', () => {
    const shown = helpSections(DEFAULT_KEYS).flatMap((s) => s.rows).map((r) => r.action).filter(Boolean);
    expect([...shown].sort()).toEqual(Object.keys(DEFAULT_KEYS).sort());
  });

  it('usa os atalhos da config, não os padrões', () => {
    const secs = helpSections({ ...DEFAULT_KEYS, zoom: ['ctrl+z'], sync: [] });
    expect(keysOf(secs, 'Maximizar ou restaurar o painel')).toEqual(['Ctrl+Z']);
    expect(keysOf(secs, 'Sincronizar a digitação nos painéis da aba')).toEqual([]);
  });

  it('inclui o que não é configurável (mouse, busca, hints)', () => {
    const secs = helpSections(DEFAULT_KEYS);
    expect(keysOf(secs, 'Rolar o histórico uma página')).toEqual(['Shift+PageUp', 'Shift+PageDown']);
    expect(keysOf(secs, 'Abrir link')).toEqual(['Ctrl+clique']);
  });
});

describe('versão na ajuda', () => {
  it('appVersion lê o parâmetro v', () => {
    expect(appVersion('?perf=1&v=0.1.0-rc.1')).toBe('0.1.0-rc.1');
    expect(appVersion('')).toBe('');
  });
});
