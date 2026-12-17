// Visualização rápida de imagens (glz show, Ctrl+clique e hints num caminho
// de imagem): por cima da janela, com as imagens da mesma pasta. O Go serve
// os arquivos em media/<id>/<n>, só os desta visualização.

export interface QuickLookMsg {
  id: string;
  index: number;
  items: { name: string; size: number }[];
}

/** tamanho de arquivo em pt-BR curto: 120 B, 850 KB, 2,3 MB, 1,2 GB */
export function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 ** 2) return `${Math.round(bytes / 1024)} KB`;
  const [v, u] = bytes < 1024 ** 3 ? [bytes / 1024 ** 2, 'MB'] : [bytes / 1024 ** 3, 'GB'];
  return `${v.toFixed(1).replace('.', ',')} ${u}`;
}

export class QuickLookOverlay {
  private el: HTMLDivElement;
  private stage: HTMLDivElement;
  private img: HTMLImageElement;
  private err: HTMLDivElement;
  private info: HTMLSpanElement;
  private pos: HTMLSpanElement;
  private idx: number;
  private dims = '';

  constructor(private msg: QuickLookMsg, private send: (m: object) => void, private onClose: () => void) {
    this.idx = msg.index;
    this.el = document.createElement('div');
    this.el.className = 'quicklook';
    this.el.setAttribute('role', 'dialog');
    this.el.setAttribute('aria-label', 'Visualização rápida');
    this.el.addEventListener('mousedown', (e) => {
      e.preventDefault(); // o foco fica no terminal, que recebe as teclas da visualização
      if (e.target === this.el || e.target === this.stage) this.onClose();
    });
    this.stage = document.createElement('div');
    this.stage.className = 'ql-stage';
    this.img = document.createElement('img');
    this.img.alt = '';
    this.img.draggable = false;
    this.img.addEventListener('load', () => {
      this.dims = `${this.img.naturalWidth}×${this.img.naturalHeight}`;
      this.renderInfo();
    });
    this.img.addEventListener('error', () => {
      const e1 = document.createElement('p');
      e1.textContent = 'Não foi possível mostrar esta imagem.';
      const e2 = document.createElement('p');
      e2.textContent = 'O abre no visualizador do sistema';
      this.err.replaceChildren(e1, e2);
      this.img.hidden = true;
    });
    this.err = document.createElement('div');
    this.err.className = 'ql-error';
    this.stage.append(this.img, this.err);

    const bar = document.createElement('div');
    bar.className = 'ql-bar';
    const line = document.createElement('div');
    line.className = 'ql-line';
    this.info = document.createElement('span');
    this.pos = document.createElement('span');
    this.pos.className = 'ql-pos';
    line.append(this.info, this.pos);
    const help = document.createElement('div');
    help.className = 'ql-help';
    help.textContent = '← →  outras da pasta · Espaço  tamanho real · O  abrir no visualizador · Esc  fecha';
    bar.append(line, help);

    this.el.append(this.stage, bar);
    document.body.appendChild(this.el);
    this.show();
  }

  /** tecla com a visualização aberta; consome todas (nada vai ao terminal) */
  key(e: KeyboardEvent): boolean {
    const last = this.msg.items.length - 1;
    switch (e.key) {
      case 'ArrowRight': this.go(Math.min(last, this.idx + 1)); break;
      case 'ArrowLeft': this.go(Math.max(0, this.idx - 1)); break;
      case 'Home': this.go(0); break;
      case 'End': this.go(last); break;
      case ' ': this.el.classList.toggle('actual'); break;
      case 'o': case 'O':
        this.send({ t: 'quicklook-open', text: this.msg.id, n: this.idx });
        this.onClose();
        break;
      case 'Escape': this.onClose(); break;
    }
    return true;
  }

  /** tira da tela e avisa o Go (as URLs desta visualização deixam de valer) */
  destroy(): void {
    this.el.remove();
    this.send({ t: 'quicklook-close', text: this.msg.id });
  }

  private go(i: number): void {
    if (i === this.idx) return;
    this.idx = i;
    this.show();
  }

  private show(): void {
    this.el.classList.remove('actual');
    this.err.replaceChildren();
    this.img.hidden = false;
    this.dims = '';
    this.img.src = this.url(this.idx);
    if (this.idx + 1 < this.msg.items.length) new Image().src = this.url(this.idx + 1); // pré-carrega
    this.renderInfo();
  }

  private renderInfo(): void {
    const it = this.msg.items[this.idx];
    this.info.textContent = [it.name, this.dims, formatSize(it.size)].filter(Boolean).join(' · ');
    this.pos.textContent = `${this.idx + 1} de ${this.msg.items.length}`;
  }

  private url(n: number): string { return `media/${encodeURIComponent(this.msg.id)}/${n}`; }
}
