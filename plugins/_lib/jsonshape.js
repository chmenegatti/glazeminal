// jsonshape.js: forma de um JSON (tipos de cada campo, juntando os itens de
// listas) e nomes para gerar tipos (json-go, json-ts). O build copia este
// arquivo para o painel que o usa no index.html.
var GlzShape = (function () {
  'use strict';

  // Shape: {kind: 'null'|'bool'|'int'|'float'|'string'|'any'} |
  //        {kind: 'array', of} | {kind: 'object', fields: [{key, shape, optional, nullable}]}
  function infer(v) {
    if (v === null) return { kind: 'null' };
    if (typeof v === 'boolean') return { kind: 'bool' };
    if (typeof v === 'number') return { kind: Number.isInteger(v) ? 'int' : 'float' };
    if (typeof v === 'string') return { kind: 'string' };
    if (Array.isArray(v)) return { kind: 'array', of: v.map(infer).reduce(merge, { kind: 'null' }) };
    return { kind: 'object', fields: Object.keys(v).map(function (k) {
      return { key: k, shape: infer(v[k]), optional: false, nullable: v[k] === null };
    }) };
  }

  function merge(a, b) {
    if (a.kind === 'null') return b;
    if (b.kind === 'null') return a;
    if (a.kind === b.kind) {
      if (a.kind === 'array') return { kind: 'array', of: merge(a.of, b.of) };
      if (a.kind === 'object') return { kind: 'object', fields: mergeFields(a.fields, b.fields) };
      return a;
    }
    if ((a.kind === 'int' && b.kind === 'float') || (a.kind === 'float' && b.kind === 'int')) return { kind: 'float' };
    return { kind: 'any' };
  }

  function mergeFields(fa, fb) {
    var out = [], byKey = {};
    fa.forEach(function (f) {
      var g = { key: f.key, shape: f.shape, optional: f.optional, nullable: f.nullable };
      byKey[f.key] = g;
      out.push(g);
    });
    fb.forEach(function (f) {
      var g = byKey[f.key];
      if (!g) { g = { key: f.key, shape: f.shape, optional: true, nullable: f.nullable }; byKey[f.key] = g; out.push(g); return; }
      g.shape = merge(g.shape, f.shape);
      g.optional = g.optional || f.optional;
      g.nullable = g.nullable || f.nullable;
    });
    // campo que faltava do outro lado é opcional
    var inB = {};
    fb.forEach(function (f) { inB[f.key] = 1; });
    out.forEach(function (g) { if (!inB[g.key]) g.optional = true; });
    return out;
  }

  // palavras de uma chave: user_id, user-id, userId, UserID, HTTPServer
  function words(key) {
    return key.replace(/([a-z0-9])([A-Z])/g, '$1 $2').replace(/([A-Z]+)([A-Z][a-z])/g, '$1 $2')
      .split(/[\s_\-.]+/).filter(Boolean);
  }

  var INITIALISMS = { ID: 1, URL: 1, HTTP: 1, API: 1, JSON: 1, UUID: 1, IP: 1 };

  // nome exportado (Go) ou de tipo (TS); '' se a chave não serve de nome
  function pascal(key) {
    if (!/^[A-Za-z][A-Za-z0-9_\-]*$/.test(key)) return '';
    return words(key).map(function (w) {
      var up = w.toUpperCase();
      return INITIALISMS[up] ? up : up[0] + w.slice(1);
    }).join('');
  }

  // item de lista: Items → Item (simples, sem dicionário)
  function singular(name) { return name.length > 1 && /s$/.test(name) && !/ss$/.test(name) ? name.slice(0, -1) : name; }

  // erro do JSON.parse com a posição, quando o motor diz
  function parseError(e) {
    var m = /position (\d+)/.exec(e.message), why = e.message.replace(/ in JSON at position.*$/, '').replace(/^JSON Parse error: /, '');
    return m ? 'JSON, posição ' + m[1] + ': ' + why : 'JSON: ' + why;
  }

  // nomes de tipo sem repetir: X, X2, X3…
  function namer() {
    var used = {};
    return function (want) {
      var n = want || 'Type', i = 2;
      while (used[n]) n = (want || 'Type') + i++;
      used[n] = 1;
      return n;
    };
  }

  return { infer: infer, merge: merge, words: words, pascal: pascal, singular: singular, parseError: parseError, namer: namer };
})();
