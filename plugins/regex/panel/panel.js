// painel do regex: casamentos destacados no texto e tabela dos grupos
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var MAX = 200000; // texto maior: só os primeiros caracteres
  var forced = null; // expressão arriscada que o usuário mandou rodar
  var ok = ''; // expressão que rodou sem erro (Copiar/Colar)

  function flags() {
    return ['i', 'm', 's', 'u'].filter(function (f) { return $('f-' + f).checked; }).join('');
  }

  function update() {
    var out = $('out'), table = $('groups'), text = $('input').value, src = $('re').value;
    out.textContent = '';
    table.innerHTML = '';
    $('note').textContent = '';
    $('force').hidden = true;
    ok = '';
    if (!src) { GlzKit.showError(''); out.textContent = text; return; }
    if (forced !== src && GlzRegex.risky(GlzRegex.parse(src, '').source)) {
      GlzKit.showError('');
      out.textContent = text;
      $('note').textContent = 'quantificador aninhado pode travar o terminal';
      $('force').hidden = false;
      return;
    }
    var cut = text.length > MAX;
    if (cut) text = text.slice(0, MAX);
    var r = GlzRegex.run(src, flags(), text);
    GlzKit.showError(r.error || '');
    if (r.error) return;
    ok = src;
    var at = 0;
    r.matches.forEach(function (m, n) {
      out.appendChild(document.createTextNode(text.slice(at, m.index)));
      var mk = GlzKit.el('mark', (n % 2 ? 'alt' : '') + (m.text ? '' : ' empty'), m.text);
      mk.title = '#' + (n + 1) + ' em ' + m.index;
      out.appendChild(mk);
      at = m.end;
    });
    out.appendChild(document.createTextNode(text.slice(at)));
    r.matches.slice(0, 100).forEach(function (m, n) {
      var tr = GlzKit.el('tr');
      tr.appendChild(GlzKit.el('th', '', '#' + (n + 1)));
      tr.appendChild(GlzKit.el('td', '', JSON.stringify(m.text)));
      m.groups.forEach(function (g, i) {
        tr.appendChild(GlzKit.el('td', '', (g.name || '$' + (i + 1)) + ' = ' + (g.value === undefined ? '—' : JSON.stringify(g.value))));
      });
      table.appendChild(tr);
    });
    var k = r.matches.length;
    $('note').textContent = (k === 0 ? 'nenhum casamento' : k === 1 ? '1 casamento' : k + ' casamentos') +
      (r.truncated ? ' (parei aqui)' : '') + (cut ? ' · só os primeiros 200 mil caracteres' : '') +
      (k > 100 ? ' · grupos dos 100 primeiros' : '') + (GlzRegex.parse(src, '').literal ? ' · flags do /…/ no lugar das caixas' : '');
  }

  var later = GlzKit.debounce(update, 200);
  $('re').addEventListener('input', later);
  $('input').addEventListener('input', later);
  ['i', 'm', 's', 'u'].forEach(function (f) { $('f-' + f).addEventListener('change', update); });
  $('force').addEventListener('click', function () { forced = $('re').value; update(); });
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = s; update(); $('re').focus(); });
  GlzKit.bindOutput(function () { return ok; });
})();
