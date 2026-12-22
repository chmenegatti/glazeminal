// b64.js: base64 e base64url de texto UTF-8 (com GlzBytes)
var GlzB64 = (function () {
  'use strict';

  // mode: 'enc' | 'dec'. Decodificado que não é UTF-8 volta em hex.
  function run(text, mode, url) {
    if (mode === 'enc') return { out: GlzBytes.toB64(GlzBytes.utf8(text), url) };
    var b;
    try { b = GlzBytes.fromB64(text); } catch (e) { return { error: e.message }; }
    var t = GlzBytes.text(b);
    return t === null ? { out: '', hex: GlzBytes.toHex(b) } : { out: t };
  }

  // parece base64 já codificado: só o alfabeto, 8+ caracteres e vira texto
  function looks(text) {
    var t = text.trim();
    if (t.length < 8 || !/^[A-Za-z0-9+/_\-\s]+={0,2}$/.test(t)) return false;
    var r = run(t, 'dec');
    return !r.error && !r.hex && r.out !== '' && !/[\u0000-\u0008\u000e-\u001f]/.test(r.out);
  }

  return { run: run, looks: looks };
})();
