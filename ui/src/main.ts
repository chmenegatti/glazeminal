import { Renderer } from './renderer';
import { Transport, type Control } from './transport';

const root = document.getElementById('term')!;
const canvas = document.createElement('canvas');
canvas.className = 'grid';
root.appendChild(canvas);

const params = new URLSearchParams(location.search);
const font = { family: '"JetBrains Mono", "DejaVu Sans Mono", monospace', sizePx: 14, lineHeight: 1.2 };
const renderer = new Renderer(canvas, font, params.get('desync') === '1');
const transport = new Transport(location.href);

renderer.onDrawn = (n) => transport.send({ t: 'ack', n });
transport.onFrame = (f) => renderer.apply(f);

function utf8FromBase64(b64: string): string {
  const bin = atob(b64);
  const bytes = Uint8Array.from(bin, (c) => c.charCodeAt(0));
  return new TextDecoder().decode(bytes);
}

transport.onControl = (c: Control) => {
  switch (c.t) {
    case 'clipboard':
      navigator.clipboard?.writeText(utf8FromBase64(String(c.data))).catch(() => {});
      break;
    case 'copy':
      if (c.text) navigator.clipboard?.writeText(String(c.text)).catch(() => {});
      break;
    case 'bell':
      root.classList.add('bell');
      setTimeout(() => root.classList.remove('bell'), 120);
      break;
    case 'error':
      root.textContent = `Erro: ${c.text}`;
      break;
  }
};

export function sendResize(): void {
  const { cols, rows } = renderer.gridFor({ w: root.clientWidth, h: root.clientHeight });
  transport.send({ t: 'resize', cols, rows });
}

transport.onOpen = sendResize;

export { renderer, transport, root };
