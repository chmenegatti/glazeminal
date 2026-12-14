import { DEFAULT_FONT_FAMILY } from './font';
import { attachInput, type TermModes } from './input';
import { Renderer, type FontSpec } from './renderer';
import { Transport, type Control } from './transport';

const root = document.getElementById('term')!;
const canvas = document.createElement('canvas');
canvas.className = 'grid';
root.appendChild(canvas);

const params = new URLSearchParams(location.search);
const font: FontSpec = { family: DEFAULT_FONT_FAMILY, sizePx: 14, lineHeight: 1.2 };
const renderer = new Renderer(canvas, font, params.get('desync') === '1');
const transport = new Transport(location.href);
const modes: TermModes = { mouse: false };

renderer.onDrawn = (n) => transport.send({ t: 'ack', n });
transport.onFrame = (f) => renderer.apply(f);
transport.onBadFrame = (err) => {
  console.error('frame inválido', err);
  transport.send({ t: 'ack', n: 1 });
};

function utf8FromBase64(b64: string): string {
  const bytes = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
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
    case 'modes':
      modes.mouse = Boolean(c.mouse);
      canvas.style.cursor = modes.mouse ? 'default' : 'text';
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

let lastGrid = '';
function sendResize(): void {
  const { cols, rows } = renderer.gridFor({ w: root.clientWidth, h: root.clientHeight });
  const key = `${cols}x${rows}`;
  if (key === lastGrid) return;
  lastGrid = key;
  transport.send({ t: 'resize', cols, rows });
}

transport.onOpen = () => { lastGrid = ''; sendResize(); };

let resizeTimer = 0;
new ResizeObserver(() => {
  clearTimeout(resizeTimer);
  resizeTimer = window.setTimeout(sendResize, 50);
}).observe(root);

attachInput(root, canvas, renderer, transport, modes, (px) => {
  renderer.setFont({ ...font, sizePx: px });
  sendResize();
});
canvas.style.cursor = 'text';

if (params.get('perf') === '1') {
  setInterval(() => {
    const p = renderer.perf;
    if (p.frames) transport.send({ t: 'perf', text: JSON.stringify(p) });
    renderer.perf = { maxDraw: 0, maxGap: 0, frames: 0 };
  }, 1000);
}
