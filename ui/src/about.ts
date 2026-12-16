// Sobre (menu ☰): o que é o Glazeminal, autor, links e a verificação de
// atualizações, que só avisa (nunca baixa nem instala).

export interface UpdateMsg {
  state: 'checking' | 'latest' | 'available' | 'error' | 'dev';
  version?: string;
  url?: string;
  notes?: string;
  error?: string;
  toast?: boolean;
}

export const ABOUT = {
  repo: 'https://github.com/chmenegatti/glazeminal',
  issues: 'https://github.com/chmenegatti/glazeminal/issues',
  author: 'Cesar Menegatti',
};

const DEV_TEXT = 'Versão de desenvolvimento: sem verificação.';

/** linha de estado da verificação no Sobre */
export function statusText(u: UpdateMsg | undefined, version: string): string {
  if (!u) return version ? '' : DEV_TEXT;
  switch (u.state) {
    case 'checking': return 'Verificando…';
    case 'latest': return 'Você está na versão mais recente.';
    case 'available': return `Versão ${u.version ?? ''} disponível`;
    case 'error': return u.error ?? '';
    case 'dev': return DEV_TEXT;
  }
}

/** se o resultado pede o aviso do canto: só versão nova achada ao abrir,
 * e sem cobrir um aviso (erro da config) que está na tela: o menu ☰ já
 * mostra "Sobre · nova versão". */
export function wantsToast(u: UpdateMsg, noticeShown: boolean): boolean {
  return !!u.toast && u.state === 'available' && !noticeShown;
}

/** aviso do canto quando a verificação ao abrir acha versão nova */
export function toastText(u: UpdateMsg): string {
  return `Glazeminal ${u.version ?? ''} disponível — veja em Sobre (menu ☰)`;
}

/** Janela Sobre, no estilo da ajuda: fecha com Esc (pelo Panes) ou
 * clicando fora. */
export class AboutOverlay {
  private el: HTMLDivElement;
  private check: HTMLButtonElement;
  private status: HTMLSpanElement;
  private extra: HTMLDivElement;

  constructor(private version: string, update: UpdateMsg | undefined,
    private send: (m: object) => void, private onClose: () => void) {
    this.el = document.createElement('div');
    this.el.className = 'help-overlay';
    this.el.addEventListener('mousedown', (e) => {
      if (e.target === this.el) { e.preventDefault(); this.onClose(); }
    });
    const box = document.createElement('div');
    box.className = 'help about';
    box.setAttribute('role', 'dialog');
    box.setAttribute('aria-label', 'Sobre o Glazeminal');

    const h = document.createElement('h2');
    h.textContent = 'Glazeminal';
    const v = document.createElement('span');
    v.className = 'about-version';
    v.textContent = version || 'desenvolvimento';
    h.appendChild(v);
    const hint = document.createElement('span');
    hint.className = 'help-close';
    hint.textContent = 'Esc fecha';
    h.appendChild(hint);

    const desc = document.createElement('p');
    desc.className = 'about-desc';
    desc.textContent = 'Terminal para Linux com abas e splits, configurado por clique. '
      + 'Feito em Go, com o desenho num WebView (Glaze).';

    const facts = document.createElement('dl');
    facts.className = 'about-facts';
    const fact = (label: string, value: Node) => {
      const dt = document.createElement('dt');
      dt.textContent = label;
      const dd = document.createElement('dd');
      dd.appendChild(value);
      facts.append(dt, dd);
    };
    fact('Autor', document.createTextNode(ABOUT.author));
    fact('Código', this.link(ABOUT.repo));
    fact('Problemas', this.link(ABOUT.issues));

    const row = document.createElement('div');
    row.className = 'about-update';
    this.check = this.button('Verificar atualizações', () => this.send({ t: 'update-check' }));
    this.status = document.createElement('span');
    this.status.className = 'about-status';
    row.append(this.check, this.status);
    this.extra = document.createElement('div');
    this.extra.className = 'about-extra';

    box.append(h, desc, facts, row, this.extra);
    this.el.appendChild(box);
    document.body.appendChild(this.el);
    this.setUpdate(update);
  }

  /** resultado novo da verificação (ou undefined: nenhum ainda) */
  setUpdate(u: UpdateMsg | undefined): void {
    this.check.disabled = u?.state === 'checking';
    this.status.textContent = statusText(u, this.version);
    this.extra.replaceChildren();
    if (u?.state !== 'available') return;
    if (u.notes) {
      const notes = document.createElement('pre');
      notes.className = 'about-notes';
      notes.textContent = u.notes;
      this.extra.appendChild(notes);
    }
    if (u.url) {
      const url = u.url;
      this.extra.appendChild(this.button('Ver release', () => this.send({ t: 'open', text: url, kind: 'url' })));
    }
  }

  destroy(): void { this.el.remove(); }

  private link(url: string): HTMLAnchorElement {
    const a = document.createElement('a');
    a.href = url;
    a.textContent = url.replace(/^https:\/\//, '');
    a.addEventListener('mousedown', (e) => e.preventDefault()); // foco fica no terminal (Esc)
    a.addEventListener('click', (e) => { e.preventDefault(); this.send({ t: 'open', text: url, kind: 'url' }); });
    return a;
  }

  private button(label: string, run: () => void): HTMLButtonElement {
    const b = document.createElement('button');
    b.type = 'button';
    b.textContent = label;
    b.addEventListener('mousedown', (e) => e.preventDefault()); // foco fica no terminal (Esc)
    b.addEventListener('click', run);
    return b;
  }
}
