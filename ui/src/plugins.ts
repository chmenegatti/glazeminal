// Plugins: caixa de permissão para os pendentes e avisos de erro. Os
// comandos vão para a paleta; os links, para o renderer.

export interface PendingPlugin { name: string; version: string; sha: string; perms: string[] }

/** o que o plugin pede, em uma linha */
export function permText(perms: string[]): string {
  if (!perms.length) return 'Não pede nada além do que recebe.';
  const txt: Record<string, string> = { 'pane.read': 'ler o texto da tela e a seleção' };
  return `Pede: ${perms.map((p) => txt[p] ?? p).join(', ')}.`;
}

/** erros de carga que ainda não apareceram */
export function newErrors(shown: string[], now: string[]): string[] {
  return now.filter((e) => !shown.includes(e));
}

/** Caixa "Plugin X quer rodar": um pendente por vez. */
export class PluginConsent {
  private box: HTMLDivElement | null = null;
  private current = '';

  constructor(private send: (m: object) => void) {}

  update(pending: PendingPlugin[]): void {
    const p = pending[0];
    if (!p) { this.close(); return; }
    if (this.box && this.current === p.name + p.sha) return;
    this.close();
    this.current = p.name + p.sha;
    const box = document.createElement('div');
    box.className = 'plugin-consent';
    box.setAttribute('role', 'dialog');
    const title = document.createElement('div');
    title.className = 'pc-title';
    const b = document.createElement('b');
    b.textContent = p.name;
    title.append('Plugin ', b, ` ${p.version} quer rodar`);
    const perms = document.createElement('div');
    perms.className = 'pc-perms';
    perms.textContent = permText(p.perms);
    const row = document.createElement('div');
    row.className = 'pc-buttons';
    const allow = document.createElement('button');
    allow.className = 'allow';
    allow.textContent = 'Permitir';
    allow.addEventListener('click', () => this.send({ t: 'plugin-allow', name: p.name, text: p.sha }));
    const deny = document.createElement('button');
    deny.className = 'deny';
    deny.textContent = 'Agora não';
    deny.addEventListener('click', () => this.send({ t: 'plugin-deny', name: p.name }));
    row.append(deny, allow);
    box.append(title, perms, row);
    document.body.appendChild(box);
    this.box = box;
  }

  private close(): void {
    this.box?.remove();
    this.box = null;
    this.current = '';
  }
}
