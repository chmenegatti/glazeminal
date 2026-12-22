// jwt.js: decodifica JWT e confere assinatura HS256/384/512 (com GlzBytes
// e GlzHash). Nada sai da máquina e o segredo não é guardado.
var GlzJwt = (function () {
  'use strict';

  function part(seg, what) {
    var b, t, v;
    try { b = GlzBytes.fromB64(seg); } catch (e) { b = null; }
    t = b && GlzBytes.text(b);
    try { v = t !== null && t !== undefined ? JSON.parse(t) : null; } catch (e) { v = null; }
    if (!v || typeof v !== 'object' || Array.isArray(v)) throw new Error(what + ' não é JSON em base64url');
    return v;
  }

  var UNITS = [['year', 31536000], ['month', 2592000], ['day', 86400], ['hour', 3600], ['minute', 60], ['second', 1]];
  function rel(sec, nowSec) {
    var d = sec - nowSec, a = Math.abs(d), rtf = new Intl.RelativeTimeFormat('pt-BR', { numeric: 'always' });
    for (var i = 0; i < UNITS.length; i++) {
      if (a >= UNITS[i][1] || i === UNITS.length - 1) return rtf.format(Math.round(d / UNITS[i][1]), UNITS[i][0]);
    }
  }
  function isoLocal(ms) {
    var d = new Date(ms), off = -d.getTimezoneOffset(), s = off >= 0 ? '+' : '-', a = Math.abs(off);
    function p(n) { return (n < 10 ? '0' : '') + n; }
    return d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate()) + 'T' + p(d.getHours()) + ':' + p(d.getMinutes()) +
      ':' + p(d.getSeconds()) + s + p(Math.floor(a / 60)) + ':' + p(a % 60);
  }

  function decode(token, now) {
    now = now === undefined ? Date.now() : now;
    var t = token.trim().replace(/^bearer\s+/i, '').replace(/\s/g, ''), p = t.split('.');
    if (p.length !== 3) return { error: 'JWT tem três partes separadas por ponto' };
    var header, payload, sig;
    try { header = part(p[0], 'cabeçalho'); payload = part(p[1], 'payload'); } catch (e) { return { error: e.message }; }
    try { sig = GlzBytes.fromB64(p[2]); } catch (e) { return { error: 'assinatura não é base64url' }; }
    var times = [];
    ['exp', 'iat', 'nbf'].forEach(function (k) {
      if (typeof payload[k] === 'number') times.push({ name: k, date: isoLocal(payload[k] * 1000), rel: rel(payload[k], now / 1000) });
    });
    return { header: header, payload: payload, sig: sig, signed: p[0] + '.' + p[1], times: times,
      expired: typeof payload.exp === 'number' && payload.exp * 1000 < now };
  }

  var ALGS = { HS256: 'sha256', HS384: 'sha384', HS512: 'sha512' };
  function verify(d, secret, secretB64) {
    var alg = ALGS[d.header.alg];
    if (!alg) return 'unsupported';
    var key;
    try { key = secretB64 ? GlzBytes.fromB64(secret) : GlzBytes.utf8(secret); } catch (e) { return 'bad'; }
    var mac = GlzHash.hmac(alg, key, GlzBytes.utf8(d.signed)), diff = mac.length ^ d.sig.length;
    for (var i = 0; i < mac.length; i++) diff |= mac[i] ^ (d.sig[i] | 0); // tempo constante
    return diff === 0 ? 'ok' : 'bad';
  }

  return { decode: decode, verify: verify };
})();
