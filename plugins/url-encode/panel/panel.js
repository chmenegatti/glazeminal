// painel do url-encode: converte e, se a entrada é URL, mostra as partes
(function () {
  'use strict';
  var mode = document.getElementById('mode'), table = document.getElementById('parts');
  function showParts(text) {
    table.innerHTML = '';
    var p = GlzUrl.parts(mode.value === 'dec' ? (GlzUrl.run(text, 'dec').out || text) : text) || GlzUrl.parts(text);
    (p || []).forEach(function (x) {
      var tr = GlzKit.el('tr');
      tr.appendChild(GlzKit.el('th', '', x.label));
      tr.appendChild(GlzKit.el('td', '', x.value));
      table.appendChild(tr);
    });
  }
  GlzKit.converter(function (text) {
    showParts(text);
    if (!text) return { out: '' };
    return GlzUrl.run(text, mode.value, document.getElementById('whole').checked);
  }, { onOpen: function (s) { mode.value = GlzUrl.looks(s) ? 'dec' : 'enc'; } });
})();
