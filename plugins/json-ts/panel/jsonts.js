// jsonts.js: JSON → tipos TypeScript (com GlzShape)
var GlzJsonTs = (function () {
  'use strict';

  var SCALAR = { bool: 'boolean', int: 'number', float: 'number', string: 'string', null: 'unknown', any: 'unknown' };

  function generate(json, root, useType) {
    var v;
    try { v = JSON.parse(json); } catch (e) { return { error: GlzJsonErr.message(json, e) }; }
    root = GlzShape.pascal(root) || 'Root';
    var name = GlzShape.namer(), queue = [], blocks = [];
    name(root);

    function typeOf(s, hint) {
      if (s.kind === 'array') {
        var t = typeOf(s.of, GlzShape.singular(hint));
        return (/[ |]/.test(t) ? '(' + t + ')' : t) + '[]';
      }
      if (s.kind !== 'object') return SCALAR[s.kind];
      var n = name(hint || 'Type');
      queue.push({ name: n, shape: s });
      return n;
    }

    function body(fields) {
      if (!fields.length) return '{}';
      return '{\n' + fields.map(function (f) {
        var key = /^[A-Za-z_$][\w$]*$/.test(f.key) ? f.key : JSON.stringify(f.key);
        var t = typeOf(f.shape, GlzShape.pascal(f.key) || 'Type');
        return '  ' + key + (f.optional ? '?' : '') + ': ' + t + (f.nullable ? ' | null' : '') + ';';
      }).join('\n') + '\n}';
    }

    function decl(n, s) {
      if (s.kind !== 'object') return 'export type ' + n + ' = ' + typeOf(s, 'Item') + ';';
      return useType ? 'export type ' + n + ' = ' + body(s.fields) + ';' : 'export interface ' + n + ' ' + body(s.fields);
    }

    blocks.push(decl(root, GlzShape.infer(v)));
    while (queue.length) {
      var q = queue.shift();
      blocks.push(decl(q.name, q.shape));
    }
    return { out: blocks.join('\n\n') + '\n' };
  }

  return { generate: generate };
})();
