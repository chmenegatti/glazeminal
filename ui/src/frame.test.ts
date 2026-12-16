import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { decodeFrame } from './frame';

const bin = readFileSync(fileURLToPath(new URL('../../internal/bridge/testdata/frame_v4.bin', import.meta.url)));
const buf = bin.buffer.slice(bin.byteOffset, bin.byteOffset + bin.byteLength);

describe('decodeFrame (contrato com internal/bridge, frame v3)', () => {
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
