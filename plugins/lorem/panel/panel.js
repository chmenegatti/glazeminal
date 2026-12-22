// painel do lorem: gera ao abrir, ao mudar uma opção e em "Gerar de novo"
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var last = '';
  function generate() {
    last = GlzLorem.make($('kind').value, Number($('count').value), $('classic').checked);
    $('out').textContent = last;
  }
  Array.prototype.forEach.call(document.querySelectorAll('input, select'), function (e) {
    e.addEventListener(e.type === 'checkbox' || e.tagName === 'SELECT' ? 'change' : 'input', generate);
  });
  $('again').addEventListener('click', generate);
  glz.on('open', generate);
  $('copy').addEventListener('click', function () { if (last) glz.copy(last); });
  $('paste').addEventListener('click', function () { if (last) glz.paste(last); });
  generate();
})();
