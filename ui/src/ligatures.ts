// Ligaduras: o renderer desenha sequências de células vizinhas com o mesmo
// estilo como um texto só, para a fonte formar ->, =>, != etc.

export interface RunCell { style: string; ch: string; wide: boolean }

const visibleASCII = (ch: string) => ch.length === 1 && ch >= '!' && ch <= '~';

/** Trechos [início, fim) de 2+ células vizinhas com o mesmo estilo, ASCII
 * visível e não largas; cada coluna de breakAt começa um trecho novo
 * (cursor, borda da seleção). */
export function runs(cells: RunCell[], breakAt: Set<number>): [start: number, end: number][] {
  const out: [number, number][] = [];
  let start = -1;
  const close = (end: number) => {
    if (start >= 0 && end - start >= 2) out.push([start, end]);
    start = -1;
  };
  for (let x = 0; x < cells.length; x++) {
    const c = cells[x];
    if (c.wide || !visibleASCII(c.ch)) { close(x); continue; }
    if (start >= 0 && (breakAt.has(x) || c.style !== cells[start].style)) close(x);
    if (start < 0) start = x;
  }
  close(cells.length);
  return out;
}
