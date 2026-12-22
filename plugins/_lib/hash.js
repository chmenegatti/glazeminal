// hash.js: MD5, SHA-1, SHA-256, SHA-384, SHA-512 e HMAC, síncronos e só
// com código nosso (o crypto.subtle pode não existir no iframe isolado).
// Entrada e saída em Uint8Array. O build copia este arquivo para o painel
// que o usa no index.html.
var GlzHash = (function () {
  'use strict';

  function rotl(x, c) { return (x << c) | (x >>> (32 - c)); }
  function rotr(x, c) { return (x >>> c) | (x << (32 - c)); }
  function get32be(p, i) { return (p[i] << 24) | (p[i + 1] << 16) | (p[i + 2] << 8) | p[i + 3]; }
  function get32le(p, i) { return p[i] | (p[i + 1] << 8) | (p[i + 2] << 16) | (p[i + 3] << 24); }
  function put32be(p, i, v) { p[i] = v >>> 24; p[i + 1] = v >>> 16; p[i + 2] = v >>> 8; p[i + 3] = v; }
  function put32le(p, i, v) { p[i] = v; p[i + 1] = v >>> 8; p[i + 2] = v >>> 16; p[i + 3] = v >>> 24; }

  // 0x80, zeros e o tamanho em bits no fim do último bloco
  function pad(b, bs, lf, le) {
    var n = b.length, total = Math.ceil((n + 1 + lf) / bs) * bs, p = new Uint8Array(total);
    p.set(b);
    p[n] = 0x80;
    var bits = n * 8, hi = Math.floor(bits / 4294967296), lo = bits >>> 0;
    if (le) { put32le(p, total - 8, lo); put32le(p, total - 4, hi); } else { put32be(p, total - 8, hi); put32be(p, total - 4, lo); }
    return p;
  }

  // constantes dos SHA-2: bits das raízes quadradas e cúbicas dos primos,
  // calculadas com inteiros exatos (BigInt) em vez de copiadas à mão
  var primes = [];
  for (var c = 2; primes.length < 80; c++) {
    var ok = true;
    for (var j = 0; j < primes.length && primes[j] * primes[j] <= c; j++) if (c % primes[j] === 0) { ok = false; break; }
    if (ok) primes.push(c);
  }
  function iroot(n, k) { // piso da raiz k-ésima de n (Newton, descendo de cima)
    var kb = BigInt(k), k1 = BigInt(k - 1);
    var x = BigInt(1) << BigInt(Math.ceil(n.toString(2).length / k) + 1);
    for (;;) {
      var y = (k1 * x + n / (x ** k1)) / kb;
      if (y >= x) return x;
      x = y;
    }
  }
  function frac(p, k, bits) { // primeiros `bits` bits da parte fracionária de p^(1/k)
    return iroot(BigInt(p) << BigInt(bits * k), k) & ((BigInt(1) << BigInt(bits)) - BigInt(1));
  }
  function n32(x) { return Number(x) | 0; }
  var K256 = [], H256 = [], K512h = [], K512l = [], H512 = [], H384 = [];
  for (var i = 0; i < 80; i++) {
    var k5 = frac(primes[i], 3, 64);
    K512h.push(n32(k5 >> BigInt(32)));
    K512l.push(n32(k5 & BigInt(0xffffffff)));
    if (i < 64) K256.push(n32(frac(primes[i], 3, 32)));
  }
  for (i = 0; i < 16; i++) {
    var h5 = frac(primes[i], 2, 64), dst = i < 8 ? H512 : H384;
    dst.push(n32(h5 >> BigInt(32)), n32(h5 & BigInt(0xffffffff)));
    if (i < 8) H256.push(n32(frac(primes[i], 2, 32)));
  }
  var KMD5 = [], SMD5 = [7, 12, 17, 22, 5, 9, 14, 20, 4, 11, 16, 23, 6, 10, 15, 21];
  for (i = 0; i < 64; i++) KMD5.push(Math.floor(Math.abs(Math.sin(i + 1)) * 4294967296) | 0);

  function md5(data) {
    var p = pad(data, 64, 8, true), a0 = 0x67452301, b0 = 0xefcdab89 | 0, c0 = 0x98badcfe | 0, d0 = 0x10325476, M = new Int32Array(16);
    for (var off = 0; off < p.length; off += 64) {
      for (var j = 0; j < 16; j++) M[j] = get32le(p, off + 4 * j);
      var A = a0, B = b0, C = c0, D = d0;
      for (var i = 0; i < 64; i++) {
        var F, g, r = i >> 4;
        if (r === 0) { F = (B & C) | (~B & D); g = i; }
        else if (r === 1) { F = (D & B) | (~D & C); g = (5 * i + 1) & 15; }
        else if (r === 2) { F = B ^ C ^ D; g = (3 * i + 5) & 15; }
        else { F = C ^ (B | ~D); g = (7 * i) & 15; }
        F = (F + A + KMD5[i] + M[g]) | 0;
        A = D; D = C; C = B;
        B = (B + rotl(F, SMD5[r * 4 + (i & 3)])) | 0;
      }
      a0 = (a0 + A) | 0; b0 = (b0 + B) | 0; c0 = (c0 + C) | 0; d0 = (d0 + D) | 0;
    }
    var out = new Uint8Array(16);
    put32le(out, 0, a0); put32le(out, 4, b0); put32le(out, 8, c0); put32le(out, 12, d0);
    return out;
  }

  function sha1(data) {
    var p = pad(data, 64, 8, false), h = [0x67452301, 0xefcdab89 | 0, 0x98badcfe | 0, 0x10325476, 0xc3d2e1f0 | 0], w = new Int32Array(80);
    for (var off = 0; off < p.length; off += 64) {
      for (var j = 0; j < 16; j++) w[j] = get32be(p, off + 4 * j);
      for (j = 16; j < 80; j++) w[j] = rotl(w[j - 3] ^ w[j - 8] ^ w[j - 14] ^ w[j - 16], 1);
      var a = h[0], b = h[1], c = h[2], d = h[3], e = h[4];
      for (var i = 0; i < 80; i++) {
        var f, k;
        if (i < 20) { f = (b & c) | (~b & d); k = 0x5a827999; }
        else if (i < 40) { f = b ^ c ^ d; k = 0x6ed9eba1; }
        else if (i < 60) { f = (b & c) | (b & d) | (c & d); k = 0x8f1bbcdc | 0; }
        else { f = b ^ c ^ d; k = 0xca62c1d6 | 0; }
        var t = (rotl(a, 5) + f + e + k + w[i]) | 0;
        e = d; d = c; c = rotl(b, 30); b = a; a = t;
      }
      h[0] = (h[0] + a) | 0; h[1] = (h[1] + b) | 0; h[2] = (h[2] + c) | 0; h[3] = (h[3] + d) | 0; h[4] = (h[4] + e) | 0;
    }
    var out = new Uint8Array(20);
    for (j = 0; j < 5; j++) put32be(out, 4 * j, h[j]);
    return out;
  }

  function sha256(data) {
    var p = pad(data, 64, 8, false), h = H256.slice(), w = new Int32Array(64);
    for (var off = 0; off < p.length; off += 64) {
      for (var j = 0; j < 16; j++) w[j] = get32be(p, off + 4 * j);
      for (j = 16; j < 64; j++) {
        var x = w[j - 15], y = w[j - 2];
        var s0 = rotr(x, 7) ^ rotr(x, 18) ^ (x >>> 3), s1 = rotr(y, 17) ^ rotr(y, 19) ^ (y >>> 10);
        w[j] = (w[j - 16] + s0 + w[j - 7] + s1) | 0;
      }
      var a = h[0], b = h[1], c = h[2], d = h[3], e = h[4], f = h[5], g = h[6], hh = h[7];
      for (var i = 0; i < 64; i++) {
        var S1 = rotr(e, 6) ^ rotr(e, 11) ^ rotr(e, 25), ch = (e & f) ^ (~e & g);
        var t1 = (hh + S1 + ch + K256[i] + w[i]) | 0;
        var S0 = rotr(a, 2) ^ rotr(a, 13) ^ rotr(a, 22), maj = (a & b) ^ (a & c) ^ (b & c);
        var t2 = (S0 + maj) | 0;
        hh = g; g = f; f = e; e = (d + t1) | 0; d = c; c = b; b = a; a = (t1 + t2) | 0;
      }
      h[0] = (h[0] + a) | 0; h[1] = (h[1] + b) | 0; h[2] = (h[2] + c) | 0; h[3] = (h[3] + d) | 0;
      h[4] = (h[4] + e) | 0; h[5] = (h[5] + f) | 0; h[6] = (h[6] + g) | 0; h[7] = (h[7] + hh) | 0;
    }
    var out = new Uint8Array(32);
    for (j = 0; j < 8; j++) put32be(out, 4 * j, h[j]);
    return out;
  }

  // SHA-512 com cada palavra de 64 bits em dois inteiros de 32 (alto, baixo)
  var T32 = 4294967296;
  function sha512core(data, H0, outLen) {
    var p = pad(data, 128, 16, false), H = H0.slice(), W = new Int32Array(160);
    for (var off = 0; off < p.length; off += 128) {
      for (var j = 0; j < 16; j++) { W[2 * j] = get32be(p, off + 8 * j); W[2 * j + 1] = get32be(p, off + 8 * j + 4); }
      for (j = 16; j < 80; j++) {
        var xh = W[2 * (j - 15)], xl = W[2 * (j - 15) + 1];
        var s0h = ((xh >>> 1) | (xl << 31)) ^ ((xh >>> 8) | (xl << 24)) ^ (xh >>> 7);
        var s0l = ((xl >>> 1) | (xh << 31)) ^ ((xl >>> 8) | (xh << 24)) ^ ((xl >>> 7) | (xh << 25));
        xh = W[2 * (j - 2)]; xl = W[2 * (j - 2) + 1];
        var s1h = ((xh >>> 19) | (xl << 13)) ^ ((xl >>> 29) | (xh << 3)) ^ (xh >>> 6);
        var s1l = ((xl >>> 19) | (xh << 13)) ^ ((xh >>> 29) | (xl << 3)) ^ ((xl >>> 6) | (xh << 26));
        var lo = (s0l >>> 0) + (s1l >>> 0) + (W[2 * (j - 16) + 1] >>> 0) + (W[2 * (j - 7) + 1] >>> 0);
        W[2 * j] = (s0h + s1h + W[2 * (j - 16)] + W[2 * (j - 7)] + Math.floor(lo / T32)) | 0;
        W[2 * j + 1] = lo | 0;
      }
      var ah = H[0], al = H[1], bh = H[2], bl = H[3], ch = H[4], cl = H[5], dh = H[6], dl = H[7];
      var eh = H[8], el = H[9], fh = H[10], fl = H[11], gh = H[12], gl = H[13], hh = H[14], hl = H[15];
      for (var i = 0; i < 80; i++) {
        var S1h = ((eh >>> 14) | (el << 18)) ^ ((eh >>> 18) | (el << 14)) ^ ((el >>> 9) | (eh << 23));
        var S1l = ((el >>> 14) | (eh << 18)) ^ ((el >>> 18) | (eh << 14)) ^ ((eh >>> 9) | (el << 23));
        var chH = (eh & fh) ^ (~eh & gh), chL = (el & fl) ^ (~el & gl);
        var t1l = (hl >>> 0) + (S1l >>> 0) + (chL >>> 0) + (K512l[i] >>> 0) + (W[2 * i + 1] >>> 0);
        var t1h = (hh + S1h + chH + K512h[i] + W[2 * i] + Math.floor(t1l / T32)) | 0;
        t1l = t1l | 0;
        var S0h = ((ah >>> 28) | (al << 4)) ^ ((al >>> 2) | (ah << 30)) ^ ((al >>> 7) | (ah << 25));
        var S0l = ((al >>> 28) | (ah << 4)) ^ ((ah >>> 2) | (al << 30)) ^ ((ah >>> 7) | (al << 25));
        var mjH = (ah & bh) ^ (ah & ch) ^ (bh & ch), mjL = (al & bl) ^ (al & cl) ^ (bl & cl);
        var t2l = (S0l >>> 0) + (mjL >>> 0);
        var t2h = (S0h + mjH + Math.floor(t2l / T32)) | 0;
        t2l = t2l | 0;
        hh = gh; hl = gl; gh = fh; gl = fl; fh = eh; fl = el;
        var sl = (dl >>> 0) + (t1l >>> 0);
        eh = (dh + t1h + Math.floor(sl / T32)) | 0; el = sl | 0;
        dh = ch; dl = cl; ch = bh; cl = bl; bh = ah; bl = al;
        sl = (t1l >>> 0) + (t2l >>> 0);
        ah = (t1h + t2h + Math.floor(sl / T32)) | 0; al = sl | 0;
      }
      var v = [ah, al, bh, bl, ch, cl, dh, dl, eh, el, fh, fl, gh, gl, hh, hl];
      for (j = 0; j < 16; j += 2) {
        var s = (H[j + 1] >>> 0) + (v[j + 1] >>> 0);
        H[j] = (H[j] + v[j] + Math.floor(s / T32)) | 0;
        H[j + 1] = s | 0;
      }
    }
    var out = new Uint8Array(64);
    for (j = 0; j < 16; j++) put32be(out, 4 * j, H[j]);
    return out.slice(0, outLen);
  }
  function sha512(d) { return sha512core(d, H512, 64); }
  function sha384(d) { return sha512core(d, H384, 48); }

  var algs = { md5: [md5, 64], sha1: [sha1, 64], sha256: [sha256, 64], sha384: [sha384, 128], sha512: [sha512, 128] };

  // HMAC (RFC 2104)
  function hmac(alg, key, msg) {
    var f = algs[alg][0], bs = algs[alg][1];
    if (key.length > bs) key = f(key);
    var ip = new Uint8Array(bs + msg.length), op = new Uint8Array(bs);
    for (var i = 0; i < bs; i++) { var k = i < key.length ? key[i] : 0; ip[i] = k ^ 0x36; op[i] = k ^ 0x5c; }
    ip.set(msg, bs);
    var inner = f(ip), o = new Uint8Array(bs + inner.length);
    o.set(op);
    o.set(inner, bs);
    return f(o);
  }

  return { md5: md5, sha1: sha1, sha256: sha256, sha384: sha384, sha512: sha512, hmac: hmac };
})();
