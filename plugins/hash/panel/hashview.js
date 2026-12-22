// hashview.js: os cinco hashes (ou HMACs) de um texto, em hex
var GlzHashView = (function () {
  'use strict';
  var ALGS = [['MD5', 'md5'], ['SHA-1', 'sha1'], ['SHA-256', 'sha256'], ['SHA-384', 'sha384'], ['SHA-512', 'sha512']];

  function all(text, key) {
    var msg = GlzBytes.utf8(text), k = key ? GlzBytes.utf8(key) : null;
    return ALGS.map(function (a) {
      return { alg: a[0], hex: GlzBytes.toHex(k ? GlzHash.hmac(a[1], k, msg) : GlzHash[a[1]](msg)) };
    });
  }

  return { all: all };
})();
