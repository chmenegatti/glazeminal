// jqview.js: lógica pura do painel do jq (colorir a saída, comando jq
// equivalente, histórico de filtros).
var GlzJq = (function () {
  'use strict';
  var NUM = /^-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/;

  // pedaços da saída JSON (uma ou várias, como o jq imprime) para colorir;
  // texto que não é JSON volta inteiro como 'plain'. Juntar os s devolve
  // o texto original.
  function tokens(text) {
    var out = [], i = 0, n = text.length, m;
    while (i < n) {
      var c = text[i];
      if (c === ' ' || c === '\n' || c === '\t' || c === '\r') {
        var j = i;
        while (j < n && /\s/.test(text[j])) j++;
        out.push({ t: 'ws', s: text.slice(i, j) });
        i = j;
      } else if (c === '"') {
        var k = i + 1;
        while (k < n && text[k] !== '"') k += text[k] === '\\' ? 2 : 1;
        if (k >= n) return [{ t: 'plain', s: text }];
        var s = text.slice(i, k + 1);
        var after = k + 1;
        while (after < n && /\s/.test(text[after])) after++;
        out.push({ t: text[after] === ':' ? 'key' : 'str', s: s });
        i = k + 1;
      } else if ('{}[],:'.indexOf(c) >= 0) {
        out.push({ t: 'punct', s: c });
        i++;
      } else if ((m = NUM.exec(text.slice(i)))) {
        out.push({ t: 'num', s: m[0] });
        i += m[0].length;
      } else if (text.startsWith('true', i) || text.startsWith('false', i)) {
        var w = text.startsWith('true', i) ? 'true' : 'false';
        out.push({ t: 'lit', s: w });
        i += w.length;
      } else if (text.startsWith('null', i)) {
        out.push({ t: 'null', s: 'null' });
        i += 4;
      } else {
        return [{ t: 'plain', s: text }];
      }
    }
    return out;
  }

  function shellQuote(s) { return "'" + String(s).replace(/'/g, "'\\''") + "'"; }

  // o mesmo filtro para rodar no terminal
  function command(filter, o) {
    var flags = (o.raw ? ' -r' : '') + (o.compact ? ' -c' : '') + (o.slurp ? ' -s' : '');
    return 'jq' + flags + ' ' + shellQuote(filter.trim() || '.');
  }

  // f na frente, sem repetir, no máximo 20; filtro vazio não entra
  function pushHistory(list, f) {
    f = String(f || '').trim();
    if (!f) return list.slice();
    return [f].concat(list.filter(function (x) { return x !== f; })).slice(0, 20);
  }

  return { tokens: tokens, shellQuote: shellQuote, command: command, pushHistory: pushHistory };
})();
