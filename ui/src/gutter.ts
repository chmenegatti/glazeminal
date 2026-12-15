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
