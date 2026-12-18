// Painel de plugin: o HTML/JS do plugin num iframe isolado (sandbox sem
// allow-same-origin: origem opaca), numa moldura flutuante. O iframe só fala
// por postMessage; este lado confere de quem veio, barra o que não pode
// (paste sem foco, mensagem grande) e repassa ao Go, que confere a permissão.

export interface PanelRef { plugin: string; title: string; url: string; width: number; height: number; x?: number; y?: number }
export interface PanelTheme { bg: string; fg: string; accent: string; font: string; fontSize: number }

const MIN_W = 240, MIN_H = 160;
const MAX_MSG = 1 << 20;

interface Open { name: string; url: string; root: HTMLDivElement; frame: HTMLIFrameElement; data?: unknown; loaded: boolean; wantFocus?: boolean; given?: boolean; hovered?: boolean; userFocus?: boolean }

export class PluginPanels {
  private refs = new Map<string, PanelRef>();
  private panels = new Map<string, Open>();
  private calls = new Map<number, { name: string; id: number }>(); // id do Go → id do painel
  private seq = 0;
  private th?: PanelTheme;

  constructor(
    private send: (m: object) => void,
    private focusedPane: () => number | undefined,
    private focusTerminal: () => void,
    private origin = location.origin,
  ) {
    window.addEventListener('message', (e) => this.onMessage(e));
    // o foco só vale quando veio de você: o terminal o deu (abrir) ou o mouse
    // está no painel; painel que se foca sozinho (timer) devolve o foco
    window.addEventListener('blur', () => setTimeout(() => this.checkFocus(), 0));
    window.addEventListener('focus', () => {
      for (const p of this.panels.values()) { p.given = false; p.userFocus = false; }
    });
  }

  private checkFocus(): void {
    const p = [...this.panels.values()].find((x) => x.frame === document.activeElement);
    if (!p) return;
    p.userFocus = !!(p.given || p.hovered);
    if (!p.userFocus) this.focusTerminal();
  }

  /** painéis dos plugins carregados (mensagem plugins); some ou mudou de token: fecha */
  update(refs: PanelRef[]): void {
    this.refs = new Map(refs.map((r) => [r.plugin, r]));
    for (const p of [...this.panels.values()]) {
      if (this.refs.get(p.name)?.url !== p.url) this.close(p.name);
    }
  }

  /** abre (ou traz para frente) o painel do plugin; data chega no evento open */
  open(name: string, data?: unknown): void {
    const ref = this.refs.get(name);
    if (!ref) return;
    let p = this.panels.get(name);
    if (!p) {
      p = this.create(ref);
      this.panels.set(name, p);
    }
    document.body.appendChild(p.root); // por cima dos outros
    p.data = data;
    if (p.loaded) this.post(p, { event: 'open', data });
    // você abriu o painel para usar: o teclado vai para ele (depois de a
    // paleta, que fecha neste mesmo clique, devolver o foco ao terminal);
    // painel ainda carregando ganha o foco no load (o documento novo nasce
    // sem foco)
    const q = p;
    q.wantFocus = !q.loaded;
    setTimeout(() => this.giveFocus(q), 0);
  }

  /** foco no iframe e, dentro dele, no campo que o glz.js escolher
   * (autofocus não vale em iframe de outra origem) */
  private giveFocus(p: Open): void {
    if (!p.root.isConnected) return;
    p.given = true;
    p.userFocus = true;
    p.frame.focus();
    if (p.loaded) this.post(p, { event: 'focus' });
  }

  /** mensagens do Go; true = era de painel */
  control(c: { t: string; [k: string]: unknown }): boolean {
    switch (c.t) {
      case 'plugin-panel':
        this.open(String(c.name), c.data);
        return true;
      case 'plugin-api-res': {
        const call = this.calls.get(Number(c.id));
        if (!call) return true;
        this.calls.delete(Number(c.id));
        const p = this.panels.get(call.name);
        if (p) this.post(p, c.ok ? { id: call.id, ok: true, value: c.value } : { id: call.id, ok: false, error: c.error });
        return true;
      }
      case 'plugin-storage': {
        const p = this.panels.get(String(c.name));
        if (p) this.post(p, { event: 'storage', data: c.keys });
        return true;
      }
    }
    return false;
  }

  /** cores e fonte do terminal para os painéis */
  theme(t: PanelTheme): void {
    this.th = t;
    for (const p of this.panels.values()) if (p.loaded) this.post(p, { event: 'theme', data: t });
  }

  hasFocus(): boolean {
    const a = document.activeElement;
    return [...this.panels.values()].some((p) => p.frame === a);
  }

  closeAll(): void {
    for (const name of [...this.panels.keys()]) this.close(name);
  }

  private close(name: string): void {
    const p = this.panels.get(name);
    if (!p) return;
    const hadFocus = document.activeElement === p.frame;
    p.root.remove();
    this.panels.delete(name);
    for (const [k, c] of this.calls) if (c.name === name) this.calls.delete(k);
    if (hadFocus) this.focusTerminal();
  }

  private post(p: Open, m: object): void {
    p.frame.contentWindow?.postMessage({ glz: 1, ...m }, '*');
  }

  private onMessage(e: MessageEvent): void {
    const p = [...this.panels.values()].find((x) => x.frame.contentWindow === e.source && e.source);
    const m = e.data as { glz?: number; id?: number; op?: string; args?: unknown } | null;
    if (!p || !m || m.glz !== 1 || typeof m.id !== 'number' || typeof m.op !== 'string') return;
    const id = m.id;
    const fail = (error: string) => this.post(p, { id, ok: false, error });
    let size = 0;
    try { size = JSON.stringify(m.args ?? null).length; } catch { fail('argumentos inválidos'); return; }
    if (size > MAX_MSG) { fail('mensagem grande demais'); return; }
    if (m.op === 'close') {
      this.post(p, { id, ok: true, value: null });
      this.close(p.name);
      return;
    }
    // colar e copiar só com o painel em foco dado por você (copiar em
    // segundo plano trocaria a área de transferência por baixo de você)
    if (m.op === 'paste' || m.op === 'copy') {
      if (document.activeElement !== p.frame || !p.userFocus) { fail('painel sem foco'); return; }
    }
    const goID = ++this.seq;
    this.calls.set(goID, { name: p.name, id });
    this.send({ t: 'plugin-api', name: p.name, id: goID, op: m.op, args: m.args, pane: this.focusedPane() ?? 0 });
    if (m.op === 'paste') this.focusTerminal(); // colou: quem digita agora é você
  }

  private create(ref: PanelRef): Open {
    const root = document.createElement('div');
    root.className = 'plugin-panel';
    const bar = document.createElement('div');
    bar.className = 'pp-bar';
    const title = document.createElement('span');
    title.className = 'pp-title';
    title.textContent = ref.title;
    const x = document.createElement('button');
    x.className = 'pp-close';
    x.title = 'Fechar';
    x.textContent = '×';
    bar.append(title, x);
    const frame = document.createElement('iframe');
    frame.setAttribute('sandbox', 'allow-scripts');
    frame.setAttribute('name', `glz-plugin-${ref.plugin}`);
    frame.setAttribute('referrerpolicy', 'no-referrer');
    frame.setAttribute('src', this.origin + ref.url);
    const grip = document.createElement('div');
    grip.className = 'pp-resize';
    grip.textContent = '◢';
    root.append(bar, frame, grip);

    const w = Math.max(MIN_W, ref.width), h = Math.max(MIN_H, ref.height);
    const left = ref.x ?? Math.max(0, window.innerWidth - w - 24);
    const top = ref.y ?? 48;
    Object.assign(root.style, { width: `${w}px`, height: `${h}px` });
    this.place(root, left, top);

    const p: Open = { name: ref.plugin, url: ref.url, root, frame, loaded: false };
    frame.addEventListener('mouseenter', () => { p.hovered = true; if (document.activeElement === frame) p.userFocus = true; });
    frame.addEventListener('mouseleave', () => { p.hovered = false; });
    frame.addEventListener('load', () => {
      p.loaded = true;
      if (this.th) this.post(p, { event: 'theme', data: this.th });
      this.post(p, { event: 'open', data: p.data });
      if (p.wantFocus) {
        p.wantFocus = false;
        this.giveFocus(p);
      }
    });
    x.addEventListener('click', () => this.close(ref.plugin));
    this.drag(p, bar);
    this.resizer(p, grip);
    return p;
  }

  private place(root: HTMLElement, x: number, y: number): void {
    const w = parseFloat(root.style.width) || MIN_W, h = parseFloat(root.style.height) || MIN_H;
    root.style.left = `${Math.round(Math.max(0, Math.min(x, window.innerWidth - w)))}px`;
    root.style.top = `${Math.round(Math.max(0, Math.min(y, window.innerHeight - h)))}px`;
  }

  private saveUI(p: Open): void {
    const s = p.root.style;
    this.send({ t: 'plugin-panel-ui', name: p.name,
      value: { x: parseFloat(s.left), y: parseFloat(s.top), w: parseFloat(s.width), h: parseFloat(s.height) } });
  }

  // arrastar e redimensionar: o iframe não engole o mouse no meio (classe moving)
  private track(p: Open, e: MouseEvent, move: (m: MouseEvent) => void): void {
    e.preventDefault();
    p.root.classList.add('moving');
    const up = (m: MouseEvent) => {
      move(m);
      window.removeEventListener('mousemove', move);
      window.removeEventListener('mouseup', up);
      p.root.classList.remove('moving');
      this.saveUI(p);
    };
    window.addEventListener('mousemove', move);
    window.addEventListener('mouseup', up);
  }

  private drag(p: Open, bar: HTMLElement): void {
    bar.addEventListener('mousedown', (e) => {
      if (e.button !== 0 || (e.target as HTMLElement).closest('button')) return;
      const dx = e.clientX - parseFloat(p.root.style.left), dy = e.clientY - parseFloat(p.root.style.top);
      this.track(p, e, (m) => this.place(p.root, m.clientX - dx, m.clientY - dy));
    });
  }

  private resizer(p: Open, grip: HTMLElement): void {
    grip.addEventListener('mousedown', (e) => {
      if (e.button !== 0) return;
      e.stopPropagation();
      const s = p.root.style;
      const w0 = parseFloat(s.width), h0 = parseFloat(s.height), left = parseFloat(s.left), top = parseFloat(s.top);
      this.track(p, e, (m) => {
        s.width = `${Math.round(Math.max(MIN_W, Math.min(w0 + m.clientX - e.clientX, window.innerWidth - left)))}px`;
        s.height = `${Math.round(Math.max(MIN_H, Math.min(h0 + m.clientY - e.clientY, window.innerHeight - top)))}px`;
      });
    });
  }
}
