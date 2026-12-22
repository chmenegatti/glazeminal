// painel do json-ts: gera os tipos enquanto digita
(function () {
  'use strict';
  GlzKit.converter(function (text) {
    if (!text.trim()) return { out: '' };
    return GlzJsonTs.generate(text, document.getElementById('root').value, document.getElementById('type').checked);
  });
})();
