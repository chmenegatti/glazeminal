// Geometria do layout que vem do Go ({t:"layout"}): retângulos dos painéis
// e dos divisores, em pixels CSS.

export interface NodeSnap { pane?: number; dir: 0 | 1; ratio?: number; a?: NodeSnap; b?: NodeSnap }
export interface TabSnap { id: number; root: NodeSnap; focus: number; zoomed: boolean; sync: boolean }
export interface LayoutSnap { tabs: TabSnap[]; active: number }
export interface Rect { x: number; y: number; w: number; h: number }
/** divisor do split entre pane (1ª folha de A) e other (1ª folha de B) */
export interface Divider { pane: number; other: number; dir: 0 | 1; rect: Rect; area: Rect }

export const DIVIDER_PX = 4;

function firstLeaf(n: NodeSnap): number {
  while (n.a) n = n.a;
  return n.pane ?? 0;
}

/** divide a área de um split em A, divisor e B */
function cut(n: NodeSnap, r: Rect): [Rect, Rect, Rect] {
  const ratio = n.ratio ?? 0.5;
  if (n.dir === 0) {
    const aw = Math.round((r.w - DIVIDER_PX) * ratio);
    return [
      { x: r.x, y: r.y, w: aw, h: r.h },
      { x: r.x + aw, y: r.y, w: DIVIDER_PX, h: r.h },
      { x: r.x + aw + DIVIDER_PX, y: r.y, w: r.w - aw - DIVIDER_PX, h: r.h },
    ];
  }
  const ah = Math.round((r.h - DIVIDER_PX) * ratio);
  return [
    { x: r.x, y: r.y, w: r.w, h: ah },
    { x: r.x, y: r.y + ah, w: r.w, h: DIVIDER_PX },
    { x: r.x, y: r.y + ah + DIVIDER_PX, w: r.w, h: r.h - ah - DIVIDER_PX },
  ];
}

export function paneRects(root: NodeSnap, area: Rect, zoomed?: number): Map<number, Rect> {
  const out = new Map<number, Rect>();
  if (zoomed) {
    out.set(zoomed, { ...area });
    return out;
  }
  const walk = (n: NodeSnap, r: Rect) => {
    if (!n.a || !n.b) { out.set(n.pane ?? 0, r); return; }
    const [a, , b] = cut(n, r);
    walk(n.a, a);
    walk(n.b, b);
  };
  walk(root, area);
  return out;
}

export function dividers(root: NodeSnap, area: Rect): Divider[] {
  const out: Divider[] = [];
  const walk = (n: NodeSnap, r: Rect) => {
    if (!n.a || !n.b) return;
    const [a, d, b] = cut(n, r);
    out.push({ pane: firstLeaf(n.a), other: firstLeaf(n.b), dir: n.dir, rect: d, area: r });
    walk(n.a, a);
    walk(n.b, b);
  };
  walk(root, area);
  return out;
}

/** margem à esquerda de cada painel para as barras de status dos comandos */
export const GUTTER = 4;

export function gridOf(r: Rect, cell: { w: number; h: number }): { cols: number; rows: number } {
  return {
    cols: Math.max(2, Math.floor((r.w - GUTTER) / cell.w)),
    rows: Math.max(1, Math.floor(r.h / cell.h)),
  };
}

/** ratio de um divisor arrastado até o ponto (x, y) dentro da área do split */
export function ratioAt(d: Divider, x: number, y: number): number {
  const r = d.dir === 0 ? (x - d.area.x) / (d.area.w - DIVIDER_PX) : (y - d.area.y) / (d.area.h - DIVIDER_PX);
  return Math.min(0.9, Math.max(0.1, r));
}

/** painéis da árvore, da esquerda/cima para a direita/baixo */
export function leavesOf(n: NodeSnap): number[] {
  if (n.a && n.b) return [...leavesOf(n.a), ...leavesOf(n.b)];
  return n.pane ? [n.pane] : [];
}
