// painel do jwt: partes, datas e conferência da assinatura com o segredo
// digitado (o segredo nunca vai para o storage)
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var cur = null;
  var NAMES = { exp: 'expira', iat: 'emitido', nbf: 'vale a partir de' };

  function check() {
    var v = $('verdict');
    v.className = '';
    v.textContent = '';
    if (!cur || !$('secret').value) return;
    var r = GlzJwt.verify(cur, $('secret').value, $('b64').checked);
    v.className = r;
    v.textContent = r === 'ok' ? 'assinatura confere' : r === 'bad' ? 'assinatura não confere' : 'só HS256/384/512';
  }

  function update() {
    var text = $('input').value, d;
    try { d = text.trim() ? GlzJwt.decode(text) : null; } catch (e) { d = { error: String((e && e.message) || e) }; }
    cur = d && !d.error ? d : null;
    GlzKit.showError(d && d.error ? d.error : '');
    $('header').textContent = cur ? JSON.stringify(cur.header, null, 2) : '';
    $('payload').textContent = cur ? JSON.stringify(cur.payload, null, 2) : '';
    $('times').innerHTML = '';
    $('note').textContent = cur ? (cur.expired ? 'expirado' : 'alg ' + cur.header.alg) : '';
    (cur ? cur.times : []).forEach(function (t) {
      var li = GlzKit.el('li', t.name === 'exp' && cur.expired ? 'expired' : '', (NAMES[t.name] || t.name) + ': ' + t.date + ' (' + t.rel + ')');
      $('times').appendChild(li);
    });
    check();
  }

  $('input').addEventListener('input', GlzKit.debounce(update, 200));
  $('secret').addEventListener('input', check);
  $('b64').addEventListener('change', check);
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = s; update(); });
  $('copy').addEventListener('click', function () { if (cur) glz.copy(JSON.stringify(cur.payload, null, 2)); });
  $('paste').addEventListener('click', function () { if (cur) glz.paste(JSON.stringify(cur.payload)); });
})();
