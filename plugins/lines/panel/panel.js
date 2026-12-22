// painel do lines
(function () {
  'use strict';
  var op = document.getElementById('op'), ci = document.getElementById('ci');
  GlzKit.converter(function (text) {
    if (!text) return { out: '' };
    return GlzLines.run(text, op.value, { ci: ci.checked });
  });
})();
