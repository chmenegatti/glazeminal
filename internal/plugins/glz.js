// glz.js: a API do painel de plugin do Glazeminal. O painel roda num iframe
// isolado e só fala com o terminal por aqui (postMessage). Inclua com
// <script src="glz.js"></script>; tudo devolve Promise.
//
//   glz.selection()                 seleção do terminal (pane.read)
//   glz.storage.get(k) / set(k, v) / keys()   dados do plugin (storage)
//   glz.paste(texto)                cola no prompt, sem Enter (pane.write)
//   glz.copy(texto)  glz.toast(texto)  glz.close()
//   glz.call(export, entrada)       chama um export do WASM do plugin
//   glz.on('open' | 'theme' | 'storage', fn)
(() => {
  'use strict';
  // incluído duas vezes: a cópia velha sai de cena
  if (window.glz && typeof window.glz._off === 'function') window.glz._off();

  const ac = new AbortController();
  const host = window.parent;
  const pending = new Map();
  const handlers = { open: [], theme: [], storage: [] };
  const last = {}; // open e theme: o último vale para quem se inscreve depois
  let seq = 0;

  function req(op, args) {
    return new Promise((resolve, reject) => {
      const id = ++seq;
      pending.set(id, { resolve, reject });
      host.postMessage({ glz: 1, id, op, args }, '*');
    });
  }

  function applyTheme(t) {
    const s = document.documentElement.style;
    if (t.bg) s.setProperty('--glz-bg', t.bg);
    if (t.fg) s.setProperty('--glz-fg', t.fg);
    if (t.accent) s.setProperty('--glz-accent', t.accent);
    if (t.font) s.setProperty('--glz-font', t.font);
    if (t.fontSize) s.setProperty('--glz-font-size', t.fontSize + 'px');
    if (Array.isArray(t.ansi)) t.ansi.forEach((c, i) => { if (typeof c === 'string') s.setProperty('--glz-ansi-' + i, c); });
  }

  window.addEventListener('message', (e) => {
    if (e.source !== host) return;
    const m = e.data;
    if (!m || m.glz !== 1) return;
    if (m.id) {
      const p = pending.get(m.id);
      if (!p) return;
      pending.delete(m.id);
      if (m.ok) p.resolve(m.value === undefined ? null : m.value);
      else p.reject(new Error(m.error || 'erro'));
      return;
    }
    const ev = m.event;
    if (ev === 'focus') { focusField(); return; }
    if (!handlers[ev]) return;
    if (ev === 'theme') applyTheme(m.data || {});
    if (ev !== 'storage') last[ev] = m.data;
    for (const fn of handlers[ev].slice()) fn(m.data);
  }, { signal: ac.signal });

  // o terminal dá o foco ao iframe, não a um campo: ao ganhar o foco sem
  // nada focado, volta ao último campo usado (ou ao [autofocus])
  let lastFocus = null;
  document.addEventListener('focusin', (e) => {
    if (e.target instanceof HTMLElement) lastFocus = e.target;
  }, { signal: ac.signal });
  function focusField() {
    const a = document.activeElement;
    if (a && a !== document.body && a !== document.documentElement) return;
    const t = lastFocus && lastFocus.isConnected ? lastFocus : document.querySelector('[autofocus]');
    if (t) t.focus();
  }
  window.addEventListener('focus', focusField, { signal: ac.signal });

  // Esc fecha o painel, a menos que o plugin trate a tecla (preventDefault)
  window.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && !e.defaultPrevented) req('close');
  }, { signal: ac.signal });

  window.glz = {
    selection: () => req('selection'),
    storage: {
      get: (key) => req('storage.get', { key }),
      set: (key, value) => req('storage.set', { key, value: value === undefined ? null : value }),
      keys: () => req('storage.keys'),
    },
    paste: (text) => req('paste', { text: String(text) }),
    copy: (text) => req('copy', { text: String(text) }),
    toast: (text) => req('toast', { text: String(text) }),
    call: (fn, input) => req('call', { fn, input: input === undefined ? '' : typeof input === 'string' ? input : JSON.stringify(input) }),
    close: () => req('close'),
    on(ev, fn) {
      if (!handlers[ev] || typeof fn !== 'function') return;
      handlers[ev].push(fn);
      if (ev in last) fn(last[ev]);
    },
    _off: () => ac.abort(),
  };
})();
