// painel do chmod: entrada (octal ou rwx) e caixas andam juntas
(function () {
  'use strict';
  function $(id) { return document.getElementById(id); }
  var BITS = [['u-r', 0o400], ['u-w', 0o200], ['u-x', 0o100], ['g-r', 0o40], ['g-w', 0o20], ['g-x', 0o10],
    ['o-r', 0o4], ['o-w', 0o2], ['o-x', 0o1], ['s-u', 0o4000], ['s-g', 0o2000], ['s-t', 0o1000]];
  var mode = null;

  function show() {
    BITS.forEach(function (b) { $('b-' + b[0]).checked = mode !== null && (mode & b[1]) !== 0; });
    $('octal').textContent = mode === null ? '' : GlzChmod.octal(mode);
    $('symbolic').textContent = mode === null ? '' : GlzChmod.symbolic(mode);
    $('explain').textContent = mode === null ? '' : GlzChmod.explain(mode);
  }
  function fromInput() {
    var t = $('input').value;
    mode = t.trim() ? GlzChmod.parse(t) : 0o644;
    GlzKit.showError(mode === null ? 'não reconheço: use 755, 0644 ou rwxr-xr-x' : '');
    show();
  }
  function fromBoxes() {
    mode = 0;
    BITS.forEach(function (b) { if ($('b-' + b[0]).checked) mode |= b[1]; });
    $('input').value = GlzChmod.octal(mode);
    GlzKit.showError('');
    show();
  }
  $('input').addEventListener('input', GlzKit.debounce(fromInput, 150));
  BITS.forEach(function (b) { $('b-' + b[0]).addEventListener('change', fromBoxes); });
  GlzKit.onOpenSelection(function (s) { if (s) $('input').value = s.trim(); fromInput(); });
  $('copy').addEventListener('click', function () { if (mode !== null) glz.copy(GlzChmod.octal(mode)); });
  $('paste').addEventListener('click', function () { if (mode !== null) glz.paste('chmod ' + GlzChmod.octal(mode) + ' '); });
})();
