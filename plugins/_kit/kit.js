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

  // botões #copy e #paste do painel: copiam ou colam no prompt (sem Enter
  // e sem a quebra de linha final) o texto de get(); sem texto, nada
  function bindOutput(get) {
    var c = document.getElementById('copy'), p = document.getElementById('paste');
    if (c) c.addEventListener('click', function () { var t = get(); if (t) glz.copy(t); });
    if (p) p.addEventListener('click', function () { var t = get().replace(/\n$/, ''); if (t) glz.paste(t); });
  }

  // mensagem na faixa de erro #err ('' limpa)
  function showError(msg) {
    var e = document.getElementById('err');
    if (e) e.textContent = msg || '';
  }

  // painel conversor: #input → run(texto) → #out (com #err e #note).
  // opts.onOpen(seleção) roda ao abrir, antes de converter (ex.: escolher
  // o modo pelo jeito da seleção).
  // run devolve {out, note} ou {error}; roda ao abrir (com a seleção), ao
  // digitar (200 ms depois) e na hora ao trocar select/checkbox/radio.
  // Erro limpa a saída: Copiar e Colar nunca mandam resultado velho.
  function converter(run, opts) {
    var input = document.getElementById('input'), out = document.getElementById('out'),
      note = document.getElementById('note'), last = '';
    function update() {
      var r;
      try { r = run(input.value) || {}; } catch (e) { r = { error: String((e && e.message) || e) }; }
      showError(r.error || '');
      last = r.error ? '' : (r.out || '');
      out.textContent = last;
      if (note) note.textContent = r.error ? '' : (r.note || '');
    }
    var later = debounce(update, 200);
    function choice(t) { return t.tagName === 'SELECT' || t.type === 'checkbox' || t.type === 'radio'; }
    Array.prototype.forEach.call(document.querySelectorAll('input, select, textarea'), function (e) {
      if (choice(e)) e.addEventListener('change', update);
      else e.addEventListener('input', later);
    });
    onOpenSelection(function (s) {
      if (s) input.value = s;
      if (opts && opts.onOpen) opts.onOpen(s);
      update();
    });
    bindOutput(function () { return last; });
    return { update: update };
  }

  return { el: el, debounce: debounce, onOpenSelection: onOpenSelection, bindOutput: bindOutput, showError: showError,
    converter: converter };
})();
