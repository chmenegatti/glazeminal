import type { UIConfig } from './config';
import { DEFAULT_FONT_FAMILY } from './font';
import { noticeShown, showNotice } from './notice';
import { toastText, wantsToast, type UpdateMsg } from './about';
import { attachKeyboard, type InputCtx } from './input';
import { Panes, type LayoutMsg } from './panes';
import { type FontSpec } from './renderer';
import { fontSpec } from './config';
import { Transport, type Control } from './transport';

const root = document.getElementById('term')!;
const tabbar = document.createElement('div');
tabbar.id = 'tabs';
const area = document.createElement('div');
area.id = 'area';
root.append(tabbar, area);

const params = new URLSearchParams(location.search);
const font: FontSpec = { family: DEFAULT_FONT_FAMILY, sizePx: 14, lineHeight: 1.2 };
const transport = new Transport(location.href);

const ctx: InputCtx = {
  send: (m) => transport.send(m),
  focused: () => panes.focused(),
  setFontSize: (px) => panes.setFont({ ...currentFont(), sizePx: px }),
  windowKey: (e) => panes.windowKey(e),
  clicked: (v) => panes.clicked(v),
  windowFocus: (on) => panes.setWindowFocus(on),
  moveStart: (v) => panes.moveStart(v),
  openSearch: (v) => panes.openSearch(v),
  captureKey: (e) => panes.captureKey(e),
  toggleHelp: () => panes.toggleHelp(),
  togglePlayer: () => panes.player.toggle(),
  openPrefs: () => panes.openPrefs(),
  openProfiles: () => panes.openProfiles(),
  openThemes: () => panes.openThemes(),
  openPalette: () => panes.openPalette(),
  modalFocus: () => panes.modalFocus(),
  contextMenu: (v, x, y, at) => panes.contextMenu(v, x, y, at),
};
const currentFont = (): FontSpec => (panes.config ? fontSpec(panes.config) : font);
const panes = new Panes(tabbar, area, font, ctx, params.get('desync') === '1');
panes.setKeyboard(attachKeyboard(root, ctx));

transport.onFrame = (f) => panes.frame(f);
transport.onBadFrame = (err, pane) => {
  console.error('frame inválido', err);
  transport.send({ t: 'ack', pane, n: 1 });
};

function utf8FromBase64(b64: string): string {
  const bytes = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
  return new TextDecoder().decode(bytes);
}

transport.onControl = (c: Control) => {
  switch (c.t) {
    case 'layout':
      panes.layout(c as unknown as LayoutMsg);
      break;
    case 'config':
      panes.applyConfig(c as unknown as UIConfig);
      if (!c.preview) panes.refreshPrefs(); // prévia de tema não muda as preferências
      break;
    case 'notice':
      showNotice(String(c.text ?? ''));
      panes.refreshPrefs(); // config com erro, ou corrigida
      break;
    case 'toast':
      showNotice(String(c.text ?? ''));
      break;
    case 'update': {
      const u = c as unknown as UpdateMsg;
      panes.setUpdate(u);
      if (wantsToast(u, noticeShown())) showNotice(toastText(u));
      break;
    }
    case 'clipboard':
      navigator.clipboard?.writeText(utf8FromBase64(String(c.data))).catch(() => {});
      break;
    case 'copy':
      if (c.text) navigator.clipboard?.writeText(String(c.text)).catch(() => {});
      break;
    case 'error':
      root.textContent = `Erro: ${c.text}`;
      break;
    default:
      panes.control(c);
  }
};
transport.onOpen = () => panes.reset();

if (params.get('perf') === '1') {
  setInterval(() => {
    let frames = 0, maxDraw = 0, maxGap = 0;
    for (const v of panes.views()) {
      const p = v.renderer.perf;
      frames += p.frames; maxDraw = Math.max(maxDraw, p.maxDraw); maxGap = Math.max(maxGap, p.maxGap);
      v.renderer.perf = { maxDraw: 0, maxGap: 0, frames: 0 };
    }
    if (frames) transport.send({ t: 'perf', text: JSON.stringify({ maxDraw, maxGap, frames }) });
  }, 1000);
}
