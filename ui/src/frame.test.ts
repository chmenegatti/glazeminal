import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { decodeFrame } from './frame';

const bin = readFileSync(fileURLToPath(new URL('../../internal/bridge/testdata/frame_v5.bin', import.meta.url)));
const buf = bin.buffer.slice(bin.byteOffset, bin.byteOffset + bin.byteLength);

describe('decodeFrame (contrato com internal/bridge, frame v5)', () => {
  const f = decodeFrame(buf);

  it('lê o cabeçalho', () => {
    expect(f.pane).toBe(9);
    expect(f.seq).toBe(7);
    expect([f.cols, f.rows, f.cx, f.cy]).toEqual([3, 2, 1, 0]);
    expect(f.cursor).toEqual({ visible: true, blink: true, style: 2 });
    expect(f.viewport).toBe(5);
    expect(f.sblen).toBe(70000);
    expect(f.reverse).toBe(false);
    expect(f.marks).toBe(true);
  });

  it('lê paleta e título', () => {
    expect(f.palette?.length).toBe(259);
    expect(f.palette?.[1]).toBe(0xcd3131);
    expect(f.palette?.[256]).toBe(0xd4d4d4);
    expect(f.title).toBe('título');
  });

  it('lê linhas, clusters, seleção e células', () => {
    expect(f.lines.length).toBe(1);
    const l = f.lines[0];
    expect(l.y).toBe(1);
    expect([l.mark, l.exit, l.folded]).toEqual([14, 2, 70000]);
    expect(l.clusters.get(1)).toBe('é');
    expect(Array.from(l.selected)).toEqual([0, 1, 0]);
    expect(l.ch[0]).toBe('a'.codePointAt(0));
    expect(l.ch[2]).toBe('c'.codePointAt(0));
    expect(l.fg[2]).toBe(0x01000001);
    expect(l.bg[2]).toBe(0x02010203);
    expect(l.ul[2]).toBe(0x010000c8);
    expect(l.attr[2]).toBe(1 | (3 << 10));
    expect(l.link[2]).toBe(2);
  });
});

describe('versão de protocolo', () => {
  it('recusa frame v1', () => {
    const b = new Uint8Array(40);
    b[0] = 0x46;
    b[1] = 1;
    expect(() => decodeFrame(b.buffer)).toThrow('versão de protocolo 1 não suportada');
  });
});

describe('decodeFrame: seção gráfica (v5)', () => {
  it('decodifica defs e fatias por linha', () => {
    const cols = 1;
    const enc = new TextEncoder().encode('abc');
    const size = 30 + 2 * (10 + 20 * cols) + 2 + (4 + 2 + 3 + 11) + 2 + 2 * 14;
    const b = new ArrayBuffer(size), dv = new DataView(b);
    dv.setUint8(0, 0x46); dv.setUint8(1, 5);
    dv.setUint16(10, cols, true); dv.setUint16(12, 2, true);
    dv.setUint8(19, 16); dv.setUint16(28, 2, true);
    let o = 30;
    for (let y = 0; y < 2; y++) { dv.setUint16(o, y, true); o += 10 + 20 * cols; }
    dv.setUint16(o, 1, true); o += 2;
    dv.setUint32(o, 7, true); dv.setUint16(o + 4, 3, true); new Uint8Array(b, o + 6, 3).set(enc); o += 9;
    dv.setUint16(o, 4, true); dv.setUint16(o + 2, 2, true); dv.setUint8(o + 4, 3); dv.setUint8(o + 5, 5); dv.setInt32(o + 6, -1, true); dv.setUint8(o + 10, 0x21); o += 11;
    dv.setUint16(o, 2, true); o += 2;
    for (let k = 0; k < 2; k++) {
      dv.setUint16(o, k, true); dv.setUint32(o + 2, 7, true); dv.setUint16(o + 6, k, true);
      dv.setUint16(o + 8, 1, true); dv.setUint16(o + 10, 2, true); dv.setUint16(o + 12, 1, true); o += 14;
    }
    const f = decodeFrame(b);
    expect(f.gfxDefs).toEqual([{ id: 7, key: 'abc', cols: 4, rows: 2, offx: 3, offy: 5, z: -1, stretch: true, kind: 2 }]);
    expect(f.lines[0].gfx).toEqual([{ id: 7, row: 0, x: 1, c0: 2, n: 1 }]);
    expect(f.lines[1].gfx).toEqual([{ id: 7, row: 1, x: 1, c0: 2, n: 1 }]);
  });
});
