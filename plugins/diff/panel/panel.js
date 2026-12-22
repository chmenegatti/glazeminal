// painel do diff: A (seleção) contra B, linhas com cor; Copiar dá o diff -u
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var SHOW = 5000; // linhas desenhadas no máximo
  var text = '';
  function update() {
    var out = $('out'), a = $('input').value, b = $('input2').value;
    out.textContent = '';
    text = '';
    $('note').textContent = '';
    var ops = GlzDiff.lines(a, b);
    GlzKit.showError(ops.error || '');
    if (ops.error) return;
    var add = 0, del = 0;
    ops.forEach(function (o) { if (o.t === '+') add++; if (o.t === '-') del++; });
    if (!add && !del) { $('note').textContent = a || b ? 'iguais' : ''; return; }
    text = GlzDiff.unified(ops);
    ops.slice(0, SHOW).forEach(function (o) {
      var cls = o.t === '+' ? 'add' : o.t === '-' ? 'del' : '';
      out.appendChild(GlzKit.el('div', cls, o.t + ' ' + o.s + (o.eol ? '' : '  ⏎̸')));
    });
    if (ops.length > SHOW) out.appendChild(GlzKit.el('div', 'gap', '… mais ' + (ops.length - SHOW) + ' linhas (Copiar leva tudo)'));
    $('note').textContent = '+' + add + ' −' + del;
  }
  var later = GlzKit.debounce(update, 250);
  $('input').addEventListener('input', later);
  $('input2').addEventListener('input', later);
  $('swap').addEventListener('click', function () {
    var t = $('input').value;
    $('input').value = $('input2').value;
    $('input2').value = t;
    update();
  });
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = s; update(); $('input2').focus(); });
  GlzKit.bindOutput(function () { return text; });
})();
