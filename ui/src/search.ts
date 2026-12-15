// Barra de busca no histórico de um painel. A busca roda no Go; aqui só
// a entrada, os atalhos da barra e o rótulo com o resultado.

export interface SearchResult { count: number; index: number; error?: string }

const DEBOUNCE_MS = 150;

/** Lógica da barra, sem DOM (testável). */
export class SearchController {
  private timer: ReturnType<typeof setTimeout> | undefined;
  private pending: string | null = null;

  constructor(private send: (m: object) => void) {}

  /** texto mudou: busca nova depois de uma pausa */
  input(text: string): void {
    this.pending = text;
    clearTimeout(this.timer);
    this.timer = setTimeout(() => this.flush(), DEBOUNCE_MS);
  }

  private flush(): void {
    clearTimeout(this.timer);
    const t = this.pending;
    this.pending = null;
    if (t === null) return;
    this.send(t === '' ? { t: 'search-clear' } : { t: 'search', text: t, delta: 0 });
  }

  /** fechar a barra: descarta o texto pendente e apaga os destaques */
  dismiss(): void {
    clearTimeout(this.timer);
    this.pending = null;
    this.send({ t: 'search-clear' });
  }

  /** tecla na barra: 'close' fecha, 'keep' foi tratada, 'pass' segue normal */
  key(e: { key: string; shiftKey: boolean }): 'close' | 'keep' | 'pass' {
    if (e.key === 'Escape') {
      this.dismiss();
      return 'close';
    }
    if (e.key === 'Enter') {
      if (this.pending !== null) this.flush(); // busca o que foi digitado antes de andar
      else this.send({ t: 'search', delta: e.shiftKey ? -1 : 1 });
      return 'keep';
    }
    return 'pass';
  }

  label(r: SearchResult): string {
    if (r.error) return r.error;
    return r.count === 0 ? 'sem ocorrências' : `${r.index}/${r.count}`;
  }
}

/** A barra no topo do painel. */
export class SearchBar {
  readonly el: HTMLDivElement;
  private input: HTMLInputElement;
  private info: HTMLSpanElement;
  private ctl: SearchController;

  constructor(host: HTMLElement, send: (m: object) => void, private onClose: () => void) {
    this.ctl = new SearchController(send);
    this.el = document.createElement('div');
    this.el.className = 'searchbar';
    this.input = document.createElement('input');
    this.input.placeholder = 'Buscar (regex)';
    this.input.spellcheck = false;
    this.info = document.createElement('span');
    const x = document.createElement('button');
    x.className = 'searchbar-close';
    x.textContent = '×';
    x.title = 'Fechar busca (Esc)';
    x.addEventListener('click', () => this.dismiss());
    this.el.append(this.input, this.info, x);
    this.el.hidden = true;
    this.el.addEventListener('mousedown', (e) => e.stopPropagation());
    this.input.addEventListener('input', () => this.ctl.input(this.input.value));
    this.input.addEventListener('keydown', (e) => {
      const r = this.ctl.key(e);
      if (r === 'pass') return;
      e.preventDefault();
      e.stopPropagation();
      if (r === 'close') this.close();
    });
    host.appendChild(this.el);
  }

  get isOpen(): boolean { return !this.el.hidden; }

  open(): void {
    this.el.hidden = false;
    this.input.focus();
    this.input.select();
  }

  /** fecha como o Esc: apaga os destaques */
  dismiss(): void {
    this.ctl.dismiss();
    this.close();
  }

  close(): void {
    this.el.hidden = true;
    this.info.textContent = '';
    this.onClose();
  }

  result(r: SearchResult): void {
    this.info.textContent = this.ctl.label(r);
    this.info.classList.toggle('error', Boolean(r.error));
  }
}
