// case.js: palavras de um identificador ou frase, nas caixas comuns
var GlzCase = (function () {
  'use strict';

  // separa por tudo que não é letra/dígito e pela troca de caixa
  // (getHTTPResponse → get HTTP Response); dígito fica com a palavra
  function words(s) {
    return s.replace(/([\p{Ll}\p{N}])(\p{Lu})/gu, '$1 $2')
      .replace(/(\p{Lu})(\p{Lu}\p{Ll})/gu, '$1 $2')
      .split(/[^\p{L}\p{N}]+/u)
      .filter(Boolean);
  }

  function cap(w) { return w.charAt(0).toUpperCase() + w.slice(1).toLowerCase(); }
  var FORMS = [
    ['camelCase', function (w) { return w.map(function (x, i) { return i ? cap(x) : x.toLowerCase(); }).join(''); }],
    ['PascalCase', function (w) { return w.map(cap).join(''); }],
    ['snake_case', function (w) { return w.join('_').toLowerCase(); }],
    ['kebab-case', function (w) { return w.join('-').toLowerCase(); }],
    ['CONSTANTE', function (w) { return w.join('_').toUpperCase(); }],
    ['Título', function (w) { return w.map(cap).join(' '); }]
  ];

  // uma linha de resultado por forma; cada linha da entrada à parte
  function all(s) {
    var ls = s.replace(/\n$/, '').split('\n');
    return FORMS.map(function (f) {
      return { label: f[0], value: ls.map(function (l) { return f[1](words(l)); }).join('\n') };
    });
  }

  return { words: words, all: all };
})();
