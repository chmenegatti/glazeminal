import { describe, expect, it } from 'vitest';
import { gutterBars } from './gutter';

describe('gutterBars', () => {
  it('barra só em comando rodando ou terminado', () => {
    expect(gutterBars(Uint8Array.from([3, 4, 0, 2, 1]), new Uint8Array(5))).toEqual([
      { row: 0, kind: 'ok', title: 'Saiu com 0' },
      { row: 3, kind: 'run', title: 'Rodando' },
    ]);
  });
  it('código diferente de zero é erro', () => {
    expect(gutterBars(Uint8Array.from([3]), Uint8Array.from([127]))).toEqual([{ row: 0, kind: 'err', title: 'Saiu com 127' }]);
  });
  it('início de saída junto do prompt não confunde o estado', () => {
    expect(gutterBars(Uint8Array.from([3 | 4, 1 | 4]), Uint8Array.from([0, 0]))).toEqual([{ row: 0, kind: 'ok', title: 'Saiu com 0' }]);
  });
});
