// painel do color: amostra e formatos da cor
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var hexv = '';
  function update() {
    var t = $('input').value.trim(), c = t ? GlzColor.find(t) : null;
    GlzKit.showError(t && !c ? 'não reconheço a cor: use #hex, rgb(), hsl() ou um nome' : '');
    var rows = c ? GlzColor.formats(c) : [];
    hexv = c ? rows[0].value : '';
    $('swatch').style.background = c ? rows[1].value : '';
    GlzRows.show($('table'), rows);
  }
  $('input').addEventListener('input', GlzKit.debounce(update, 150));
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = s.trim(); update(); });
  $('paste').addEventListener('click', function () { if (hexv) glz.paste(hexv); });
})();
