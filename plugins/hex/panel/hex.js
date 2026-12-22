// hex.js: texto ↔ hex e dump no formato do xxd (GlzBytes.dump)
var GlzHex = (function () {
  'use strict';

  var dump = GlzBytes.dump;

  function run(text, mode, sep) {
    if (mode === 'enc') return { out: GlzBytes.toHex(GlzBytes.utf8(text), sep) };
    var b;
    try { b = GlzBytes.fromHex(text); } catch (e) { return { error: e.message }; }
    var t = GlzBytes.text(b);
    return t === null ? { out: '', dump: dump(b) } : { out: t };
  }

  function looks(text) {
    var t = text.trim();
    return /^(0x)?[0-9a-f]{2}([\s:,]*(0x)?[0-9a-f]{2})*$/i.test(t) && !run(t, 'dec').error;
  }

  return { run: run, dump: dump, looks: looks };
})();
