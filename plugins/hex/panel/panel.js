// painel do hex
(function () {
  'use strict';
  var mode = document.getElementById('mode');
  GlzKit.converter(function (text) {
    if (!text) return { out: '' };
    var r = GlzHex.run(text, mode.value, document.getElementById('sep').value);
    return r.dump !== undefined ? { out: r.dump, note: 'não é texto UTF-8; dump dos bytes' } : r;
  }, { onOpen: function (s) { mode.value = GlzHex.looks(s) ? 'dec' : 'enc'; } });
})();
