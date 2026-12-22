// painel do cron: explicação e próximas 5 execuções
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var WD = ['dom', 'seg', 'ter', 'qua', 'qui', 'sex', 'sáb'];
  function pad(n) { return (n < 10 ? '0' : '') + n; }
  function fmt(ms) {
    var d = new Date(ms);
    return WD[d.getDay()] + ' ' + pad(d.getDate()) + '/' + pad(d.getMonth() + 1) + '/' + d.getFullYear() + ' ' + pad(d.getHours()) + ':' + pad(d.getMinutes());
  }
  // linha de crontab: os 5 campos (ou o @macro) sem o comando
  function cut(s) {
    var p = s.trim().split('\n')[0].trim().split(/\s+/);
    return p[0] && p[0][0] === '@' ? p[0] : p.slice(0, 5).join(' ');
  }
  var ok = '';
  function update() {
    var e = $('input').value.trim(), list = $('next');
    list.innerHTML = '';
    $('explain').textContent = '';
    $('note').textContent = '';
    ok = '';
    if (!e) { GlzKit.showError(''); return; }
    var x = GlzCron.explain(e);
    if (x.error) { GlzKit.showError(x.error); return; }
    GlzKit.showError('');
    ok = e;
    $('explain').textContent = x;
    var n = GlzCron.next(e, Date.now(), 5);
    n.forEach(function (ms) { list.appendChild(GlzKit.el('li', '', fmt(ms))); });
    if (!n.length) $('note').textContent = 'nunca roda (nos próximos 10 anos)';
  }
  $('input').addEventListener('input', GlzKit.debounce(update, 200));
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = cut(s); update(); });
  GlzKit.bindOutput(function () { return ok; });
})();
