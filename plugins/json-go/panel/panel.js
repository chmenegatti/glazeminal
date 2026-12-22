// painel do json-go: gera os tipos enquanto digita
(function () {
  'use strict';
  GlzKit.converter(function (text) {
    if (!text.trim()) return { out: '' };
    return GlzJsonGo.generate(text, document.getElementById('root').value, document.getElementById('inline').checked);
  });
})();
