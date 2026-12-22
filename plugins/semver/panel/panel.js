// painel do semver: decompõe a versão; com o segundo campo, compara ou
// testa a faixa
(function () {
  'use strict';
  var b = document.getElementById('b');
  GlzKit.converter(function (text) {
    if (!text.trim()) return { out: '' };
    var v = GlzSemver.parse(text);
    if (!v) return { error: 'versão inválida: use MAIOR.MENOR.CORREÇÃO' };
    var a = GlzSemver.str(v), other = b.value.trim();
    if (!other) {
      return { out: 'maior ' + v.M + ' · menor ' + v.m + ' · correção ' + v.p +
        (v.pre.length ? '\npré-lançamento ' + v.pre.join('.') : '') + (v.build ? '\nbuild ' + v.build : '') };
    }
    var w = GlzSemver.parse(other);
    if (w) {
      var d = GlzSemver.compare(v, w);
      return { out: a + ' ' + (d < 0 ? '<' : d > 0 ? '>' : '=') + ' ' + GlzSemver.str(w), note: d === 0 && (v.build || w.build) ? 'build não conta na ordem' : '' };
    }
    var ok = GlzSemver.satisfies(text, other);
    if (ok === null) return { error: 'faixa inválida: ' + other };
    return { out: a + (ok ? ' satisfaz ' : ' não satisfaz ') + other };
  });
})();
