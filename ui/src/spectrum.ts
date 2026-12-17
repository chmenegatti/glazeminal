/** Alturas (0..1) de n barras a partir dos bins de frequência do
 * AnalyserNode (0..255): faixas em escala logarítmica, graves à esquerda. */
export function bars(data: Uint8Array, n: number): number[] {
  const N = data.length;
  const out: number[] = [];
  for (let i = 0; i < n; i++) {
    const lo = Math.min(N - 1, Math.max(0, Math.floor(N ** (i / n)) - 1));
    const hi = Math.min(N, Math.max(lo + 1, Math.floor(N ** ((i + 1) / n)) - 1));
    let sum = 0;
    for (let k = lo; k < hi; k++) sum += data[k];
    out.push(N === 0 ? 0 : sum / (hi - lo) / 255);
  }
  return out;
}
