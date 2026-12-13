// WebSocket com o Go: frames binários e controles JSON chegam; mensagens
// JSON saem. A URL do WS é relativa à página (que já leva o token).
import { decodeFrame, type DecodedFrame } from './frame';

export type Control = { t: string; [k: string]: unknown };

export class Transport {
  private ws: WebSocket;
  onFrame?: (f: DecodedFrame) => void;
  onControl?: (c: Control) => void;
  onOpen?: () => void;
  onClose?: () => void;

  constructor(pageURL: string) {
    const u = new URL('ws', pageURL);
    u.protocol = u.protocol === 'https:' ? 'wss:' : 'ws:';
    this.ws = new WebSocket(u);
    this.ws.binaryType = 'arraybuffer';
    this.ws.onopen = () => this.onOpen?.();
    this.ws.onclose = () => this.onClose?.();
    this.ws.onmessage = (e) => {
      const buf = e.data as ArrayBuffer;
      const kind = new Uint8Array(buf, 0, 1)[0];
      if (kind === 0x46) this.onFrame?.(decodeFrame(buf));
      else if (kind === 0x43) this.onControl?.(JSON.parse(new TextDecoder().decode(new Uint8Array(buf, 1))));
    };
  }

  send(msg: object): void {
    if (this.ws.readyState === WebSocket.OPEN) this.ws.send(JSON.stringify(msg));
  }
}
