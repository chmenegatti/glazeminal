// Paleta padrão (igual a screen.DefaultPalette): 256 cores + fg, bg, cursor.
export function defaultPalette(): Uint32Array {
  const p = new Uint32Array(259);
  const base = [0x000000, 0xcd3131, 0x0dbc79, 0xe5e510, 0x2472c8, 0xbc3fbc, 0x11a8cd, 0xe5e5e5,
    0x666666, 0xf14c4c, 0x23d18b, 0xf5f543, 0x3b8eea, 0xd670d6, 0x29b8db, 0xffffff];
  base.forEach((c, i) => (p[i] = c));
  const lv = [0, 95, 135, 175, 215, 255];
  let i = 16;
  for (let r = 0; r < 6; r++) for (let g = 0; g < 6; g++) for (let b = 0; b < 6; b++) p[i++] = (lv[r] << 16) | (lv[g] << 8) | lv[b];
  for (let k = 0; k < 24; k++) { const v = 8 + k * 10; p[232 + k] = (v << 16) | (v << 8) | v; }
  p[256] = 0xd4d4d4; p[257] = 0x1e1e1e; p[258] = 0xd4d4d4;
  return p;
}
