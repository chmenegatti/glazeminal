// painel do case: a entrada nas seis caixas, cada uma com copiar
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  function update() { var t = $('input').value; GlzRows.show($('table'), t.trim() ? GlzCase.all(t) : []); }
  $('input').addEventListener('input', GlzKit.debounce(update, 150));
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = s; update(); });
})();
