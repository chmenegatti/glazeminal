// rows.js: tabela "rótulo | valor | copiar" dos painéis do catálogo. O
// build copia este arquivo para o painel que o usa no index.html.
var GlzRows = (function () {
  'use strict';
  // mesmos rótulos de antes: só troca os valores (a linha fica; seleção e
  // clique em andamento não se perdem quando o painel atualiza sozinho)
  function show(table, rows) {
    var old = table._glzRows;
    if (old && old.length === rows.length && old.every(function (r, i) { return r.label === rows[i].label; })) {
      rows.forEach(function (r, i) {
        if (old[i].value !== r.value) { old[i].value = r.value; table.rows[i].cells[1].textContent = r.value; }
      });
      return;
    }
    table.innerHTML = '';
    table._glzRows = rows.map(function (r) { return { label: r.label, value: r.value }; });
    table._glzRows.forEach(function (r) {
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
