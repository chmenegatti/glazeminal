// Renderer canvas 2D: guarda o modelo da grade, aplica frames na hora e
// desenha as linhas sujas no próximo rAF (ou na hora, com ?desync=1).
import { LRU } from './atlas';
import { runs, type RunCell } from './ligatures';
import type { DecodedFrame } from './frame';
import { baselineFor } from './metrics';
import { defaultPalette } from './palette';
import { mediaSpans, type Span } from './medialinks';

export interface FontSpec {
  family: string;
  sizePx: number;
  lineHeight: number;
  /** desenha sequências como um texto só para a fonte formar ligaduras */
  ligatures?: boolean;
}

const A = {
  bold: 1, dim: 2, italic: 4, blink: 8, inverse: 16, invisible: 32, strike: 64, overline: 128,
  wideHead: 256, wideTail: 512, ulShift: 10, ulMask: 7 << 10,
  match: 1 << 13, matchCurrent: 1 << 14,
};

function mixRGB(a: number, b: number, t: number): number {
  const ch = (s: number) => Math.round(((a >> s) & 255) * (1 - t) + ((b >> s) & 255) * t) << s;
  return (ch(16) | ch(8) | ch(0)) >>> 0;
}

/** cores do destaque da busca: amarelo do tema (40% sobre o fundo) e o
 * amarelo brilhante para a ocorrência atual */
export function matchColors(p: Uint32Array): { match: number; current: number } {
  return { match: mixRGB(p[257], p[3], 0.4), current: p[11] };
}

const hexCache = new Map<number, string>();
function css(rgb: number): string {
  let s = hexCache.get(rgb);
  if (!s) { s = '#' + rgb.toString(16).padStart(6, '0'); hexCache.set(rgb, s); }
  return s;
}

type GlyphCanvas = OffscreenCanvas | HTMLCanvasElement;
interface Glyph { canvas: GlyphCanvas; w: number }

// Chaves do cache de glifos. Um glifo começa pelo próprio texto (nunca
// vazio); um trecho com ligadura começa por \u0000, que texto de célula não
// tem. (Antes o trecho começava por "R\u0000" e a letra R caía nele.)
export function glyphKey(text: string, bold: boolean, italic: boolean, fg: string, wide: boolean): string {
  return `${text}\u0000${bold ? 1 : 0}\u0000${italic ? 1 : 0}\u0000${fg}\u0000${wide ? 1 : 0}`;
}

export function runKey(text: string, bold: boolean, italic: boolean, fg: string, cells: number): string {
  return `\u0000${text}\u0000${bold ? 1 : 0}\u0000${italic ? 1 : 0}\u0000${fg}\u0000${cells}`;
}

export const isRunKey = (key: string): boolean => key.startsWith('\u0000');

export function parseRunKey(key: string): { text: string; bold: boolean; italic: boolean; fg: string; cells: number } {
  const [, text, b, it, fg, n] = key.split('\u0000');
  return { text, bold: b === '1', italic: it === '1', fg, cells: Number(n) };
}

function newCanvas(w: number, h: number): GlyphCanvas {
  if (typeof OffscreenCanvas !== 'undefined') return new OffscreenCanvas(w, h);
  const c = document.createElement('canvas');
  c.width = w;
  c.height = h;
  return c;
}

export class Renderer {
  private ctx: CanvasRenderingContext2D;
  private dpr = 1;
  private cw = 8;
  private ch = 16;
  private baseline = 12;
  cols = 0;
  rows = 0;
  private gch = new Uint32Array(0);
  private gfg = new Uint32Array(0);
  private gbg = new Uint32Array(0);
  private gul = new Uint32Array(0);
  private gattr = new Uint16Array(0);
  private gsel = new Uint8Array(0);
  private glink = new Uint16Array(0);
  private hoverLink = 0;
  private hoverSpan: { row: number; start: number; end: number } | null = null; // URL solta sob o mouse
  private media = true; // nomes de imagem/vídeo sublinhados (desligado na tela alternativa)
  private rowMedia: Span[] = []; // os da linha sendo desenhada
  private plinks: { row: number; col: number; len: number }[] = []; // trechos de plugins (Go)
  private clusters = new Map<number, string>();
  private palette = defaultPalette();
  private matchCol = matchColors(this.palette);
  private reverse = false;
  /** imagens atrás do texto (Kitty z<0): fundo padrão fica transparente */
  transparentDefault = false;
  private cur = { x: 0, y: 0, visible: true, blink: true, style: 0 as 0 | 1 | 2 };
  private blinkOn = true;
  private blinkTimer = 0;
  focused = true;
  /** fundo da seleção (do tema) */
  selectionBG = 0x264f78;
  private dirty = new Set<number>();
  private pending = 0;
  private rafQueued = false;
  private glyphs: LRU<Glyph>;
  /** chamado após desenhar, com o número de frames aplicados (para o ack) */
  onDrawn?: (n: number) => void;
  /** chamado quando o cursor muda de lugar (posiciona o textarea do IME) */
  onCursor?: () => void;
  /** chamado quando as marcas de bloco (ou as cores delas) mudam */
  onMarks?: () => void;
  /** estado do comando por linha visível (bits 0-1) e início da saída (bit 2) */
  marks = new Uint8Array(0);
  /** código de saída por linha visível */
  exits = new Uint8Array(0);
  /** linhas recolhidas logo abaixo, por linha visível */
  folded = new Uint32Array(0);
  /** a shell integration já mandou marcas neste painel */
  blocks = false;
  viewport = 0;
  sblen = 0;

  constructor(private canvas: HTMLCanvasElement, private font: FontSpec, private desync = false) {
    const ctx = canvas.getContext('2d', { alpha: false, desynchronized: desync });
    if (!ctx) throw new Error('canvas 2D indisponível');
    this.ctx = ctx;
    this.glyphs = new LRU<Glyph>(4096, (k) => this.rasterize(k));
    this.measure();
    this.watchDPR();
    this.restartBlink();
  }

  setFont(font: FontSpec): void {
    this.font = font;
    this.measure();
    this.glyphs.clear();
    this.resizeCanvas();
    this.markAll();
    this.onMarks?.(); // altura da linha mudou: barras dos blocos no lugar novo
  }

  private fontCSS(bold: boolean, italic: boolean): string {
    return `${italic ? 'italic ' : ''}${bold ? 'bold ' : ''}${this.font.sizePx}px ${this.font.family}`;
  }

  private measure(): void {
    this.dpr = window.devicePixelRatio || 1;
    this.ctx.font = this.fontCSS(false, false);
    const m = this.ctx.measureText('M');
    this.cw = Math.max(1, m.width);
    this.ch = Math.ceil(this.font.sizePx * this.font.lineHeight);
    const ascent = m.fontBoundingBoxAscent ?? this.font.sizePx * 0.8;
    const descent = m.fontBoundingBoxDescent ?? this.font.sizePx * 0.2;
    const us = this.ctx.measureText('_').actualBoundingBoxDescent ?? descent;
    this.baseline = baselineFor(this.ch, ascent, descent, us);
  }

  private watchDPR(): void {
    const mq = window.matchMedia(`(resolution: ${window.devicePixelRatio}dppx)`);
    mq.addEventListener('change', () => {
      this.measure();
      this.glyphs.clear();
      this.resizeCanvas();
      this.markAll();
      this.onMarks?.();
      this.watchDPR();
    }, { once: true });
  }

  cellSize(): { w: number; h: number } {
    return { w: this.cw, h: this.ch };
  }

  gridFor(px: { w: number; h: number }): { cols: number; rows: number } {
    return { cols: Math.max(2, Math.floor(px.w / this.cw)), rows: Math.max(1, Math.floor(px.h / this.ch)) };
  }

  /** posição do cursor em pixels CSS (para posicionar o textarea do IME) */
  cursorPx(): { x: number; y: number; h: number } {
    return { x: this.cur.x * this.cw, y: this.cur.y * this.ch, h: this.ch };
  }

  private alloc(cols: number, rows: number): void {
    this.cols = cols;
    this.rows = rows;
    const n = cols * rows;
    this.gch = new Uint32Array(n).fill(32);
    this.gfg = new Uint32Array(n);
    this.gbg = new Uint32Array(n);
    this.gul = new Uint32Array(n);
    this.gattr = new Uint16Array(n);
    this.gsel = new Uint8Array(n);
    this.glink = new Uint16Array(n);
    this.marks = new Uint8Array(rows);
    this.exits = new Uint8Array(rows);
    this.folded = new Uint32Array(rows);
    this.clusters.clear();
    this.resizeCanvas();
  }

  private resizeCanvas(): void {
    const w = this.canvas.clientWidth, h = this.canvas.clientHeight;
    this.canvas.width = Math.round(w * this.dpr);
    this.canvas.height = Math.round(h * this.dpr);
    this.ctx.setTransform(this.dpr, 0, 0, this.dpr, 0, 0);
    this.ctx.fillStyle = css(this.palette[257]);
    this.ctx.fillRect(0, 0, w, h);
  }

  setSelectionBG(c: number): void {
    if (c === this.selectionBG) return;
    this.selectionBG = c;
    this.markAll();
  }

  /** o canvas mudou de tamanho na página (layout novo, aba que voltou) */
  /** cor da paleta em vigor (0–255 ANSI, 256 fg, 257 bg) em CSS */
  paletteCSS(i: number): string { return css(this.palette[i]); }

  refit(): void {
    this.resizeCanvas();
    this.markAll();
  }

  /** painel fechado: para o pisca */
  destroy(): void {
    clearInterval(this.blinkTimer);
    this.onDrawn = undefined;
    this.onCursor = undefined;
    this.onMarks = undefined;
  }

  markAll(): void {
    for (let y = 0; y < this.rows; y++) this.dirty.add(y);
    this.schedule();
  }

  apply(f: DecodedFrame): void {
    let marksChanged = false;
    if (f.cols !== this.cols || f.rows !== this.rows) {
      marksChanged = true;
      this.alloc(f.cols, f.rows);
      for (let y = 0; y < f.rows; y++) this.dirty.add(y);
    }
    if (f.palette) {
      const bgChanged = f.palette[257] !== this.palette[257];
      this.palette = f.palette;
      this.matchCol = matchColors(f.palette);
      this.glyphs.clear();
      if (bgChanged) this.resizeCanvas(); // repinta a sobra abaixo/à direita do grid
      marksChanged = true; // cores das barras
      for (let y = 0; y < this.rows; y++) this.dirty.add(y);
    }
    if (f.reverse !== this.reverse) {
      this.reverse = f.reverse;
      for (let y = 0; y < this.rows; y++) this.dirty.add(y);
    }
    if (f.lines.length) this.plinks = []; // tela mudou: o Go manda os novos
    for (const l of f.lines) {
      const o = l.y * this.cols;
      this.gch.set(l.ch, o);
      this.gfg.set(l.fg, o);
      this.gbg.set(l.bg, o);
      this.gul.set(l.ul, o);
      this.gattr.set(l.attr, o);
      this.gsel.set(l.selected, o);
      this.glink.set(l.link, o);
      for (let x = 0; x < this.cols; x++) this.clusters.delete(o + x);
      for (const [x, s] of l.clusters) this.clusters.set(o + x, s);
      if (this.marks[l.y] !== l.mark || this.exits[l.y] !== l.exit || this.folded[l.y] !== l.folded) {
        this.marks[l.y] = l.mark;
        this.exits[l.y] = l.exit;
        this.folded[l.y] = l.folded;
        marksChanged = true;
      }
      this.dirty.add(l.y);
    }
    if (f.cx !== this.cur.x || f.cy !== this.cur.y) {
      this.dirty.add(this.cur.y);
      this.dirty.add(f.cy);
      this.restartBlink();
    }
    this.cur = { x: f.cx, y: f.cy, visible: f.cursor.visible, blink: f.cursor.blink, style: f.cursor.style };
    this.onCursor?.();
    this.viewport = f.viewport;
    this.sblen = f.sblen;
    this.blocks = f.marks;
    if (marksChanged) this.onMarks?.();
    this.pending++;
    if (!this.firstApply) this.firstApply = performance.now();
    if (this.desync) this.draw();
    else this.schedule();
  }

  private schedule(): void {
    if (!this.rafQueued) {
      this.rafQueued = true;
      requestAnimationFrame(() => this.draw());
    }
  }

  private restartBlink(): void {
    clearInterval(this.blinkTimer);
    this.blinkOn = true;
    this.blinkTimer = window.setInterval(() => {
      if (!this.cur.blink || !this.focused) return;
      this.blinkOn = !this.blinkOn;
      this.dirty.add(this.cur.y);
      this.schedule();
    }, 530);
  }

  setFocused(f: boolean): void {
    this.focused = f;
    this.blinkOn = true;
    this.dirty.add(this.cur.y);
    this.schedule();
  }

  private color(c: number, isFG: boolean): number {
    const kind = c >>> 24;
    if (kind === 0) return this.palette[isFG !== this.reverse ? 256 : 257];
    if (kind === 1) return this.palette[c & 255];
    return c & 0xffffff;
  }

  /** cor de fundo para pintar; -1 = fundo padrão transparente (imagem atrás do texto) */
  private bgKey(i: number): number {
    if (this.transparentDefault && this.gbg[i] === 0 && !this.reverse && !this.gsel[i] &&
      !(this.gattr[i] & (A.inverse | A.match | A.matchCurrent))) return -1;
    return this.colors(i).bg;
  }

  /** cores efetivas de uma célula, já com inverso e seleção */
  private colors(i: number): { fg: number; bg: number } {
    let fg = this.color(this.gfg[i], true);
    let bg = this.color(this.gbg[i], false);
    if (this.gattr[i] & A.inverse) [fg, bg] = [bg, fg];
    const at = this.gattr[i];
    if (at & A.matchCurrent) [fg, bg] = [this.palette[257], this.matchCol.current];
    else if (at & A.match) bg = this.matchCol.match;
    if (this.gsel[i]) bg = this.selectionBG;
    return { fg, bg };
  }

  private text(i: number): string {
    return this.clusters.get(i) ?? String.fromCodePoint(this.gch[i] || 32);
  }

  private rasterize(key: string): Glyph {
    if (isRunKey(key)) return this.rasterizeRun(key);
    const [text, b, it, fgs, wide] = key.split('\u0000');
    const w = Math.ceil(this.cw * (wide === '1' ? 2 : 1) * this.dpr) + 2;
    const h = Math.ceil(this.ch * this.dpr);
    const c = newCanvas(w, h);
    const g = c.getContext('2d') as CanvasRenderingContext2D;
    g.scale(this.dpr, this.dpr);
    g.font = this.fontCSS(b === '1', it === '1');
    g.fillStyle = fgs;
    g.textBaseline = 'alphabetic';
    g.fillText(text, 0, this.baseline);
    return { canvas: c, w };
  }

  /** trecho de n células como um texto só; w = 0 se a largura não bate
   * com n células (a fonte não é monoespaçada ali): desenha célula a célula */
  private rasterizeRun(key: string): Glyph {
    const { text, bold, italic, fg: fgs, cells } = parseRunKey(key);
    const w = Math.ceil(this.cw * cells * this.dpr) + 2;
    const h = Math.ceil(this.ch * this.dpr);
    const c = newCanvas(w, h);
    const g = c.getContext('2d') as CanvasRenderingContext2D;
    g.font = this.fontCSS(bold, italic);
    if (Math.abs(g.measureText(text).width - cells * this.cw) > 0.5) return { canvas: c, w: 0 };
    g.scale(this.dpr, this.dpr);
    g.fillStyle = fgs;
    g.textBaseline = 'alphabetic';
    g.fillText(text, 0, this.baseline);
    return { canvas: c, w };
  }

  /** trechos com ligadura da linha y: início → fim */
  private ligRuns(y: number): Map<number, number> {
    const base = y * this.cols;
    const cells: RunCell[] = [];
    for (let x = 0; x < this.cols; x++) {
      const i = base + x, a = this.gattr[i];
      const st = a & (A.bold | A.italic | A.dim | A.invisible | A.match | A.matchCurrent);
      cells.push({ style: `${st}|${this.colors(i).fg}|${this.gsel[i]}`, ch: this.text(i), wide: (a & (A.wideHead | A.wideTail)) !== 0 });
    }
    const c = this.cur, brk = new Set<number>();
    if (c.visible && c.y === y) { brk.add(c.x); brk.add(c.x + 1); }
    return new Map(runs(cells, brk));
  }

  /** maior tempo de desenho e maior espera entre um frame chegar e ser desenhado (ms), para ?perf=1 */
  perf = { maxDraw: 0, maxGap: 0, frames: 0 };
  private firstApply = 0;

  private draw(): void {
    this.rafQueued = false;
    const t0 = performance.now();
    if (this.firstApply) this.perf.maxGap = Math.max(this.perf.maxGap, t0 - this.firstApply);
    this.firstApply = 0;
    for (const y of this.dirty) if (y < this.rows) this.drawRow(y);
    this.dirty.clear();
    this.drawCursor();
    if (this.pending && this.onDrawn) {
      const n = this.pending;
      this.pending = 0;
      this.onDrawn(n);
    }
    const t1 = performance.now();
    this.perf.maxDraw = Math.max(this.perf.maxDraw, t1 - t0);
    this.perf.frames++;
  }

  private drawRow(y: number): void {
    const ctx = this.ctx, cw = this.cw, ch = this.ch, py = y * ch, base = y * this.cols;
    // fundos em corridas
    let x = 0;
    while (x < this.cols) {
      const bg = this.bgKey(base + x);
      let e = x + 1;
      while (e < this.cols && this.bgKey(base + e) === bg) e++;
      const rw = (e - x) * cw + (e === this.cols ? cw : 0);
      if (bg < 0) ctx.clearRect(x * cw, py, rw, ch);
      else {
        ctx.fillStyle = css(bg);
        ctx.fillRect(x * cw, py, rw, ch);
      }
      x = e;
    }
    const lig = this.font.ligatures ? this.ligRuns(y) : undefined;
    this.rowMedia = this.mediaSpansOf(y);
    for (x = 0; x < this.cols; x++) {
      const i = base + x, a = this.gattr[i];
      if (a & A.wideTail) continue;
      const end = lig?.get(x);
      if (end !== undefined) {
        const { fg } = this.colors(i);
        let text = '';
        for (let k = x; k < end; k++) text += this.text(base + k);
        const g = this.glyphs.get(runKey(text, (a & A.bold) !== 0, (a & A.italic) !== 0, css(fg), end - x));
        if (g.w > 0) {
          if (!(a & A.invisible)) {
            ctx.globalAlpha = a & A.dim ? 0.5 : 1;
            ctx.drawImage(g.canvas, x * cw, py, g.w / this.dpr, ch);
            ctx.globalAlpha = 1;
          }
          for (let k = x; k < end; k++) this.drawDecorations(base + k, k, py, 1, this.colors(base + k).fg);
          x = end - 1;
          continue;
        }
      }
      const { fg } = this.colors(i);
      const wide = (a & A.wideHead) !== 0;
      const t = this.text(i);
      if (t !== ' ' && !(a & A.invisible)) {
        const key = glyphKey(t, (a & A.bold) !== 0, (a & A.italic) !== 0, css(fg), wide);
        const g = this.glyphs.get(key);
        ctx.globalAlpha = a & A.dim ? 0.5 : 1;
        ctx.drawImage(g.canvas, x * cw, py, g.w / this.dpr, ch);
        ctx.globalAlpha = 1;
      }
      this.drawDecorations(i, x, py, wide ? 2 : 1, fg);
    }
  }

  /** texto da linha como está na tela, uma runa por coluna (ver rowString) */
  rowText(row: number): string {
    if (row < 0 || row >= this.rows) return '';
    const o = row * this.cols;
    const local = new Map<number, string>();
    for (let x = 0; x < this.cols; x++) {
      const c = this.clusters.get(o + x);
      if (c !== undefined) local.set(x, c);
    }
    return rowString(this.gch.subarray(o, o + this.cols), this.gattr.subarray(o, o + this.cols), local);
  }

  /** id do hyperlink OSC 8 da célula (0 = nenhum) */
  linkAt(col: number, row: number): number {
    if (col < 0 || row < 0 || col >= this.cols || row >= this.rows) return 0;
    return this.glink[row * this.cols + col];
  }

  /** sublinha as células do link id (0 = nenhum), com Ctrl sobre ele */
  /** há células selecionadas na tela (o menu de contexto habilita Copiar) */
  hasSelection(): boolean {
    return this.gsel.some((b) => b !== 0);
  }

  setHoverLink(id: number): void {
    if (id === this.hoverLink) return;
    const old = this.hoverLink;
    this.hoverLink = id;
    for (let y = 0; y < this.rows; y++) {
      for (let x = 0; x < this.cols; x++) {
        const l = this.glink[y * this.cols + x];
        if (l !== 0 && (l === old || l === id)) { this.dirty.add(y); break; }
      }
    }
    this.schedule();
  }

  /** sublinha as colunas [start, end) da linha (URL solta sob o mouse; null = nenhuma) */
  setHoverSpan(s: { row: number; start: number; end: number } | null): void {
    const o = this.hoverSpan;
    if (o === s || (o && s && o.row === s.row && o.start === s.start && o.end === s.end)) return;
    if (o) this.dirty.add(o.row);
    if (s) this.dirty.add(s.row);
    this.hoverSpan = s;
    this.schedule();
  }

  /** trechos de links de plugin da tela atual (mensagem plinks) */
  setPluginLinks(links: { row: number; col: number; len: number }[]): void {
    this.plinks = links;
  }

  /** trecho de plugin sob a célula, ou null */
  pluginSpanAt(row: number, col: number): Span | null {
    const l = this.plinks.find((p) => p.row === row && col >= p.col && col < p.col + p.len);
    return l ? { start: l.col, end: l.col + l.len } : null;
  }

  /** liga/desliga o pontilhado dos nomes de imagem e vídeo (e o clique simples) */
  setMediaLinks(on: boolean): void {
    if (on === this.media) return;
    this.media = on;
    for (let y = 0; y < this.rows; y++) this.dirty.add(y);
    this.schedule();
  }

  mediaLinks(): boolean {
    return this.media;
  }

  /** nomes de mídia da linha (vazio com o pontilhado desligado) */
  mediaSpansOf(row: number): Span[] {
    return this.media ? mediaSpans(this.rowText(row)) : [];
  }

  private inMedia(x: number): boolean {
    return this.rowMedia.some((s) => x >= s.start && x < s.end);
  }

  private inHoverSpan(i: number, x: number): boolean {
    const s = this.hoverSpan;
    return s !== null && Math.floor(i / this.cols) === s.row && x >= s.start && x < s.end;
  }

  private drawDecorations(i: number, x: number, py: number, span: number, fg: number): void {
    const a = this.gattr[i], ctx = this.ctx, cw = this.cw, ch = this.ch;
    const x0 = x * cw, w = span * cw;
    const ul = (a & A.ulMask) >> A.ulShift || (this.hoverLink !== 0 && this.glink[i] === this.hoverLink || this.inHoverSpan(i, x) ? 1 : this.inMedia(x) ? 4 : 0);
    if (ul) {
      const c = this.gul[i] ? this.color(this.gul[i], true) : fg;
      ctx.fillStyle = css(c);
      ctx.strokeStyle = css(c);
      const uy = py + Math.min(ch - 2, this.baseline + 2);
      switch (ul) {
        case 1: ctx.fillRect(x0, uy, w, 1); break;
        case 2: ctx.fillRect(x0, uy - 1, w, 1); ctx.fillRect(x0, uy + 1, w, 1); break;
        case 3: {
          ctx.beginPath();
          for (let k = 0; k <= w; k += 1) {
            const yy = uy + Math.sin((k / cw) * Math.PI * 2) * 1.2;
            if (k === 0) ctx.moveTo(x0 + k, yy); else ctx.lineTo(x0 + k, yy);
          }
          ctx.lineWidth = 1;
          ctx.stroke();
          break;
        }
        case 4: for (let k = 0; k < w; k += 2) ctx.fillRect(x0 + k, uy, 1, 1); break;
        case 5: for (let k = 0; k < w; k += 4) ctx.fillRect(x0 + k, uy, 2, 1); break;
      }
    }
    if (a & (A.strike | A.overline)) {
      ctx.fillStyle = css(fg);
      if (a & A.strike) ctx.fillRect(x0, py + Math.round(ch / 2), w, 1);
      if (a & A.overline) ctx.fillRect(x0, py, w, 1);
    }
  }

  private drawCursor(): void {
    const c = this.cur;
    if (!c.visible || c.y >= this.rows || c.x >= this.cols) return;
    if (c.blink && this.focused && !this.blinkOn) return;
    const ctx = this.ctx, cw = this.cw, ch = this.ch;
    const i = c.y * this.cols + c.x;
    const wide = (this.gattr[i] & A.wideHead) !== 0;
    const w = cw * (wide ? 2 : 1), px = c.x * cw, py = c.y * ch;
    const color = css(this.palette[258]);
    if (!this.focused) {
      ctx.strokeStyle = color;
      ctx.lineWidth = 1;
      ctx.strokeRect(px + 0.5, py + 0.5, w - 1, ch - 1);
      return;
    }
    ctx.fillStyle = color;
    if (c.style === 1) { ctx.fillRect(px, py + ch - 2, w, 2); return; }
    if (c.style === 2) { ctx.fillRect(px, py, 2, ch); return; }
    ctx.fillRect(px, py, w, ch);
    const t = this.text(i);
    if (t !== ' ') {
      const a = this.gattr[i];
      const bg = this.colors(i).bg;
      const key = glyphKey(t, (a & A.bold) !== 0, (a & A.italic) !== 0, css(bg), wide);
      const g = this.glyphs.get(key);
      ctx.drawImage(g.canvas, px, py, g.w / this.dpr, ch);
    }
  }
}

/** Uma runa por coluna, como o Go espera em hints.Find: metade direita de
 * caractere largo vira \0, cluster vira o primeiro code point, vazio vira
 * espaço. */
export function rowString(ch: ArrayLike<number>, attr: ArrayLike<number>, clusters: Map<number, string>): string {
  let out = '';
  for (let x = 0; x < ch.length; x++) {
    if (attr[x] & A.wideTail) { out += '\u0000'; continue; }
    const c = clusters.get(x);
    out += c !== undefined ? String.fromCodePoint(c.codePointAt(0)!) : String.fromCodePoint(ch[x] || 32);
  }
  return out;
}
