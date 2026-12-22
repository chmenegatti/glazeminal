// tomljson.js: TOML ↔ JSON com o smol-toml (global SmolToml)
var GlzTomlJson = (function () {
  'use strict';

  function isJSON(t) { try { JSON.parse(t); return true; } catch (e) { return false; } }

  // JSON com inteiro grande do TOML (BigInt) escrito com todos os dígitos
  var MARK = '\u0000big:';
  function toJSON(v, indent) {
    var s = JSON.stringify(v, function (k, x) { return typeof x === 'bigint' ? MARK + x.toString() : x; }, indent);
    return s.replace(/"\\u0000big:(-?\d+)"/g, '$1') + '\n';
  }

  // caminho do primeiro null (TOML não tem null)
  function findNull(v, path) {
    if (v === null) return path || '(raiz)';
    if (typeof v !== 'object') return '';
    var keys = Object.keys(v);
    for (var i = 0; i < keys.length; i++) {
      var k = keys[i], p = Array.isArray(v) ? path + '[' + k + ']' : (path ? path + '.' + k : k);
      var r = findNull(v[k], p);
      if (r) return r;
    }
    return '';
  }

  function tomlError(e) {
    var m = String((e && e.message) || e).split('\n')[0].replace(/^Invalid TOML document: /, '');
    return e && e.line ? 'TOML, linha ' + e.line + ': ' + m : 'TOML: ' + m;
  }

  // dir: 'auto' | 't2j' | 'j2t'. Devolve {out, dir} ou {error}.
  function convert(text, dir, indent) {
    var d = dir === 'auto' ? (isJSON(text) ? 'j2t' : 't2j') : dir;
    if (!text.trim()) return { out: '', dir: d };
    if (d === 't2j') {
      try { return { out: toJSON(SmolToml.parse(text, { integersAsBigInt: 'asNeeded' }), indent), dir: d }; }
      catch (e) { return { error: tomlError(e) }; }
    }
    var v;
    try { v = JSON.parse(text); } catch (e) { return { error: GlzJsonErr.message(text, e) }; }
    if (v === null || typeof v !== 'object' || Array.isArray(v)) return { error: 'TOML precisa de um objeto na raiz' };
    var n = findNull(v, '');
    if (n) return { error: 'TOML não tem null (em ' + n + ')' };
    try { return { out: SmolToml.stringify(v), dir: d }; } catch (e) { return { error: 'TOML: ' + e.message }; }
  }

  return { convert: convert };
})();
