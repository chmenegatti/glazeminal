// WebSocket com o Go: frames binários e controles JSON chegam; mensagens
// JSON saem. A URL do WS é relativa à página (que já leva o token).
import { decodeFrame, type DecodedFrame } from './frame';

export type Control = { t: string; [k: string]: unknown };

export interface Handlers {
  onFrame?: (f: DecodedFrame) => void;
  onControl?: (c: Control) => void;
  /** frame que não decodificou ou não aplicou: quem chama manda o ack
   * mesmo assim, senão o Go para de mandar (no máximo 2 em voo) */
  onBadFrame?: (err: unknown, pane: number) => void;
}

const utf8 = new TextDecoder();

export function route(buf: ArrayBuffer, h: Handlers): void {
  const kind = new Uint8Array(buf, 0, 1)[0];
  if (kind === 0x46) {
    try {
      const f = decodeFrame(buf);
      h.onFrame?.(f);
    } catch (err) {
      const pane = buf.byteLength >= 6 ? new DataView(buf).getUint32(2, true) : 0;
      h.onBadFrame?.(err, pane);
    }
  } else if (kind === 0x43) {
    try {
      h.onControl?.(JSON.parse(utf8.decode(new Uint8Array(buf, 1))));
    } catch { /* controle inválido: ignora */ }
  }
}

export class Transport {
  private ws: WebSocket;
  onFrame?: (f: DecodedFrame) => void;
  onControl?: (c: Control) => void;
  onBadFrame?: (err: unknown, pane: number) => void;
  onOpen?: () => void;
  onClose?: () => void;

  constructor(pageURL: string) {
    const u = new URL('ws', pageURL);
    u.protocol = u.protocol === 'https:' ? 'wss:' : 'ws:';
    this.ws = new WebSocket(u);
    this.ws.binaryType = 'arraybuffer';
    this.ws.onopen = () => this.onOpen?.();
    this.ws.onclose = () => this.onClose?.();
    this.ws.onmessage = (e) => route(e.data as ArrayBuffer, this);
  }

  send(msg: object): void {
    if (this.ws.readyState === WebSocket.OPEN) this.ws.send(JSON.stringify(msg));
  }
}
