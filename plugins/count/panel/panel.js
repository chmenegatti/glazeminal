// painel do count: contagens ao vivo
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  function update() { GlzRows.show($('table'), GlzCount.count($('input').value)); }
  $('input').addEventListener('input', GlzKit.debounce(update, 100));
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = s; update(); });
})();
