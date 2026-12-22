// painel do yaml-json: converte enquanto digita
(function () {
  'use strict';
  var names = { y2j: 'YAML → JSON', j2y: 'JSON → YAML' };
  function val(id) { return document.getElementById(id).value; }
  GlzKit.converter(function (text) {
    var r = GlzYamlJson.convert(text, val('dir'), Number(val('indent')));
    if (r.error) return r;
    return { out: r.out, note: text.trim() ? names[r.dir] : '' };
  });
})();
