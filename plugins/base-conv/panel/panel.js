// painel do base-conv
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var dec = '';
  function update() {
    var t = $('input').value, r = t.trim() ? GlzBase.parse(t, $('base').value) : null;
    GlzKit.showError(r && r.error ? r.error : '');
    var ok = r && !r.error;
    dec = ok ? r.n.toString() : '';
    GlzRows.show($('table'), ok ? GlzBase.rows(r.n) : []);
    $('note').textContent = ok && $('base').value === 'auto' ? 'lido na base ' + r.base : '';
  }
  $('input').addEventListener('input', GlzKit.debounce(update, 150));
  $('base').addEventListener('change', update);
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = s.trim(); update(); });
  $('paste').addEventListener('click', function () { if (dec) glz.paste(dec); });
})();
