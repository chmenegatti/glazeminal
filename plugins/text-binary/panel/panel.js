// painel do text-binary
(function () {
  'use strict';
  var mode = document.getElementById('mode');
  GlzKit.converter(function (text) {
    if (!text) return { out: '' };
    var r = GlzBin.run(text, mode.value);
    return r.dump !== undefined ? { out: r.dump, note: 'não é texto UTF-8; dump dos bytes' } : r;
  }, { onOpen: function (s) { mode.value = GlzBin.looks(s) ? 'dec' : 'enc'; } });
})();
