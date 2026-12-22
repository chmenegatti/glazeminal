// jsongo.js: JSON → structs Go (com GlzShape), no formato do gofmt
var GlzJsonGo = (function () {
  'use strict';

  var SCALAR = { bool: 'bool', int: 'int64', float: 'float64', string: 'string', null: 'any', any: 'any' };

  function generate(json, root, inline) {
    var v;
    try { v = JSON.parse(json); } catch (e) { return { error: GlzJsonErr.message(json, e) }; }
    root = GlzShape.pascal(root) || 'Root';
    var name = GlzShape.namer(), queue = [], blocks = [];
    name(root);

    // tipo Go de uma forma; objetos viram tipo novo (na fila) ou struct anônima
    function typeOf(s, hint, depth) {
      if (s.kind === 'array') return '[]' + typeOf(s.of, GlzShape.singular(hint), depth);
      if (s.kind !== 'object') return SCALAR[s.kind];
      if (inline) return structBody(s.fields, depth);
      var n = name(hint || 'Type');
      queue.push({ name: n, shape: s });
      return n;
    }

    // corpo "struct {…}" com os campos alinhados como o gofmt
    function structBody(fields, depth) {
      if (!fields.length) return 'struct{}';
      var tabs = '\t'.repeat(depth + 1), used = {}, n = 0, rows = [];
      fields.forEach(function (f) {
        var fname = GlzShape.pascal(f.key);
        if (!fname) fname = 'Field' + ++n;
        var base = fname, i = 2;
        while (used[fname]) fname = base + i++;
        used[fname] = 1;
        var t = typeOf(f.shape, fname, depth + 1);
        if (f.nullable && /^(bool|int64|float64|string)$/.test(t)) t = '*' + t;
        rows.push({ name: fname, type: t, tag: tag(f.key, f.optional) });
      });
      var out = [], i0 = 0;
      // blocos de linhas simples alinham entre si; campo de várias linhas quebra o bloco
      // (o nome dele entra no alinhamento do bloco de cima; o tipo não)
      function flush(end, multi) {
        var blk = rows.slice(i0, end), w1 = multi ? multi.name.length : 0, w2 = 0;
        blk.forEach(function (r) { w1 = Math.max(w1, r.name.length); w2 = Math.max(w2, r.type.length); });
        blk.forEach(function (r) { out.push(tabs + pad(r.name, w1) + ' ' + pad(r.type, w2) + ' ' + r.tag); });
        if (multi) out.push(tabs + pad(multi.name, w1) + ' ' + multi.type + ' ' + multi.tag);
      }
      rows.forEach(function (r, i) {
        if (r.type.indexOf('\n') >= 0) { flush(i, r); i0 = i + 1; }
      });
      flush(rows.length);
      return 'struct {\n' + out.join('\n') + '\n' + '\t'.repeat(depth) + '}';
    }

    var s = GlzShape.infer(v);
    blocks.push('type ' + root + ' ' + (s.kind === 'object' ? structBody(s.fields, 0) : typeOf(s, 'Item', 0)));
    while (queue.length) {
      var q = queue.shift();
      blocks.push('type ' + q.name + ' ' + structBody(q.shape.fields, 0));
    }
    return { out: blocks.join('\n\n') + '\n' };
  }

  // nome que o encoding/json aceita numa tag (isValidTag do Go); o resto
  // não tem como mapear: vira comentário
  function validTag(k) {
    if (!k) return false;
    for (var it = k[Symbol.iterator](), c = it.next(); !c.done; c = it.next()) {
      if (!/[\p{L}\p{N}]/u.test(c.value) && '!#$%&()*+-./:;<=>?@[]^_{|}~ '.indexOf(c.value) < 0) return false;
    }
    return true;
  }
  function tag(k, optional) {
    if (k === '-') return '`json:"-,' + (optional ? 'omitempty' : '') + '"`';
    if (!validTag(k)) return '// chave ' + JSON.stringify(k) + ' não cabe numa tag json';
    return '`json:"' + k + (optional ? ',omitempty' : '') + '"`';
  }

  function pad(s, w) { while (s.length < w) s += ' '; return s; }

  return { generate: generate };
})();
