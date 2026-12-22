// uuid.js: UUID v4 e v7 (RFC 9562) e ULID, com crypto.getRandomValues
var GlzUuid = (function () {
  'use strict';

  function crand(n) { return crypto.getRandomValues(new Uint8Array(n)); }
  function hex(b) {
    var s = '';
    for (var i = 0; i < b.length; i++) s += (b[i] < 16 ? '0' : '') + b[i].toString(16);
    return s.slice(0, 8) + '-' + s.slice(8, 12) + '-' + s.slice(12, 16) + '-' + s.slice(16, 20) + '-' + s.slice(20);
  }
  function setTime(b, now) { // 48 bits de milissegundos, big-endian
    for (var i = 5; i >= 0; i--) { b[i] = now % 256; now = Math.floor(now / 256); }
  }
  function mark(b, v) { b[6] = (b[6] & 0x0f) | (v << 4); b[8] = (b[8] & 0x3f) | 0x80; return b; }

  function v4(rand) { return hex(mark(rand(16), 4)); }

  function v7bytes(now, rand) { var b = rand(16); setTime(b, now); return mark(b, 7); }
  function v7(now, rand) { return hex(v7bytes(now, rand)); }

  // soma 1 nos 74 bits aleatórios do v7 (sem tocar versão e variante);
  // false se estourou
  function bump(b) {
    for (var i = 15; i >= 9; i--) { if (b[i] < 255) { b[i]++; return true; } b[i] = 0; }
    if ((b[8] & 0x3f) < 0x3f) { b[8]++; return true; }
    b[8] &= 0xc0;
    if (b[7] < 255) { b[7]++; return true; }
    b[7] = 0;
    if ((b[6] & 0x0f) < 0x0f) { b[6]++; return true; }
    b[6] &= 0xf0;
    return false;
  }

  var CROCK = '0123456789ABCDEFGHJKMNPQRSTVWXYZ';
  function ulid(now, rand) {
    var s = '', t = now, i;
    for (i = 0; i < 10; i++) { s = CROCK[t % 32] + s; t = Math.floor(t / 32); }
    var r = rand(10), acc = 0, bits = 0;
    for (i = 0; i < 10; i++) {
      acc = (acc << 8) | r[i];
      bits += 8;
      while (bits >= 5) { bits -= 5; s += CROCK[(acc >> bits) & 31]; }
      acc &= (1 << bits) - 1;
    }
    return s;
  }

  // vários de uma vez; v7 do mesmo milissegundo sai em ordem crescente
  function make(kind, count, upper) {
    count = Math.max(1, Math.min(1000, Math.floor(count) || 1));
    var out = [], last = null, lastMs = -1;
    for (var i = 0; i < count; i++) {
      var id;
      if (kind === 'v7') {
        var now = Date.now();
        if (last && now <= lastMs && bump(last)) id = hex(last);
        else {
          // milissegundo novo (ou contador estourou: passa para o próximo)
          lastMs = last && now <= lastMs ? lastMs + 1 : now;
          last = v7bytes(lastMs, crand);
          id = hex(last);
        }
      } else id = kind === 'ulid' ? ulid(Date.now(), crand) : v4(crand);
      out.push(upper ? id.toUpperCase() : kind === 'ulid' ? id : id.toLowerCase());
    }
    return out;
  }

  return { v4: v4, v7: v7, ulid: ulid, make: make };
})();
