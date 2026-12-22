// painel do csv-table: tabela da seleção, ordenação e cópia
(function () {
  'use strict';
  var MAX = 1000;
  var input = document.getElementById('input'), table = document.getElementById('table'),
    note = document.getElementById('note'), delim = document.getElementById('delim'), header = document.getElementById('header');
  var rows = null, sortCol = -1, desc = false;

  function view() { return rows && sortCol >= 0 ? GlzCsv.sort(rows, sortCol, desc, header.checked) : rows; }

  function render() {
    table.innerHTML = '';
    note.textContent = '';
    if (!rows || !rows.length) return;
    var r = view(), cols = GlzCsv.names(r, header.checked), body = header.checked ? r.slice(1) : r;
    var thead = GlzKit.el('thead'), tr = GlzKit.el('tr');
    cols.forEach(function (c, i) {
      var th = GlzKit.el('th', '', c + (i === sortCol ? (desc ? ' ▾' : ' ▴') : ''));
      th.title = 'Ordenar';
      th.addEventListener('click', function () {
        if (sortCol === i) desc = !desc; else { sortCol = i; desc = false; }
        render();
      });
      tr.appendChild(th);
    });
    thead.appendChild(tr);
    var tbody = GlzKit.el('tbody');
    body.slice(0, MAX).forEach(function (row) {
      var t = GlzKit.el('tr');
      for (var i = 0; i < cols.length; i++) t.appendChild(GlzKit.el('td', '', row[i] === undefined ? '' : row[i]));
      tbody.appendChild(t);
    });
    table.appendChild(thead);
    table.appendChild(tbody);
    var n = body.length;
    note.textContent = n + (n === 1 ? ' linha' : ' linhas') + ' × ' + cols.length + (cols.length === 1 ? ' coluna' : ' colunas') +
      (n > MAX ? ' · mostrando ' + MAX : '');
  }

  function update() {
    var r = GlzCsv.parse(input.value, delim.value || undefined);
    if (r.error) { rows = null; GlzKit.showError(r.error); } else { rows = input.value.trim() ? r.rows : null; GlzKit.showError(''); }
    if (rows && sortCol >= GlzCsv.width(rows)) sortCol = -1;
    render();
  }

  input.addEventListener('input', GlzKit.debounce(update, 200));
  delim.addEventListener('change', update);
  header.addEventListener('change', render);
  GlzKit.onOpenSelection(function (s) { if (s) input.value = s; sortCol = -1; update(); });
  function md() { return rows ? GlzCsv.toMarkdown(view(), header.checked) : ''; }
  document.getElementById('json').addEventListener('click', function () { if (rows) glz.copy(GlzCsv.toJSON(view(), header.checked)); });
  document.getElementById('md').addEventListener('click', function () { var t = md(); if (t) glz.copy(t); });
  GlzKit.bindOutput(md);
})();
