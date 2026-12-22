// entities.js: entidades HTML
var GlzEntities = (function () {
  'use strict';

  var BASIC = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };

  // nonAscii: todo caractere acima de 127 vira &#xHEX; (emoji inteiro)
  function encode(text, nonAscii) {
    var out = '';
    for (var it = text[Symbol.iterator](), s = it.next(); !s.done; s = it.next()) {
      var ch = s.value, cp = ch.codePointAt(0);
      out += BASIC[ch] || (nonAscii && cp > 127 ? '&#x' + cp.toString(16) + ';' : ch);
    }
    return out;
  }

  // o próprio navegador decodifica (conhece todas as nomeadas); com o '<'
  // escapado antes, nada vira elemento
  function decode(text) {
    var t = document.createElement('textarea');
    t.innerHTML = text.replace(/</g, '&lt;');
    return t.value;
  }

  function looks(text) { return /&(#\d+|#x[0-9a-f]+|[a-z][a-z0-9]*);/i.test(text); }

  return { encode: encode, decode: decode, looks: looks };
})();
