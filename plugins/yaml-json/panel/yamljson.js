// yamljson.js: YAML ↔ JSON com o js-yaml (global jsyaml)
var GlzYamlJson = (function () {
  'use strict';

  function isJSON(t) { try { JSON.parse(t); return true; } catch (e) { return false; } }

  // dir: 'auto' | 'y2j' | 'j2y'. Devolve {out, dir} ou {error}.
  function convert(text, dir, indent) {
    var d = dir === 'auto' ? (isJSON(text) ? 'j2y' : 'y2j') : dir;
    if (!text.trim()) return { out: '', dir: d };
    if (d === 'y2j') {
      try {
        var docs = jsyaml.loadAll(text), v = docs.length === 1 ? docs[0] : docs;
        return { out: JSON.stringify(v === undefined ? null : v, null, indent) + '\n', dir: d };
      } catch (e) {
        return { error: e && e.name === 'YAMLException' && e.mark ? 'YAML, linha ' + (e.mark.line + 1) + ': ' + e.reason : 'YAML: ' + (e.message || e) };
      }
    }
    var v2;
    try { v2 = JSON.parse(text); } catch (e) { return { error: GlzJsonErr.message(text, e) }; }
    return { out: jsyaml.dump(v2, { indent: indent, lineWidth: -1, noRefs: true }), dir: d };
  }

  return { convert: convert };
})();
