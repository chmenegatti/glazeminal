import { describe, expect, it } from 'vitest';
import { baselineFor } from './metrics';

describe('baselineFor', () => {
  it('centraliza a fonte na célula', () => {
    expect(baselineFor(20, 14, 4, 2)).toBe(15);
  });
  it('sobe a linha de base para o "_" caber na célula (DejaVu 14px, line-height 1,2)', () => {
    // célula de 17 px, ascent 13, descent 3,3, "_" desce 4 px: centralizado daria 13 e o "_" iria até 17
    const b = baselineFor(17, 13, 3.3, 4);
    expect(b + 4).toBeLessThanOrEqual(16);
  });
});
