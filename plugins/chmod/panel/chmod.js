// chmod.js: modo de arquivo do Unix, octal ↔ rwx (com setuid, setgid e sticky)
var GlzChmod = (function () {
  'use strict';

  // "755", "0644", "4755", "rwxr-xr-x", "-rw-r--r--", "drwxrwxrwt"; null
  // se não for nada disso
  function parse(s) {
    s = s.trim();
    if (/^0?[0-7]{3,4}$/.test(s) && s.replace(/^0(?=\d{3,4}$)/, '').length <= 4) {
      var n = parseInt(s, 8);
      return n <= 0o7777 ? n : null;
    }
    var m = /^[-dlcbps]?([r-][w-][xsS-][r-][w-][xsS-][r-][w-][xtT-])\+?\.?@?$/.exec(s);
    if (!m) return null;
    var p = m[1], mode = 0;
    for (var i = 0; i < 9; i++) {
      var c = p[i], bit = 1 << (8 - i);
      if (c !== '-' && c !== 'S' && c !== 'T') mode |= bit;
    }
    if (/[sS]/.test(p[2])) mode |= 0o4000;
    if (/[sS]/.test(p[5])) mode |= 0o2000;
    if (/[tT]/.test(p[8])) mode |= 0o1000;
    return mode;
  }

  function octal(n) {
    var s = n.toString(8);
    return n > 0o777 ? s : ('00' + s).slice(-3);
  }

  function symbolic(n) {
    var out = '';
    for (var i = 0; i < 9; i++) out += n & (1 << (8 - i)) ? 'rwx'[i % 3] : '-';
    function special(pos, flag, low) {
      var on = out[pos] !== '-';
      if (n & flag) out = out.slice(0, pos) + (on ? low : low.toUpperCase()) + out.slice(pos + 1);
    }
    special(2, 0o4000, 's');
    special(5, 0o2000, 's');
    special(8, 0o1000, 't');
    return out;
  }

  function explain(n) {
    var who = ['dono', 'grupo', 'outros'], verbs = ['ler', 'escrever', 'executar'];
    var parts = who.map(function (w, k) {
      var can = verbs.filter(function (v, j) { return n & (1 << (8 - k * 3 - j)); });
      return w + ': ' + (can.length ? can.join(', ') : 'nada');
    });
    if (n & 0o4000) parts.push('setuid');
    if (n & 0o2000) parts.push('setgid');
    if (n & 0o1000) parts.push('sticky');
    return parts.join(' · ');
  }

  return { parse: parse, octal: octal, symbolic: symbolic, explain: explain };
})();
