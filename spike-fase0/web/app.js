'use strict';
// Front do spike: recebe frames de grade (canvas) ou bytes crus (xterm.js),
// desenha e mede latência / fluidez.

const P = new URLSearchParams(location.search);
const MODE = P.get('mode') || 'canvas';
const TR = P.get('transport') || 'ws';
const BENCH = P.get('bench') || '';
const PROBES = +P.get('probes') || 300;
const XTERM = MODE.startsWith('xterm');

const FONT_PX = 14;
const FONT_FAMILY = '"JetBrains Mono","DejaVu Sans Mono","Liberation Mono",monospace';
const DEF_FG = '#d4d4d4', DEF_BG = '#1e1e1e';

const sleep = ms => new Promise(r => setTimeout(r, ms));
const now = () => performance.now();

// ---------- transporte ----------
let ws;
function out(obj) {
  const s = JSON.stringify(obj);
  if (TR === 'ws') ws.send(s); else window.__out(s);
}
const dec = new TextDecoder();
function onMsg(buf) {
  const u8 = new Uint8Array(buf);
  switch (u8[0]) {
    case 70: onFrame(buf); break;              // 'F'
    case 68: onData(u8.subarray(1)); break;    // 'D'
    case 67: onCtl(JSON.parse(dec.decode(u8.subarray(1)))); break; // 'C'
  }
}
function b64ToBuf(b64) {
  if (Uint8Array.fromBase64) return Uint8Array.fromBase64(b64).buffer;
  const bin = atob(b64), u = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) u[i] = bin.charCodeAt(i);
  return u.buffer;
}

// ---------- métrica do canvas ----------
const canvas = document.getElementById('c');
const ctx = canvas.getContext('2d', { alpha: false });
let cw, chh, dpr, vcols, vrows;
function measure() {
  dpr = window.devicePixelRatio || 1;
  ctx.font = `${FONT_PX}px ${FONT_FAMILY}`;
  cw = ctx.measureText('M').width;
  chh = Math.ceil(FONT_PX * 1.3);
  vcols = Math.max(2, Math.floor(innerWidth / cw));
  vrows = Math.max(2, Math.floor(innerHeight / chh));
}

// ---------- renderer canvas ----------
let cols = 0, rows = 0, R, FG, BG, FL;
let curX = 0, curY = 0, curShow = 1;
const dirty = new Set();
let pendingAcks = 0, rafPending = false, framesDrawn = 0;

const pal = (() => {
  const base = ['#000000','#cd3131','#0dbc79','#e5e510','#2472c8','#bc3fbc','#11a8cd','#e5e5e5',
                '#666666','#f14c4c','#23d18b','#f5f543','#3b8eea','#d670d6','#29b8db','#ffffff'];
  const p = base.slice(), lv = [0, 95, 135, 175, 215, 255];
  const hx = v => v.toString(16).padStart(2, '0');
  for (let r = 0; r < 6; r++) for (let g = 0; g < 6; g++) for (let b = 0; b < 6; b++)
    p.push('#' + hx(lv[r]) + hx(lv[g]) + hx(lv[b]));
  for (let i = 0; i < 24; i++) { const v = 8 + i * 10; p.push('#' + hx(v) + hx(v) + hx(v)); }
  return p;
})();
const rgbCache = new Map();
function color(c, def) {
  const k = c >>> 24;
  if (k === 0) return def;
  if (k === 1) return pal[c & 255];
  let s = rgbCache.get(c);
  if (!s) { s = '#' + (c & 0xffffff).toString(16).padStart(6, '0'); rgbCache.set(c, s); }
  return s;
}

function alloc(c, r) {
  cols = c; rows = r;
  R = new Uint32Array(c * r); FG = new Uint32Array(c * r);
  BG = new Uint32Array(c * r); FL = new Uint8Array(c * r);
  canvas.width = Math.round(innerWidth * dpr);
  canvas.height = Math.round(innerHeight * dpr);
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.fillStyle = DEF_BG; ctx.fillRect(0, 0, innerWidth, innerHeight);
  ctx.textBaseline = 'top';
}

function onFrame(buf) {
  const dv = new DataView(buf);
  const c = dv.getUint16(5, true), r = dv.getUint16(7, true);
  if (c !== cols || r !== rows) alloc(c, r);
  const ncx = dv.getUint16(9, true), ncy = dv.getUint16(11, true), show = dv.getUint8(13);
  const n = dv.getUint16(14, true);
  let o = 16;
  for (let k = 0; k < n; k++) {
    const y = dv.getUint16(o, true); o += 2;
    let i = y * cols;
    for (let x = 0; x < cols; x++, i++, o += 13) {
      R[i] = dv.getUint32(o, true);
      FG[i] = dv.getUint32(o + 4, true);
      BG[i] = dv.getUint32(o + 8, true);
      FL[i] = dv.getUint8(o + 12);
    }
    dirty.add(y);
  }
  if (ncx !== curX || ncy !== curY || show !== curShow) { dirty.add(curY); dirty.add(ncy); }
  curX = ncx; curY = ncy; curShow = show;
  if (probe && !probe.tRecv && R[probe.y * cols + probe.x] === probe.code) probe.tRecv = now();
  pendingAcks++;
  schedule();
}

function schedule() {
  if (!rafPending) { rafPending = true; requestAnimationFrame(draw); }
}

function fontFor(fl) {
  return `${fl & 2 ? 'italic ' : ''}${fl & 1 ? 'bold ' : ''}${FONT_PX}px ${FONT_FAMILY}`;
}

function drawRow(y) {
  const py = y * chh, base = y * cols;
  ctx.fillStyle = DEF_BG;
  ctx.fillRect(0, py, innerWidth, chh);
  // fundos
  for (let x = 0; x < cols;) {
    const i = base + x, fl = FL[i];
    const bg = fl & 8 ? (FG[i] || 0x01000007) : BG[i];
    let e = x + 1;
    while (e < cols) {
      const j = base + e, b2 = FL[j] & 8 ? (FG[j] || 0x01000007) : BG[j];
      if (b2 !== bg) break; e++;
    }
    if (bg !== 0) { ctx.fillStyle = color(bg, DEF_BG); ctx.fillRect(x * cw, py, (e - x) * cw, chh); }
    x = e;
  }
  // texto em corridas de mesmo estilo
  let x = 0;
  while (x < cols) {
    const i = base + x, fl = FL[i] & 7 | FL[i] & 8;
    const fg = FL[i] & 8 ? (BG[i] || 0x01000000) : FG[i];
    let s = '', e = x;
    while (e < cols) {
      const j = base + e;
      const fg2 = FL[j] & 8 ? (BG[j] || 0x01000000) : FG[j];
      if (fg2 !== fg || (FL[j] & 15) !== fl) break;
      if (FL[j] & 16) { e++; continue; }
      const wide = e + 1 < cols && (FL[j + 1] & 16);
      if (wide && s) break;
      s += String.fromCodePoint(R[j] || 32);
      e++;
      if (wide) { e++; break; }
    }
    if (e === x) e = x + 1;
    if (s.trim()) {
      ctx.font = fontFor(fl);
      ctx.fillStyle = color(fg, fl & 8 ? DEF_BG : DEF_FG);
      ctx.fillText(s, x * cw, py + 2);
      if (fl & 4) ctx.fillRect(x * cw, py + chh - 2, (e - x) * cw, 1);
    }
    x = e;
  }
}

function drawCursor() {
  if (!curShow || curY >= rows || curX >= cols) return;
  const i = curY * cols + curX;
  ctx.fillStyle = DEF_FG;
  ctx.fillRect(curX * cw, curY * chh, cw, chh);
  if (R[i] && R[i] !== 32) {
    ctx.font = fontFor(FL[i]);
    ctx.fillStyle = DEF_BG;
    ctx.fillText(String.fromCodePoint(R[i]), curX * cw, curY * chh + 2);
  }
}

function draw() {
  rafPending = false;
  for (const y of dirty) if (y < rows) drawRow(y);
  dirty.clear();
  drawCursor();
  framesDrawn++;
  if (pendingAcks) { out({ t: 'ack', n: pendingAcks }); pendingAcks = 0; }
  checkProbe(() => probe && R[probe.y * cols + probe.x] === probe.code);
}

// ---------- modo xterm.js ----------
let term, ackBytes = 0, ackTimer = 0;
function loadScript(src) {
  return new Promise((ok, err) => {
    const s = document.createElement('script'); s.src = src; s.onload = ok; s.onerror = err;
    document.head.appendChild(s);
  });
}
async function initXterm() {
  const l = document.createElement('link'); l.rel = 'stylesheet'; l.href = 'vendor/xterm.css';
  document.head.appendChild(l);
  await loadScript('vendor/xterm.js');
  if (MODE === 'xterm-webgl') await loadScript('vendor/addon-webgl.js');
  canvas.hidden = true;
  const el = document.getElementById('x'); el.hidden = false;
  term = new Terminal({ fontFamily: FONT_FAMILY, fontSize: FONT_PX, scrollback: 1000,
                        theme: { background: DEF_BG, foreground: DEF_FG } });
  term.open(el);
  if (MODE === 'xterm-webgl') term.loadAddon(new WebglAddon.WebglAddon());
  term.resize(vcols, Math.max(2, vrows - 1));
  term.onData(d => out({ t: 'k', d }));
  term.onRender(() => {
    framesDrawn++;
    checkProbe(() => {
      if (!probe) return false;
      const line = term.buffer.active.getLine(probe.y);
      const cell = line && line.getCell(probe.x);
      return cell && cell.getChars() === probe.ch;
    });
  });
  term.focus();
}
function onData(u8) {
  const n = u8.length;
  term.write(u8, () => {
    if (probe && !probe.tRecv) {
      const line = term.buffer.active.getLine(probe.y), cell = line && line.getCell(probe.x);
      if (cell && cell.getChars() === probe.ch) probe.tRecv = now();
    }
    ackBytes += n;
    if (!ackTimer) ackTimer = setTimeout(() => { ackTimer = 0; out({ t: 'ackb', n: ackBytes }); ackBytes = 0; }, 0);
  });
}

// ---------- teclado (modo canvas) ----------
const KEYS = { Enter: '\r', Backspace: '\x7f', Tab: '\t', Escape: '\x1b',
  ArrowUp: '\x1b[A', ArrowDown: '\x1b[B', ArrowRight: '\x1b[C', ArrowLeft: '\x1b[D',
  Home: '\x1b[H', End: '\x1b[F', Delete: '\x1b[3~', PageUp: '\x1b[5~', PageDown: '\x1b[6~' };
function keyToSeq(e) {
  if (KEYS[e.key]) return KEYS[e.key];
  if (e.key.length !== 1) return null;
  if (e.ctrlKey && !e.altKey) {
    const c = e.key.toLowerCase().charCodeAt(0);
    if (c >= 97 && c <= 122) return String.fromCharCode(c - 96);
    if (e.key === '[') return '\x1b';
    if (e.key === ' ') return '\x00';
    return null;
  }
  return e.altKey ? '\x1b' + e.key : e.key;
}
window.addEventListener('keydown', e => {
  if (XTERM) return;
  if (e.ctrlKey && e.shiftKey && e.key === 'V') return; // deixa o paste acontecer
  const s = keyToSeq(e);
  if (s != null) { e.preventDefault(); out({ t: 'k', d: s }); }
});
window.addEventListener('paste', e => {
  if (XTERM) return;
  out({ t: 'k', d: '\x1b[200~' + e.clipboardData.getData('text') + '\x1b[201~' });
});
let resizeT = 0;
window.addEventListener('resize', () => {
  clearTimeout(resizeT);
  resizeT = setTimeout(() => {
    measure();
    if (XTERM) { term.resize(vcols, Math.max(2, vrows - 1)); out({ t: 'resize', cols: vcols, rows: Math.max(2, vrows - 1) }); }
    else out({ t: 'resize', cols: vcols, rows: vrows });
  }, 50);
});

// ---------- medições ----------
function stats(a) {
  if (!a.length) return {};
  const s = a.slice().sort((x, y) => x - y);
  const q = p => +s[Math.min(s.length - 1, Math.floor(p * s.length))].toFixed(2);
  return { p50: q(0.5), p90: q(0.9), p99: q(0.99), max: +s[s.length - 1].toFixed(2) };
}

let probe = null;
function checkProbe(matches) {
  if (!probe || !matches()) return;
  const p = probe, tDraw = now();
  probe = null;
  requestAnimationFrame(() => p.resolve({ recv: (p.tRecv || tDraw) - p.t0, draw: tDraw - p.t0, next: now() - p.t0 }));
}
function cursorPos() {
  if (XTERM) { const b = term.buffer.active; return { x: b.cursorX, y: b.baseY + b.cursorY }; }
  return { x: curX, y: curY };
}

async function latencyBench() {
  await sleep(1500);
  const recvs = [], draws = [], nexts = [];
  let lost = 0, col = 0;
  for (let i = 0; i < PROBES; i++) {
    if (col >= 60) { out({ t: 'k', d: '\r' }); col = 0; await sleep(150); }
    const ch = String.fromCharCode(97 + (i % 26));
    const pos = cursorPos();
    const res = await new Promise(resolve => {
      probe = { ch, code: ch.charCodeAt(0), x: pos.x, y: pos.y, t0: now(), resolve };
      out({ t: 'k', d: ch });
      setTimeout(() => { if (probe && probe.resolve === resolve) { probe = null; resolve(null); } }, 1000);
    });
    col++;
    if (res) { recvs.push(res.recv); draws.push(res.draw); nexts.push(res.next); } else lost++;
    await sleep(15 + Math.random() * 20);
  }
  const v = stats(recvs), d = stats(draws), n = stats(nexts);
  out({ t: 'result', r: {
    lat_recv_p50: v.p50, lat_recv_p90: v.p90, lat_recv_p99: v.p99, lat_recv_max: v.max,
    lat_draw_p50: d.p50, lat_draw_p90: d.p90, lat_draw_p99: d.p99, lat_draw_max: d.max,
    lat_paint_p50: n.p50, lat_paint_p90: n.p90, lat_paint_p99: n.p99, lat_paint_max: n.max,
    samples: draws.length, lost } });
}

// fluidez da UI durante a enxurrada: intervalos entre rAFs
let gaps = [], gapStop = false, gapLast = 0;
function gapTick(t) {
  if (gapLast) gaps.push(t - gapLast);
  gapLast = t;
  if (!gapStop) requestAnimationFrame(gapTick);
}

function onCtl(m) {
  if (m.t === 'done' && BENCH === 'flood') {
    requestAnimationFrame(() => requestAnimationFrame(() => {
      gapStop = true;
      const g = stats(gaps);
      out({ t: 'result', r: { raf_p50: g.p50, raf_p99: g.p99, raf_max: g.max,
        raf_over_50ms: gaps.filter(x => x > 50).length, frames_drawn: framesDrawn } });
    }));
  }
}

// ---------- início ----------
async function init() {
  measure();
  if (XTERM) await initXterm(); else { alloc(vcols, vrows); canvas.focus(); }
  const r = XTERM ? Math.max(2, vrows - 1) : vrows;
  out({ t: 'ready', cols: vcols, rows: r });
  if (BENCH === 'flood') requestAnimationFrame(gapTick);
  if (BENCH === 'latency') latencyBench();
}

if (TR === 'ws') {
  ws = new WebSocket(`ws://${location.host}/ws?token=${P.get('token')}`);
  ws.binaryType = 'arraybuffer';
  ws.onmessage = e => onMsg(e.data);
  ws.onopen = init;
} else {
  window.__in = b64 => onMsg(b64ToBuf(b64));
  const go = () => (window.__out ? init() : setTimeout(go, 20));
  go();
}
