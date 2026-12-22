// painel do hash: os cinco hashes do texto (HMAC com chave)
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var rows = [];
  function update() {
    var t = $('input').value;
    rows = t ? GlzHashView.all(t, $('key').value || null).map(function (r) { return { label: r.alg, value: r.hex }; }) : [];
    GlzRows.show($('table'), rows);
    $('note').textContent = t && $('key').value ? 'HMAC' : '';
  }
  var later = GlzKit.debounce(update, 200);
  $('input').addEventListener('input', later);
  $('key').addEventListener('input', later);
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = s; update(); });
  $('paste').addEventListener('click', function () { if (rows[2]) glz.paste(rows[2].value); });
})();
