// Decodificador do frame binário v3 (ver internal/bridge/protocol.go).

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
}

export const PROTOCOL_VERSION = 4;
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
  return f;
}
