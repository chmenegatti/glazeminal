import { describe, expect, it } from 'vitest';
import { DEFAULT_FONT_FAMILY } from './font';

describe('pilha de fontes padrão', () => {
  const fams = DEFAULT_FONT_FAMILY.split(',').map((f) => f.trim().replace(/"/g, ''));
  it('tem Nerd Fonts antes da fonte genérica, para os ícones da área privada (U+E000–U+F8FF)', () => {
    const nerd = fams.findIndex((f) => /Nerd Font/.test(f));
    expect(nerd).toBeGreaterThan(-1);
    expect(nerd).toBeLessThan(fams.indexOf('DejaVu Sans Mono'));
    expect(fams).toContain('MesloLGS Nerd Font Mono');
    expect(fams).toContain('Symbols Nerd Font Mono');
  });
  it('termina em monospace', () => {
    expect(fams.at(-1)).toBe('monospace');
  });
});
