// Barras de status dos comandos (shell integration) na margem esquerda do
// painel: uma por linha de prompt cujo comando roda ou terminou.

export interface Bar { row: number; kind: 'ok' | 'err' | 'run'; title: string }

const RUNNING = 2, DONE = 3;

/** barras para as marcas por linha visível (bits 0-1 = estado do comando) */
export function gutterBars(marks: Uint8Array, exits: Uint8Array): Bar[] {
  const out: Bar[] = [];
  for (let row = 0; row < marks.length; row++) {
    const st = marks[row] & 3;
    if (st === RUNNING) out.push({ row, kind: 'run', title: 'Rodando' });
    else if (st === DONE) out.push({ row, kind: exits[row] === 0 ? 'ok' : 'err', title: `Saiu com ${exits[row]}` });
  }
  return out;
}

const FOLDED = 8;

/** aviso de saída recolhida: "▸ 1 linha", "▸ 12.345 linhas" */
export function foldLabel(n: number): string {
  return `▸ ${String(n).replace(/\B(?=(\d{3})+(?!\d))/g, '.')} ${n === 1 ? 'linha' : 'linhas'}`;
}

export interface Chip { row: number; text: string }

/** avisos nas linhas que têm linhas recolhidas logo abaixo */
export function foldChips(folded: Uint32Array): Chip[] {
  const out: Chip[] = [];
  folded.forEach((n, row) => { if (n > 0) out.push({ row, text: foldLabel(n) }); });
  return out;
}

/** Item do menu para a linha clicada: sobe até o prompt mais próximo. Com
 * linha recolhida no caminho, "expand"; prompt de comando terminado,
 * "collapse"; sem prompt na visão, "collapse" (o Go decide e avisa). */
export function foldStateAt(marks: Uint8Array, row: number): 'collapse' | 'expand' | undefined {
  for (let r = Math.min(row, marks.length - 1); r >= 0; r--) {
    if (marks[r] & FOLDED) return 'expand';
    const st = marks[r] & 3;
    if (st === 0) continue;
    // prompt de várias linhas: o recolhido fica marcado na última linha do comando
    for (let d = r + 1; d < marks.length && (marks[d] & 3) === 0; d++) if (marks[d] & FOLDED) return 'expand';
    return st === DONE ? 'collapse' : undefined;
  }
  return 'collapse';
}
