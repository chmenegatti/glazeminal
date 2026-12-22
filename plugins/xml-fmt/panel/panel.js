// painel do xml-fmt: formata (ou compacta) e confere enquanto digita
(function () {
  'use strict';
  GlzKit.converter(function (text) {
    if (!text.trim()) return { out: '' };
    var r = document.getElementById('minify').checked ? GlzXml.minify(text)
      : GlzXml.format(text, Number(document.getElementById('indent').value));
    return r.error ? r : { out: r.out, note: 'XML válido' };
  });
})();
