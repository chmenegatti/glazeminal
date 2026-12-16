import { describe, expect, it } from 'vitest';
import { foldChips, foldLabel, foldStateAt, gutterBars } from './gutter';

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

describe('recolher', () => {
  it('rótulo do aviso', () => {
    expect(foldLabel(1)).toBe('▸ 1 linha');
    expect(foldLabel(3)).toBe('▸ 3 linhas');
    expect(foldLabel(12345)).toBe('▸ 12.345 linhas');
  });
  it('aviso nas linhas com recolhidas abaixo', () => {
    expect(foldChips(Uint32Array.from([0, 3, 0]))).toEqual([{ row: 1, text: '▸ 3 linhas' }]);
  });
  it('estado do menu sobe até o prompt', () => {
    expect(foldStateAt(Uint8Array.from([3, 4, 4, 1]), 2)).toBe('collapse');
    expect(foldStateAt(Uint8Array.from([3 | 8, 1]), 0)).toBe('expand');
    expect(foldStateAt(Uint8Array.from([3 | 8, 1]), 1)).toBeUndefined(); // outro prompt, sem comando
    expect(foldStateAt(Uint8Array.from([2, 4]), 1)).toBeUndefined(); // rodando
    expect(foldStateAt(Uint8Array.from([0, 0]), 1)).toBe('collapse'); // prompt acima da visão: o Go decide
  });
  it('comando de várias linhas: recolhido marcado na última', () => {
    expect(foldStateAt(Uint8Array.from([3, 8, 1]), 1)).toBe('expand');
    expect(foldStateAt(Uint8Array.from([3, 8, 1]), 0)).toBe('expand'); // clique na 1ª linha do prompt
  });
});
