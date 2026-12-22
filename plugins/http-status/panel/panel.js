// painel do http-status: busca na tabela de códigos
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var hits = [];
  function update() {
    hits = GlzHttp.find($('input').value);
    var t = $('table');
    t.innerHTML = '';
    hits.forEach(function (s) {
      var tr = GlzKit.el('tr');
      tr.appendChild(GlzKit.el('th', '', String(s.code)));
      tr.appendChild(GlzKit.el('td', '', s.name));
      tr.appendChild(GlzKit.el('td', 'muted', s.desc));
      t.appendChild(tr);
    });
    $('note').textContent = hits.length === 1 ? '' : hits.length ? hits.length + ' códigos' : 'nenhum código';
  }
  $('input').addEventListener('input', GlzKit.debounce(update, 150));
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = s.trim().split('\n')[0]; update(); $('input').select(); });
  // copia a primeira linha da busca; cola só o código
  var c = $('copy'), p = $('paste');
  c.addEventListener('click', function () { if (hits[0]) glz.copy(hits[0].code + ' ' + hits[0].name); });
  p.addEventListener('click', function () { if (hits[0]) glz.paste(String(hits[0].code)); });
})();
