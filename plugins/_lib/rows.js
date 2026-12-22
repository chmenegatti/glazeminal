// rows.js: tabela "rótulo | valor | copiar" dos painéis do catálogo. O
// build copia este arquivo para o painel que o usa no index.html.
var GlzRows = (function () {
  'use strict';
  function show(table, rows) {
    table.innerHTML = '';
    rows.forEach(function (r) {
      var tr = GlzKit.el('tr'), td = GlzKit.el('td', 'out', r.value), b = GlzKit.el('button', '', 'copiar');
      td.style.whiteSpace = 'pre-wrap';
      td.style.wordBreak = 'break-all';
      b.addEventListener('click', function () { glz.copy(r.value); });
      tr.appendChild(GlzKit.el('th', '', r.label));
      tr.appendChild(td);
      tr.appendChild(GlzKit.el('td')).appendChild(b);
      table.appendChild(tr);
    });
  }
  return { show: show };
})();
