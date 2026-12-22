// bin.js: texto ↔ binário (bytes UTF-8 em grupos de 8 bits)
var GlzBin = (function () {
  'use strict';

  function run(text, mode) {
    var b = GlzBytes.utf8(text), i;
    if (mode === 'enc') {
      var out = [];
      for (i = 0; i < b.length; i++) out.push(('0000000' + b[i].toString(2)).slice(-8));
      return { out: out.join(' ') };
    }
    var t = text.replace(/\s/g, '');
    if (/[^01]/.test(t)) return { error: 'só 0 e 1' };
    if (t.length % 8) return { error: 'quantidade de bits não é múltipla de 8' };
    var bytes = new Uint8Array(t.length / 8);
    for (i = 0; i < bytes.length; i++) bytes[i] = parseInt(t.substr(i * 8, 8), 2);
    var s = GlzBytes.text(bytes);
    return s === null ? { out: '', dump: GlzBytes.dump(bytes) } : { out: s };
  }

  function looks(text) { var t = text.replace(/\s/g, ''); return t.length >= 8 && t.length % 8 === 0 && !/[^01]/.test(t); }

  return { run: run, looks: looks };
})();
