// pass.js: senha e frase-senha com crypto.getRandomValues, sem viés
var GlzPass = (function () {
  'use strict';

  var SETS = { lower: 'abcdefghijklmnopqrstuvwxyz', upper: 'ABCDEFGHIJKLMNOPQRSTUVWXYZ', digits: '0123456789',
    symbols: '!@#$%&*-_=+?.,:;' };
  var AMBIGUOUS = /[0O1lI]/g;

  // inteiro em [0, n) sem viés: descarta o resto que não divide 65536
  function randInt(n, rand) {
    var limit = 65536 - (65536 % n);
    for (;;) {
      var b = rand(2), v = (b[0] << 8) | b[1];
      if (v < limit) return v % n;
    }
  }

  function chars(name, noAmb) { return noAmb ? SETS[name].replace(AMBIGUOUS, '') : SETS[name]; }
  function pool(sets, noAmb) {
    return Object.keys(SETS).filter(function (k) { return sets[k]; }).map(function (k) { return chars(k, noAmb); }).join('');
  }

  // pelo menos um caractere de cada classe escolhida, em posição sorteada
  function password(len, sets, noAmb, rand) {
    var names = Object.keys(SETS).filter(function (k) { return sets[k]; });
    if (!names.length) return '';
    var all = pool(sets, noAmb), out = [];
    len = Math.max(4, names.length, Math.min(128, len));
    names.forEach(function (k) { var c = chars(k, noAmb); out.push(c[randInt(c.length, rand)]); });
    while (out.length < len) out.push(all[randInt(all.length, rand)]);
    for (var i = out.length - 1; i > 0; i--) { var j = randInt(i + 1, rand), t = out[i]; out[i] = out[j]; out[j] = t; }
    return out.join('');
  }

  function phrase(n, sep, rand) {
    var out = [];
    for (var i = 0; i < Math.max(3, Math.min(12, n)); i++) out.push(GlzWords[randInt(GlzWords.length, rand)]);
    return out.join(sep);
  }

  function bits(len, alphabet) { return alphabet > 1 ? len * Math.log2(alphabet) : 0; }

  return { password: password, phrase: phrase, bits: bits, pool: pool };
})();
