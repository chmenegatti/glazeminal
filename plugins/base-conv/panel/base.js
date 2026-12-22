// base.js: inteiros (BigInt, sem limite) entre as bases 2, 8, 10 e 16
var GlzBase = (function () {
  'use strict';
  var PREFIX = { '0b': 2, '0o': 8, '0x': 16 };

  // base 'auto' (prefixo 0b/0o/0x; letras a–f sem prefixo = hex; senão
  // decimal) ou '2', '8', '10', '16'; aceita _ e espaços entre dígitos
  function parse(s, base) {
    s = s.trim().replace(/[_\s]/g, '').toLowerCase();
    var neg = s[0] === '-';
    if (neg || s[0] === '+') s = s.slice(1);
    var b = base === 'auto' ? 0 : +base;
    var p = PREFIX[s.slice(0, 2)];
    if (p && (!b || b === p)) { b = p; s = s.slice(2); }
    if (/[.,]/.test(s)) return { error: 'só inteiros' };
    if (!s) return { error: 'número vazio' };
    if (!b) b = /[a-f]/.test(s) ? 16 : 10;
    var n = 0n, B = BigInt(b);
    for (var i = 0; i < s.length; i++) {
      var d = parseInt(s[i], 36);
      if (isNaN(d) || d >= b) return { error: 'dígito "' + s[i] + '" não existe na base ' + b };
      n = n * B + BigInt(d);
    }
    return { n: neg ? -n : n, base: b };
  }

  function rows(n) {
    var neg = n < 0n, a = neg ? -n : n, sign = neg ? '-' : '';
    return [
      { label: 'Decimal', value: sign + a.toString(10) },
      { label: 'Hexadecimal', value: sign + '0x' + a.toString(16) },
      { label: 'Octal', value: sign + '0o' + a.toString(8) },
      { label: 'Binário', value: sign + '0b' + a.toString(2) },
      { label: 'Bits', value: String(a === 0n ? 0 : a.toString(2).length) }
    ];
  }

  return { parse: parse, rows: rows };
})();
