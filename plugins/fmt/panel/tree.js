// Lógica do visualizador de JSON (sem DOM): caminhos no estilo jq, busca e
// datas. Script clássico: expõe GlzTree.
var GlzTree = (function () {
  'use strict';

  function pathOf(parts) {
    if (!parts.length) return '.';
    var s = '';
    for (var i = 0; i < parts.length; i++) {
      var p = parts[i];
      if (typeof p === 'number') s += '[' + p + ']';
      else if (/^[A-Za-z_$][\w$]*$/.test(p)) s += '.' + p;
      else s += '[' + JSON.stringify(p) + ']';
    }
    return s;
  }

  function norm(s) {
    return String(s).normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
  }

  // caminhos que aparecem com a busca q: os que casam (chave ou valor) e
  // seus ancestrais; null = sem busca (tudo aparece)
  function filter(value, q) {
    var n = norm(q).trim();
    if (!n) return null;
    var keep = new Set();
    function walk(v, parts, key) {
      var hit = key !== undefined && typeof key === 'string' && norm(key).indexOf(n) >= 0;
      if (v !== null && typeof v === 'object') {
        var any = false;
        if (Array.isArray(v)) {
          for (var i = 0; i < v.length; i++) if (walk(v[i], parts.concat([i]), i)) any = true;
        } else {
          for (var k in v) if (Object.prototype.hasOwnProperty.call(v, k) && walk(v[k], parts.concat([k]), k)) any = true;
        }
        hit = hit || any;
      } else {
        hit = hit || norm(v === null ? 'null' : v).indexOf(n) >= 0;
      }
      if (hit) keep.add(pathOf(parts));
      return hit;
    }
    walk(value, []);
    return keep;
  }

  function fmtDate(sec, locale, tz) {
    var o = { dateStyle: 'short', timeStyle: 'medium' };
    if (tz) o.timeZone = tz;
    return new Intl.DateTimeFormat(locale, o).format(new Date(sec * 1000));
  }

  return { pathOf: pathOf, filter: filter, fmtDate: fmtDate };
})();
