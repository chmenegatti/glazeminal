/** Linha de base da célula: a fonte centralizada na altura da linha, mas
 * subindo o bastante para o "_" (o glifo que mais desce em fontes mono)
 * caber com 1 px de folga; senão ele é cortado no atlas. */
export function baselineFor(cellH: number, ascent: number, descent: number, underscoreDescent: number): number {
  const centered = Math.round((cellH - (ascent + descent)) / 2 + ascent);
  return Math.min(centered, cellH - 1 - Math.ceil(underscoreDescent));
}
