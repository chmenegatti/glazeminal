// bytes.js: UTF-8, hex e base64 para os painéis do catálogo do Glazeminal.
// O build copia este arquivo para o painel que o usa no index.html.
var GlzBytes = (function () {
  'use strict';

  function utf8(s) { return new TextEncoder().encode(s); }

  // texto dos bytes, ou null se não for UTF-8 válido
  function text(b) {
    try { return new TextDecoder('utf-8', { fatal: true }).decode(b); } catch (e) { return null; }
  }

  function toHex(b, sep) {
    var a = new Array(b.length);
    for (var i = 0; i < b.length; i++) a[i] = (b[i] < 16 ? '0' : '') + b[i].toString(16);
    return a.join(sep || '');
  }

  // aceita espaços, quebras, ':' , ',' e o prefixo 0x de cada grupo
  function fromHex(s) {
    var t = s.replace(/(^|[\s:,])0x/gi, '$1').replace(/[\s:,]/g, '');
    if (t.length % 2 || /[^0-9a-f]/i.test(t)) throw new Error('hex inválido');
    var b = new Uint8Array(t.length / 2);
    for (var i = 0; i < b.length; i++) b[i] = parseInt(t.substr(i * 2, 2), 16);
    return b;
  }

  function toB64(b, url) {
    var s = '';
    for (var i = 0; i < b.length; i += 0x8000) s += String.fromCharCode.apply(null, b.subarray(i, i + 0x8000));
    var r = btoa(s);
    return url ? r.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '') : r;
  }

  // aceita os dois alfabetos, com ou sem '=', com espaços e quebras
  function fromB64(s) {
    var t = s.replace(/\s/g, '').replace(/-/g, '+').replace(/_/g, '/').replace(/=+$/, '');
    if (/[^A-Za-z0-9+/]/.test(t) || t.length % 4 === 1) throw new Error('base64 inválido');
    while (t.length % 4) t += '=';
    var bin = atob(t), b = new Uint8Array(bin.length);
    for (var i = 0; i < bin.length; i++) b[i] = bin.charCodeAt(i);
    return b;
  }

  // 00000000: 4865 6c6c …  Hello… (16 bytes por linha)
  function dump(b) {
    var lines = [];
    for (var off = 0; off < b.length; off += 16) {
      var row = b.subarray(off, off + 16), hex = '', asc = '';
      for (var i = 0; i < row.length; i++) {
        hex += (row[i] < 16 ? '0' : '') + row[i].toString(16) + (i % 2 && i < 15 ? ' ' : '');
        asc += row[i] >= 0x20 && row[i] < 0x7f ? String.fromCharCode(row[i]) : '.';
      }
      var o = off.toString(16);
      lines.push('00000000'.slice(o.length) + o + ': ' + pad(hex.replace(/ $/, ''), 39) + '  ' + asc);
    }
    return lines.join('\n');
  }
  function pad(s, w) { while (s.length < w) s += ' '; return s; }

  return { utf8: utf8, text: text, toHex: toHex, fromHex: fromHex, toB64: toB64, fromB64: fromB64, dump: dump };
})();
