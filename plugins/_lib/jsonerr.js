// jsonerr.js: erro de JSON com linha e coluna. O JSON.parse do WebKit não
// diz onde errou, então um leitor pequeno acha o ponto. O build copia este
// arquivo para o painel que o usa no index.html.
var GlzJsonErr = (function () {
  'use strict';

  var NUM = /-?(0|[1-9]\d*)(\.\d+)?([eE][+-]?\d+)?/y;

  // índice do primeiro erro de sintaxe, ou -1 se o JSON é válido
  function locate(s) {
    var i = 0, n = s.length;
    function ws() { while (i < n && ' \t\n\r'.indexOf(s[i]) >= 0) i++; }
    function fail() { throw { at: i }; }
    function str() {
      i++;
      for (;;) {
        if (i >= n) fail();
        var c = s[i];
        if (c === '"') { i++; return; }
        if (c === '\\') {
          i++;
          if (s[i] === 'u') { if (!/^[0-9a-fA-F]{4}$/.test(s.substr(i + 1, 4))) fail(); i += 5; continue; }
          if ('"\\/bfnrt'.indexOf(s[i]) < 0 || i >= n) fail();
          i++;
          continue;
        }
        if (c < ' ') fail();
        i++;
      }
    }
    function value() {
      ws();
      var c = s[i];
      if (c === '{') {
        i++; ws();
        if (s[i] === '}') { i++; return; }
        for (;;) {
          ws();
          if (s[i] !== '"') fail();
          str(); ws();
          if (s[i] !== ':') fail();
          i++;
          value(); ws();
          if (s[i] === ',') { i++; continue; }
          if (s[i] === '}') { i++; return; }
          fail();
        }
      }
      if (c === '[') {
        i++; ws();
        if (s[i] === ']') { i++; return; }
        for (;;) {
          value(); ws();
          if (s[i] === ',') { i++; continue; }
          if (s[i] === ']') { i++; return; }
          fail();
        }
      }
      if (c === '"') return str();
      if (c === '-' || (c >= '0' && c <= '9')) {
        NUM.lastIndex = i;
        if (!NUM.exec(s)) fail();
        i = NUM.lastIndex;
        return;
      }
      var lits = ['true', 'false', 'null'];
      for (var k = 0; k < lits.length; k++) if (s.startsWith(lits[k], i)) { i += lits[k].length; return; }
      fail();
    }
    try {
      value(); ws();
      if (i < n) fail();
      return -1;
    } catch (e) {
      if (e && typeof e.at === 'number') return e.at;
      throw e;
    }
  }

  // "JSON, linha L, coluna C: motivo" (motivo do motor, sem a parte de posição)
  function message(text, e) {
    var why = String((e && e.message) || e).replace(/^JSON Parse error: /, '').replace(/ in JSON at position.*$/, '')
      .replace(/, ".*" is not valid JSON$/, '');
    var at = locate(text);
    if (at < 0) return 'JSON: ' + why;
    var before = text.slice(0, at), line = before.split('\n').length;
    return 'JSON, linha ' + line + ', coluna ' + (at - before.lastIndexOf('\n')) + ': ' + why;
  }

  return { locate: locate, message: message };
})();
