// count.js: contagens de um texto
var GlzCount = (function () {
  'use strict';
  var seg = typeof Intl !== 'undefined' && Intl.Segmenter ? new Intl.Segmenter('pt', { granularity: 'grapheme' }) : null;

  // caracteres como a gente vê (grafemas: 👍🏽 e e+◌́ contam 1)
  function graphemes(s) {
    if (!seg) return Array.from(s);
    var out = [];
    for (var it = seg.segment(s)[Symbol.iterator](), x = it.next(); !x.done; x = it.next()) out.push(x.value.segment);
    return out;
  }

  function count(s) {
    var g = graphemes(s);
    var words = s.match(/[\p{L}\p{N}]+(?:['’-][\p{L}\p{N}]+)*/gu) || [];
    var lines = s === '' ? 0 : s.split('\n').length - (s[s.length - 1] === '\n' ? 1 : 0);
    var fmt = function (n) { return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, '.'); };
    return [
      { label: 'Caracteres', value: fmt(g.length) },
      { label: 'Pontos de código', value: fmt(Array.from(s).length) },
      { label: 'Palavras', value: fmt(words.length) },
      { label: 'Linhas', value: fmt(lines) },
      { label: 'Bytes (UTF-8)', value: fmt(new TextEncoder().encode(s).length) },
      { label: 'Sem espaços', value: fmt(g.filter(function (c) { return !/^\s+$/.test(c); }).length) }
    ];
  }

  return { count: count };
})();
