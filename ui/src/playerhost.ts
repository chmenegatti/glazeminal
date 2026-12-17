// O mini-player na janela: cria o widget no primeiro retrato do Go, repassa
// os comandos do MPRIS e decide quando o teclado é do player (só com ele em
// foco — o player nunca rouba teclas do terminal).
import { PlayerWidget, type PlayerState } from './player';

export class PlayerHost {
  private w?: PlayerWidget;
  private visible = false;
  private swallow = new Set<string>();

  constructor(private send: (m: object) => void, private focusTerminal: () => void) {}

  /** Ctrl+Shift+M, menu ≡, paleta: mostra ou esconde (sem parar o som) */
  toggle(): void { this.send({ t: 'player-toggle' }); }

  /** controle vindo do Go; true = era do player */
  control(c: { t: string; [k: string]: unknown }): boolean {
    if (c.t === 'player') {
      const s = c as unknown as PlayerState;
      this.w ??= new PlayerWidget(this.send, () => this.focusTerminal());
      this.visible = s.visible;
      this.w.update(s);
      if (!s.visible && this.w.hasFocus) this.focusTerminal();
      return true;
    }
    if (c.t === 'player-cmd') {
      this.w?.command(c as unknown as { cmd: string; value?: number });
      return true;
    }
    return false;
  }

  /** tecla da janela; true = consumida pelo player */
  captureKey(e: KeyboardEvent): boolean {
    if (e.type === 'keyup') return this.swallow.delete(e.code) || this.swallow.delete(e.key);
    if (!this.w || !this.visible || !this.w.hasFocus || e.type !== 'keydown') return false;
    if (!this.w.key(e)) return false;
    this.swallow.add(e.code || e.key);
    return true;
  }

  destroy(): void { this.w?.destroy(); this.w = undefined; }
}
