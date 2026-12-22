// painel do password: gera ao abrir, ao mudar uma opção e em "Gerar de novo"
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var last = '';
  function generate() {
    var phrase = $('mode').value === 'phrase', rand = function (n) { return crypto.getRandomValues(new Uint8Array(n)); };
    $('passopts').hidden = phrase;
    $('phraseopts').hidden = !phrase;
    var bits;
    if (phrase) {
      var n = Number($('words').value) || 5;
      last = GlzPass.phrase(n, $('sep').value, rand);
      bits = GlzPass.bits(Math.max(3, Math.min(12, n)), GlzWords.length);
    } else {
      var sets = { lower: $('lower').checked, upper: $('upperc').checked, digits: $('digits').checked, symbols: $('symbols').checked };
      last = GlzPass.password(Number($('len').value) || 20, sets, $('noamb').checked, rand);
      bits = GlzPass.bits(last.length, GlzPass.pool(sets, $('noamb').checked).length);
    }
    $('out').textContent = last;
    $('note').textContent = last ? '~ ' + Math.floor(bits) + ' bits' : 'escolha pelo menos uma classe';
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
