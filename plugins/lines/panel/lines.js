// lines.js: operações sobre as linhas de um texto
var GlzLines = (function () {
  'use strict';
  var coll = new Intl.Collator('pt-BR', { numeric: true, sensitivity: 'base' });

  // sorteio de 0 a n-1 sem viés (crypto, com rejeição)
  function cryptoRand(n) {
    var lim = Math.floor(0x100000000 / n) * n, b = new Uint32Array(1);
    do crypto.getRandomValues(b); while (b[0] >= lim);
    return b[0] % n;
  }

  // op: sort, sort-desc, unique, reverse, shuffle, blank, trim;
  // o.ci ignora maiúsculas e acentos em sort/unique; o.rand para testes
  function run(t, op, o) {
    o = o || {};
    var l = t === '' ? [] : t.replace(/\n$/, '').split('\n'), r;
    var cmp = o.ci ? coll.compare : new Intl.Collator('pt-BR', { numeric: true }).compare;
    switch (op) {
      case 'sort': r = l.slice().sort(cmp); break;
      case 'sort-desc': r = l.slice().sort(function (a, b) { return cmp(b, a); }); break;
      case 'reverse': r = l.slice().reverse(); break;
      case 'unique': {
        var seen = {};
        r = l.filter(function (x) {
          var k = o.ci ? x.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase() : x;
          if (Object.prototype.hasOwnProperty.call(seen, k)) return false;
          seen[k] = true;
          return true;
        });
        break;
      }
      case 'shuffle': {
        var rand = o.rand || cryptoRand;
        r = l.slice();
        for (var i = r.length - 1; i > 0; i--) { var j = rand(i + 1), x = r[i]; r[i] = r[j]; r[j] = x; }
        break;
      }
      case 'blank': r = l.filter(function (x) { return x.trim() !== ''; }); break;
      case 'trim': r = l.map(function (x) { return x.trim(); }); break;
      default: r = l;
    }
    return { out: r.join('\n'), note: l.length === r.length ? l.length + ' linhas' : l.length + ' linhas → ' + r.length };
  }

  return { run: run };
})();
