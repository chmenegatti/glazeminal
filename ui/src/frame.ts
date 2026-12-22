// Decodificador do frame binário v5 (ver internal/bridge/protocol.go).

/** fatia de imagem numa linha: linha `row` da posição `id`, a partir da coluna `x`, colunas c0..c0+n-1 da imagem */
export interface GfxRef { id: number; row: number; x: number; c0: number; n: number }
/** posição de imagem: chave na rota gfx, tamanho em células, deslocamento em px e camada */
export interface GfxDef { id: number; key: string; cols: number; rows: number; offx: number; offy: number; z: number; stretch: boolean; kind: number }

export interface FrameLine {
  y: number;
  ch: Uint32Array;
  fg: Uint32Array;
  bg: Uint32Array;
  ul: Uint32Array;
  attr: Uint16Array;
  link: Uint16Array;
  selected: Uint8Array;
  clusters: Map<number, string>;
  /** bits 0-1: estado do comando no prompt (0 nenhum, 1 sem comando, 2 rodando, 3 terminou); bit 2: início da saída; bit 3: há linhas recolhidas logo abaixo */
  mark: number;
  /** código de saída (com estado 3) */
  exit: number;
  /** linhas recolhidas logo abaixo desta (bit 3 de mark) */
  folded: number;
  /** fatias de imagem (ausente = nenhuma) */
  gfx?: GfxRef[];
}

export interface DecodedFrame {
  pane: number;
  seq: number;
  cols: number;
  rows: number;
  cx: number;
  cy: number;
  cursor: { visible: boolean; blink: boolean; style: 0 | 1 | 2 };
  reverse: boolean;
  /** a shell integration já mandou marcas neste painel */
  marks: boolean;
  viewport: number;
  sblen: number;
  palette?: Uint32Array;
  title?: string;
  lines: FrameLine[];
  /** posições de imagem novas */
  gfxDefs?: GfxDef[];
}

export const PROTOCOL_VERSION = 5;
const HEADER = 30;
const CELL = 20;
const PALETTE = 259;
const utf8 = new TextDecoder();

export function decodeFrame(buf: ArrayBuffer): DecodedFrame {
  const dv = new DataView(buf);
  if (dv.getUint8(0) !== 0x46) throw new Error('não é um frame');
  const ver = dv.getUint8(1);
  if (ver !== PROTOCOL_VERSION) throw new Error(`versão de protocolo ${ver} não suportada`);
  const cols = dv.getUint16(10, true);
  const curByte = dv.getUint8(18);
  const flags = dv.getUint8(19);
  const f: DecodedFrame = {
    pane: dv.getUint32(2, true),
    seq: dv.getUint32(6, true),
    cols,
    rows: dv.getUint16(12, true),
    cx: dv.getUint16(14, true),
    cy: dv.getUint16(16, true),
    cursor: { visible: (curByte & 1) !== 0, blink: (curByte & 2) !== 0, style: ((curByte >> 2) & 3) as 0 | 1 | 2 },
    reverse: (flags & 4) !== 0,
    marks: (flags & 8) !== 0,
    viewport: dv.getUint32(20, true),
    sblen: dv.getUint32(24, true),
    lines: [],
  };
  const nrows = dv.getUint16(28, true);
  let o = HEADER;
  if (flags & 1) {
    f.palette = new Uint32Array(PALETTE);
    for (let i = 0; i < PALETTE; i++, o += 4) f.palette[i] = dv.getUint32(o, true);
  }
  if (flags & 2) {
    const n = dv.getUint16(o, true);
    f.title = utf8.decode(new Uint8Array(buf, o + 2, n));
    o += 2 + n;
  }
  for (let r = 0; r < nrows; r++) {
    const y = dv.getUint16(o, true);
    const ncl = dv.getUint16(o + 2, true);
    const mark = dv.getUint8(o + 4);
    const exit = dv.getUint8(o + 5);
    const folded = dv.getUint32(o + 6, true);
    o += 10;
    const clusters = new Map<number, string>();
    for (let k = 0; k < ncl; k++) {
      const x = dv.getUint16(o, true);
      const n = dv.getUint16(o + 2, true);
      clusters.set(x, utf8.decode(new Uint8Array(buf, o + 4, n)));
      o += 4 + n;
    }
    const line: FrameLine = {
      y,
      ch: new Uint32Array(cols),
      fg: new Uint32Array(cols),
      bg: new Uint32Array(cols),
      ul: new Uint32Array(cols),
      attr: new Uint16Array(cols),
      link: new Uint16Array(cols),
      selected: new Uint8Array(cols),
      clusters,
      mark,
      exit,
      folded,
    };
    for (let x = 0; x < cols; x++, o += CELL) {
      const ch = dv.getUint32(o, true);
      line.ch[x] = ch & 0x7fffffff;
      line.selected[x] = ch >>> 31;
      line.fg[x] = dv.getUint32(o + 4, true);
      line.bg[x] = dv.getUint32(o + 8, true);
      line.ul[x] = dv.getUint32(o + 12, true);
      line.attr[x] = dv.getUint16(o + 16, true);
      line.link[x] = dv.getUint16(o + 18, true);
    }
    f.lines.push(line);
  }
  if (flags & 16) o = decodeGfx(dv, buf, o, f);
  return f;
}

function decodeGfx(dv: DataView, buf: ArrayBuffer, o: number, f: DecodedFrame): number {
  const ndefs = dv.getUint16(o, true);
  o += 2;
  f.gfxDefs = [];
  for (let i = 0; i < ndefs; i++) {
    const id = dv.getUint32(o, true), n = dv.getUint16(o + 4, true);
    const key = utf8.decode(new Uint8Array(buf, o + 6, n));
    o += 6 + n;
    f.gfxDefs.push({ id, key, cols: dv.getUint16(o, true), rows: dv.getUint16(o + 2, true), offx: dv.getUint8(o + 4), offy: dv.getUint8(o + 5), z: dv.getInt32(o + 6, true), stretch: (dv.getUint8(o + 10) & 1) !== 0, kind: dv.getUint8(o + 10) >> 4 });
    o += 11;
  }
  const nrefs = dv.getUint16(o, true);
  o += 2;
  const byY = new Map(f.lines.map((l) => [l.y, l]));
  for (let i = 0; i < nrefs; i++, o += 14) {
    const l = byY.get(dv.getUint16(o, true));
    if (!l) continue;
    (l.gfx ??= []).push({ id: dv.getUint32(o + 2, true), row: dv.getUint16(o + 6, true), x: dv.getUint16(o + 8, true), c0: dv.getUint16(o + 10, true), n: dv.getUint16(o + 12, true) });
  }
  return o;
}
