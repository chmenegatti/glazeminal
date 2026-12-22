// time.js: datas para os painéis do catálogo (tempo relativo em português e
// ISO 8601 com o offset de um fuso). O build copia este arquivo para o
// painel que o usa no index.html.
var GlzTime = (function () {
  'use strict';

  var UNITS = [['year', 31536000], ['month', 2592000], ['day', 86400], ['hour', 3600], ['minute', 60], ['second', 1]];

  // "há 3 horas", "em 2 dias"
  function rel(sec, nowSec) {
    var d = sec - nowSec, a = Math.abs(d), rtf = new Intl.RelativeTimeFormat('pt-BR', { numeric: 'always' });
    for (var i = 0; i < UNITS.length; i++) {
      if (a >= UNITS[i][1] || i === UNITS.length - 1) return rtf.format(Math.round(d / UNITS[i][1]), UNITS[i][0]);
    }
  }

  // 2023-11-14T19:13:20-03:00 no fuso tz (sem tz: o do sistema)
  function iso(ms, tz) {
    var o = { hourCycle: 'h23', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit',
      second: '2-digit', timeZoneName: 'longOffset' };
    if (tz) o.timeZone = tz;
    var p = {};
    new Intl.DateTimeFormat('en-US', o).formatToParts(new Date(ms)).forEach(function (x) { p[x.type] = x.value; });
    var off = (p.timeZoneName || '').replace('GMT', '') || '+00:00';
    return p.year + '-' + p.month + '-' + p.day + 'T' + p.hour + ':' + p.minute + ':' + p.second + off;
  }

  return { rel: rel, iso: iso };
})();
