// Painel do plugin jq: filtro ao vivo sobre o JSON da seleção, saída
// colorida, histórico de filtros e copiar/colar o resultado.
(function () {
  'use strict';
  var J = GlzJq, K = GlzKit;
  var $ = function (id) { return document.getElementById(id); };
  var filter = $('filter'), input = $('input'), out = $('out'), err = $('err'), note = $('note');
  var opts = { raw: $('raw'), compact: $('compact'), slurp: $('slurp') };
  var history = [], hpos = -1, seq = 0, last = '';

  function options() { return { raw: opts.raw.checked, compact: opts.compact.checked, slurp: opts.slurp.checked }; }

  function show(text, raw) {
    out.textContent = '';
    var toks = raw ? [{ t: 'plain', s: text }] : J.tokens(text);
    toks.forEach(function (x) {
      if (x.t === 'ws' || x.t === 'plain') out.appendChild(document.createTextNode(x.s));
      else out.appendChild(K.el('span', x.t, x.s));
    });
  }

  function run() {
    var id = ++seq, o = options();
    var req = { filter: filter.value, input: input.value, slurp: o.slurp, raw: o.raw, compact: o.compact };
    glz.call('run', req).then(function (res) {
      if (id !== seq) return; // resposta velha: o filtro já mudou
      var r = JSON.parse(res);
      if (!r.ok) { err.textContent = r.error || 'erro'; return; }
      err.textContent = '';
      last = r.out || '';
      show(last, o.raw);
      note.textContent = r.truncated ? 'saída cortada em 1 MiB' : '';
    }, function (e) {
      if (id === seq) err.textContent = e && e.message ? e.message : String(e);
    });
  }
  var later = K.debounce(run, 300);

  function remember() {
    history = J.pushHistory(history, filter.value);
    hpos = -1;
    glz.storage.set('history', history).catch(function () {});
  }

  filter.addEventListener('input', later);
  input.addEventListener('input', later);
  Object.keys(opts).forEach(function (k) { opts[k].addEventListener('change', run); });
  filter.addEventListener('keydown', function (e) {
    if (e.key === 'Enter') { e.preventDefault(); run(); remember(); }
    else if (e.key === 'ArrowUp' && history.length) {
      e.preventDefault();
      hpos = Math.min(hpos + 1, history.length - 1);
      filter.value = history[hpos];
    } else if (e.key === 'ArrowDown' && hpos >= 0) {
      e.preventDefault();
      hpos--;
      filter.value = hpos >= 0 ? history[hpos] : '';
    }
  });

  $('copy').addEventListener('click', function () { glz.copy(last); });
  $('paste').addEventListener('click', function () {
    glz.paste(last.replace(/\n$/, '')).catch(function (e) { glz.toast(e && e.message ? e.message : String(e)); });
  });
  $('cmd').addEventListener('click', function () { glz.copy(J.command(filter.value, options())); });

  glz.storage.get('history').then(function (h) { if (Array.isArray(h)) history = h.filter(function (x) { return typeof x === 'string'; }); },
    function () {});
  K.onOpenSelection(function (text) {
    if (text.trim()) input.value = text;
    run();
  });
})();
