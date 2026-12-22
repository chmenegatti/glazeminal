// painel do cidr: tabela da rede do endereço digitado
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var net = '';
  function update() {
    var t = $('input').value.trim(), r = t ? GlzCidr.info(t) : { rows: [], cidr: '' };
    GlzKit.showError(r.error || '');
    net = r.error ? '' : r.cidr;
    GlzRows.show($('table'), r.error ? [] : r.rows);
  }
  $('input').addEventListener('input', GlzKit.debounce(update, 200));
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = s.trim().split(/\s+/)[0]; update(); });
  $('paste').addEventListener('click', function () { if (net) glz.paste(net); });
})();
