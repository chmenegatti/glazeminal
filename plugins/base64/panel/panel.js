// painel do base64
(function () {
  'use strict';
  var mode = document.getElementById('mode');
  GlzKit.converter(function (text) {
    if (!text) return { out: '' };
    var r = GlzB64.run(text, mode.value, document.getElementById('url').checked);
    if (r.hex !== undefined) return { out: r.hex, note: 'não é texto UTF-8; bytes em hex' };
    return r;
  }, { onOpen: function (s) { mode.value = GlzB64.looks(s) ? 'dec' : 'enc'; } });
})();
