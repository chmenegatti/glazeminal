// Hints: rótulos de teclado sobre URLs, caminhos, hashes e IPs que o Go
// achou na tela. Letra abre, Shift+letra copia, Esc cancela.

export interface Hint { row: number; col: number; len: number; text: string; kind: string; label: string }

/** Escolha do rótulo pelo teclado, sem DOM (testável). */
export class HintPicker {
  typed = '';
  private copy = false;

  constructor(private hints: Hint[], private act: (h: Hint, copy: boolean) => void) {}

  /** 'wait' = falta letra; 'done' = acabou (agiu ou cancelou) */
  key(e: { key: string; shiftKey: boolean }): 'wait' | 'done' {
    if (['Shift', 'Control', 'Alt', 'Meta', 'CapsLock'].includes(e.key)) return 'wait';
    if (e.key.length !== 1) return 'done'; // Esc, Enter, setas: cancela
    this.copy ||= e.shiftKey;
    this.typed += e.key.toLowerCase();
    const hit = this.hints.find((h) => h.label === this.typed);
    if (hit) {
      this.act(hit, this.copy);
      return 'done';
    }
    return this.hints.some((h) => h.label.startsWith(this.typed)) ? 'wait' : 'done';
  }

  /** rótulos que ainda casam com o que foi digitado */
  matching(): Hint[] { return this.hints.filter((h) => h.label.startsWith(this.typed)); }
}

/** Os rótulos desenhados por cima do canvas do painel. */
export class HintOverlay {
  readonly picker: HintPicker;
  private layer: HTMLDivElement;

  constructor(host: HTMLElement, canvas: HTMLCanvasElement, cell: { w: number; h: number },
    hints: Hint[], act: (h: Hint, copy: boolean) => void) {
    this.picker = new HintPicker(hints, act);
    this.layer = document.createElement('div');
    this.layer.className = 'hints';
    this.layer.style.left = `${canvas.offsetLeft}px`;
    this.layer.style.top = `${canvas.offsetTop}px`;
    for (const h of hints) {
      const mark = document.createElement('div');
      mark.className = 'hint-target';
      Object.assign(mark.style, {
        left: `${h.col * cell.w}px`, top: `${h.row * cell.h}px`,
        width: `${h.len * cell.w}px`, height: `${cell.h}px`,
      });
      const tag = document.createElement('span');
      tag.textContent = h.label;
      tag.dataset.label = h.label;
      mark.appendChild(tag);
      this.layer.appendChild(mark);
    }
    host.appendChild(this.layer);
  }

  key(e: KeyboardEvent): 'wait' | 'done' {
    const r = this.picker.key(e);
    const keep = new Set(this.picker.matching().map((h) => h.label));
    for (const el of this.layer.querySelectorAll<HTMLElement>('.hint-target')) {
      el.hidden = !keep.has(el.firstElementChild?.getAttribute('data-label') ?? '');
    }
    return r;
  }

  destroy(): void { this.layer.remove(); }
}
