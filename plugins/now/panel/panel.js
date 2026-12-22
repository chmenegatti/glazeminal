// painel do now: o instante da entrada (vazia = agora, atualizando) em
// vários formatos
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var ms = null;
  function update() {
    var t = $('input').value;
    ms = GlzNow.parse(t, Date.now());
    GlzKit.showError(ms === null ? 'não reconheço essa data' : '');
    if (ms === null) { GlzRows.show($('table'), []); $('note').textContent = ''; return; }
    GlzRows.show($('table'), GlzNow.formats(ms));
    $('note').textContent = t.trim() ? '' : 'agora (atualiza a cada segundo)';
  }
  $('input').addEventListener('input', GlzKit.debounce(update, 200));
  setInterval(function () { if (!$('input').value.trim()) update(); }, 1000);
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = s; update(); });
  $('paste').addEventListener('click', function () { if (ms !== null) glz.paste(String(Math.floor(ms / 1000))); });
})();
