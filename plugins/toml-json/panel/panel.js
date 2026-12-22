// painel do toml-json: converte enquanto digita
(function () {
  'use strict';
  var names = { t2j: 'TOML → JSON', j2t: 'JSON → TOML' };
  function val(id) { return document.getElementById(id).value; }
  GlzKit.converter(function (text) {
    var r = GlzTomlJson.convert(text, val('dir'), Number(val('indent')));
    if (r.error) return r;
    return { out: r.out, note: text.trim() ? names[r.dir] : '' };
  });
})();
