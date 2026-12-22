// now.js: um instante em vários formatos; entende epoch (s, ms, µs, ns),
// ISO 8601 e RFC 2822 (com GlzTime)
var GlzNow = (function () {
  'use strict';

  // ms desde 1970, ou null; vazio é agora
  function parse(text, now) {
    var t = text.trim();
    if (!t) return now;
    var m = /^([+-]?)(\d+)$/.exec(t);
    if (m) {
      var d = m[2], ms;
      if (d.length <= 11) ms = Number(d) * 1000;
      else if (d.length <= 14) ms = Number(d);
      else if (d.length <= 17) ms = Number(d.slice(0, d.length - 3));
      else if (d.length <= 19) ms = Number(d.slice(0, d.length - 6));
      else return null;
      return m[1] === '-' ? -ms : ms;
    }
    var p = Date.parse(t);
    return isNaN(p) ? null : p;
  }

  function formats(ms, tz, now) {
    var d = new Date(ms), o = { dateStyle: 'full', timeStyle: 'long' };
    if (tz) o.timeZone = tz;
    return [
      { label: 'Epoch (s)', value: String(Math.floor(ms / 1000)) },
      { label: 'Epoch (ms)', value: String(ms) },
      { label: 'ISO 8601 UTC', value: d.toISOString() },
      { label: 'ISO 8601 local', value: GlzTime.iso(ms, tz) },
      { label: 'RFC 2822', value: d.toUTCString().replace(/ GMT$/, ' +0000') },
      { label: 'Por extenso', value: new Intl.DateTimeFormat('pt-BR', o).format(d) },
      { label: 'Relativo', value: GlzTime.rel(ms / 1000, (now === undefined ? Date.now() : now) / 1000) },
    ];
  }

  return { parse: parse, formats: formats };
})();
