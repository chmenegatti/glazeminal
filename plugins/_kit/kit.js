// kit.js: ajudas comuns dos painéis do catálogo do Glazeminal. O build
// copia este arquivo para a pasta de cada painel; inclua depois do glz.js:
// <script src="glz.js"></script><script src="kit.js"></script>
var GlzKit = (function () {
  'use strict';

  function el(tag, cls, text) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined) e.textContent = text;
    return e;
  }

  // fn só roda ms depois da última chamada, com os últimos argumentos
  function debounce(fn, ms) {
    var t = null;
    return function () {
      var args = arguments, self = this;
      clearTimeout(t);
      t = setTimeout(function () { t = null; fn.apply(self, args); }, ms);
    };
  }

  // a cada abertura do painel, entrega a seleção do terminal (ou '' sem
  // seleção ou sem permissão) e os dados do evento open
  function onOpenSelection(cb) {
    glz.on('open', function (data) {
      glz.selection().then(function (s) { cb(typeof s === 'string' ? s : '', data); },
        function () { cb('', data); });
    });
  }

  return { el: el, debounce: debounce, onOpenSelection: onOpenSelection };
})();
