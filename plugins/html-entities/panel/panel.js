// painel do html-entities
(function () {
  'use strict';
  var mode = document.getElementById('mode');
  GlzKit.converter(function (text) {
    if (!text) return { out: '' };
    return { out: mode.value === 'dec' ? GlzEntities.decode(text) : GlzEntities.encode(text, document.getElementById('nonascii').checked) };
  }, { onOpen: function (s) { mode.value = GlzEntities.looks(s) ? 'dec' : 'enc'; } });
})();
