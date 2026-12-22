// Camada de imagens da saída (iTerm2, Sixel, Kitty): cada fatia de imagem de
// uma linha vira uma faixa (div recortada, altura de uma célula) com o <img>
// inteiro dentro, deslocado para mostrar a linha certa. Fatias moram nas
// linhas do Go, então a camada só espelha as linhas de cada frame.
import type { DecodedFrame, GfxDef, GfxRef } from './frame';
import { MediaLayer, type MediaCtx, type MediaVis } from './medialayer';

export class GfxLayer {
  private front: HTMLElement;
  private back: HTMLElement;
  private defs = new Map<number, GfxDef>();
  private rows = new Map<number, { refs: GfxRef[]; els: HTMLElement[] }>();
  private cw = 0;
  private ch = 0;
  private behind = 0; // faixas na camada de trás

  private media?: MediaLayer; // vídeo, áudio e HTML (um elemento por posição)

  constructor(host: HTMLElement, private url: (key: string) => string, media?: MediaCtx) {
    this.back = document.createElement('div');
    this.back.className = 'gfx-layer gfx-back';
    this.front = document.createElement('div');
    this.front.className = 'gfx-layer gfx-front';
    host.append(this.back, this.front);
    if (media) this.media = new MediaLayer(this.front, media);
  }

  /** camadas para posicionar junto do canvas */
  elements(): [HTMLElement, HTMLElement] { return [this.back, this.front]; }

  apply(f: DecodedFrame): void {
    for (const d of f.gfxDefs ?? []) this.defs.set(d.id, d);
    for (const l of f.lines) this.setRow(l.y, l.gfx ?? []);
    for (const y of [...this.rows.keys()]) if (y >= f.rows) this.setRow(y, []);
    // definição sem faixa sai: o Go a reenvia junto com a linha que a usar
    if (this.defs.size > 0) {
      const used = new Set<number>();
      for (const r of this.rows.values()) for (const g of r.refs) used.add(g.id);
      for (const id of this.defs.keys()) if (!used.has(id)) this.defs.delete(id);
    }
    this.syncMedia();
  }

  /** posições de mídia visíveis → camada de mídia (a 1ª fatia de cada uma) */
  private syncMedia(): void {
    if (!this.media) return;
    const vis = new Map<number, MediaVis>();
    for (const [y, r] of this.rows) for (const g of r.refs) {
      const d = this.defs.get(g.id);
      if (d && d.kind !== 0 && !vis.has(g.id)) vis.set(g.id, { def: d, y, row: g.row });
    }
    this.media.sync(vis, this.cw, this.ch);
  }

  layout(cw: number, ch: number): void {
    if (cw === this.cw && ch === this.ch) return;
    this.cw = cw;
    this.ch = ch;
    for (const [y, r] of [...this.rows]) this.setRow(y, r.refs);
    this.syncMedia();
  }

  hasBehind(): boolean { return this.behind > 0; }

  clear(): void {
    for (const y of [...this.rows.keys()]) this.setRow(y, []);
    this.defs.clear();
    this.media?.clear();
  }

  private setRow(y: number, refs: GfxRef[]): void {
    const old = this.rows.get(y);
    if (old) for (const e of old.els) {
      if (e.parentElement === this.back) this.behind--;
      e.remove();
    }
    if (refs.length === 0) {
      this.rows.delete(y);
      return;
    }
    const els: HTMLElement[] = [];
    for (const r of refs) {
      const d = this.defs.get(r.id);
      if (!d || d.kind !== 0) continue; // mídia: camada de mídia
      els.push(this.strip(y, r, d));
    }
    this.rows.set(y, { refs, els });
  }

  private strip(y: number, r: GfxRef, d: GfxDef): HTMLElement {
    const { cw, ch } = this;
    const s = document.createElement('div');
    s.className = 'gfx-strip';
    Object.assign(s.style, { left: `${r.x * cw}px`, top: `${y * ch}px`, width: `${r.n * cw}px`, height: `${ch}px` });
    const img = document.createElement('img');
    img.alt = '';
    img.draggable = false;
    Object.assign(img.style, {
      // caixa de células menos o deslocamento; sem stretch a imagem cabe
      // nela sem distorcer (células arredondam o tamanho para cima)
      width: `${Math.max(1, d.cols * cw - d.offx)}px`, height: `${Math.max(1, d.rows * ch - d.offy)}px`,
      left: `${-r.c0 * cw + d.offx}px`, top: `${-r.row * ch + d.offy}px`,
      objectFit: d.stretch ? 'fill' : 'contain', objectPosition: 'left top',
    });
    img.addEventListener('error', () => {
      s.classList.add('gfx-gone');
      img.remove();
      if (r.row === 0) s.textContent = 'imagem descartada';
    });
    img.src = this.url(d.key);
    s.append(img);
    if (d.z < 0) {
      this.back.append(s);
      this.behind++;
    } else this.front.append(s);
    return s;
  }
}
