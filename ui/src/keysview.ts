// Seção Atalhos das preferências: etiquetas por ação, captura da tecla
// ("+"), conflito ("Substituir?"), aviso de tecla que o terminal usa e
// restaurar padrão. Cada mudança vai ao Go como keys-set; o estado volta no
// prefs seguinte. A lógica pura fica em keyseditor.ts.
import { formatChord } from './help';
import { chordOf } from './keys';
import {
  addChord, conflictOf, filterKeyRows, keyGroups, removeChord, reservedForTerminal, restoreAll,
  type KeyRow, type KeyState,
} from './keyseditor';
import { h } from './switchlist';

const MODIFIERS = new Set(['Control', 'Shift', 'Alt', 'AltGraph', 'Meta', 'OS', 'Super', 'Hyper']);

interface Ask { action: string; chord: string; owner: string | null; reserved: boolean }

export class KeysSection {
  private state: KeyState[] = [];
  private capturing = ''; // ação esperando a tecla
  private ask?: Ask; // tecla capturada esperando confirmação
  private confirmAll = false;
  private warning = ''; // aviso do último keys-set
  private warnAction = ''; // linha que o originou ('' = topo da seção)
  private focusAction = ''; // linha que recebe o foco quando um redesenho o derruba
  private listening = false;
  private readonly onKeyDown = (e: KeyboardEvent) => this.captured(e);

  constructor(private send: (m: object) => void, private redraw: () => void) {}

  /** o que exige redesenhar a seção */
  shape(): string {
    return JSON.stringify([this.state, this.capturing, this.ask, this.confirmAll, this.warning, this.warnAction]);
  }

  setState(keys: KeyState[] | undefined): void { this.state = keys ?? []; }

  /** aviso do keys-set que acabou de voltar */
  warn(text: string): void { this.warning = text; }

  /** Esc na tela: fecha a pergunta aberta; false se não havia nenhuma */
  escape(): boolean {
    if (this.ask) { this.focusAction = this.ask.action; this.ask = undefined; this.redraw(); return true; }
    if (this.confirmAll) { this.confirmAll = false; this.redraw(); return true; }
    return false;
  }

  /** sai da captura e das perguntas (troca de seção, busca, fechar) */
  stop(): void {
    this.unlisten();
    this.capturing = '';
    this.ask = undefined;
    this.confirmAll = false;
  }

  /** desenha em body; com q, só as linhas que casam (busca). Devolve quantas linhas. */
  build(body: HTMLElement, q = ''): number {
    const searching = q.trim() !== '';
    const groups = searching ? filterKeyRows(keyGroups(this.state), q) : keyGroups(this.state);
    const n = groups.reduce((s, g) => s + g.rows.length, 0);
    if (!searching) body.append(this.top());
    else if (n > 0) body.append(h('h3', 'keys-group', 'Atalhos'));
    for (const g of groups) {
      if (!searching) body.append(h('h3', 'keys-group', g.title));
      for (const r of g.rows) body.append(this.row(r));
    }
    // o redesenho (replaceChildren) tira o foco: devolve-o à linha mexida,
    // senão o teclado da tela (Esc, Ctrl+,) para de responder
    const a = document.activeElement;
    if (this.focusAction && (!a || a === document.body || !a.isConnected)) {
      const row = body.querySelector<HTMLElement>(`.keys-row[data-action="${this.focusAction}"]`);
      (row?.querySelector<HTMLElement>('.keys-ok, .keys-add') ?? row?.querySelector<HTMLElement>('button'))?.focus();
    }
    return n;
  }

  private top(): HTMLElement {
    const el = h('div', 'keys-top');
    el.append(h('p', 'prefs-desc', 'Clique em + e aperte a combinação. Vale na hora, em todas as janelas.'));
    const bar = h('div', 'prefs-ctl');
    if (this.confirmAll) {
      bar.append(h('span', '', 'Apagar todas as personalizações de atalho?'));
      const yes = h('button', 'prefs-btn danger', 'Sim');
      yes.addEventListener('click', () => { this.confirmAll = false; this.change(restoreAll(this.state), ''); });
      const no = h('button', 'prefs-reset', 'Não');
      no.addEventListener('click', () => { this.confirmAll = false; this.redraw(); });
      bar.append(yes, no);
    } else {
      const all = h('button', 'prefs-reset keys-restore-all', 'Restaurar todos');
      all.disabled = !this.state.some((s) => s.inFile);
      all.addEventListener('click', () => { this.confirmAll = true; this.redraw(); });
      bar.append(all);
    }
    el.append(bar);
    if (this.warning && !this.warnAction) el.append(h('div', 'prefs-warn', this.warning));
    return el;
  }

  private row(r: KeyRow): HTMLElement {
    const el = h('div', 'prefs-field keys-row');
    el.dataset.action = r.action;
    const top = h('div', 'prefs-top');
    top.append(h('span', 'prefs-label', r.label));
    if (r.inFile) {
      const mark = h('span', 'prefs-mark', '●');
      mark.title = 'Alterado no config.toml';
      const reset = h('button', 'prefs-reset keys-restore', '↺ Padrão');
      reset.title = `Voltar ao padrão (${r.default.map(formatChord).join(', ') || 'sem atalho'})`;
      reset.addEventListener('click', () => { this.focusAction = r.action; this.change({ [r.action]: null }, r.action); });
      top.append(mark, reset);
    }
    const ctl = h('div', 'prefs-ctl');
    if (this.ask?.action === r.action) ctl.append(...this.askView(this.ask));
    else if (this.capturing === r.action) {
      ctl.append(h('span', 'keys-capture', 'Pressione o atalho… (Esc cancela)'));
      const cancel = h('button', 'prefs-reset', 'Cancelar');
      cancel.addEventListener('click', () => { this.stop(); this.focusAction = r.action; this.redraw(); });
      ctl.append(cancel);
    } else {
      for (const k of r.keys) {
        const chip = h('span', 'keychip', formatChord(k));
        const x = h('button', 'keychip-x', '×');
        x.setAttribute('aria-label', `Remover ${formatChord(k)}`);
        x.addEventListener('click', () => { this.focusAction = r.action; this.change(removeChord(this.state, r.action, k), r.action); });
        chip.append(x);
        ctl.append(chip);
      }
      if (r.keys.length === 0) ctl.append(h('span', 'prefs-desc', 'Sem atalho'));
      const add = h('button', 'prefs-reset keys-add', '+');
      add.title = 'Adicionar atalho';
      add.setAttribute('aria-label', `Adicionar atalho a ${r.label}`);
      add.addEventListener('click', () => this.start(r.action));
      ctl.append(add);
    }
    el.append(top, ctl);
    const w = this.warning && this.warnAction === r.action ? this.warning : (r.warning ?? '');
    if (w) el.append(h('div', 'prefs-warn', w));
    return el;
  }

  private askView(a: Ask): HTMLElement[] {
    const out: HTMLElement[] = [];
    const key = formatChord(a.chord);
    if (a.owner) {
      const label = keyGroups(this.state).flatMap((g) => g.rows).find((r) => r.action === a.owner)?.label ?? a.owner;
      out.push(h('span', 'keys-ask', `Já usado em ${label}. Substituir?`));
    }
    if (a.reserved) out.push(h('span', 'keys-ask', `Os programas no terminal deixam de receber ${key}.`));
    const ok = h('button', 'prefs-btn keys-ok', a.owner ? 'Substituir' : 'Usar mesmo assim');
    ok.addEventListener('click', () => { this.ask = undefined; this.change(addChord(this.state, a.action, a.chord), a.action); });
    const cancel = h('button', 'prefs-reset', 'Cancelar');
    cancel.addEventListener('click', () => { this.ask = undefined; this.focusAction = a.action; this.redraw(); });
    out.push(ok, cancel);
    return out;
  }

  private start(action: string): void {
    this.stop();
    this.capturing = action;
    this.focusAction = action;
    this.listening = true;
    document.addEventListener('keydown', this.onKeyDown, true);
    this.redraw();
  }

  private unlisten(): void {
    if (!this.listening) return;
    this.listening = false;
    document.removeEventListener('keydown', this.onKeyDown, true);
  }

  /** keydown durante a captura: nada chega à janela, ao terminal nem à tela */
  private captured(e: KeyboardEvent): void {
    e.preventDefault();
    e.stopPropagation();
    const action = this.capturing;
    if (e.key === 'Escape') { this.stop(); this.focusAction = action; this.redraw(); return; }
    if (MODIFIERS.has(e.key) || e.isComposing) return;
    const chord = chordOf(e);
    this.stop();
    this.focusAction = action;
    const own = this.state.find((s) => s.action === action)?.keys ?? [];
    if (own.includes(chord)) { this.redraw(); return; }
    const owner = conflictOf(this.state, chord, action);
    const reserved = reservedForTerminal(chord);
    if (owner || reserved) { this.ask = { action, chord, owner, reserved }; this.redraw(); return; }
    this.change(addChord(this.state, action, chord), action);
  }

  private change(keys: Record<string, string[] | null>, action: string): void {
    if (Object.keys(keys).length === 0) { this.redraw(); return; }
    this.warning = '';
    this.warnAction = action;
    this.send({ t: 'keys-set', keys });
    this.redraw();
  }
}
